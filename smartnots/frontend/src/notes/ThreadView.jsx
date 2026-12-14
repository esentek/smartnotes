// Açık açıklamanın ipliği: işaretli metin ve üç parça.

import { useState } from "react";

import { LanguageNoteLayout } from "./LanguageNoteLayout.jsx";
import { LanguageNoteView } from "./LanguageNoteView.jsx";
import { LanguageNotePaste } from "./LanguageNotePaste.jsx";
import { LanguagePromptBox } from "./LanguagePromptBox.jsx";
import { ThreadPart, move } from "./ThreadPart.jsx";
import { threadButton, threadButtonDanger } from "../ui.js";
import { MAX_TAGS, MAX_TURNS } from "./limits.js";
import { TagBox } from "./TagBox.jsx";
import { TurnEditor } from "./TurnEditor.jsx";

// DEFAULT_ORDER, parçaların varsayılan düzeni.
//
// Etiketler üstte: etiket CÜMLEYE ait, tek tek yazılara değil — işaretli
// cümlenin hemen altında durması bunu söylüyor (08 design → karar 6).
const DEFAULT_ORDER = ["tags", "free", "form"];

// ThreadView, bir açıklamanın ipliğini gösterir ve yazdırır.
//
// GÖVDENİN AKIŞINDA duruyor: bu bileşen gövdedeki bir widget
// dekorasyonunun içine React portal ile yazılıyor (aciklamaKatmani.js).
// Altındaki metin aşağı kayıyor, iplik metnin üstüne binmiyor —
// okunan cümleyle iplik arasındaki bağ böyle kuruluyor.
//
// ZEMİNİ GÖVDEDEN BİR TIK GRİ. Gövde beyaz; gri, "burası senin yazdığın
// yer" sınırını çiziyor ama dikkati metinden çalmıyor.
//
// ÜÇ PARÇA (11 design → karar 9): Etiketler · Açıklamalar · Dil notu.
//
// Önce tek listeydi: etiketler sabit üstte, altında bütün halkalar açık.
// Bir açıklamada hem birkaç serbest halka hem de yirmi kayıtlık bir dil
// notu olabiliyor; hepsi birden açık gelince kutu ekranı dolduruyor ve
// okunan makale gözden kayboluyor. Şimdi parçalar açılıp kapanıyor ve
// KAPALI geliyor.
//
// HALKA SIRASI SUNUCUDAN geliyor ve numaralar DEĞİŞMİYOR: bir halkaya
// verilen numara ömrü boyunca aynı kalıyor. Parça sırasını değiştirmek
// de bu numaralara dokunmuyor.
//
// BAŞLANGIÇ, ipliğin HANGİ İŞ İÇİN açıldığını söylüyor ve o işin parçası
// AÇIK doğuyor:
//
//   "aciklama"  yazı kutusu açık gelir
//   "etiket"    etiket kutusu açık gelir
//   "dilnotu"   dil notu parçası açık gelir
//   null        işarete tıklanarak açıldı; hiçbiri açılmaz
//
// Sebebi şu: kullanıcı balonda "Açıklama ekle"ye bastığında niyetini
// zaten söylemiş oluyor. Kutunun kapalı açılıp bir de "+ Açıklama
// ekle"ye bastırması, aynı kararı iki kere sordurmak demekti.
export function ThreadView({
  annotation,
  gate,
  start,
  onClose,
  onDrop,
  onChanged,
}) {
  const [err, setError] = useState("");

  const [tagBox, setTagBox] = useState(start === "etiket");
  const [askingRemove, setAskingRemove] = useState(false);
  const [draft, setDraft] = useState(start === "aciklama");
  const [running, setRunning] = useState(false);

  // promptKutusu, prompt üreticisinin açık olduğu.
  const [promptBox, setPromptBox] = useState(false);

  // yapistirma, dil notu parçasındaki yapıştırma alanının açık olduğu.
  //
  // PROMPT KUTUSU KAPANINCA AÇILIYOR: kullanıcı promptu almıştır,
  // sıradaki iş cevabı yapıştırmaktır ve bunun ekranda görünmesi
  // gerekiyor (11 design → karar 3).
  const [paste, setPaste] = useState(false);

  const [layoutOpen, setLayoutOpen] = useState(false);

  const turns = annotation.turns || [];
  const tags = annotation.tags || [];

  const languageNote = turns.find((h) => h.kind === "form") || null;
  const freeOnes = turns.filter((h) => h.kind !== "form");

  const full = turns.length >= MAX_TURNS;

  // acikParcalar, hangi parçanın açık olduğu.
  //
  // KAPALI BAŞLIYOR, yalnız niyetle açılan parça açık doğuyor.
  const [openParts, setOpenParts] = useState({
    free: start === "aciklama",
    form: start === "dilnotu",
  });

  // order, parçaların çizim sırası.
  //
  // SUNUCUDAN GELEN SIRA DOĞRU SAYILIYOR; yoksa ya da tanınmıyorsa
  // varsayılana düşülüyor — sıra bozuk diye ipliği çizmemek olmaz.
  const order = validOrder(annotation.partOrder);

  function toggle(part) {
    setOpenParts((o) => ({ ...o, [part]: !o[part] }));
  }

  // call, hatayı KENDİ gösteren çağrı: ipliğin altında kırmızı satır.
  //
  // Tek tıklamayla biten işler için doğru — etiket çıkarmak, halka
  // silmek, parça taşımak. Kullanıcının o anda yazmakta olduğu bir şey
  // yok, kaybedecek bir şey de yok.
  async function call(is) {
    setError("");
    setRunning(true);
    try {
      onChanged(await is());
    } catch (ex) {
      setError(ex.message);
    } finally {
      setRunning(false);
    }
  }

  // callOrThrow, hatayı YUTMAYAN çağrı: çağıran kendi gösteriyor.
  //
  // İÇİNDE YAZILMIŞ BİR ŞEY OLAN kutular bunu kullanıyor — yapıştırma
  // alanı ve düzen düzenleyicisi. `cagir` hatayı yutunca o kutular
  // isteğin BAŞARILI olduğunu sanıyor ve kendilerini kapatıyor;
  // kullanıcının yapıştırdığı metin ya da verdiği sıra o anda
  // kayboluyor. Bir test bu hatayı yakaladı.
  async function callOrThrow(is) {
    setError("");
    setRunning(true);
    try {
      onChanged(await is());
    } finally {
      setRunning(false);
    }
  }

  async function movePart(pos, direction) {
    const next = move(order, pos, direction);
    if (next === order) return;
    await call(() => gate.setPartOrder(annotation.id, next));
  }

  // removeWarning, kaldırmanın NE GÖTÜRECEĞİNİ sayan cümle.
  //
  // DİL NOTU DA SAYILIYOR: yirmi kayıtlık bir dil notunu "bir açıklama"
  // diye saymak, kullanıcıya ne kaybettiğini söylememek olurdu.
  function removeWarning() {
    const parts = [];
    if (freeOnes.length > 0) {
      parts.push(`${freeOnes.length} açıklama`);
    }
    if (languageNote) {
      parts.push("dil notu");
    }
    if (tags.length > 0) {
      parts.push(`${tags.length} etiket`);
    }

    if (parts.length === 0) return "Bu açıklama kaldırılacak.";

    // SON CÜMLE NEYİN GİTTİĞİNE GÖRE DEĞİŞİYOR. "Etiketler de gidecek"
    // ifadesi yalnız etiket varken gerekiyor: o durumda "bu açıklama
    // kaldırılacak" demek, giden şeyin etiketler olduğunu söylememek
    // olurdu ve kullanıcı bunu onaydan SONRA öğreniyordu (08 düzeltme).
    let closing;
    if (parts.length === 1 && tags.length > 0) {
      closing = "Kaldırırsan etiketler de gidecek.";
    } else if (parts.length === 2) {
      closing = "Kaldırırsan ikisi de gidecek.";
    } else {
      closing = "Kaldırırsan hepsi gidecek.";
    }

    return `Bu kutuda ${turkishList(parts)} var. ${closing}`;
  }

  return (
    <div
      // `contentEditable=false` kapsayıcıda da var (BodyEditor kutuyu
      // öyle kuruyor); burada bir kere daha söylemek, kutunun React
      // tarafından yeniden çizilmesi hâlinde de geçerli kalmasını
      // sağlıyor.
      contentEditable={false}
      suppressContentEditableWarning
      className="my-4 overflow-hidden rounded-2xl border border-threadLine bg-thread shadow-[0_1px_3px_rgba(21,33,40,0.06)]"
    >
      {/* BAŞLIK BANDI: ipliğin "neyin açıklaması" kısmı ile
          "açıklamanın kendisi" kısmını ayırıyor. */}
      <div className="flex items-start gap-3 border-b border-threadLine bg-card px-4 py-3">
        {/* Turkuaz şerit: gövdedeki alt çizginin aynı rengi. */}
        <span className="mt-0.5 h-[1.45rem] w-[3px] shrink-0 rounded-full bg-mark" />

        <div className="min-w-0 flex-1">
          {/* BAŞLIK BANDININ ZEMİNİ `card`: parçaların hiçbiriyle aynı
              değil. Üstteki "neyin açıklaması" kısmı ile içerideki üç
              parça böylece ilk bakışta ayrılıyor. */}
          <p className="mb-1 font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-ink/70">
            İşaretli cümle
          </p>

          {/* İŞARETLİ METİN BURADA YAZILI, gövdeden okunmuyor. Metin
              sunucuda kaydın içinde saklanıyor ve işi GÖSTERİM — konum
              bulmaya yaramıyor (07 design → karar 12). */}
          <p className="font-content text-[1.0625rem] italic leading-[1.6] text-mark">
            “{annotation.selectedText}”
          </p>
        </div>

        <div className="flex shrink-0 items-center gap-1">
          {/* ÜST BANTTAKİ İŞLER BÜTÜN AÇIKLAMAYI İLGİLENDİRİYOR, tek
              tek yazıları değil (08 design → karar 6).
              "Dil notu ekle" de burada: dil notu bir açıklamanın
              parçası, alternatifi değil — seçim balonuna konsaydı
              kullanıcı önce hangisini açacağına karar etmek zorunda
              kalırdı (11 design → karar 1). */}
          <button
            type="button"
            onClick={() => setTagBox(true)}
            disabled={tags.length >= MAX_TAGS}
            title={
              tags.length >= MAX_TAGS
                ? `Bu açıklamada etiket sınırı doldu (${MAX_TAGS}).`
                : "Bu cümleye etiket ekle"
            }
            className={threadButton}
          >
            Etiket ekle
          </button>

          <button
            type="button"
            onClick={() => {
              setPromptBox(true);
              setOpenParts((o) => ({ ...o, form: true }));
            }}
            disabled={full && !languageNote}
            title={
              languageNote
                ? "Yeni bir prompt hazırla — cevabı Dil notu bölümüne yapıştırırsın"
                : "Bu cümleyi kendi yapay zeka aracında çözümlet"
            }
            className={threadButton}
          >
            {languageNote ? "Yeni dil promptu" : "Dil notu ekle"}
          </button>

          <button
            type="button"
            onClick={() => setAskingRemove(true)}
            title="Açıklamayı kaldır — cümle yerinde kalır"
            className={threadButtonDanger}
          >
            Kaldır
          </button>

          <button
            type="button"
            onClick={onClose}
            aria-label="İpliği kapat"
            title="Kapat — işaret metinde kalıyor"
            className="rounded-lg px-1.5 py-1 text-base leading-4 text-muted hover:bg-thread hover:text-ink"
          >
            ✕
          </button>
        </div>
      </div>

      {/* ONAY SATIRI PENCERE DEĞİL, ŞERİT: iplik zaten gövdenin
          akışında duran bir kutu; onu bir ekran penceresiyle örtmek,
          kullanıcının neyi kaldırdığını görmesini engellerdi. */}
      {askingRemove && (
        <div className="border-b border-red-200 bg-red-50 px-4 py-3">
          <p className="text-sm leading-6 text-red-800">{removeWarning()}</p>
          <p className="mt-0.5 text-sm leading-6 text-red-700/80">
            Cümlenin kendisi yerinde kalıyor; giden şey altındaki çizgi ve bu
            kutu. Geri alınamaz.
          </p>

          {tags.length > 0 && (
            <p className="mt-0.5 text-sm leading-6 text-red-700/80">
              Aynı etiket başka notlardaki cümlelerde duruyorsa orada kalıyor.
            </p>
          )}

          <div className="mt-2.5 flex items-center gap-2">
            <button
              type="button"
              onClick={() => {
                setAskingRemove(false);
                onDrop();
              }}
              className="rounded-lg bg-red-700 px-3 py-1 text-xs font-medium text-white hover:opacity-90"
            >
              Evet, kaldır
            </button>
            <button
              type="button"
              onClick={() => setAskingRemove(false)}
              className="rounded-lg border border-red-200 bg-white px-3 py-1 text-xs font-medium text-red-800 hover:bg-red-50"
            >
              Hayır
            </button>
          </div>
        </div>
      )}

      <div className="space-y-3 px-4 py-3.5">
        {order.map((part, i) => {
          const shared = {
            part,
            isFirst: i === 0,
            isLast: i === order.length - 1,
            onUp: () => movePart(i, -1),
            onDown: () => movePart(i, 1),
          };

          // BOŞ PARÇA HİÇ ÇİZİLMİYOR. Tek serbest halkası olan bir
          // açıklamada üç kapalı başlık görünmez. Etiketler ve dil notu
          // için giriş üst bantta duruyor, yani kullanıcı onları
          // kutunun içinden bulmak zorunda değil.
          if (part === "tags") {
            if (tags.length === 0 && !tagBox) return null;
            return (
              <ThreadPart key={part} {...shared} count={0} open>
                <TagPart
                  tags={tags}
                  boxOpen={tagBox}
                  onClose={() => setTagBox(false)}
                  onAdd={(name) => call(() => gate.addTag(annotation.id, name))}
                  onRemove={(name) =>
                    call(() => gate.removeTag(annotation.id, name))
                  }
                />
              </ThreadPart>
            );
          }

          if (part === "form") {
            // BOŞ PARÇA ÇİZİLMİYOR — ama yapıştırma bekliyorsa boş
            // değil: kullanıcı promptu almış, cevabı buraya koyacak.
            if (!languageNote && !paste) return null;
            return (
              <ThreadPart
                key={part}
                {...shared}
                count={languageNote ? 1 : 0}
                summary={languageNoteSummary(languageNote)}
                open={openParts.form}
                onToggle={() => toggle("form")}
              >
                <LanguageNotePart
                  turn={languageNote}
                  pasteOpen={paste}
                  onOpenPaste={() => setPaste(true)}
                  onPasteClose={() => setPaste(false)}
                  onAdd={(schema, text) =>
                    callOrThrow(() => gate.setForm(annotation.id, schema, text))
                  }
                  layoutOpen={layoutOpen}
                  onLayout={() => setLayoutOpen(true)}
                  onLayoutClose={() => setLayoutOpen(false)}
                  onSave={(name, fieldOrder, groups) =>
                    callOrThrow(() =>
                      gate.setFormLayout(
                        annotation.id,
                        languageNote.id,
                        name,
                        fieldOrder,
                        groups,
                      ),
                    )
                  }
                  onDelete={() =>
                    call(() => gate.deleteTurn(annotation.id, languageNote.id))
                  }
                />
              </ThreadPart>
            );
          }

          return (
            <ThreadPart
              key={part}
              {...shared}
              count={freeOnes.length}
              open={openParts.free}
              onToggle={() => toggle("free")}
            >
              <FreePart
                turns={freeOnes}
                draft={draft}
                full={full}
                running={running}
                onOpenDraft={() => {
                  setDraft(true);
                  setOpenParts((o) => ({ ...o, free: true }));
                }}
                onDraftClose={() => setDraft(false)}
                onSave={(doc) => call(() => gate.addTurn(annotation.id, doc))}
                onUpdate={(turnId, doc) =>
                  call(() => gate.updateTurn(annotation.id, turnId, doc))
                }
                onDelete={(turnId) =>
                  call(() => gate.deleteTurn(annotation.id, turnId))
                }
              />
            </ThreadPart>
          );
        })}

        {err && <p className="text-xs leading-5 text-red-700">{err}</p>}
      </div>

      {promptBox && (
        <LanguagePromptBox
          selectedText={annotation.selectedText}
          onClose={() => setPromptBox(false)}
          // KOPYALAYINCA YAPIŞTIRMA ALANI AÇILIYOR: kullanıcı kutuyu
          // kapattığında sıradaki adım gözünün önünde duruyor.
          onCopied={() => {
            setPaste(true);
            setOpenParts((o) => ({ ...o, form: true }));
          }}
          // Prompt üretmeden doğrudan yapıştırma: cevap günler önce
          // alınmış olabilir.
          onAnswerReady={() => {
            setPromptBox(false);
            setPaste(true);
            setOpenParts((o) => ({ ...o, form: true }));
          }}
        />
      )}
    </div>
  );
}

