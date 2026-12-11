// Açık açıklamanın ipliği: işaretli metin ve halkalar.

import { useState } from "react";

import { notes as notesApi } from "../api/notes.js";
import { MAX_TAGS, MAX_TURNS } from "./limits.js";
import { TagBox } from "./TagBox.jsx";
import { TurnEditor } from "./TurnEditor.jsx";

// ThreadView, bir açıklamanın ipliğini gösterir ve yazdırır.
//
// GÖVDENİN AKIŞINDA duruyor: bu bileşen gövdedeki bir widget
// dekorasyonunun içine React portal ile yazılıyor (aciklamaKatmani.js).
// Altındaki metin aşağı kayıyor, iplik metnin üstüne binmiyor —
// okunan cümleyle iplik arasındaki bağ böyle kuruluyor.
//
// ZEMİNİ GÖVDEDEN BİR TIK GRİ. Gövde beyaz; gri, "burası senin yazdığın
// yer" sınırını çiziyor ama dikkati metinden çalmıyor — okunan şey hâlâ
// makale.
//
// HALKA SIRASI SUNUCUDAN geliyor ve numaralar DEĞİŞMİYOR: bir halkaya
// verilen numara ömrü boyunca aynı kalıyor. Aradan bir halka silinince
// kalanların numarası kaymıyor, yoksa açık bir ipliğin numaraları
// kullanıcının gözü önünde değişirdi.
//
// BAŞLANGIÇ, ipliğin HANGİ İŞ İÇİN açıldığını söylüyor ve kutu o işe
// hazır doğuyor (08 düzeltme):
//
//   "aciklama"  yazı kutusu açık gelir
//   "etiket"    etiket kutusu açık gelir
//   null        işarete tıklanarak açıldı; hiçbiri açılmaz
//
// Sebebi şu: kullanıcı balonda "Açıklama ekle"ye bastığında niyetini
// zaten söylemiş oluyor. Kutunun kapalı açılıp bir de "+ Açıklama
// ekle"ye bastırması, aynı kararı iki kere sordurmak demekti.
export function ThreadView({
  aciklama,
  noteId,
  baslangic,
  onKapat,
  onKaldir,
  onDegisti,
}) {
  const [hata, setHata] = useState("");

  // etiketKutusu, etiket ekleme kutusunun açık olduğu.
  const [etiketKutusu, setEtiketKutusu] = useState(baslangic === "etiket");

  // kaldirSoruluyor, açıklamayı kaldırma onayının açık olduğu.
  const [kaldirSoruluyor, setKaldirSoruluyor] = useState(false);
  const [taslak, setTaslak] = useState(baslangic === "aciklama");
  const [calisiyor, setCalisiyor] = useState(false);

  const halkalar = aciklama.turns || [];
  const etiketler = aciklama.tags || [];
  const dolu = halkalar.length >= MAX_TURNS;

  // kaldirUyarisi, kaldırmanın NE GÖTÜRECEĞİNİ sayan cümle.
  //
  // ETİKET DE SAYILIYOR. Önce yalnız yazılar sayılıyordu: yazısı
  // olmayan ama etiketli bir kutuda ekranda "bu açıklama
  // kaldırılacak" yazıyordu, oysa o anda giden şey etiketlerdi ve
  // kullanıcı ne kaybettiğini onaydan sonra öğreniyordu.
  function kaldirUyarisi() {
    const y = halkalar.length;
    const e = etiketler.length;

    if (y > 0 && e > 0) {
      return `Bu kutuda ${y} açıklama ve ${e} etiket var. Kaldırırsan ikisi de gidecek.`;
    }
    if (y > 0) {
      return `Bu kutuda ${y} açıklama var. Kaldırırsan hepsi gidecek.`;
    }
    if (e > 0) {
      return `Bu kutuda ${e} etiket var. Kaldırırsan etiketler de gidecek.`;
    }
    return "Bu açıklama kaldırılacak.";
  }

  async function cagir(is) {
    setHata("");
    setCalisiyor(true);
    try {
      onDegisti(await is());
    } catch (ex) {
      setHata(ex.message);
    } finally {
      setCalisiyor(false);
    }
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
      {/* BAŞLIK BANDI.
          Kendi zemini var ve gövdeden bir ton açık: ipliğin "neyin
          açıklaması" kısmı ile "açıklamanın kendisi" kısmı ilk bakışta
          ayrılıyor. Önce ikisi tek bir metin yığını gibi okunuyordu. */}
      <div className="flex items-start gap-3 border-b border-threadLine bg-white/70 px-4 py-3">
        {/* Turkuaz şerit: gövdedeki alt çizginin aynı rengi. İpliğin
            hangi işarete ait olduğunu renk de söylüyor. */}
        <span className="mt-0.5 h-[1.45rem] w-[3px] shrink-0 rounded-full bg-mark" />

        <div className="min-w-0 flex-1">
          {/* BAŞLIK YAZI TİPİ AYRI (Manrope) ve bir tık BÜYÜK.
              Önce 10 piksellik Inter'di: büyük harfle yazılan bu
              kadar küçük bir yazı okunmuyor, bakılıp geçiliyordu. */}
          <p className="mb-1 font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-muted">
            İşaretli cümle
          </p>

          {/* İŞARETLİ METİN BURADA YAZILI, gövdeden okunmuyor.
              Kullanıcı hangi açıklamanın ipliğine baktığını görüyor;
              dahası açıklamalı cümle uzunsa iplik kendi başlığıyla
              duruyor. Metin sunucuda kaydın içinde saklanıyor ve işi
              GÖSTERİM — konum bulmaya yaramıyor (07 design → karar 12). */}
          <p className="font-content text-[1.0625rem] italic leading-[1.6] text-mark">
            “{aciklama.selectedText}”
          </p>
        </div>

        <div className="flex shrink-0 items-center gap-1">
          {/* KALDIR: açıklamanın kendisini söküyor, metni DEĞİL.
              Halkaların tek tek silinmesi açıklamayı bitirmiyordu —
              işaret ve çizgi yerinde kalıyordu ve kullanıcının onu
              kaldıracak bir yolu yoktu. */}
          {/* ETİKET EKLE ve KALDIR üst bantta, yan yana: ikisi de
              BÜTÜN açıklamayı ilgilendiren işler, tek tek yazıları
              değil (08 design → karar 6). */}
          <button
            type="button"
            onClick={() => setEtiketKutusu(true)}
            disabled={etiketler.length >= MAX_TAGS}
            title={
              etiketler.length >= MAX_TAGS
                ? `Bu açıklamada etiket sınırı doldu (${MAX_TAGS}).`
                : "Bu cümleye etiket ekle"
            }
            className="rounded-lg px-2.5 py-1 font-label text-[0.8125rem] font-semibold text-muted hover:bg-white hover:text-mark disabled:cursor-not-allowed disabled:opacity-50"
          >
            Etiket ekle
          </button>

          <button
            type="button"
            onClick={() => setKaldirSoruluyor(true)}
            title="Açıklamayı kaldır — cümle yerinde kalır"
            className="rounded-lg px-2.5 py-1 font-label text-[0.8125rem] font-semibold text-muted hover:bg-red-50 hover:text-red-700"
          >
            Kaldır
          </button>

          <button
            type="button"
            onClick={onKapat}
            aria-label="İpliği kapat"
            title="Kapat — işaret metinde kalıyor"
            className="rounded-lg px-1.5 py-1 text-base leading-4 text-muted hover:bg-thread hover:text-ink"
          >
            ✕
          </button>
        </div>
      </div>

      {/* ONAY SATIRI PENCERE DEĞİL, ŞERİT.
          İplik zaten gövdenin akışında duran bir kutu; onu bir ekran
          penceresiyle örtmek, kullanıcının neyi kaldırdığını
          görmesini engellerdi. Şerit açıklamanın üstünde duruyor ve
          işaretli cümle gözünün önünde kalıyor. */}
      {kaldirSoruluyor && (
        <div className="border-b border-red-200 bg-red-50 px-4 py-3">
          <p className="text-sm leading-6 text-red-800">{kaldirUyarisi()}</p>
          <p className="mt-0.5 text-sm leading-6 text-red-700/80">
            Cümlenin kendisi yerinde kalıyor; giden şey altındaki çizgi ve
            bu kutu. Geri alınamaz.
          </p>

          {/* ETİKET YALNIZ BURADAN KALKIYOR. Etiket bir KAYIT değil,
              cümleye takılan bir ad: aynı ad başka notlardaki
              cümlelerde de olabilir ve onlara dokunulmuyor. Bunu
              yazmak gerekiyordu — "etiketler gidecek" cümlesi tek
              başına "o etiket defterden siliniyor" gibi okunuyor. */}
          {etiketler.length > 0 && (
            <p className="mt-0.5 text-sm leading-6 text-red-700/80">
              Aynı etiketler başka notlardaki cümlelerde duruyorsa orada
              kalıyor.
            </p>
          )}

          <div className="mt-2.5 flex items-center gap-2">
            <button
              type="button"
              onClick={() => {
                setKaldirSoruluyor(false);
                onKaldir();
              }}
              className="rounded-lg bg-red-700 px-3 py-1 text-xs font-medium text-white hover:opacity-90"
            >
              Evet, kaldır
            </button>
            <button
              type="button"
              onClick={() => setKaldirSoruluyor(false)}
              className="rounded-lg border border-red-200 bg-white px-3 py-1 text-xs font-medium text-red-800 hover:bg-red-50"
            >
              Hayır
            </button>
          </div>
        </div>
      )}

      <div className="px-4 py-3.5">
        {/* ETİKETLER CÜMLENİN HEMEN ALTINDA, açıklamaların ÜSTÜNDE.

            Önce en altta, "+ Açıklama ekle"nin üstündeydi ve orada
            yanlış şeyin parçası gibi okunuyordu: kutunun dibindeki
            bir yazı, son açıklamanın eki sanılıyor.

            Etiket CÜMLEYE ait — tek tek yazılara değil (08 design →
            karar 6). Yeri de bunu söylemeli: işaretli cümle, hemen
            altında cümlenin etiketleri, sonra cümle hakkında
            yazılanlar. */}
        {(etiketler.length > 0 || etiketKutusu) && (
          <div className="mb-4 border-b border-threadLine pb-3.5">
            <p className="mb-2 font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-muted">
              Etiketler
            </p>

            {etiketler.length > 0 && (
              <ul className="flex flex-wrap gap-1.5">
                {etiketler.map((e) => (
                  <li key={e} className="group/etiket">
                    <span className="inline-flex items-center gap-1 rounded-lg border border-threadLine bg-white px-2.5 py-1 font-label text-[0.8125rem] font-medium text-mark">
                      #{e}
                      <button
                        type="button"
                        onClick={() =>
                          cagir(() =>
                            notesApi.removeTag(noteId, aciklama.id, e),
                          )
                        }
                        aria-label={e + ' etiketini kaldır'}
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

            {etiketKutusu && (
              <div className="mt-2 max-w-xs">
                <TagBox
                  mevcut={etiketler}
                  onEkle={async (ad) => {
                    await cagir(() =>
                      notesApi.addTag(noteId, aciklama.id, ad),
                    );
                  }}
                  onKapat={() => setEtiketKutusu(false)}
                />
              </div>
            )}
          </div>
        )}

        {halkalar.length === 0 && !taslak && (
          <p className="mb-2.5 text-xs leading-5 text-muted">
            Bu cümle için henüz bir şey yazmadın. İlk açıklamanı yaz.
          </p>
        )}

        {/* Halkalar arasında NEFES VAR: bitişik durduklarında iki ayrı
            açıklama tek bir kutu gibi okunuyordu. */}
        <div className="space-y-4">
          {halkalar.map((h, i) => (
            <TurnEditor
              key={h.id}
              belge={h.payload}
              etiket={"Açıklama " + (i + 1)}
              onKaydet={(belge) =>
                cagir(() =>
                  notesApi.updateTurn(noteId, aciklama.id, h.id, belge),
                )
              }
              // SİLME ONAYI YOK ve bu bilinçli: silinen şey tek bir
              // halka, açıklamanın kendisi değil. Onay penceresi
              // gövdedeki AÇIKLAMA silmede var — orada kaybolan şey
              // ipliğin tamamı (07 design → karar 8).
              onSil={() =>
                cagir(() => notesApi.deleteTurn(noteId, aciklama.id, h.id))
              }
            />
          ))}

          {taslak && (
            <TurnEditor
              yeni
              belge={null}
              etiket={"Açıklama " + (halkalar.length + 1)}
              otomatikOdak
              yerTutucu="Bu cümle için söyleyeceğin…"
              onKaydet={async (belge) => {
                await cagir(() => notesApi.addTurn(noteId, aciklama.id, belge));
                setTaslak(false);
              }}
              onVazgec={() => setTaslak(false)}
            />
          )}
        </div>

        {hata && <p className="mt-2.5 text-xs leading-5 text-red-700">{hata}</p>}

        {!taslak && (
          <div className="mt-3.5 flex items-center gap-2">
            <button
              type="button"
              onClick={() => setTaslak(true)}
              disabled={dolu || calisiyor}
              className={
                dolu
                  ? "cursor-not-allowed rounded-lg border border-threadLine px-3 py-1 text-xs font-medium text-muted opacity-60"
                  : "rounded-lg border border-threadLine bg-white px-3 py-1 text-xs font-medium text-mark shadow-sm hover:border-mark"
              }
            >
              + Açıklama ekle
            </button>

            {dolu && (
              <p className="text-xs leading-5 text-muted">
                Bu iplikte açıklama sınırı doldu ({MAX_TURNS}).
              </p>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
