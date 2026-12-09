// Not sayfası: ad, kaynak linki, işlemler menüsü ve doğrudan
// yazılabilir gövde.

import { useEffect, useRef, useState } from "react";

import { notes as notesApi } from "../api/notes.js";
import { ParentPicker } from "../topics/ParentPicker.jsx";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, field, ghost, kolon } from "../ui.js";
import { BOS_BELGE, ayniMi, plainText } from "./document.js";
import { MAX_BODY } from "./limits.js";
import { BodyEditor } from "./BodyEditor.jsx";
import { EditorToolbar } from "./EditorToolbar.jsx";
import { NoteActions } from "./NoteActions.jsx";
import { TagRail } from "./TagRail.jsx";

// GOVDE_TIPI, gövdenin tipografisi.
//
// Serif ve 1.7 satır aralığı: Georgia'nın gövde harfleri yüksek, 2.0
// aralık satırları birbirinden koparıyordu.
const GOVDE_TIPI = "font-content text-[1.0625rem] leading-[1.7]";

// OTO_KAYIT_MS, yazma durduktan sonra kaydetmeye kadar beklenen süre.
//
// Her tuşta kaydetmek yüz istek/dakika demek olurdu. Çok uzun tutmak ise
// sekmeyi kapatan kullanıcının son cümlesini kaybettiriyor.
const OTO_KAYIT_MS = 1200;

