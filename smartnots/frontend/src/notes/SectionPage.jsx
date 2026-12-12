// Bölüm sayfası: bölümün adı, işlemleri ve doğrudan yazılabilir
// gövdesi (ADR-0036).

import { useCallback, useEffect, useRef, useState } from "react";

import { notes as notesApi } from "../api/notes.js";
import {
  numarala,
  sayfaSayisi,
  sections as sectionsApi,
} from "../api/sections.js";
import { araBasliklar } from "./araBasliklar.js";
import { BosEkran } from "../ui/BosEkran.jsx";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, field, ghost, kolon } from "../ui.js";
import { AddHeadingDialog } from "./AddHeadingDialog.jsx";
import { AddSectionDialog } from "./AddSectionDialog.jsx";
import { bolumKapisi } from "./aciklamaKapisi.js";
import { BodyEditor } from "./BodyEditor.jsx";
import {
  ayniMi,
  BOS_BELGE,
  plainText,
  resimleriSatirIciYap,
} from "./document.js";
import { EditorToolbar } from "./EditorToolbar.jsx";
import { MAX_BODY } from "./limits.js";
import { TagRail } from "./TagRail.jsx";

// Not sayfasıyla AYNI iki sabit: tipografi ve oto-kayıt süresi.
//
// İkisi de orada yorumlarıyla anlatılıyor; burada tekrarlanmıyor ama
// DEĞERLERİ aynı olmak zorunda — bölüm bir sayfa ve notun birinci
// sayfasıyla aynı okuma deneyimini vermeli. Ayrı düşerse kullanıcı
// sayfa değiştirdiğinde yazı boyu zıplar.
const GOVDE_TIPI = "font-content text-[1.1875rem] leading-[1.8]";
const OTO_KAYIT_MS = 1200;