// languageNoteSummary, dil notu parçasının başlığındaki özet.
//
// "(1)" YAZMIYOR. Bir açıklamada zaten en fazla bir dil notu var, yani
// o sayı hiçbir şey anlatmıyordu. Burada işe yarayan bilgi şema ve kaç
// soru sorulduğu.
function languageNoteSummary(languageNote) {
  if (!languageNote?.form) return "— yapıştırma bekliyor";

  // KULLANICININ VERDİĞİ AD varsa o kazanıyor ve BÜYÜK yazılıyor: şema
  // ile soru sayısı uygulamanın bildiği şeyler, ad kullanıcının
  // bildiği şey. Önce ikisi de aynı küçük soluk puntodaydı ve verilen
  // ad başlıkta kaybolmuştu.
  const name = languageNote.form.label?.trim();
  if (name) {
    return (
      <span className="text-[0.9375rem] font-semibold normal-case tracking-normal text-mark">
        {name}
      </span>
    );
  }

  const schema = languageNote.form.schemaId === "word" ? "kelime" : "cümle";
  const entry = languageNote.form.entries?.length || 0;
  if (entry === 0) return schema;
  return `${schema} · ${entry} soru`;
}

// türkçeListe, parçaları Türkçe okunacak biçimde birleştirir.
//
// "1 açıklama, dil notu, 1 etiket" değil "1 açıklama, dil notu ve
// 1 etiket": son öğeden önce "ve" gelmezse cümle liste gibi değil
// kesik gibi okunuyor.
function turkishList(parts) {
  if (parts.length <= 1) return parts.join("");
  return parts.slice(0, -1).join(", ") + " ve " + parts.at(-1);
}

