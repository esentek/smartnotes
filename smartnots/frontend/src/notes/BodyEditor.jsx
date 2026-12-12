// Gövdenin zengin metin editörü.

import { EditorContent, useEditor } from "@tiptap/react";
import { useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";

import { Sheet } from "../ui/Sheet.jsx";
import { btn, ghost } from "../ui.js";
import { AciklamaKatmani } from "./aciklamaKatmani.js";
import { AnnotationBubble } from "./AnnotationBubble.jsx";
import {
  aciklamaAraliklari,
  gidenAciklamalar,
  isaretTuru,
} from "./annotations.js";
import { ACIKLAMA_ISARETI, eklentiler } from "./editorSchema.js";
import { LinkBubble } from "./LinkBubble.jsx";
import { normalleBicimler } from "./pasteNormalize.js";
import { resimDosyalari, resimleriYukle } from "./resimYukle.js";
import { ThreadView } from "./ThreadView.jsx";

// SILME_ONAYI, "bu işlemin açıklama silme onayı alınmış" işareti.
//
// Hem kullanıcının onayladığı işlem hem de PROGRAMLA yapılan içerik
// değişiklikleri bunu taşıyor. İkincisi zorunlu: nota geçildiğinde
// gövde komple değişiyor ve o işlem eski notun bütün açıklamalarını
// "gidiyor" gösterirdi — her not değişiminde onay penceresi çıkardı.
const SILME_ONAYI = "aciklamaSilmeOnayi";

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
  belge,
  onDegisti,
  onEditor,
  yerTutucu,
  aciklamalar,
  noteId,
  kapi,
  onAciklamaDegisti,
  onBolumReferansi,
  bolumVarMi,
}) {
  // sonYapistirma, en son yapıştırılan parçanın yeri ve düz metni.
  // "Düz metin olarak yapıştır" şeridi bunu kullanıyor.
  const [sonYapistirma, setSonYapistirma] = useState(null);
  const bekleyen = useRef(null);

  // resimDurumu, yükleme sırasındaki şerit: kaç dosya, hata ne.
  const [resimDurumu, setResimDurumu] = useState(null);

  // acik, o an ipliği açık olan açıklamanın kimliği. Aynı işarete
  // tekrar tıklamak kapatıyor ve İŞARET KALIYOR: iplik kapanınca
  // açıklama silinmiyor.
  const [acik, setAcik] = useState(null);

  // acilis, ipliğin HANGİ İŞ İÇİN açıldığı: "aciklama", "etiket" ya
  // da işarete tıklanarak açıldıysa null.
  //
  // Balondaki düğme kullanıcının niyetini zaten söylüyor; kutunun
  // kapalı açılıp aynı kararı bir daha sordurması gereksizdi.
  // `acik` ile AYRI duruyor çünkü aynı ipliği işarete tıklayarak
  // açmak başka bir şey — o zaman hiçbir kutu açılmıyor.
  const [acilis, setAcilis] = useState(null);

  // acikRef, eklentinin okuduğu güncel değer. Eklenti editörle BİR KERE
  // kuruluyor, yani durumu doğrudan göremiyor — ref üzerinden okuyor.
  const acikRef = useRef(null);
  acikRef.current = acik;

  // kayitlar, dekorasyonun okuduğu güncel açıklama listesi.
  //
  // Ref üzerinden: eklenti editörle birlikte BİR KERE kuruluyor,
  // kayıtlar ise her etiket eklemede değişiyor.
  const kayitlarRef = useRef(aciklamalar);
  kayitlarRef.current = aciklamalar;

  // kutu, ipliğin gövdenin akışına yerleştirilen kapsayıcısı.
  //
  // BİR KERE kuruluyor ve hiç değişmiyor: dekorasyon her çizimde aynı
  // DOM düğümünü alıyor, yani içindeki yazı kutusu odağını
  // kaybetmiyor. Her çizimde yeni bir düğüm verilse kullanıcı yazarken
  // imleç halkadan düşerdi.
  const kutu = useMemo(() => {
    if (typeof document === "undefined") return null;
    const el = document.createElement("div");

    // GÖVDENİN METNİ DEĞİL. Olmazsa ProseMirror kutuyu kendi içeriği
    // sanıp imleci içine sokar.
    el.contentEditable = "false";
    el.setAttribute("data-alan", "iplik");
    return el;
  }, []);

  // bekleyenSilme, onay bekleyen açıklama silme işlemi.
  const [bekleyenSilme, setBekleyenSilme] = useState(null);

  // onaySor, filtreden çağrılan işlev. Ref üzerinden: filtre editörle
  // birlikte bir kere kuruluyor.
  const onaySor = useRef(null);
  onaySor.current = (idler, tr) => setBekleyenSilme({ idler, tr });

  // suzgec, her işlemin geçtiği kapı.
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
  const suzgec = useRef(null);
  suzgec.current = (tr, state) => {
    if (tr.getMeta(SILME_ONAYI)) return true;
    if (!tr.docChanged) return true;

    const giden = gidenAciklamalar(state.doc, tr.doc);
    if (giden.length === 0) return true;

    // İşlem REDDEDİLİYOR ve saklanıyor. Onaylanırsa aynı işlem
    // onay işaretiyle yeniden veriliyor — silme kodu ikinci kere
    // yazılmıyor, kullanıcının yaptığı işlemin kendisi koşuyor.
    onaySor.current?.(giden, tr);
    return false;
  };

  const editor = useEditor({
    extensions: [
      ...eklentiler(yerTutucu),
      AciklamaKatmani.configure({
        acik: () => acikRef.current,
        kutu: () => kutu,
        suz: (tr, state) => suzgec.current(tr, state),

        // İKON NE TAŞIDIĞINA BAKIYOR (08 design → karar 2).
        //
        // Kaydı HENÜZ GELMEMİŞ bir işaret olabilir: açıklama yeni
        // açıldı ve notun son hâli tazelenmedi. O aralıkta `(i)`
        // çiziliyor — yazı eklemek en olağan devam.
        tur: (id) =>
          isaretTuru((kayitlarRef.current || []).find((x) => x.id === id)),
      }),
    ],
    content: belge && belge.type === "doc" ? belge : "",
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
            setAcik((o) => (o === id ? null : id));

            // İŞARETE TIKLAYARAK AÇMAK bir niyet bildirmiyor:
            // kullanıcı yazmaya da gelmiş olabilir, yazılanı okumaya
            // da. Hiçbir kutu açılmıyor.
            setAcilis(null);
            return false;
          }

          // BÖLÜM REFERANSINA TIKLAMAK O SAYFAYA GİDİYOR (ADR-0036).
          //
          // `Ctrl` İSTEMİYOR, bağlantının aksine: referans uygulama
          // içinde kalıyor ve tıklama sayfayı değiştiriyor, dışarıya
          // atmıyor. Hedef kimliği DOM'dan okunuyor — açıklama
          // işaretiyle aynı kalıp.
          const r = event.target?.closest?.("[data-section-ref]");
          if (r && onBolumReferansi) {
            const hedef = r.getAttribute("data-section-ref");

            // KIRIK REFERANS DÜZ METİN GİBİ DAVRANIYOR: hedefi bu
            // notun bölümleri arasında yoksa tıklama hiçbir şey
            // yapmıyor ve hata GÖSTERMİYOR (`section-references`
            // spec'i). Kullanıcının yazdığı yerinde duruyor, yalnız
            // tıklanabilirliği gitmiş oluyor.
            if (!bolumVarMi || bolumVarMi(hedef)) {
              event.preventDefault();
              onBolumReferansi(hedef);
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
        return normalleBicimler(slice, view.state.schema);
      },

      handlePaste(view, event) {
        // PANODA DOSYA VARSA O YOL KOŞUYOR.
        //
        // Kullanıcı resme sağ tıklayıp kopyaladığında pano METİN
        // değil DOSYA taşıyor. Tarayıcının kendi yapıştırması bu
        // durumda hiçbir şey yapmıyor ya da base64 bir `img`
        // bırakıyor — ikisi de istediğimiz şey değil.
        const dosyalar = resimDosyalari(event.clipboardData);
        if (dosyalar.length > 0) {
          event.preventDefault();
          resimleriYukle(view, noteId, dosyalar, setResimDurumu);
          return true;
        }

        const duz = event.clipboardData?.getData("text/plain") || "";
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
          setResimDurumu({ tur: "sayfa" });
        }

        // Biçim taşımayan yapıştırmada seçenek sunmanın anlamı yok.
        if (!html || !duz) return false;

        const bas = view.state.selection.from;

        // Yapıştırma HENÜZ OLMADI: `false` döndürüp ProseMirror'ın
        // kendi işini yapmasına izin veriyoruz. Parçanın nerede bittiği
        // ancak o iş bittikten sonra belli oluyor, o yüzden ölçüm bir
        // sonraki turda alınıyor.
        bekleyen.current = { bas, duz };
        setTimeout(() => {
          const b = bekleyen.current;
          if (!b) return;
          bekleyen.current = null;
          setSonYapistirma({
            bas: b.bas,
            son: view.state.selection.from,
            duz: b.duz,
          });
        }, 0);

        return false;
      },
    },
    onUpdate: ({ editor: e }) => onDegisti(e.getJSON()),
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
    const SINIF = "baglanti-acilabilir";

    function guncelle(e) {
      dom.classList.toggle(SINIF, e.ctrlKey || e.metaKey);
    }
    function birak() {
      dom.classList.remove(SINIF);
    }

    window.addEventListener("keydown", guncelle);
    window.addEventListener("keyup", guncelle);
    // Sekme değişince `keyup` gelmiyor ve sınıf asılı kalıyor.
    window.addEventListener("blur", birak);

    return () => {
      window.removeEventListener("keydown", guncelle);
      window.removeEventListener("keyup", guncelle);
      window.removeEventListener("blur", birak);
      birak();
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
    if (!editor || !bolumVarMi) return;

    function isaretle() {
      const dugumler = editor.view.dom.querySelectorAll("[data-section-ref]");
      for (const d of dugumler) {
        const hedef = d.getAttribute("data-section-ref");
        d.classList.toggle("kirik", !bolumVarMi(hedef));
      }
    }

    isaretle();

    // Gövde her değiştiğinde yeniden bakılıyor: kullanıcı yeni bir
    // referans ekleyebilir ya da metni yapıştırabilir.
    editor.on("update", isaretle);
    return () => {
      editor.off("update", isaretle);
    };
  }, [editor, bolumVarMi]);

  // Not değişince editörün içeriği yenileniyor.
  //
  // `emitUpdate: false` ZORUNLU: yoksa içeriği programla değiştirmek
  // `onUpdate` tetikler ve oto-kayıt, kullanıcı hiçbir şey yazmadan
  // yeni notun üstüne eskisini yazmaya kalkardı.
  useEffect(() => {
    if (!editor) return;
    const gelen = belge && belge.type === "doc" ? belge : { type: "doc" };
    if (JSON.stringify(editor.getJSON()) === JSON.stringify(gelen)) return;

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
      .setMeta(SILME_ONAYI, true)
      .setContent(gelen, { emitUpdate: false })
      .run();

    setSonYapistirma(null);
    setAcik(null);
    setAcilis(null);
  }, [editor, belge]);

  function duzeCevir() {
    if (!editor || !sonYapistirma) return;
    const { bas, son, duz } = sonYapistirma;

    // Düz metin PARAGRAF DÜĞÜMLERİNE çevriliyor, dize olarak
    // eklenmiyor.
    //
    // Dize olarak eklendiğinde ProseMirror onu tek bir metin parçası
    // sayıyor: satır sonları gidiyor ve araya giren bütün paragraflar
    // TEK BLOĞA çöküyor. Sonrasında alıntıya ya da kod bloğuna
    // basıldığında o tek dev blok sarmalanıyor — "bütün sayfa
    // etkilendi" diye görünen şey buydu.
    const paragraflar = duz.split(/\r?\n/).map((satir) => ({
      type: "paragraph",
      content: satir ? [{ type: "text", text: satir }] : [],
    }));

    editor
      .chain()
      .focus()
      .insertContentAt({ from: bas, to: son }, paragraflar)
      .run();
    setSonYapistirma(null);
  }

  // Açık iplik değişince dekorasyonlar YENİDEN HESAPLANIYOR.
  //
  // ProseMirror dekorasyonları yalnız belge ya da durum değişince
  // yeniden soruyor; "hangi iplik açık" bilgisi ise React tarafında
  // duruyor. Boş bir işlem göndermek o yeniden sormayı tetikliyor.
  useEffect(() => {
    if (!editor) return;
    editor.view.dispatch(editor.state.tr.setMeta(SILME_ONAYI, true));
  }, [editor, acik, aciklamalar]);

  // acikKayit, açık ipliğin sunucudaki kaydı.
  //
  // İşaret gövdede olup kaydı GELMEMİŞ olabilir: açıklama yeni açıldı
  // ve notun son hâli henüz tazelenmedi. O durumda kutu boş kalıyor,
  // uydurma bir iplik çizilmiyor.
  const acikKayit = acik
    ? (aciklamalar || []).find((a) => a.id === acik) || null
    : null;

  // aciklamaKaldir, bir açıklamanın İŞARETİNİ gövdeden söker.
  //
  // KAYDI SİLEN BİR UÇ YOK ve olmayacak (07 design → karar 13).
  // İşaret kalkınca gövde kaydı kaydı da düşürüyor: sunucu, gövdede
  // karşılığı olmayan ipliği atıyor (gövde kazanır). Ayrı bir silme
  // ucu olsaydı iki yere birden dokunmak gerekirdi — gövde ve kayıt —
  // ve bu projede transaction yok.
  //
  // METİN SİLİNMİYOR, yalnız işaret. Cümle yerinde kalıyor; giden şey
  // altındaki çizgi, (i) işareti ve iplik.
  function aciklamaKaldir(id) {
    if (!editor) return;

    const aralik = aciklamaAraliklari(editor.state.doc).get(id);
    setAcik(null);
    setAcilis(null);
    if (!aralik) return;

    const tip = editor.state.schema.marks[ACIKLAMA_ISARETI];
    if (!tip) return;

    // ONAY İŞARETİ: kullanıcı zaten ipliğin içinde onayladı. Olmasa
    // süzgeç ikinci bir pencere açardı.
    editor.view.dispatch(
      editor.state.tr
        .removeMark(aralik.bas, aralik.son, tip)
        .setMeta(SILME_ONAYI, true),
    );
  }

  function onayla() {
    const b = bekleyenSilme;
    setBekleyenSilme(null);
    if (!b || !editor) return;

    // İŞLEM BAŞKA BİR BELGEYE AİTSE UYGULANMIYOR. Pencere açıkken
    // gövde değişmiş olabilir; eski bir işlemi yeni belgeye uygulamak
    // metni bozardı.
    if (b.tr.before !== editor.state.doc) return;

    editor.view.dispatch(b.tr.setMeta(SILME_ONAYI, true));
  }

  return (
    <>
      <EditorContent editor={editor} />

      {/* İPLİK GÖVDENİN AKIŞINDA.
          Kutu gövdenin içinde bir widget dekorasyonu olarak duruyor ve
          React buraya portal ile yazıyor — iplik, açıklamalı cümlenin
          bulunduğu bloğun hemen altında açılıyor ve altındaki metin
          aşağı kayıyor (07 design → karar 11'in yeri). */}
      {kutu &&
        acikKayit &&
        createPortal(
          <ThreadView
            // KİMLİK ANAHTAR: başka bir açıklamaya geçilince kutu
            // yeniden doğuyor. Olmasaydı React aynı bileşeni
            // kullanmaya devam ederdi ve `baslangic` yalnız ilk
            // açılışta işe yarardı — ikinci cümlede "Açıklama ekle"
            // artık yazı kutusunu açmazdı.
            key={acikKayit.id}
            aciklama={acikKayit}
            kapi={kapi}
            baslangic={acilis}
            onKapat={() => {
              setAcik(null);
              setAcilis(null);
            }}
            onKaldir={() => aciklamaKaldir(acikKayit.id)}
            onDegisti={onAciklamaDegisti}
          />,
          kutu,
        )}

      {bekleyenSilme && (
        <Sheet
          title="Açıklama Silinecek"
          onClose={() => setBekleyenSilme(null)}
        >
          <div className="space-y-4">
            <p className="text-sm leading-6 text-stone-700">
              Sildiğin metinle birlikte{" "}
              <span className="font-medium">
                {bekleyenSilme.idler.length} açıklama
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
                onClick={() => setBekleyenSilme(null)}
              >
                Vazgeç
              </button>
              <button type="button" className={btn} onClick={onayla}>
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
        kapi={kapi}
        annotations={aciklamalar}
        onEklendi={(n, kimlik, secenek) => {
          onAciklamaDegisti(n);

          // İPLİK HER İKİ DÜĞMEDE DE HEMEN AÇILIYOR ve yapılacak işe
          // hazır geliyor: "Etiket ekle" etiket kutusunu, "Açıklama
          // ekle" yazı kutusunu açık getiriyor.
          //
          // Önce yalnız "Etiket ekle" ipliği açıyordu, o da kapalı:
          // kullanıcı cümleyi seçip düğmeye basıyor, sonra kutudaki
          // ikinci bir düğmeye daha basmak zorunda kalıyordu. Aynı
          // karar iki kere soruluyordu.
          setAcik(kimlik);
          setAcilis(secenek?.etiket ? "etiket" : "aciklama");
        }}
      />

      {/* RESİM ŞERİDİ.
          Üç şey söylüyor ve üçü de sessiz kalsa kullanıcı neyin
          olduğunu anlamıyor: yükleniyor, olmadı, ya da sayfa
          kopyasının resimleri gelmedi. */}
      {resimDurumu && (
        <div className="sticky bottom-3 z-10 mt-3 flex items-center gap-2 rounded-xl border border-line bg-white px-3 py-2 text-xs shadow-lg">
          {resimDurumu.tur === "yukleniyor" && (
            <span className="text-muted">
              {resimDurumu.sayi > 1
                ? `${resimDurumu.sayi} resim yükleniyor…`
                : "Resim yükleniyor…"}
            </span>
          )}

          {resimDurumu.tur === "hata" && (
            <span className="text-red-700">{resimDurumu.mesaj}</span>
          )}

          {resimDurumu.tur === "sayfa" && (
            <span className="text-muted">
              Sayfadaki resimler gelmedi — resme sağ tıklayıp ayrıca yapıştır.
            </span>
          )}

          {resimDurumu.tur !== "yukleniyor" && (
            <button
              type="button"
              onClick={() => setResimDurumu(null)}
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
      {sonYapistirma && (
        <div className="sticky bottom-3 z-10 mt-3 flex items-center gap-2 rounded-xl border border-line bg-white px-3 py-2 text-xs shadow-lg">
          <span className="text-muted">Biçimiyle yapıştırıldı.</span>
          <button
            type="button"
            onClick={duzeCevir}
            className="rounded-lg bg-accentSoft px-2 py-1 text-accent hover:opacity-90"
          >
            Düz metin olarak yapıştır
          </button>
          <button
            type="button"
            onClick={() => setSonYapistirma(null)}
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