// SectionPage, bir bölümü gösterir ve düzenletir.
//
// NOT SAYFASINDAN ÜÇ ŞEYİ YOK ve her birinin sebebi ayrı:
//
//   kaynaklar   kaynak nota ait, sayfaya degil: bir makalenin
//               adresi butun bolumleri icin ayni.
//   statu       okuma statusu nota ait (ADR-0036 Non-Goals).
//   tasima      konu basligina tasima nota ait; bolum notunun
//               icinde tasiniyor ve o SIRA degistirmek.
//
// Bunun yerine SIRA DEĞİŞTİRME var, notta olmayan bir işlem.
export function SectionPage({
  noteId,
  sectionId,
  onChanged,
  onEtiket,
  onSayfa,
  onBolumSec,
  onSilindi,
}) {
  const [bolum, setBolum] = useState(null);
  const [liste, setListe] = useState([]);

  // not, bölümün bağlı olduğu notun künyesi.
  //
  // ÜÇÜNCÜ İSTEK ve gerekçesi iki ayrı şey: ağaç notun konu başlığını
  // ve statüsünü bilmek zorunda (satır kendi yerinde görünsün diye),
  // kullanıcı da hangi notun içinde olduğunu görmek zorunda.
  //
  // Bölümün kaydında bu bilgiler YOK ve olması da istenmedi: notun
  // konu başlığı bölüme kopyalanmıyor (10 design → karar 11).
  const [not, setNot] = useState(null);
  const [err, setErr] = useState("");

  // yok, adresteki kimlik bu kullanıcıda karşılık bulmadı. `err`'den
  // AYRI: err ekrana yazılıyor, bu yazılmıyor — "yok" ile "senin
  // değil" ayrımı ekrana taşınmıyor (ADR-0012).
  const [yok, setYok] = useState(false);
  const [draft, setDraft] = useState(BOS_BELGE);
  const [editor, setEditor] = useState(null);
  const [kayit, setKayit] = useState("");
  const [dialog, setDialog] = useState(null);

  const zamanlayici = useRef(null);
  const sonYazilan = useRef(BOS_BELGE);
  const canli = useRef(true);

  useEffect(() => {
    canli.current = true;
    return () => {
      canli.current = false;
    };
  }, []);

  useEffect(() => {
    let iptal = false;

    setBolum(null);
    setErr("");
    setYok(false);
    setKayit("");

    // ÜÇ İSTEK: bu sayfanın gövdesi, notun bölüm listesi ve notun
    // künyesi.
    //
    // Liste gerekiyor çünkü sayfa "3 / 5 bölüm" gibi bir yer bilgisi
    // ve sıra değiştirme sunuyor; ikisi de nottaki bütün bölümleri
    // bilmeyi gerektiriyor. Liste GÖVDESİZ olduğu için ucuz
    // (10 design → karar 4).
    //
    // Notun künyesi gerekiyor çünkü ağaç bölüm satırını notun konu
    // başlığı ve statüsünün altına koyuyor, kullanıcı da hangi notun
    // içinde olduğunu görmek zorunda. O bilgiler bölümün kaydında YOK
    // ve olması da istenmedi (10 design → karar 11).
    Promise.all([
      sectionsApi.get(noteId, sectionId),
      sectionsApi.list(noteId),
      notesApi.get(noteId),
    ])
      .then(([s, l, n]) => {
        if (iptal) return;
        setBolum(s);
        setListe(numarala(l?.sections));
        setNot(n);

        // Eski kayıtlardaki blok resimler paragrafa alınıyor — not
        // sayfasıyla aynı sebep: editör onları şemaya uymadığı için
        // sessizce atardı.
        const govde = resimleriSatirIciYap(s?.body || BOS_BELGE);
        setDraft(govde);
        sonYazilan.current = govde;
      })
      .catch((ex) => {
        if (iptal) return;
        if (ex?.status === 404) setYok(true);
        else setErr(ex.message);
      });

    return () => {
      iptal = true;
      if (zamanlayici.current) clearTimeout(zamanlayici.current);
    };
  }, [noteId, sectionId]);

  // AĞACA BİLDİRİM — not sayfasıyla aynı kalıp ve aynı gerekçe.
  //
  // Ara başlıklar `draft`'tan türüyor: kullanıcı başlık yazdığı anda
  // ağaçta görmeli, oto-kaydı beklememeli.
  useEffect(() => {
    if (!onSayfa || !not) return;

    onSayfa({
      id: noteId,
      title: not.title,
      topicId: not.topicId,
      status: not.status,
      sectionId,
      bolumler: liste,
      araBasliklar: araBasliklar(draft),
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [noteId, sectionId, not, liste, draft]);

  // bolumVarMi ve onBolumReferansi — not sayfasıyla aynı kalıp ve
  // aynı gerekçe (`useCallback` olmadan effect her çizimde koşardı).
  //
  // KENDİ SAYFASI DA GEÇERLİ HEDEF SAYILIYOR: liste bütün bölümleri
  // taşıyor. Seçici onu dışarıda bırakıyor ama var olan bir referans
  // kendi sayfasını gösteriyorsa kırık değil — tıklamak aynı sayfada
  // kalıyor ve bu bir hata değil.
  const bolumVarMi = useCallback(
    (id) => liste.some((s) => s.id === id),
    [liste],
  );

  const onBolumReferansi = useCallback(
    (id) => {
      if (onBolumSec) onBolumSec(id);
    },
    [onBolumSec],
  );

  // govdeKaydet, gövdeyi sunucuya yazar.
  //
  // Kimlikler PARAMETRE olarak geliyor, kapanıştan okunmuyor: bekleyen
  // bir kayıt varken kullanıcı başka sayfaya geçerse metin doğru
  // bölüme gitmeli.
  async function govdeKaydet(nId, sId, metin, listeyiTazele) {
    if (ayniMi(metin, sonYazilan.current)) return;

    setKayit("kaydediliyor");
    try {
      const s = await sectionsApi.updateBody(nId, sId, metin);
      sonYazilan.current = metin;
      if (!canli.current) return;
      setKayit("kaydedildi");
      if (nId === noteId && sId === sectionId) setBolum(s);

      // Ağaç ve sayılar YALNIZ odak gidince tazeleniyor — not
      // sayfasıyla aynı gerekçe: her oto-kayıtta tazelenseydi
      // kullanıcı yazarken ağaç saniyede bir yeniden çekilirdi.
      if (listeyiTazele) await onChanged();
    } catch (ex) {
      if (canli.current) {
        setErr(ex.message);
        setKayit("");
      }
    }
  }

  function govdeDegisti(metin) {
    setDraft(metin);
    setKayit("");
    setErr("");

    if (zamanlayici.current) clearTimeout(zamanlayici.current);
    if (plainText(metin).length > MAX_BODY) return;

    const nId = noteId;
    const sId = sectionId;
    zamanlayici.current = setTimeout(() => {
      govdeKaydet(nId, sId, metin, false);
    }, OTO_KAYIT_MS);
  }

  function govdeBirakildi() {
    if (zamanlayici.current) clearTimeout(zamanlayici.current);
    if (plainText(draft).length > MAX_BODY) return;
    govdeKaydet(noteId, sectionId, draft, true);
  }

  // Seçim yapılmamış ekranın AYNISI (not sayfasıyla aynı karar):
  // uydurma bir kimlikle gelen kullanıcı "bu adres bir şeye denk geldi
  // mi" sorusunun cevabını alamıyor.
  if (yok) return <BosEkran />;

  if (err && !bolum) {
    return (
      <div className={kolon + " py-10"}>
        <p className="text-sm leading-6 text-red-700">{err}</p>
      </div>
    );
  }
  if (!bolum) {
    return <p className={kolon + " py-10 text-muted"}>Yükleniyor…</p>;
  }

  const govdeMetni = plainText(draft);
  const asim = govdeMetni.length > MAX_BODY;

  // sira, bu bölümün listedeki yeri. Numara SIRADAN hesaplanıyor
  // (ADR-0036 madde 6); sunucudan gelmiyor.
  // NUMARA LİSTEDEN GELİYOR, burada hesaplanmıyor.
  //
  // Önce `indeks + 1` yazılıydı: bölümler kendi aralarında 1'den
  // sayılıyordu ve sol ray onları 2'den sayıyordu. Aynı sayfanın iki
  // numarası vardı. Tek kural `api/sections.js` → `numarala`'da.
  const bu = liste.find((s) => s.id === sectionId);
  const numara = bu ? bu.numara : null;

  // digerSayfalarinEtiketleri, BU sayfa dışındaki bölümlerin etiket
  // adları.
  //
  // Bu sayfanınkiler dışarıda bırakılıyor çünkü onlar `annotations`
  // üzerinden zaten geliyor ve orada GÜNCEL: kullanıcı etiket
  // taktığında liste yanıtı değil bölüm yanıtı tazeleniyor. Listeden
  // de alınsa bayat bir kopya ikinci kez sayılırdı.
  const digerSayfalarinEtiketleri = liste
    .filter((s) => s.id !== sectionId)
    .flatMap((s) => s.tags || []);

  return (
    <div>
      {/* ÜÇ BANT: künye / çizgi / gövde — not sayfasıyla aynı iskelet.
          Kullanıcı sayfa değiştirdiğinde yerleşim zıplamıyor. */}
      <div className={kolon + " flex items-stretch pb-3 pt-5"}>
        <div className="min-w-0 flex-1 pr-5">
          <div className="flex items-center gap-2.5">
            <SectionActions
              onRename={() => setDialog("rename")}
              onReorder={() => setDialog("reorder")}
              onDelete={() => setDialog("delete")}
              onBolumEkle={() => setDialog("bolum")}
              onAraBaslikEkle={() => setDialog("arabaslik")}
            />

            <h1 className="min-w-0 font-content text-[1.875rem] font-medium leading-tight tracking-[-0.015em]">
              {/* NUMARA BAŞLIĞIN İÇİNDE, ayrı bir satırda değil:
                  kullanıcı "kaçıncı sayfadayım" sorusunu başlığa
                  bakarken cevaplıyor. */}
              {numara && (
                <span aria-hidden="true" className="mr-2 text-muted">
                  {numara}.
                </span>
              )}
              {bolum.title}
            </h1>
          </div>

          {/* Yer bilgisi: hangi sayfanın kaçtan kaçıncısı. Bölüm
              sayısı birden fazlaysa yazılıyor; tek bölümlü notta
              "1 / 1" demek bilgi taşımıyor. */}
          <p className="mt-1 text-xs text-muted">
            {/* HANGİ NOTUN İÇİNDEYİZ: bölüm sayfası tek başına
                okunduğunda bağlamı kaybetmemeli. */}
            {not && <span>{not.title}</span>}

            {/* SAYFA SAYISI, bölüm sayısı değil: not birinci sayfa
                (ADR-0036 madde 2), yani toplam bölüm sayısının bir
                fazlası. "1 / 4 bölüm" yazmak dördüncü bölümün var
                olduğunu söylerdi ve numara ona uymazdı. */}
            {numara && (
              <span>
                {not ? " · " : ""}
                {numara}. sayfa / {sayfaSayisi(liste)}
              </span>
            )}
          </p>
        </div>

        <div className="hidden w-px shrink-0 bg-line lg:block" />

        <div
          className="hidden min-w-0 flex-1 pl-5 lg:block"
          data-alan="bicim-araclari"
        >
          <EditorToolbar editor={editor} />
        </div>
      </div>

      <div className="border-t border-line" />

      <div className="flex items-stretch">
        <div className={kolon + " min-w-0 flex-1 py-8"}>
          {err && <p className="mb-3 text-sm leading-6 text-red-700">{err}</p>}

          {/* `data-alan="govde"`: ara başlığa tıklandığında kaydırma
              bu alanın içindeki başlıkları sayıyor. */}
          <div className={GOVDE_TIPI} data-alan="govde" onBlur={govdeBirakildi}>
            {/* KAPI `bolumKapisi`: açıklama çağrıları BÖLÜMÜN kaydına
                gidiyor, notun kaydına değil (10 design → karar 2).
                Bileşen hangi hedefe yazdığını bilmiyor; kapıyı
                çağırıyor. */}
            <BodyEditor
              belge={draft}
              onDegisti={govdeDegisti}
              onEditor={setEditor}
              yerTutucu="Bu bölümün metnini buraya yaz…"
              noteId={noteId}
              kapi={bolumKapisi(noteId, sectionId)}
              aciklamalar={bolum.annotations}
              onAciklamaDegisti={setBolum}
              onBolumReferansi={onBolumReferansi}
              bolumVarMi={bolumVarMi}
            />
          </div>

          <p className="mt-3 text-xs text-muted">
            {kayit === "kaydediliyor" && "Kaydediliyor…"}
            {kayit === "kaydedildi" && "Kaydedildi"}
            {asim && (
              <span className="text-red-700">
                Gövde en fazla {MAX_BODY.toLocaleString("tr")} karakter olabilir
                — şu an {govdeMetni.length.toLocaleString("tr")}. Kaydedilmiyor.
              </span>
            )}
          </p>
        </div>

        {/* ETİKET RAYI NOTUN TAMAMINI gösteriyor, yalnız bu sayfayı
            değil (`tag-index` spec'i): liste hangi sayfada
            bulunulduğundan bağımsız. Ray notun kimliğini alıyor. */}
        <TagRail
          aciklamalar={bolum.annotations}
          bolumEtiketleri={digerSayfalarinEtiketleri}
          onEtiket={onEtiket}
        />
      </div>

      {dialog === "bolum" && (
        <AddSectionDialog
          noteId={noteId}
          bolumler={liste}
          onClose={() => setDialog(null)}
          onDone={async () => {
            setDialog(null);
            setListe(numarala((await sectionsApi.list(noteId))?.sections));
            await onChanged();
          }}
        />
      )}

      {dialog === "arabaslik" && (
        <AddHeadingDialog editor={editor} onClose={() => setDialog(null)} />
      )}

      {dialog === "rename" && (
        <RenameSectionDialog
          noteId={noteId}
          bolum={bolum}
          onClose={() => setDialog(null)}
          onDone={async (s) => {
            setBolum(s);
            setListe(numarala((await sectionsApi.list(noteId))?.sections));
            setDialog(null);
            await onChanged();
          }}
        />
      )}

      {dialog === "reorder" && (
        <ReorderSectionDialog
          noteId={noteId}
          sectionId={sectionId}
          liste={liste}
          onClose={() => setDialog(null)}
          onDone={async (yeniListe) => {
            setListe(numarala(yeniListe));
            setDialog(null);
            await onChanged();
          }}
        />
      )}

      {dialog === "delete" && (
        <DeleteSectionDialog
          noteId={noteId}
          bolum={bolum}
          onClose={() => setDialog(null)}
          onDone={async () => {
            // SIRA ÖNEMLİ: önce pencere kapanıyor, sonra sayfadan
            // çıkılıyor, en son ağaç tazeleniyor.
            //
            // Önce yalnız `onChanged` çağrılıyordu ve pencere açık
            // kalıyordu: bölüm silinmiş, sayfa onu çizmeye devam
            // ediyor ve ekran donmuş görünüyordu. Kullanıcı ancak
            // girip çıkınca kurtuluyordu.
            //
            // Silinen bölümün sayfasında KALINAMAZ: o adres artık
            // bulunamadı döndürüyor. Notun birinci sayfasına
            // dönülüyor — kullanıcının geldiği yer orası.
            setDialog(null);
            if (onSilindi) onSilindi();
            await onChanged();
          }}
        />
      )}
    </div>
  );
}

// SectionActions, bölümün işlemler menüsü.
//
// ÜÇ İŞLEM, ayrı ayrı düğmeler değil tek menü: not sayfasında da aynı
// karar verildi — üç düğme künyeyi şişiriyor ve okunan şeyin önüne
// geçiyor.
function SectionActions({
  onRename,
  onReorder,
  onDelete,
  onBolumEkle,
  onAraBaslikEkle,
}) {
  const [acik, setAcik] = useState(false);

  return (
    <div className="relative shrink-0">
      {/* TETİK DÜĞMESİ NOT SAYFASIYLA AYNI: çerçeveli ve zeminli.
          Önce çıplak üç noktaydı ve dinlenme hâlinde tıklanabilir
          görünmüyordu — not sayfasında aynı karar bir kere verilmişti
          (NoteActions), bölüm sayfası onu izlemiyordu. */}
      <button
        type="button"
        onClick={() => setAcik(!acik)}
        aria-label="Bölüm işlemleri"
        aria-expanded={acik}
        aria-haspopup="menu"
        className={
          "rounded-xl border border-line px-2.5 py-1 text-xl leading-none " +
          "text-muted " +
          (acik ? "bg-card" : "bg-white hover:bg-card")
        }
      >
        {/* Üç nokta TEK KARAKTER (U+22EF): üç ayrı nokta yazıldığında
            yazı tipine göre araları açılıyor ve hizası kayıyor. */}
        <span aria-hidden="true">⋯</span>
      </button>

      {acik && (
        <div
          role="menu"
          className="absolute left-0 z-20 mt-1 w-48 rounded-xl border border-line bg-white py-1 shadow-lg"
        >
          {/* SAYFA İŞLEMLERİ ÖNCE: bölüm eklemek ve ara başlık koymak
              her sayfadan yapılabiliyor — not sayfasından da, bölüm
              sayfasından da (ADR-0036). Önce yalnız not listesindeki
              kutudan yapılabiliyordu. */}
          <MenuSatir
            onClick={() => {
              setAcik(false);
              onBolumEkle();
            }}
          >
            Bölüm ekle
          </MenuSatir>
          <MenuSatir
            onClick={() => {
              setAcik(false);
              onAraBaslikEkle();
            }}
          >
            Ara başlık ekle
          </MenuSatir>

          <div className="my-1 border-t border-line" />

          <MenuSatir
            onClick={() => {
              setAcik(false);
              onRename();
            }}
          >
            Adını değiştir
          </MenuSatir>
          <MenuSatir
            onClick={() => {
              setAcik(false);
              onReorder();
            }}
          >
            Sırasını değiştir
          </MenuSatir>
          <div className="my-1 border-t border-line" />
          {/* Sil ayrı bölmede VE kırmızı: geri alınamayan tek işlem.
              Not sayfasında aynı karar verilmişti; bölüm sayfası onu
              izlemiyordu ve silme öbür satırlarla aynı görünüyordu. */}
          <MenuSatir
            tehlike
            onClick={() => {
              setAcik(false);
              onDelete();
            }}
          >
            Bölümü sil
          </MenuSatir>
        </div>
      )}
    </div>
  );
}

function MenuSatir({ onClick, tehlike, children }) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={onClick}
      className={
        "block w-full px-3 py-1.5 text-left text-sm " +
        (tehlike ? "text-red-700 hover:bg-red-50" : "hover:bg-card")
      }
    >
      {children}
    </button>
  );
}

// RenameSectionDialog, bölümün adını değiştirir.
function RenameSectionDialog({ noteId, bolum, onClose, onDone }) {
  const [title, setTitle] = useState(bolum.title);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");

    if (!title.trim()) {
      setErr("Bölüm adı yaz");
      return;
    }

    setBusy(true);
    try {
      await onDone(await sectionsApi.rename(noteId, bolum.id, title.trim()));
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Bölüm Adını Değiştir" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <input
          className={field}
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          aria-label="Bölüm adı"
          maxLength={200}
          autoFocus
        />
        {err && <p className="text-sm text-red-700">{err}</p>}
        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn} disabled={busy}>
            Kaydet
          </button>
        </div>
      </form>
    </Sheet>
  );
}