// validOrder, saklanan parça sırasını çizilebilir hâle getirir.
//
// Tanınmayan ad atılıyor, eksik kalan parçalar varsayılan sıradaki
// yerlerinden sona ekleniyor. Sunucudaki `NormalizePartOrder`'ın aynısı;
// istemcide de olması gerekiyor çünkü eski kayıtlarda bu alan hiç yok.
function validOrder(given) {
  const order = [];
  for (const p of given || []) {
    if (DEFAULT_ORDER.includes(p) && !order.includes(p)) order.push(p);
  }
  if (order.length === 0) return DEFAULT_ORDER;
  for (const p of DEFAULT_ORDER) {
    if (!order.includes(p)) order.push(p);
  }
  return order;
}

// TagPart, etiketler parçasının gövdesi.
function TagPart({ tags, boxOpen, onClose, onAdd, onRemove }) {
  return (
    <>
      {tags.length > 0 && (
        <ul className="flex flex-wrap gap-1.5">
          {tags.map((e) => (
            <li key={e}>
              <span className="inline-flex items-center gap-1 rounded-lg border border-threadLine bg-white px-2.5 py-1 font-label text-[0.8125rem] font-medium text-mark">
                #{e}
                <button
                  type="button"
                  onClick={() => onRemove(e)}
                  aria-label={e + " etiketini kaldır"}
                  title="Bu cümleden kaldır — başka notlardaki aynı etiket kalır"
                  className="text-muted hover:text-red-700"
                >
                  ✕
                </button>
              </span>
            </li>
          ))}
        </ul>
      )}

      {boxOpen && (
        <div className="mt-2 max-w-xs">
          <TagBox current={tags} onAdd={onAdd} onClose={onClose} />
        </div>
      )}
    </>
  );
}

