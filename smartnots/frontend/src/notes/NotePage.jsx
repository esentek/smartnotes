// Not sayfası: ad, kaynak linki, işlemler menüsü ve doğrudan
// yazılabilir gövde.

import { useCallback, useEffect, useRef, useState } from "react";

import { notes as notesApi } from "../api/notes.js";
import { ParentPicker } from "../topics/ParentPicker.jsx";
import { EmptyScreen } from "../ui/EmptyScreen.jsx";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, btnSoft, field, ghost, column } from "../ui.js";
import { EMPTY_DOC, isSame, plainText, inlineImages } from "./document.js";
import { withNumbers, sections as sectionsApi } from "../api/sections.js";
import { subheadings } from "./subheadings.js";
import { AddHeadingDialog } from "./AddHeadingDialog.jsx";
import { AddSectionDialog } from "./AddSectionDialog.jsx";
import { noteGate } from "./annotationGate.js";
import { MAX_BODY } from "./limits.js";
import { noteContents } from "./noteContents.js";
import { BodyEditor } from "./BodyEditor.jsx";
import { EditorToolbar } from "./EditorToolbar.jsx";
import { NoteActions } from "./NoteActions.jsx";
import { SourcesSection } from "./SourcesSection.jsx";
import { TagRail } from "./TagRail.jsx";

// BODY_TYPE, gövdenin tipografisi.
//
// 19px / 1.8. Önce 17px / 1.7 idi ve ekranda SIKIŞIK duruyordu:
// okunacak bir sayfadan çok bir form alanı gibi. Uzun metin okunan
// bir defterde yazının kendisi arayüzden büyük olmak zorunda.
//
// Literata bu boyda tasarlandı: gövde harfleri yüksek, 1.8 aralık
// satırları ayırıyor ama koparmıyor.
const BODY_TYPE = "font-content text-[1.1875rem] leading-[1.8]";

