// Gövdenin zengin metin editörü.

import { EditorContent, useEditor } from "@tiptap/react";
import { useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";

import { Sheet } from "../ui/Sheet.jsx";
import { btn, ghost } from "../ui.js";
import { AnnotationLayer } from "./annotationLayer.js";
import { AnnotationBubble } from "./AnnotationBubble.jsx";
import {
  annotationRanges,
  removedAnnotations,
  markType,
} from "./annotations.js";
import { ANNOTATION_MARK, extensions } from "./editorSchema.js";
import { LinkBubble } from "./LinkBubble.jsx";
import { normalizedFormats } from "./pasteNormalize.js";
import { imageFiles, uploadImages } from "./uploadImage.js";
import { ThreadView } from "./ThreadView.jsx";

// DELETE_CONFIRM, "bu işlemin açıklama silme onayı alınmış" işareti.
//
// Hem kullanıcının onayladığı işlem hem de PROGRAMLA yapılan içerik
// değişiklikleri bunu taşıyor. İkincisi zorunlu: nota geçildiğinde
// gövde komple değişiyor ve o işlem eski notun bütün açıklamalarını
// "gidiyor" gösterirdi — her not değişiminde onay penceresi çıkardı.
const DELETE_CONFIRM = "aciklamaSilmeOnayi";

// BodyEditor, gövdeyi biçimli olarak yazdırır.
//
// GÖVDE HER ZAMAN YAZILABİLİR. "Metni düzenle" adımı yok: sayfanın
// kendisi yazı yüzeyi (05-not-yuzeyi design → karar 10).
//
// Editörün belgesi ProseMirror JSON'u. Sunucuda aynı küme beyaz liste
// olarak duruyor ve istemcinin gönderdiğine GÜVENİLMİYOR — belge
// ileride paylaşım yoluyla başka bir hesabın tarayıcısında çizilecek.
//
// `onEditor` yukarı veriliyor çünkü araç çubuğu künyenin SAĞINDA, yani
// bu bileşenin dışında. Editör örneğini orası da görmek zorunda.
export function BodyEditor({
  doc,
  onChanged,
  onEditor,
  placeholder,
  annotations,
  noteId,
  gate,
  onAnnotationChange,
  onSectionRef,
  hasSection,
}) {
  // sonYapistirma, en son yapıştırılan parçanın yeri ve düz metni.
  // "Düz metin olarak yapıştır" şeridi bunu kullanıyor.
  const [lastPaste, setLastPaste] = useState(null);
  const pending = useRef(null);

  // resimDurumu, yükleme sırasındaki şerit: kaç dosya, hata ne.
  const [imageStatus, setImageStatus] = useState(null);

  // acik, o an ipliği açık olan açıklamanın kimliği. Aynı işarete
  // tekrar tıklamak kapatıyor ve İŞARET KALIYOR: iplik kapanınca
  // açıklama silinmiyor.
  const [open, setOpen] = useState(null);

  // acilis, ipliğin HANGİ İŞ İÇİN açıldığı: "aciklama", "etiket" ya
  // da işarete tıklanarak açıldıysa null.
  //
  // Balondaki düğme kullanıcının niyetini zaten söylüyor; kutunun
  // kapalı açılıp aynı kararı bir daha sordurması gereksizdi.
  // `acik` ile AYRI duruyor çünkü aynı ipliği işarete tıklayarak
  // açmak başka bir şey — o zaman hiçbir kutu açılmıyor.
  const [opening, setOpening] = useState(null);

  // openRef, eklentinin okuduğu güncel değer. Eklenti editörle BİR KERE
  // kuruluyor, yani durumu doğrudan göremiyor — ref üzerinden okuyor.
  const openRef = useRef(null);
  openRef.current = open;

  // entriesRef, dekorasyonun okuduğu güncel açıklama listesi.
  //
  // Ref üzerinden: eklenti editörle birlikte BİR KERE kuruluyor,
  // kayıtlar ise her etiket eklemede değişiyor.
  const entriesRef = useRef(annotations);
  entriesRef.current = annotations;

  // box, ipliğin gövdenin akışına yerleştirilen kapsayıcısı.
  //
  // BİR KERE kuruluyor ve hiç değişmiyor: dekorasyon her çizimde aynı
  // DOM düğümünü alıyor, yani içindeki yazı kutusu odağını
  // kaybetmiyor. Her çizimde yeni bir düğüm verilse kullanıcı yazarken
  // imleç halkadan düşerdi.
  const box = useMemo(() => {
    if (typeof document === "undefined") return null;
    const el = document.createElement("div");

    // GÖVDENİN METNİ DEĞİL. Olmazsa ProseMirror kutuyu kendi içeriği
    // sanıp imleci içine sokar.
    el.contentEditable = "false";
    el.setAttribute("data-field", "iplik");
    return el;
  }, []);

  // bekleyenSilme, onay bekleyen açıklama silme işlemi.
  const [pendingDelete, setPendingDelete] = useState(null);

  // askConfirm, filtreden çağrılan işlev. Ref üzerinden: filtre editörle
  // birlikte bir kere kuruluyor.
  const askConfirm = useRef(null);
  askConfirm.current = (idler, tr) => setPendingDelete({ idler, tr });

  // filter, her işlemin geçtiği kapı.
  //
  // AÇIKLAMA SİLME TEK YERDE YAKALANIYOR (07 design → karar 8).
  // Kullanıcının bir açıklamayı yok edebileceği yol bir değil:
  // seçimi silmek, üstüne yazmak, kesmek, yapıştırmak, geri almak.
  // Her yolu kendi yerinde yakalamak her yeni yolda bir boşluk
  // bırakırdı. Burası ProseMirror'ın BÜTÜN işlemlerinin geçtiği
  // kapı: biri bile buradan kaçamıyor.
  //
  // KISMİ SİLME ONAY İSTEMİYOR. İşaretin bir kısmı silindiğinde
  // açıklama gövdede duruyor, yani kullanıcı bir şey kaybetmiyor;
  // her harf silmede pencere açmak yazmayı imkânsız yapardı.
  const filter = useRef(null);
  filter.current = (tr, state) => {
    if (tr.getMeta(DELETE_CONFIRM)) return true;
    if (!tr.docChanged) return true;

    const removed = removedAnnotations(state.doc, tr.doc);
    if (removed.length === 0) return true;

    // İşlem REDDEDİLİYOR ve saklanıyor. Onaylanırsa aynı işlem
    // onay işaretiyle yeniden veriliyor — silme kodu ikinci kere
    // yazılmıyor, kullanıcının yaptığı işlemin kendisi koşuyor.
    askConfirm.current?.(removed, tr);
    return false;
  };

  const editor = useEditor({
    extensions: [
      ...extensions(placeholder),
      AnnotationLayer.configure({
        open: () => openRef.current,
        box: () => box,
        filter: (tr, state) => filter.current(tr, state),

        // İKON NE TAŞIDIĞINA BAKIYOR (08 design → karar 2).
        //
        // Kaydı HENÜZ GELMEMİŞ bir işaret olabilir: açıklama yeni
        // açıldı ve notun son hâli tazelenmedi. O aralıkta `(i)`
        // çiziliyor — yazı eklemek en olağan devam.
        kind: (id) =>
          markType((entriesRef.current || []).find((x) => x.id === id)),
      }),
    ],
    content: doc && doc.type === "doc" ? doc : "",
    editorProps: {
      attributes: {
        "aria-label": "Gövde",
        // `min-h` boş notta imlecin geniş bir alanda yanıp sönmesi
        // için: tıklanacak küçük bir kutu değil.
        class: "prose-govde min-h-[60vh] outline-none",
      },

      handleDOMEvents: {
        // BAĞLANTI `Ctrl` (macOS'ta `Cmd`) ile tıklanınca açılıyor.
        //
        // Düz tıklama AÇMIYOR çünkü gövde her zaman düzenlenebilir:
        // bağlantının ortasına imleç koymak isteyen her tıklama
        // kullanıcıyı sayfadan atardı. Kelime işlemcilerin tamamı bu
        // yüzden aynı kuralı kullanıyor.
        click(view, event) {
          // İŞARETE TIKLAMAK İPLİĞİ AÇIP KAPATIYOR.
          //
          // Kimlik DOM'dan okunuyor, belgedeki konumdan hesaplanmıyor:
          // tıklanan `span` kimliği zaten taşıyor ve konumdan
          // hesaplamak aynı bilgiyi ikinci bir yolla üretmek olurdu.
          const i = event.target?.closest?.("[data-annotation-id]");
          if (i) {
            const id = i.getAttribute("data-annotation-id");

            // `preventDefault` YOK: imleç yine cümlenin içine
            // yerleşiyor. Gövde her zaman yazılabilir ve tıklamanın
            // imleci taşımaması kullanıcıyı şaşırtırdı.
            setOpen((o) => (o === id ? null : id));

            // İŞARETE TIKLAYARAK AÇMAK bir niyet bildirmiyor:
            // kullanıcı yazmaya da gelmiş olabilir, yazılanı okumaya
            // da. Hiçbir kutu açılmıyor.
            setOpening(null);
            return false;
          }

          // BÖLÜM REFERANSINA TIKLAMAK O SAYFAYA GİDİYOR (ADR-0036).
          //
          // `Ctrl` İSTEMİYOR, bağlantının aksine: referans uygulama
          // içinde kalıyor ve tıklama sayfayı değiştiriyor, dışarıya
          // atmıyor. Hedef kimliği DOM'dan okunuyor — açıklama
          // işaretiyle aynı kalıp.
          const r = event.target?.closest?.("[data-section-ref]");
          if (r && onSectionRef) {
            const target = r.getAttribute("data-section-ref");

            // KIRIK REFERANS DÜZ METİN GİBİ DAVRANIYOR: hedefi bu
            // notun bölümleri arasında yoksa tıklama hiçbir şey
            // yapmıyor ve hata GÖSTERMİYOR (`section-references`
            // spec'i). Kullanıcının yazdığı yerinde duruyor, yalnız
            // tıklanabilirliği gitmiş oluyor.
            if (!hasSection || hasSection(target)) {
              event.preventDefault();
              onSectionRef(target);
              return true;
            }
            return false;
          }

          const a = event.target?.closest?.("a[href]");
          if (!a) return false;
          if (!event.ctrlKey && !event.metaKey) return false;

          event.preventDefault();
          // `noopener`: açılan sayfa window.opener üzerinden bizi başka
          // bir adrese yönlendirebilir (ADR-0021).
          window.open(a.getAttribute("href"), "_blank", "noopener,noreferrer");
          return true;
        },
      },

      // Yapıştırılan biçimler sunucunun kabul ettiği hâle çevriliyor.
      // Çevrilmeseydi `rgb(...)` renkler ve ondalık boyutlar kayıt
      // sırasında sessizce atılırdı (pasteNormalize.js).
      transformPasted(slice, view) {
        return normalizedFormats(slice, view.state.schema);
      },

      handlePaste(view, event) {
        // PANODA DOSYA VARSA O YOL KOŞUYOR.
        //
        // Kullanıcı resme sağ tıklayıp kopyaladığında pano METİN
        // değil DOSYA taşıyor. Tarayıcının kendi yapıştırması bu
        // durumda hiçbir şey yapmıyor ya da base64 bir `img`
        // bırakıyor — ikisi de istediğimiz şey değil.
        const files = imageFiles(event.clipboardData);
        if (files.length > 0) {
          event.preventDefault();
          uploadImages(view, noteId, files, setImageStatus);
          return true;
        }

        const plain = event.clipboardData?.getData("text/plain") || "";
        const html = event.clipboardData?.getData("text/html") || "";

        // SAYFA KOPYASINDAKİ RESİMLER GELMİYOR ve bu SÖYLENİYOR.
        //
        // Panodaki HTML resimleri `<img src="https://...">` olarak
        // taşıyor: kaynak siteye bağlı adresler. İndirmek dışa istek
        // (ADR-0020), adres olarak bırakmak hotlink. Üçüncü yol yok.
        //
        // Şema onları zaten reddediyor (editorSchema.js → Resim).
        // Buradaki iş yalnız kullanıcıya söylemek: söylenmezse
        // "resimlerim kayboldu" diye okunuyor.
        if (/<img[\s>]/i.test(html)) {
          setImageStatus({ kind: "sayfa" });
        }

        // Biçim taşımayan yapıştırmada seçenek sunmanın anlamı yok.
        if (!html || !plain) return false;

        const head = view.state.selection.from;

        // Yapıştırma HENÜZ OLMADI: `false` döndürüp ProseMirror'ın
        // kendi işini yapmasına izin veriyoruz. Parçanın nerede bittiği
        // ancak o iş bittikten sonra belli oluyor, o yüzden ölçüm bir
        // sonraki turda alınıyor.
        pending.current = { head, plain };
        setTimeout(() => {
          const b = pending.current;
          if (!b) return;
          pending.current = null;
          setLastPaste({
            head: b.head,
            last: view.state.selection.from,
            plain: b.plain,
          });
        }, 0);

        return false;
      },
    },
    onUpdate: ({ editor: e }) => onChanged(e.getJSON()),
  });

  useEffect(() => {
    if (onEditor) onEditor(editor);
  }, [editor, onEditor]);

  // `Ctrl` (macOS'ta `Cmd`) BASILIYKEN bağlantının imleci el işaretine
  // dönüyor.
  //
  // `contenteditable` içinde tarayıcı her zaman metin imleci gösteriyor;
  // bağlantı renkli ve altı çizili görünse de "burası tıklanır" demiyor.
  // Düz tıklama zaten AÇMIYOR (imleç yerleştiriyor), o yüzden imleci her
  // zaman el yapmak yalan söylemek olurdu — yalnız tuş basılıyken
  // değişiyor. VS Code'un yaptığı da bu.
  useEffect(() => {
    if (!editor) return;

    const dom = editor.view.dom;
    const CLASS_NAME = "baglanti-acilabilir";

    function update(e) {
      dom.classList.toggle(CLASS_NAME, e.ctrlKey || e.metaKey);
    }
    function release() {
      dom.classList.remove(CLASS_NAME);
    }

    window.addEventListener("keydown", update);
    window.addEventListener("keyup", update);
    // Sekme değişince `keyup` gelmiyor ve sınıf asılı kalıyor.
    window.addEventListener("blur", release);

    return () => {
      window.removeEventListener("keydown", update);
      window.removeEventListener("keyup", update);
      window.removeEventListener("blur", release);
      release();
    };
  }, [editor]);

  // KIRIK BÖLÜM REFERANSLARI İŞARETLENİYOR (ADR-0036).
  //
  // Hedefi olmayan referans DÜZ METİN gibi çiziliyor: kesik çizgi
  // kalkıyor, imleç değişmiyor (`section-references` spec'i). Sınıf
  // `.bolum-referansi.kirik` `index.css`'te.
  //
  // SINIF ÇİZİM ANINDA EKLENİYOR, belgeye yazılmıyor: kırıklık
  // saklanan bir şey değil — hedef bölüm silinince ortaya çıkıyor ve
  // geri eklenemediği için kalıcı. Belgeye yazılsaydı sunucunun beyaz
  // listesine girmesi gerekirdi ve o liste bir çizim detayını
  // taşımamalı.
  //
  // `bolumVarMi` GELMEZSE hiçbir şey işaretlenmiyor: çağıran taraf
  // hangi bölümlerin var olduğunu bilmiyorsa, kırık olduğunu
  // varsaymak çalışan referansları da düz metne çevirirdi.
  useEffect(() => {
    if (!editor || !hasSection) return;

    function mark() {
      const nodes = editor.view.dom.querySelectorAll("[data-section-ref]");
      for (const d of nodes) {
        const target = d.getAttribute("data-section-ref");
        d.classList.toggle("kirik", !hasSection(target));
      }
    }

    mark();

    // Gövde her değiştiğinde yeniden bakılıyor: kullanıcı yeni bir
    // referans ekleyebilir ya da metni yapıştırabilir.
    editor.on("update", mark);
    return () => {
      editor.off("update", mark);
    };
  }, [editor, hasSection]);

  // Not değişince editörün içeriği yenileniyor.
  //
  // `emitUpdate: false` ZORUNLU: yoksa içeriği programla değiştirmek
  // `onUpdate` tetikler ve oto-kayıt, kullanıcı hiçbir şey yazmadan
  // yeni notun üstüne eskisini yazmaya kalkardı.
  useEffect(() => {
    if (!editor) return;
    const incoming = doc && doc.type === "doc" ? doc : { type: "doc" };
    if (JSON.stringify(editor.getJSON()) === JSON.stringify(incoming)) return;

    // ONAY İŞARETİ SAVUNMA AMAÇLI. Bu işlem gövdeyi KOMPLE
    // değiştiriyor; eski belgede olup yeni belgede olmayan her
    // açıklama süzgece "gidiyor" görünürdü ve kullanıcı hiçbir şey
    // silmediği hâlde onay penceresiyle karşılaşırdı.
    //
    // BUGÜN O DURUM OLUŞMUYOR ve bu deneyle doğrulandı: not değişince
    // sayfa `note`'u bir an `null` yapıyor, editör sökülüyor ve yeni
    // editör doğru belgeyle doğuyor — işaret kaldırıldığında hiçbir
    // test kırmızıya düşmedi.
    //
    // Yine de duruyor: sayfa bir gün editörü sökmeden not
    // değiştirirse ya da gövde dışarıdan tazelenirse o gün gerekiyor.
    // Kanıtlanmamış olduğu burada yazılı ki yanlış güven vermesin.
    editor
      .chain()
      .setMeta(DELETE_CONFIRM, true)
      .setContent(incoming, { emitUpdate: false })
      .run();

    setLastPaste(null);
    setOpen(null);
    setOpening(null);
  }, [editor, doc]);

  function toPlain() {
    if (!editor || !lastPaste) return;
    const { head, last, plain } = lastPaste;

    // Düz metin PARAGRAF DÜĞÜMLERİNE çevriliyor, dize olarak
    // eklenmiyor.
    //
    // Dize olarak eklendiğinde ProseMirror onu tek bir metin parçası
    // sayıyor: satır sonları gidiyor ve araya giren bütün paragraflar
    // TEK BLOĞA çöküyor. Sonrasında alıntıya ya da kod bloğuna
    // basıldığında o tek dev blok sarmalanıyor — "bütün sayfa
    // etkilendi" diye görünen şey buydu.
    const paragraphs = plain.split(/\r?\n/).map((row) => ({
      type: "paragraph",
      content: row ? [{ type: "text", text: row }] : [],
    }));

    editor
      .chain()
      .focus()
      .insertContentAt({ from: head, to: last }, paragraphs)
      .run();
    setLastPaste(null);
  }

  // Açık iplik değişince dekorasyonlar YENİDEN HESAPLANIYOR.
  //
  // ProseMirror dekorasyonları yalnız belge ya da durum değişince
  // yeniden soruyor; "hangi iplik açık" bilgisi ise React tarafında
  // duruyor. Boş bir işlem göndermek o yeniden sormayı tetikliyor.
  useEffect(() => {
    if (!editor) return;
    editor.view.dispatch(editor.state.tr.setMeta(DELETE_CONFIRM, true));
  }, [editor, open, annotations]);

  // openEntry, açık ipliğin sunucudaki kaydı.
  //
  // İşaret gövdede olup kaydı GELMEMİŞ olabilir: açıklama yeni açıldı
  // ve notun son hâli henüz tazelenmedi. O durumda kutu boş kalıyor,
  // uydurma bir iplik çizilmiyor.
  const openEntry = open
    ? (annotations || []).find((a) => a.id === open) || null
    : null;

  // removeAnnotation, bir açıklamanın İŞARETİNİ gövdeden söker.
  //
  // KAYDI SİLEN BİR UÇ YOK ve olmayacak (07 design → karar 13).
  // İşaret kalkınca gövde kaydı kaydı da düşürüyor: sunucu, gövdede
  // karşılığı olmayan ipliği atıyor (gövde kazanır). Ayrı bir silme
  // ucu olsaydı iki yere birden dokunmak gerekirdi — gövde ve kayıt —
  // ve bu projede transaction yok.
  //
  // METİN SİLİNMİYOR, yalnız işaret. Cümle yerinde kalıyor; giden şey
  // altındaki çizgi, (i) işareti ve iplik.
  function removeAnnotation(id) {
    if (!editor) return;

    const range = annotationRanges(editor.state.doc).get(id);
    setOpen(null);
    setOpening(null);
    if (!range) return;

    const kind = editor.state.schema.marks[ANNOTATION_MARK];
    if (!kind) return;

    // ONAY İŞARETİ: kullanıcı zaten ipliğin içinde onayladı. Olmasa
    // süzgeç ikinci bir pencere açardı.
    editor.view.dispatch(
      editor.state.tr
        .removeMark(range.head, range.last, kind)
        .setMeta(DELETE_CONFIRM, true),
    );
  }

  function confirm() {
    const b = pendingDelete;
    setPendingDelete(null);
    if (!b || !editor) return;

    // İŞLEM BAŞKA BİR BELGEYE AİTSE UYGULANMIYOR. Pencere açıkken
    // gövde değişmiş olabilir; eski bir işlemi yeni belgeye uygulamak
    // metni bozardı.
    if (b.tr.before !== editor.state.doc) return;

    editor.view.dispatch(b.tr.setMeta(DELETE_CONFIRM, true));
  }

  return (
    <>
      <EditorContent editor={editor} />

      {/* İPLİK GÖVDENİN AKIŞINDA.
          Kutu gövdenin içinde bir widget dekorasyonu olarak duruyor ve
          React buraya portal ile yazıyor — iplik, açıklamalı cümlenin
          bulunduğu bloğun hemen altında açılıyor ve altındaki metin
          aşağı kayıyor (07 design → karar 11'in yeri). */}
      {box &&
        openEntry &&
        createPortal(
          <ThreadView
            // KİMLİK ANAHTAR: başka bir açıklamaya geçilince kutu
            // yeniden doğuyor. Olmasaydı React aynı bileşeni
            // kullanmaya devam ederdi ve `baslangic` yalnız ilk
            // açılışta işe yarardı — ikinci cümlede "Açıklama ekle"
            // artık yazı kutusunu açmazdı.
            key={openEntry.id}
            annotation={openEntry}
            gate={gate}
            start={opening}
            onClose={() => {
              setOpen(null);
              setOpening(null);
            }}
            onDrop={() => removeAnnotation(openEntry.id)}
            onChanged={onAnnotationChange}
          />,
          box,
        )}

      {pendingDelete && (
        <Sheet
          title="Açıklama Silinecek"
          onClose={() => setPendingDelete(null)}
        >
          <div className="space-y-4">
            <p className="text-sm leading-6 text-stone-700">
              Sildiğin metinle birlikte{" "}
              <span className="font-medium">
                {pendingDelete.idler.length} açıklama
              </span>{" "}
              gidecek. İplikleri de silinir.
            </p>
            <p className="text-sm leading-6 text-stone-500">
              Bu işlem geri alınamaz: çöp kutusu yok.
            </p>

            <div className="flex justify-end gap-2">
              <button
                type="button"
                className={ghost}
                onClick={() => setPendingDelete(null)}
              >
                Vazgeç
              </button>
              <button type="button" className={btn} onClick={confirm}>
                Sil
              </button>
            </div>
          </div>
        </Sheet>
      )}

      {/* İmleç bağlantıdayken beliren kutu: adresi okunur biçimde
          gösteriyor ve açılabilir kılıyor. `Ctrl` + tık da çalışmaya
          devam ediyor; kutu onu BİLMEK ZORUNDA kalmayı kaldırıyor. */}
      <LinkBubble editor={editor} />

      {/* SEÇİM BALONU BURADA, NotePage'de değil.

          Eklendikten sonra ipliğin AÇILMASI gerekiyor ve `acik`
          durumu bu bileşende yaşıyor. NotePage'de kalsaydı o durumu
          yukarı taşımak ya da bu bileşene emir vermek gerekirdi. */}
      <AnnotationBubble
        editor={editor}
        gate={gate}
        annotations={annotations}
        onAdded={(n, id2, option) => {
          onAnnotationChange(n);

          // İPLİK HER İKİ DÜĞMEDE DE HEMEN AÇILIYOR ve yapılacak işe
          // hazır geliyor: "Etiket ekle" etiket kutusunu, "Açıklama
          // ekle" yazı kutusunu açık getiriyor.
          //
          // Önce yalnız "Etiket ekle" ipliği açıyordu, o da kapalı:
          // kullanıcı cümleyi seçip düğmeye basıyor, sonra kutudaki
          // ikinci bir düğmeye daha basmak zorunda kalıyordu. Aynı
          // karar iki kere soruluyordu.
          setOpen(id2);
          setOpening(option?.tag ? "etiket" : "aciklama");
        }}
      />

      {/* RESİM ŞERİDİ.
          Üç şey söylüyor ve üçü de sessiz kalsa kullanıcı neyin
          olduğunu anlamıyor: yükleniyor, olmadı, ya da sayfa
          kopyasının resimleri gelmedi. */}
      {imageStatus && (
        <div className="sticky bottom-3 z-10 mt-3 flex items-center gap-2 rounded-xl border border-line bg-white px-3 py-2 text-xs shadow-lg">
          {imageStatus.kind === "yukleniyor" && (
            <span className="text-muted">
              {imageStatus.count > 1
                ? `${imageStatus.count} resim yükleniyor…`
                : "Resim yükleniyor…"}
            </span>
          )}

          {imageStatus.kind === "hata" && (
            <span className="text-red-700">{imageStatus.message}</span>
          )}

          {imageStatus.kind === "sayfa" && (
            <span className="text-muted">
              Sayfadaki resimler gelmedi — resme sağ tıklayıp ayrıca yapıştır.
            </span>
          )}

          {imageStatus.kind !== "yukleniyor" && (
            <button
              type="button"
              onClick={() => setImageStatus(null)}
              aria-label="Kapat"
              className="ml-auto rounded-lg px-1.5 py-1 text-muted hover:bg-card"
            >
              ✕
            </button>
          )}
        </div>
      )}

      {/* YAPIŞTIRMA ŞERİDİ.
          Yapıştırmadan ÖNCE soru sorulmuyor: her yapıştırmada bir
          pencere açmak, en sık yapılan işi en yavaş iş hâline
          getirirdi. Şerit yapıştırmadan sonra beliriyor ve tek tıkla
          geri alınabiliyor — Google Docs'un yaptığı da bu. */}
      {lastPaste && (
        <div className="sticky bottom-3 z-10 mt-3 flex items-center gap-2 rounded-xl border border-line bg-white px-3 py-2 text-xs shadow-lg">
          <span className="text-muted">Biçimiyle yapıştırıldı.</span>
          <button
            type="button"
            onClick={toPlain}
            className="rounded-lg bg-accentSoft px-2 py-1 text-accent hover:opacity-90"
          >
            Düz metin olarak yapıştır
          </button>
          <button
            type="button"
            onClick={() => setLastPaste(null)}
            aria-label="Kapat"
            className="ml-auto rounded-lg px-1.5 py-1 text-muted hover:bg-card"
          >
            ✕
          </button>
        </div>
      )}
    </>
  );
}