// ReorderSectionDialog, bölümü yeni bir sıraya taşır.
//
// SÜRÜKLE-BIRAK DEĞİL, hedef sıra seçme. Sürükleme dokunmatik ekranda
// ve klavyeyle erişilebilir değil; bir seçme listesi üçünde de
// çalışıyor. Bölüm sayısı 100 ile sınırlı olduğu için liste de uzun
// değil.
function ReorderSectionDialog({ noteId, sectionId, liste, onClose, onDone }) {
  const mevcut = liste.findIndex((s) => s.id === sectionId);
  const [hedef, setHedef] = useState(mevcut >= 0 ? mevcut : 0);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      const yanit = await sectionsApi.reorder(noteId, sectionId, hedef);
      await onDone(yanit?.sections);
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Bölümün Sırasını Değiştir" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <p className="text-sm leading-6 text-muted">
          Bu bölüm kaçıncı sayfa olsun? Diğer bölümlerin numaraları
          kendiliğinden kayar.
        </p>

        {/* ETİKETLER SAYFA NUMARASIYLA ve "şu an orada ne var" ile
            yazılıyor.

            Önce "1. Deneme 1.3", "2. (buraya)" diye yazıyordu ve iki
            şey birden karıştırıyordu: numara bölüm sırasıydı (sol ray
            sayfa numarası gösteriyordu) ve "(buraya)" hangi satırın
            hedef hangisinin mevcut olduğunu söylemiyordu. */}
        <select
          className={field}
          value={hedef}
          onChange={(e) => setHedef(Number(e.target.value))}
          aria-label="Yeni sıra"
        >
          {liste.map((s, i) => (
            <option key={s.id} value={i}>
              {s.numara}. sayfa
              {s.id === sectionId ? " — şu an burada" : ` — şu an: ${s.title}`}
            </option>
          ))}
        </select>

        {err && <p className="text-sm text-red-700">{err}</p>}

        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn} disabled={busy}>
            Taşı
          </button>
        </div>
      </form>
    </Sheet>
  );
}