// NotePage, bir notu gösterir ve düzenletir.
//
// GÖVDE HER ZAMAN YAZILABİLİR. "Metni düzenle" düğmesi YOK: sayfanın
// kendisi yazı yüzeyi, Word ya da bir telefon not uygulaması gibi.
// Kullanıcı tıklayıp yazıyor, yazdığı kendiliğinden kaydediliyor.
//
// Bunun 06 ile bir çakışması var ve bilinerek alınıyor: açıklama
// gelince seçilen cümle RENKLENECEK, ama bir yazı kutusunun içine renk
// konamıyor. O gün ya kipli hâle dönecek ya da saydam yazı kutusu renkli
// bir katmanın üstüne bindirilecek. Karar 06'ya ait.
//
// Açıklama, etiket ve paylaşım bölümleri BURADA YOK. Üçü de ayrı yetenek
// ve ayrı faz; o fazlar bu iskelete kendi bölümlerini ekleyecek.
//
// Notu kendisi çekiyor: Desk'in her not için ayrı durum tutması
// gerekmiyor ve sayfa açıldığında güncel hâli geliyor.
export function NotePage({ noteId, flat, statuses, onChanged }) {
  const [note, setNote] = useState(null);
  const [err, setErr] = useState("");
  const [draft, setDraft] = useState(BOS_BELGE);

  // editor, araç çubuğunun da gördüğü editör örneği. Araçlar künyenin
  // SAĞINDA, yani editör bileşeninin dışında duruyor.
  const [editor, setEditor] = useState(null);
  const [kayit, setKayit] = useState("");
  const [dialog, setDialog] = useState(null);

  // zamanlayici, bekleyen oto-kayıt. sonYazilan, sunucuya en son giden
  // metin: aynı metni iki kere göndermemek için.
  const zamanlayici = useRef(null);
  const sonYazilan = useRef(BOS_BELGE);
  const canli = useRef(true);

  // Kutu İÇERİĞE GÖRE büyüyor: yüksekliği sıfırlanıp `scrollHeight`
  // kadar veriliyor. Sabit yükseklikteyken kutu kendi içinde kayıyordu
  // ve sayfa duruyordu; metin bir pencerenin içinde akıyordu.
  //
  // `auto` ataması ZORUNLU: olmadan yükseklik yalnız büyür, satır
  // silindiğinde küçülmezdi.

  useEffect(() => {
    canli.current = true;
    return () => {
      canli.current = false;
    };
  }, []);

  useEffect(() => {
    let iptal = false;

    setNote(null);
    setErr("");
    setKayit("");

    notesApi
      .get(noteId)
      .then((n) => {
        if (iptal) return;
        setNote(n);
        setDraft(n?.body || BOS_BELGE);
        sonYazilan.current = n?.body || BOS_BELGE;
      })
      .catch((ex) => {
        if (!iptal) setErr(ex.message);
      });

    // Not değişirken eski istek dönerse yeni notun üstüne yazmasın.
    // Bekleyen oto-kayıt da iptal ediliyor: o metin eski nota aitti.
    return () => {
      iptal = true;
      if (zamanlayici.current) clearTimeout(zamanlayici.current);
    };
  }, [noteId]);

  // govdeKaydet, gövdeyi sunucuya yazar.
  //
  // `id` PARAMETRE olarak geliyor, kapanıştan okunmuyor: bekleyen bir
  // kayıt varken kullanıcı başka nota geçerse metin doğru nota gitmeli.
  async function govdeKaydet(id, metin, listeyiTazele) {
    if (ayniMi(metin, sonYazilan.current)) return;

    setKayit("kaydediliyor");
    try {
      const n = await notesApi.updateBody(id, metin);
      sonYazilan.current = metin;
      if (!canli.current) return;
      setKayit("kaydedildi");
      if (id === noteId) setNote(n);

      // Liste YALNIZ odak gidince tazeleniyor. Her oto-kayıtta
      // tazelenseydi ağaç, sayılar ve liste saniyede bir yeniden
      // çekilirdi; dahası liste "en son dokunulan üstte" sıralı, yani
      // kullanıcı yazarken satırlar altından kayardı.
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

    const id = noteId;
    zamanlayici.current = setTimeout(() => {
      govdeKaydet(id, metin, false);
    }, OTO_KAYIT_MS);
  }

  // govdeBirakildi, odak gövdeden çıkınca bekleyeni HEMEN yazar.
  //
  // Kullanıcının listeden başka bir nota tıklaması önce odağı
  // düşürüyor, sonra sayfayı değiştiriyor — yani son cümle bu yolla
  // kurtuluyor.
  function govdeBirakildi() {
    if (zamanlayici.current) clearTimeout(zamanlayici.current);
    if (plainText(draft).length > MAX_BODY) return;
    govdeKaydet(noteId, draft, true);
  }

  async function statuDegistir(value) {
    setErr("");
    try {
      const n = await notesApi.setStatus(noteId, value);
      setNote(n);
      await onChanged();
    } catch (ex) {
      setErr(ex.message);
    }
  }

  if (err && !note) {
    return (
      <div>
        <p className="text-red-700 text-sm leading-6">{err}</p>
      </div>
    );
  }
  if (!note) {
    return <p className="text-muted">Yükleniyor…</p>;
  }

  // Sınır METİN İÇERİĞİ üzerinden sayılıyor, belgenin ağırlığı değil:
  // kullanıcı yazdığını sayabiliyor, JSON'un ağırlığını sayamıyor.
  // Kural sunucudakiyle aynı.
  const govdeMetni = plainText(draft);
  const asim = govdeMetni.length > MAX_BODY;

  return (
    <div>
      {/* ÜÇ BANT: künye / çizgi / gövde.
          Çizgi yatay boşluğun DIŞINDA, yani raylın kenarından sayfanın
          sonuna kadar uzuyor — makalenin header'ı o.

          Künye kendi içinde İKİYE bölünüyor: solda ad, kaynak ve işlemler
          menüsü; dikey ayırıcıdan sonra sağda biçim araçları. Araçlar
          grup 7'de geliyor, o yüzden sağ bölme şimdilik boş — çalışmayan
          bir araç çubuğu çizmek olmayan bir özelliği varmış gibi
          gösterirdi. */}
      <div className={kolon + " flex items-stretch pb-3 pt-5"}>
        <div className="min-w-0 flex-1 pr-5">
          {/* MENÜ ADIN SOLUNDA, AYNI SATIRDA. Altında dururken künyeye
              üçüncü bir satır yüksekliği ekliyordu; künye gereğinden
              yüksek duruyordu. */}
          <div className="flex items-center gap-2.5">
            <NoteActions
              note={note}
              statuses={statuses}
              onPickStatus={statuDegistir}
              onRename={() => setDialog("rename")}
              onEditSource={() => setDialog("source")}
              onMove={() => setDialog("move")}
              onDelete={() => setDialog("delete")}
            />

            {/* Not adı İÇERİK yazı tipinde: okunan şey içerik, arayüz
                etiketi değil. */}
            <h1 className="min-w-0 font-content text-2xl leading-snug tracking-tight">
              {note.title}
            </h1>
          </div>

          {note.sourceUrl && (
            // Kaynak TAM ADRESİYLE duruyor — kısaltma yalnız listede.
            // Önünde "Kaynak:" yazıyor: çıplak bir adres satırı neye ait
            // olduğunu söylemiyordu.
            //
            // rel="noopener": bu olmadan açılan sayfa window.opener
            // üzerinden bizi başka bir adrese yönlendirebilir.
            <p className="mt-1 text-xs text-muted">
              Kaynak:{" "}
              <a
                className="hover:text-accent hover:underline"
                href={note.sourceUrl}
                target="_blank"
                rel="noopener noreferrer"
              >
                {note.sourceUrl}
              </a>
            </p>
          )}
        </div>

        {/* Dikey ayırıcı KENDİ ELEMANI ve künye ORTASINDA: iki bölme de
            `flex-1`, yani çizgi tam yarıda duruyor.

            `items-stretch` sayesinde BOYDAN uzuyor. Önce araç bölmesinin
            sol kenarlığıydı ve sabit yüksekliği vardı; kısa bir parça
            olarak duruyordu ve başlık uzayınca künyeyle birlikte
            büyümüyordu.

            Başlık uzadığında alta taşıyor ve künye yükseliyor — çizgi de
            onunla uzuyor. Başlık çizgiyi GEÇEMİYOR, çünkü sol bölme
            `flex-1` ile yarıda sınırlı. */}
        <div className="hidden w-px shrink-0 bg-line lg:block" />

        {/* Biçim araçları bölmesi. Araç çubuğu editör örneğini
            görmek zorunda, o yüzden editör `onEditor` ile onu yukarı
            veriyor — gövde bandında, araçlar künyede. */}
        <div
          className="hidden min-w-0 flex-1 pl-5 lg:block"
          data-alan="bicim-araclari"
        >
          <EditorToolbar editor={editor} />
        </div>
      </div>

      <div className="border-t border-line" />

      {/* GÖVDE BANDI: solda gövde, sağda etiket rayı.

          `olcu` YOK: gövde sol konu ağacı ile sağ etiket rayının
          arasındaki alanın tamamını kaplıyor (design → karar 7).

          Liste sayfasında `olcu` KALIYOR: liste kısa satırlardan oluşuyor
          ve tam genişlikte germek onları okunmaz yapardı.

          Bedeli bilinerek alındı: geniş monitörde satır uzunluğu artıyor
          (1920'de ~170 karakter). Geri dönüş tek sabitle.

          Etiket rayı BU BANTTA, künyede değil: künyenin sağı biçim
          araçlarına ayrıldı ve ray oradan geçseydi ikisi üst üste
          binerdi. */}
      <div className="flex items-stretch">
        <div className={kolon + " min-w-0 flex-1 py-8"}>
          {err && <p className="mb-3 text-sm leading-6 text-red-700">{err}</p>}

          {/* GÖVDE: çerçevesiz, zeminsiz, sayfanın kendisi. Yüksekliği
              içeriğe göre büyüyor — kutunun kendi kaydırma çubuğu yok,
              SAYFA kayıyor (05-not-yuzeyi design → karar 15).

              `textarea` DEĞİL: bir yazı kutusunun içine renk, kalınlık
              ve liste konamıyor. Editör aynı duyguyu koruyor —
              "düzenle" adımı yok, tıkla ve yaz. */}
          <div className={GOVDE_TIPI} onBlur={govdeBirakildi}>
            <BodyEditor
              belge={draft}
              onDegisti={govdeDegisti}
              onEditor={setEditor}
              yerTutucu="Makaleyi buraya yapıştır…"
            />
          </div>

          {/* Kayıt durumu: kullanıcı kaydet düğmesine basmadığı için
              yazdığının gittiğini başka bir yerden görmesi gerekiyor.

              KARAKTER SAYACI KALKTI. Altında bir çizgiyle birlikte
              duruyordu ve gövdeyi bir forma çeviriyordu; dahası 06'da
              zengin metin gelince sınır karakter üzerinden yeniden
              tanımlanacak, şimdiki sayı yanıltıcı olurdu. Aşım hâlinde
              uyarı duruyor — sessizce kaybolan yazı en kötüsü. */}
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

        <TagRail />
      </div>

      {dialog === "rename" && (
        <RenameNoteDialog
          note={note}
          onClose={() => setDialog(null)}
          onDone={async (n) => {
            setNote(n);
            setDialog(null);
            await onChanged();
          }}
        />
      )}

      {dialog === "source" && (
        <EditSourceDialog
          note={note}
          onClose={() => setDialog(null)}
          onDone={async (n) => {
            setNote(n);
            setDialog(null);
            await onChanged();
          }}
        />
      )}

      {dialog === "move" && (
        <MoveNoteDialog
          flat={flat}
          note={note}
          onClose={() => setDialog(null)}
          onDone={async (n) => {
            setNote(n);
            setDialog(null);
            await onChanged();
          }}
        />
      )}

      {dialog === "delete" && (
        <DeleteNoteDialog
          note={note}
          onClose={() => setDialog(null)}
          onDone={async () => {
            setDialog(null);
            await onChanged(true);
          }}
        />
      )}
    </div>
  );
}

// EditSourceDialog, notun kaynak linkini değiştirir.
//
// Şema listesini SUNUCU doğruluyor (`http`/`https`); buradaki tek kontrol
// boşlukların kırpılması. İstemcide ikinci bir şema listesi tutmak, iki
// listenin zamanla ayrı düşmesi demek olurdu.
function EditSourceDialog({ note, onClose, onDone }) {
  const [value, setValue] = useState(note.sourceUrl || "");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      await onDone(await notesApi.updateSource(note.id, value.trim()));
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Kaynak Linkini Düzenle" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <input
          className={field}
          value={value}
          onChange={(e) => setValue(e.target.value)}
          aria-label="Kaynak linki"
          placeholder="https://..."
          autoFocus
        />
        {/* Linkin ne İŞE YARAMADIĞI yazılı: kullanıcı sunucunun o adresi
            okuduğunu sanıp "içeriği çekmiyor mu" diye bekliyor. */}
        <p className="text-xs leading-5 text-muted">
          Link yalnızca künye olarak saklanıyor; sunucu o adrese istek atmıyor
          ve içeriğini çekmiyor. Boş bırakırsan kaynak kaldırılır.
        </p>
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

// RenameNoteDialog, notun adını değiştirir.
function RenameNoteDialog({ note, onClose, onDone }) {
  const [value, setValue] = useState(note.title || "");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");

    if (!value.trim()) {
      setErr("Not adı yaz");
      return;
    }

    setBusy(true);
    try {
      await onDone(await notesApi.rename(note.id, value.trim()));
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Notu Yeniden Adlandır" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <input
          className={field}
          value={value}
          onChange={(e) => setValue(e.target.value)}
          aria-label="Not adı"
          maxLength={200}
          autoFocus
        />
        {err && <p className="text-red-700 text-sm">{err}</p>}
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

// MoveNoteDialog, notu başka bir konu başlığının altına taşır.
//
// Hedef AĞAÇTAN seçiliyor: yolu ayraçla yazan düz liste, atalarını her
// satırda tekrar ederdi (03-topic-tree, karar 12).
function MoveNoteDialog({ flat, note, onClose, onDone }) {
  const [topicId, setTopicId] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");

    if (!topicId) {
      setErr("Bir konu başlığı seç");
      return;
    }

    setBusy(true);
    try {
      await onDone(await notesApi.move(note.id, topicId));
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title={note.title + " — Taşı"} onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <p className="text-xs text-stone-500">
          Yeni konu başlığı. Notun okuma statüsü değişmez.
        </p>
        {/* allowRoot YOK: not köke bağlanamaz. */}
        <ParentPicker flat={flat} value={topicId} onChange={setTopicId} />
        {err && <p className="text-red-700 text-sm">{err}</p>}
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

// DeleteNoteDialog, notu siler.
//
// Onay uygulama içi pencerede ve red aynı pencerede kalıyor — konu
// başlığı silmedeki kalıbın aynısı (03-topic-tree, karar 14).
function DeleteNoteDialog({ note, onClose, onDone }) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function sil() {
    setErr("");
    setBusy(true);
    try {
      await notesApi.remove(note.id);
      await onDone();
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Notu Sil" onClose={onClose}>
      <div className="space-y-4">
        {err ? (
          <div className="rounded-2xl border border-red-200 bg-red-50 p-4 space-y-1">
            <p className="text-sm font-medium text-red-800">
              “{note.title}” silinemez
            </p>
            <p className="text-sm text-red-700 leading-6">{err}</p>
          </div>
        ) : (
          <div className="space-y-1">
            <p className="text-sm text-stone-700 leading-6">
              <span className="font-medium">“{note.title}”</span> silinecek.
            </p>
            <p className="text-sm text-stone-500 leading-6">
              Bu işlem geri alınamaz: çöp kutusu yok.
            </p>
          </div>
        )}

        <div className="flex justify-end gap-2">
          {err ? (
            <button className={btnSoft} onClick={onClose}>
              Kapat
            </button>
          ) : (
            <>
              <button className={ghost} onClick={onClose}>
                Vazgeç
              </button>
              <button className={btn} onClick={sil} disabled={busy}>
                Sil
              </button>
            </>
          )}
        </div>
      </div>
    </Sheet>
  );
}