// AUTOSAVE_MS, yazma durduktan sonra kaydetmeye kadar beklenen süre.
//
// Her tuşta kaydetmek yüz istek/dakika demek olurdu. Çok uzun tutmak ise
// sekmeyi kapatan kullanıcının son cümlesini kaybettiriyor.
const AUTOSAVE_MS = 1200;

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
export function NotePage({
  noteId,
  flat,
  statuses,
  onChanged,
  onTag,
  onPage,
  onSelectSection,
}) {
  const [note, setNote] = useState(null);
  const [err, setErr] = useState("");

  // yok, "adresteki kimlik bu kullanıcıda karşılık bulmadı" demek.
  // `err`'den AYRI tutuluyor: err ekrana yazılıyor, bu yazılmıyor.
  const [missing, setMissing] = useState(false);
  const [draft, setDraft] = useState(EMPTY_DOC);

  // editor, araç çubuğunun da gördüğü editör örneği. Araçlar künyenin
  // SAĞINDA, yani editör bileşeninin dışında duruyor.
  const [editor, setEditor] = useState(null);
  const [entry, setEntry] = useState("");
  const [dialog, setDialog] = useState(null);

  // bolumler, notun bölüm listesi — GÖVDESİZ.
  //
  // İki şey için gerekiyor: etiket rayının notun BÜTÜN sayfalarının
  // etiketlerini göstermesi (`tag-index` spec'i) ve silme onayının kaç
  // bölümün gideceğini sayması (`reading-notes` spec'i).
  const [sections, setSections] = useState([]);

  // timer, bekleyen oto-kayıt. sonYazilan, sunucuya en son giden
  // metin: aynı metni iki kere göndermemek için.
  const timer = useRef(null);
  const lastWritten = useRef(EMPTY_DOC);
  const live = useRef(true);

  // Kutu İÇERİĞE GÖRE büyüyor: yüksekliği sıfırlanıp `scrollHeight`
  // kadar veriliyor. Sabit yükseklikteyken kutu kendi içinde kayıyordu
  // ve sayfa duruyordu; metin bir pencerenin içinde akıyordu.
  //
  // `auto` ataması ZORUNLU: olmadan yükseklik yalnız büyür, satır
  // silindiğinde küçülmezdi.

  useEffect(() => {
    live.current = true;
    return () => {
      live.current = false;
    };
  }, []);

  useEffect(() => {
    let cancel = false;

    setNote(null);
    setErr("");
    setMissing(false);
    setEntry("");

    // Bölüm listesi AYRI İSTEK ve hatası YUTULUYOR: liste gelmezse
    // ray yalnız bu sayfanın etiketlerini gösterir ve silme onayı
    // bölüm saymaz — ikisi de eksik ama notun kendisi okunabilir
    // kalıyor. Not okunamazsa zaten ekranda hata var.
    sectionsApi
      .list(noteId)
      .then((l) => {
        if (!cancel) setSections(withNumbers(l?.sections));
      })
      .catch(() => {
        if (!cancel) setSections([]);
      });

    notesApi
      .get(noteId)
      .then((n) => {
        if (cancel) return;
        setNote(n);

        // ESKİ KAYITLARDAKİ BLOK RESİMLER paragrafa alınıyor.
        // Alınmazsa editör onları şemaya uymadığı için sessizce
        // atar ve kullanıcı resimlerinin kaybolduğunu görür.
        const body = inlineImages(n?.body || EMPTY_DOC);

        setDraft(body);
        lastWritten.current = body;
      })
      .catch((ex) => {
        if (cancel) return;

        // 404 HATA SAYILMIYOR, boş ekrana düşüyor. Sunucu "yok" ile
        // "senin değil" ayrımını yapmıyor; istemci de yapmamalı, yoksa
        // ayrım ekrana taşınır (ADR-0012).
        //
        // Başka durum kodları GÖSTERİLİYOR: sunucu çökmüşse ya da ağ
        // kopmuşsa kullanıcı bunu bilmeli, yoksa notu boş sanır.
        if (ex?.status === 404) setMissing(true);
        else setErr(ex.message);
      });

    // Not değişirken eski istek dönerse yeni notun üstüne yazmasın.
    // Bekleyen oto-kayıt da iptal ediliyor: o metin eski nota aitti.
    return () => {
      cancel = true;
      if (timer.current) clearTimeout(timer.current);
    };
  }, [noteId]);

  // AĞACA BİLDİRİM. Ağaç açık notun sayfalarını çiziyor ve bilgiyi
  // buradan alıyor (ADR-0036, `section-navigation` spec'i).
  //
  // `draft`'tan türüyor, `note.body`'den DEĞİL: kullanıcı başlık
  // yazdığı anda ağaçta görmeli, oto-kaydın 1,2 saniyesini
  // beklememeli.
  //
  // `onSayfa` BAĞIMLILIKTA DEĞİL: Desk onu her çizimde yeniden
  // kuruyorsa effect sonsuz döngüye girerdi. Kimlik değişmediği sürece
  // yeniden çağırmanın da bir faydası yok.
  useEffect(() => {
    if (!onPage || !note) return;

    onPage({
      id: noteId,
      title: note.title,
      topicId: note.topicId,
      status: note.status,
      sectionId: null,
      sections,
      subheadings: subheadings(draft),
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [noteId, note, sections, draft]);

  // hasSection, bir referans hedefinin bu notta var olup olmadığı.
  //
  // `useCallback` ZORUNLU: BodyEditor bu işlevi effect bağımlılığında
  // taşıyor ve her çizimde yeni bir işlev verilirse effect her
  // çizimde yeniden koşar — gövde her tuşta yeniden taranırdı.
  const hasSection = useCallback(
    (id) => sections.some((s) => s.id === id),
    [sections],
  );

  // onSectionRef, referansa tıklanınca o bölümün sayfasına gider.
  const onSectionRef = useCallback(
    (id) => {
      if (onSelectSection) onSelectSection(id);
    },
    [onSelectSection],
  );

  // saveBody, gövdeyi sunucuya yazar.
  //
  // `id` PARAMETRE olarak geliyor, kapanıştan okunmuyor: bekleyen bir
  // kayıt varken kullanıcı başka nota geçerse metin doğru nota gitmeli.
  async function saveBody(id, text, refreshList) {
    if (isSame(text, lastWritten.current)) return;

    setEntry("kaydediliyor");
    try {
      const n = await notesApi.updateBody(id, text);
      lastWritten.current = text;
      if (!live.current) return;
      setEntry("kaydedildi");
      if (id === noteId) setNote(n);

      // Liste YALNIZ odak gidince tazeleniyor. Her oto-kayıtta
      // tazelenseydi ağaç, sayılar ve liste saniyede bir yeniden
      // çekilirdi; dahası liste "en son dokunulan üstte" sıralı, yani
      // kullanıcı yazarken satırlar altından kayardı.
      if (refreshList) await onChanged();
    } catch (ex) {
      if (live.current) {
        setErr(ex.message);
        setEntry("");
      }
    }
  }

  function bodyChanged(text) {
    setDraft(text);
    setEntry("");
    setErr("");

    if (timer.current) clearTimeout(timer.current);
    if (plainText(text).length > MAX_BODY) return;

    const id = noteId;
    timer.current = setTimeout(() => {
      saveBody(id, text, false);
    }, AUTOSAVE_MS);
  }

  // bodyBlurred, odak gövdeden çıkınca bekleyeni HEMEN yazar.
  //
  // Kullanıcının listeden başka bir nota tıklaması önce odağı
  // düşürüyor, sonra sayfayı değiştiriyor — yani son cümle bu yolla
  // kurtuluyor.
  function bodyBlurred() {
    if (timer.current) clearTimeout(timer.current);
    if (plainText(draft).length > MAX_BODY) return;
    saveBody(noteId, draft, true);
  }

  async function changeStatus(value) {
    setErr("");
    try {
      const n = await notesApi.setStatus(noteId, value);
      setNote(n);
      await onChanged();
    } catch (ex) {
      setErr(ex.message);
    }
  }

  // Seçim yapılmamış ekranın AYNISI. Ayrı bir ekran olsaydı, uydurma bir
  // kimlikle gelen kullanıcı "bu adres bir şeye denk geldi mi" sorusunun
  // cevabını ekranın şeklinden okurdu.
  if (missing) return <EmptyScreen />;

  if (err && !note) {
    return (
      <div className={column + " py-10"}>
        <p className="text-sm leading-6 text-red-700">{err}</p>
      </div>
    );
  }
  if (!note) {
    return <p className="text-muted">Yükleniyor…</p>;
  }

  // Sınır METİN İÇERİĞİ üzerinden sayılıyor, belgenin ağırlığı değil:
  // kullanıcı yazdığını sayabiliyor, JSON'un ağırlığını sayamıyor.
  // Kural sunucudakiyle aynı.
  const bodyText = plainText(draft);
  const overflow = bodyText.length > MAX_BODY;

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
      <div className={column + " flex items-stretch pb-3 pt-5"}>
        <div className="min-w-0 flex-1 pr-5">
          {/* MENÜ ADIN SOLUNDA, AYNI SATIRDA. Altında dururken künyeye
              üçüncü bir satır yüksekliği ekliyordu; künye gereğinden
              yüksek duruyordu. */}
          <div className="flex items-center gap-2.5">
            <NoteActions
              note={note}
              statuses={statuses}
              onPickStatus={changeStatus}
              onRename={() => setDialog("rename")}
              onMove={() => setDialog("move")}
              onDelete={() => setDialog("delete")}
              onAddSection={() => setDialog("bolum")}
              onAddSubheading={() => setDialog("arabaslik")}
            />

            {/* Not adı İÇERİK yazı tipinde: okunan şey içerik, arayüz
                etiketi değil. */}
            <h1 className="min-w-0 font-content text-[1.875rem] font-medium leading-tight tracking-[-0.015em]">
              {note.title}
            </h1>
          </div>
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
          data-field="bicim-araclari"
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
        <div className={column + " min-w-0 flex-1 py-8"}>
          {err && <p className="mb-3 text-sm leading-6 text-red-700">{err}</p>}

          {/* GÖVDE: çerçevesiz, zeminsiz, sayfanın kendisi. Yüksekliği
              içeriğe göre büyüyor — kutunun kendi kaydırma çubuğu yok,
              SAYFA kayıyor (05-not-yuzeyi design → karar 15).

              `textarea` DEĞİL: bir yazı kutusunun içine renk, kalınlık
              ve liste konamıyor. Editör aynı duyguyu koruyor —
              "düzenle" adımı yok, tıkla ve yaz. */}
          {/* `data-field="govde"`: ara başlığa tıklandığında kaydırma
              bu alanın içindeki başlıkları sayıyor. Sayfanın başka
              yerlerinde de başlık elemanları var (not adı bir `h1`) ve
              belgedeki sıra onlarla karışırsa kaydırma yanlış yere
              gider. */}
          <div className={BODY_TYPE} data-field="govde" onBlur={bodyBlurred}>
            <BodyEditor
              doc={draft}
              onChanged={bodyChanged}
              onEditor={setEditor}
              placeholder="Makaleyi buraya yapıştır…"
              noteId={noteId}
              gate={noteGate(noteId)}
              annotations={note.annotations}
              onAnnotationChange={setNote}
              onSectionRef={onSectionRef}
              hasSection={hasSection}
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
            {entry === "kaydediliyor" && "Kaydediliyor…"}
            {entry === "kaydedildi" && "Kaydedildi"}
            {overflow && (
              <span className="text-red-700">
                Gövde en fazla {MAX_BODY.toLocaleString("tr")} karakter olabilir
                — şu an {bodyText.length.toLocaleString("tr")}. Kaydedilmiyor.
              </span>
            )}
          </p>

          {/* KAYNAKLAR GÖVDENİN ALTINDA (07 design → karar 19).
              Künyede duramıyor: künyenin sağı biçim araçlarına
              ayrıldı ve üç dört kaynak orayı okunmaz yapardı. */}
          <SourcesSection
            noteId={noteId}
            sources={note.sources}
            onChanged={setNote}
          />
        </div>

        {/* RAY NOTUN AÇIKLAMALARINDAN besleniyor: hangi etiketlerin
            bu notta olduğunu oradan biliyor. Sayılar ise defterin
            tamamından (08 design → karar 7). */}
        <TagRail
          annotations={note.annotations}
          sectionTags={sections.flatMap((s) => s.tags || [])}
          onTag={onTag}
        />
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

      {dialog === "bolum" && (
        <AddSectionDialog
          noteId={noteId}
          sections={sections}
          onClose={() => setDialog(null)}
          onDone={async () => {
            setDialog(null);
            setSections(
              withNumbers((await sectionsApi.list(noteId))?.sections),
            );
            await onChanged();
          }}
        />
      )}

      {dialog === "arabaslik" && (
        <AddHeadingDialog editor={editor} onClose={() => setDialog(null)} />
      )}

      {dialog === "delete" && (
        <DeleteNoteDialog
          note={note}
          // GÖVDE EKRANDAKİ HÂLİYLE gidiyor, `note.body` değil:
          // kullanıcı az önce bir resim yapıştırmış ve oto-kayıt
          // henüz gitmemiş olabilir. Onay, gördüğü şeyi saymalı.
          body={draft}
          // BÖLÜMLER DE SAYILIYOR: not silinince onlar da gidiyor
          // (`reading-notes` spec'i). Onay yalnız birinci sayfayı
          // sayarsa kullanıcı on bölümlük bir notu "boş" sanıp
          // silebilir.
          sections={sections}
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
function DeleteNoteDialog({ note, body, sections, onClose, onDone }) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  // content, notun NE TAŞIDIĞI. Onayın asıl işi bunu söylemek:
  // "silinecek" cümlesi tek başına neyin gittiğini anlatmıyordu ve
  // çöp kutusu yok (ADR-0010) — öğrenmenin ikinci bir şansı yok.
  const content = noteContents(note, body, sections);

  async function remove() {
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
          <div className="space-y-3">
            <p className="text-sm text-stone-700 leading-6">
              <span className="font-medium">“{note.title}”</span> silinecek.
            </p>

            {/* DÖKÜM YALNIZ DOLU NOTTA.
                Boş bir notu silmekte kaybedilen bir şey yok; orada da
                uzun bir uyarı çıkarmak, gerçek uyarıyı da
                değersizleştirirdi — her seferinde aynı kutuyu gören
                kullanıcı okumayı bırakıyor. */}
            {!content.empty && (
              <div className="space-y-2 rounded-2xl border border-amber-200 bg-amber-50 p-4">
                <p className="font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-amber-900/70">
                  Bu notta ne var
                </p>

                <ul className="space-y-1 text-sm leading-6 text-amber-900">
                  {/* BÖLÜMLER EN ÜSTTE: en ağır kayıp onlar. Her biri
                      kendi gövdesini ve açıklamalarını taşıyor ve
                      notla birlikte gidiyor (ADR-0036). */}
                  {content.sections > 0 && (
                    <li>
                      <span className="font-medium">
                        {content.sections} bölüm
                      </span>
                      {" — her biri kendi yazısıyla birlikte"}
                    </li>
                  )}

                  {content.annotations > 0 && (
                    <li>
                      <span className="font-medium">
                        {content.annotations} açıklama
                      </span>
                      {content.turns > 0 && ` — içinde ${content.turns} yazı`}
                    </li>
                  )}

                  {content.images > 0 && (
                    <li>
                      <span className="font-medium">
                        {content.images} resim
                      </span>
                    </li>
                  )}

                  {content.sources > 0 && (
                    <li>
                      <span className="font-medium">
                        {content.sources} kaynak bağlantısı
                      </span>
                    </li>
                  )}

                  {/* ETİKETLER SAYILMIYOR, ADLARIYLA YAZILIYOR.
                      "2 etiket" bir şey anlatmıyor; `#aggregate`
                      görünce kullanıcı o notun defterdeki yerini
                      hatırlıyor ve kararı ona göre veriyor. */}
                  {content.tags.length > 0 && (
                    <li>
                      <span className="font-medium">
                        {content.tags.length} etiket
                      </span>
                      <span className="ml-1.5 inline-flex flex-wrap gap-1.5 align-middle">
                        {content.tags.map((e) => (
                          <span
                            key={e}
                            className="rounded-lg border border-amber-300/70 bg-white/70 px-2 py-0.5 font-label text-[0.8125rem] font-medium"
                          >
                            #{e}
                          </span>
                        ))}
                      </span>
                    </li>
                  )}
                </ul>

                {content.tags.length > 0 && (
                  <p className="text-sm leading-6 text-amber-900/80">
                    Bu etiketlerden gelen bağlar kopuyor. Etiketlerin kendisi
                    duruyor: aynı adlar başka notlardaki cümlelerde varsa orada
                    kalıyor.
                  </p>
                )}
              </div>
            )}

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
              <button className={btn} onClick={remove} disabled={busy}>
                Sil
              </button>
            </>
          )}
        </div>
      </div>
    </Sheet>
  );
}