// FreePart, kullanıcının kendi yazdığı halkalar.
function FreePart({
  turns,
  draft,
  full,
  running,
  onOpenDraft,
  onDraftClose,
  onSave,
  onUpdate,
  onDelete,
}) {
  return (
    <>
      {turns.length === 0 && !draft && (
        <p className="mb-2.5 text-xs leading-5 text-muted">
          Bu cümle için henüz bir şey yazmadın. İlk açıklamanı yaz.
        </p>
      )}

      {/* Halkalar arasında NEFES VAR: bitişik durduklarında iki ayrı
          açıklama tek bir kutu gibi okunuyordu. */}
      <div className="space-y-4">
        {turns.map((h, i) => (
          <TurnEditor
            key={h.id}
            doc={h.payload}
            tag={"Açıklama " + (i + 1)}
            onSave={(doc) => onUpdate(h.id, doc)}
            // SİLME ONAYI YOK ve bu bilinçli: silinen şey tek bir
            // halka, açıklamanın kendisi değil. Onay penceresi
            // gövdedeki AÇIKLAMA silmede var (07 design → karar 8).
            onDelete={() => onDelete(h.id)}
          />
        ))}

        {draft && (
          <TurnEditor
            next
            doc={null}
            tag={"Açıklama " + (turns.length + 1)}
            autoFocus
            placeholder="Bu cümle için söyleyeceğin…"
            onSave={async (doc) => {
              await onSave(doc);
              onDraftClose();
            }}
            onCancel={onDraftClose}
          />
        )}
      </div>

      {!draft && (
        <div className="mt-3.5 flex items-center gap-2">
          <button
            type="button"
            onClick={onOpenDraft}
            disabled={full || running}
            className={
              full
                ? "cursor-not-allowed rounded-lg border border-threadLine px-3 py-1 text-xs font-medium text-muted opacity-60"
                : "rounded-lg border border-threadLine bg-white px-3 py-1 text-xs font-medium text-mark shadow-sm hover:border-mark"
            }
          >
            + Açıklama ekle
          </button>

          {full && (
            <p className="text-xs leading-5 text-muted">
              Bu iplikte açıklama sınırı doldu ({MAX_TURNS}).
            </p>
          )}
        </div>
      )}
    </>
  );
}