// DeleteSectionDialog, bölümü siler.
//
// ONAY NE GİDECEĞİNİ SAYIYOR (`note-sections` spec'i). Çöp kutusu yok:
// silinen bölüm geri gelmiyor, o yüzden kullanıcının ne kaybettiğini
// silmeden ÖNCE görmesi gerekiyor.
//
// İÇİ DOLUYKEN DE SİLİNİYOR (10 design → karar 6): konu başlığının
// "yalnız içi boşken silinir" kuralı buraya taşınmıyor, çünkü bölümün
// altında başka kayıt yok — yalnız kendi metni.
function DeleteSectionDialog({ noteId, bolum, onClose, onDone }) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  // baglayanlar, bu bölüme referans veren sayfalar.
  //
  // NİÇİN GÖSTERİLİYOR: bölüm silinince o bağlar sökülüyor ve
  // kullanıcının NEYİN değişeceğini önceden görmesi gerekiyor. Önce
  // hiç söylenmiyordu: kullanıcı bölümü siliyor, başka bir sayfada
  // altı çizili bir metin kalıyor ve tıklayınca hiçbir şey olmuyordu.
  //
  // `null` = henüz okunmadı, `[]` = bağ yok.
  const [baglayanlar, setBaglayanlar] = useState(null);

  useEffect(() => {
    let iptal = false;

    sectionsApi
      .referrers(noteId, bolum.id)
      .then((y) => {
        if (!iptal) setBaglayanlar(y?.referrers || []);
      })
      .catch(() => {
        // HATA YUTULUYOR ve liste BOŞ sayılıyor: bağ listesi
        // okunamazsa silme yine yapılabilmeli. Onayın asıl işi "geri
        // alınamaz" demek; bağ listesi onun üstüne eklenen bilgi.
        if (!iptal) setBaglayanlar([]);
      });

    return () => {
      iptal = true;
    };
  }, [noteId, bolum.id]);

  // KIRPILIYOR. `plainText` her bloğun sonuna satır sonu koyuyor, yani
  // boş bir paragraf 1 karakter sayılıyor ve "boş bölüm" hiç boş
  // görünmüyordu — döküm her silmede çıkıyordu. Kullanıcı için de
  // doğrusu bu: yalnız boşluktan oluşan bir gövdede kaybedilecek bir
  // şey yok.
  const harf = plainText(bolum.body || BOS_BELGE).trim().length;
  const aciklama = (bolum.annotations || []).length;
  const bosMu = harf === 0 && aciklama === 0;

  async function sil() {
    setErr("");
    setBusy(true);
    try {
      await sectionsApi.remove(noteId, bolum.id);
      await onDone();
    } catch (ex) {
      setErr(ex.message);
      setBusy(false);
    }
  }

  return (
    <Sheet title="Bölümü Sil" onClose={onClose}>
      <div className="space-y-4">
        {err && (
          <div className="space-y-1 rounded-2xl border border-red-200 bg-red-50 p-4">
            <p className="text-sm font-medium text-red-800">Silinemedi.</p>
            <p className="text-sm leading-6 text-red-700">{err}</p>
          </div>
        )}

        <p className="text-sm leading-6">
          <span className="font-medium">“{bolum.title}”</span> bölümü silinecek.
        </p>

        {/* BOŞ BÖLÜMDE DÖKÜM YOK: sayacak bir şey yokken "0 açıklama"
            yazmak gürültü. Geri alınamazlık yine yazıyor. */}
        {!bosMu && (
          <div className="space-y-2 rounded-2xl border border-amber-200 bg-amber-50 p-4">
            <p className="font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-amber-900/70">
              Gidecekler
            </p>
            <ul className="space-y-1 text-sm leading-6 text-amber-900">
              {harf > 0 && (
                <li>
                  <span className="font-medium">
                    {harf.toLocaleString("tr")} karakter
                  </span>{" "}
                  yazı
                </li>
              )}
              {aciklama > 0 && (
                <li>
                  <span className="font-medium">{aciklama} açıklama</span>
                </li>
              )}
            </ul>
          </div>
        )}

        {/* BAĞLAR AYRI KUTUDA ve farklı renkte: "gidecekler" bu
            bölümün İÇİNDEKİLER, bu ise BAŞKA sayfalarda değişecek
            olan. İkisi aynı kutuda dururken hangisinin nerede olduğu
            okunmuyordu. */}
        {baglayanlar && baglayanlar.length > 0 && (
          <div className="space-y-2 rounded-2xl border border-line bg-mist/60 p-4">
            <p className="font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-muted">
              Bu bölüme bağlanan yerler
            </p>
            <p className="text-sm leading-6">
              Aşağıdaki sayfalarda bu bölüme bağlı metinler var. Bölüm silinince
              o bağlar kalkacak —{" "}
              <span className="font-medium">yazılar yerinde kalacak</span>,
              yalnız tıklanabilirlikleri gidecek.
            </p>
            <ul className="space-y-1 text-sm leading-6">
              {baglayanlar.map((b) => (
                <li key={b.sectionId || "birinci"}>
                  <span className="font-medium">{b.title}</span>
                  {!b.sectionId && " (notun ilk sayfası)"}
                  {b.count > 1 && ` — ${b.count} yerde`}
                </li>
              ))}
            </ul>
          </div>
        )}

        <p className="text-sm leading-6 text-muted">Bu işlem geri alınamaz.</p>

        <div className="flex justify-end gap-2">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button
            type="button"
            className="rounded-2xl bg-red-700 px-4 py-2.5 text-sm text-white hover:opacity-90 disabled:opacity-40"
            onClick={sil}
            disabled={busy}
          >
            Sil
          </button>
        </div>
      </div>
    </Sheet>
  );
}