// LanguageNotePart, dil notu parçasının gövdesi.
//
// ÜÇ HÂLİ VAR:
//
//   dil notu yok,  yapıştırma açık   -> yalnız yapıştırma alanı
//   dil notu var,  yapıştırma kapalı -> form + "Cevabı yapıştır" düğmesi
//   dil notu var,  yapıştırma açık   -> form + yapıştırma alanı (tazeleme)
function LanguageNotePart({
  turn,
  pasteOpen,
  onOpenPaste,
  onPasteClose,
  onAdd,
  layoutOpen,
  onLayout,
  onLayoutClose,
  onSave,
  onDelete,
}) {
  // silSoruluyor, silme onayının açık olduğu.
  //
  // ONAY VAR, serbest halkada yoksa da. Serbest halkayı silmek tek bir
  // yazıyı siliyor; dil notu yirmi kayıtlık bir birikim olabiliyor ve
  // geri getirmenin tek yolu bütün sohbeti yeniden yapıştırmak.
  const [askingDelete, setAskingDelete] = useState(false);

  const form = turn?.form || null;
  const schema = form?.schemaId === "word" ? "kelime / deyim" : "cümle";
  const entryCount = form?.entries?.length || 0;

  return (
    <div className="space-y-2.5">
      {form && (
        <div className="flex flex-wrap items-center gap-1.5">
          <p className="flex-1 text-xs leading-5 text-muted">
            Şema: {schema}
            {entryCount > 0 && ` · ${entryCount} soru-cevap`}
          </p>

          {!pasteOpen && (
            <button
              type="button"
              onClick={onOpenPaste}
              title="Sohbette yeni soru sorduysan, dönen cevabı buradan yapıştır"
              className={threadButton}
            >
              Cevabı yapıştır
            </button>
          )}

          <button
            type="button"
            onClick={layoutOpen ? onLayoutClose : onLayout}
            title="Kutuların sırasını değiştir, soruları başlık altında grupla"
            className={threadButton}
          >
            {layoutOpen ? "Düzeni kapat" : "Düzeni değiştir"}
          </button>

          {/* AYRI SİLME UCU YOK: dil notu da bir halka, var olan halka
              silme yolundan gidiyor. */}
          <button
            type="button"
            onClick={() => setAskingDelete(true)}
            title="Dil notunu sil — açıklamanın kendisi kalır"
            className={threadButtonDanger}
          >
            Sil
          </button>
        </div>
      )}

      {askingDelete && (
        <div className="rounded-xl border border-red-200 bg-red-50 px-3.5 py-3">
          <p className="text-sm leading-6 text-red-800">
            Bu dil notu silinecek
            {entryCount > 0 &&
              `: ${schema} çözümlemesi ve ${entryCount} soru-cevap`}
            .
          </p>
          <p className="mt-0.5 text-sm leading-6 text-red-700/80">
            Geri alınamaz. Geri getirmenin tek yolu sohbetteki cevabı yeniden
            yapıştırmak — sohbeti kapattıysan o da gitmiş olur. İşaretli cümle,
            etiketler ve kendi yazdığın açıklamalar yerinde kalıyor.
          </p>

          <div className="mt-2.5 flex items-center gap-2">
            <button
              type="button"
              onClick={() => {
                setAskingDelete(false);
                onDelete();
              }}
              className="rounded-lg bg-red-700 px-3 py-1 text-xs font-medium text-white hover:opacity-90"
            >
              Evet, sil
            </button>
            <button
              type="button"
              onClick={() => setAskingDelete(false)}
              className="rounded-lg border border-red-200 bg-white px-3 py-1 text-xs font-medium text-red-800 hover:bg-red-50"
            >
              Hayır
            </button>
          </div>
        </div>
      )}

      {pasteOpen && (
        <LanguageNotePaste
          currentSchema={form?.schemaId}
          entryCount={entryCount}
          onAdd={onAdd}
          onClose={onPasteClose}
        />
      )}

      {layoutOpen && form && (
        <LanguageNoteLayout
          form={form}
          onSave={onSave}
          onClose={onLayoutClose}
        />
      )}

      {form && <LanguageNoteView form={form} />}
    </div>
  );
}
