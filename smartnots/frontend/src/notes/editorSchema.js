// Gövdenin izin verilen biçimleri: editör eklentileri ve seçicilerin
// kümeleri.

import { Mark, Node, mergeAttributes } from "@tiptap/core";
import { ReactNodeViewRenderer } from "@tiptap/react";
import Highlight from "@tiptap/extension-highlight";
import Link from "@tiptap/extension-link";
import { TaskItem, TaskList } from "@tiptap/extension-list";
import TextAlign from "@tiptap/extension-text-align";
import { Placeholder } from "@tiptap/extensions";
import {
  Color,
  FontFamily,
  FontSize,
  TextStyle,
} from "@tiptap/extension-text-style";
import StarterKit from "@tiptap/starter-kit";

import { ImageView } from "./ImageView.jsx";

// BU DOSYA SUNUCUNUN BEYAZ LİSTESİNİN EŞİ.
//
// `domain/document.go` içindeki küme ile aynı olmak zorunda: istemci
// sunucunun tanımadığı bir biçim üretirse o biçim kayıt sırasında
// sessizce atılıyor ve kullanıcı yazdığı şeyin kaybolduğunu görüyor.
// İkisi AYNI change içinde değişiyor ve bir test aynılığı sınıyor.

// FONT_FAMILIES, seçilebilen yazı tipleri.
//
// İLK İKİSİ PAKETLE GELİYOR, gerisi işletim sisteminde kurulu.
//
// DIŞARIDAN ÇEKİLEN HİÇBİRİ YOK: Google Fonts gibi bir dağıtım
// ağından çekmek, her not sayfası açılışında kullanıcının
// tarayıcısının o siteye istek atması demek. Burası gizli bir
// defter — hangi notu ne zaman açtığı dışarı sızmamalı.
//
// `@fontsource` paketleri aynı yazı tiplerini npm üzerinden
// getiriyor ve dosyalar uygulamanın kendi sunucusundan iniyor;
// kural çiğnenmiyor, yalnız dosyanın nereden geldiği değişiyor.
//
// Değerler CSS yığını olarak duruyor ki yazı tipi bulunamazsa aynı
// aileden bir karşılığa düşsün. Sunucudaki küme ile AYNI; bir test
// aynılığı sınıyor.
export const FONT_FAMILIES = [
  // PAKETLE GELEN İKİ AİLE, listenin başında: uygulamanın kendi
  // yazı tipleri bunlar ve varsayılan olarak da bunlar kullanılıyor.
  {
    name: "Literata",
    value: '"Literata Variable", Georgia, serif',
    group: "Tırnaklı",
  },
  {
    name: "Inter",
    value: '"Inter Variable", system-ui, sans-serif',
    group: "Tırnaksız",
  },

  { name: "Georgia", value: "Georgia, serif", group: "Tırnaklı" },
  {
    name: "Times New Roman",
    value: '"Times New Roman", serif',
    group: "Tırnaklı",
  },
  { name: "Palatino", value: '"Palatino Linotype", serif', group: "Tırnaklı" },
  { name: "Book Antiqua", value: '"Book Antiqua", serif', group: "Tırnaklı" },

  { name: "Arayüz", value: "system-ui, sans-serif", group: "Tırnaksız" },
  { name: "Segoe UI", value: '"Segoe UI", sans-serif', group: "Tırnaksız" },
  { name: "Arial", value: "Arial, Helvetica, sans-serif", group: "Tırnaksız" },
  { name: "Verdana", value: "Verdana, sans-serif", group: "Tırnaksız" },
  { name: "Tahoma", value: "Tahoma, sans-serif", group: "Tırnaksız" },
  {
    name: "Trebuchet",
    value: '"Trebuchet MS", sans-serif',
    group: "Tırnaksız",
  },
  {
    name: "Lucida Sans",
    value: '"Lucida Sans Unicode", sans-serif',
    group: "Tırnaksız",
  },

  { name: "Daktilo", value: "ui-monospace, monospace", group: "Eş aralıklı" },
  {
    name: "Courier New",
    value: '"Courier New", monospace',
    group: "Eş aralıklı",
  },

  { name: "Comic Sans", value: '"Comic Sans MS", cursive', group: "Diğer" },
  { name: "Impact", value: "Impact, fantasy", group: "Diğer" },
];

// SIZES, hazır yazı boyutları.
//
// Sunucu artık sabit liste değil ARALIK doğruluyor (8–96 px), yani bu
// liste sunucuya dokunmadan genişleyebiliyor. Hazır değerler kelime
// işlemcilerin alıştırdığı basamaklar.
export const SIZES = [
  "10px",
  "11px",
  "12px",
  "14px",
  "16px",
  "18px",
  "20px",
  "24px",
  "28px",
  "32px",
  "40px",
  "48px",
  "64px",
];

// COLORS, hazır renk kutucukları.
//
// Hazır kutucuklar hızlı seçim için; bunların dışında kullanıcı KENDİ
// rengini seçebiliyor. Sunucu sabit bir liste değil `#rrggbb` BİÇİMİ
// doğruluyor, yani her renk geçiyor ve serbest CSS geçmiyor.
export const COLORS = [
  "#152128",
  "#5c7079",
  "#94a3b8",
  "#ffffff",
  "#b91c1c",
  "#ea580c",
  "#ca8a04",
  "#15803d",
  "#0e7490",
  "#1d4ed8",
  "#7e22ce",
  "#be185d",
  "#991b1b",
  "#9a3412",
  "#854d0e",
  "#14532d",
  "#164e63",
  "#1e3a8a",
  "#581c87",
  "#831843",
];

// HIGHLIGHTS, zemin için hazır renkler. Yazı renklerinden AYRI ve daha
// açık: koyu bir zemin üstündeki metin okunmuyor.
export const HIGHLIGHTS = [
  "#fef08a",
  "#fed7aa",
  "#bbf7d0",
  "#bfdbfe",
  "#fbcfe8",
  "#e9d5ff",
  "#fecaca",
  "#d9f99d",
  "#a5f3fc",
  "#e2e8f0",
];

// ANNOTATION_MARK, açıklama işaretinin tip adı.
//
// Sunucuda `domain/document.go` içindeki `markAnnotation` sabitiyle
// AYNI olmak zorunda; bir test aynılığı sınıyor. Ad değişirse iki
// tarafta aynı anda değişiyor, yoksa işaret kayıt sırasında beyaz
// listeden geçmez ve sessizce atılır.
export const ANNOTATION_MARK = "annotation";

// SECTION_REF, bölüm referansı işaretinin tip adı.
//
// Sunucuda `domain/document.go` içindeki `markSectionRef` sabitiyle
// AYNI olmak zorunda; bir test aynılığı sınıyor.
export const SECTION_REF = "sectionRef";

// SectionRef, bir metin aralığını aynı notun başka bir bölümüne
// bağlayan işaret (ADR-0036).
//
// NEDEN `link` DEĞİL: bağlantı işareti yalnız `http`/`https` kabul
// ediyor ve uygulama içi bir adresi gövdeye yazmak rota biçimini
// saklanan verinin parçası yapardı — rota değişince eski notlar
// bozulurdu. Bölüm kimliği rotadan bağımsız.
//
// Tek niteliği hedefin kimliği. Hedefin VAR OLUP OLMADIĞI burada
// bilinmiyor; kırıklık çizim anında ele alınıyor.
export const SectionRef = Mark.create({
  name: SECTION_REF,

  // `inclusive: false`: referansın sonuna yazılan harf referansa
  // GİRMİYOR. Bağlantı ve açıklama işareti de aynı sebeple böyle —
  // yoksa kullanıcı referanslı metnin bittiği yere devam yazdığında
  // yazdığı her şey referansın içine katılırdı.
  inclusive: false,

  addAttributes() {
    return {
      sectionId: {
        default: null,
        parseHTML: (el) => el.getAttribute("data-section-ref"),
        renderHTML: (attrs) =>
          attrs.sectionId ? { "data-section-ref": attrs.sectionId } : {},
      },
    };
  },

  parseHTML() {
    return [{ tag: "span[data-section-ref]" }];
  },

  renderHTML({ HTMLAttributes }) {
    // `a` DEĞİL `span`: gerçek bir bağlantı olsaydı tarayıcı onu
    // adresiyle çizer ve sağ tık menüsünde "adresi kopyala" çıkardı —
    // kopyalanacak bir adres yok, hedef uygulamanın kendi gezinmesiyle
    // açılıyor.
    //
    // Biçim CSS sınıfında (`index.css` → `.bolum-referansi`), satır içi
    // `style` olarak değil: satır içi stil belgeye yazılmıyor ama her
    // çizimde tekrar ediyor ve temayla birlikte değişemiyor.
    return [
      "span",
      mergeAttributes(HTMLAttributes, { class: "bolum-referansi" }),
      0,
    ];
  },
});

// Annotation, bir metin aralığını açıklamaya bağlayan işaret.
//
// İŞARET METNE YAPIŞIK DURUYOR, aralık olarak saklanmıyor: kullanıcı
// açıklamalı cümlenin başına kelime eklediğinde işaret metinle birlikte
// kayıyor ve yeniden hizalama koduna gerek kalmıyor (ADR-0032).
//
// Tek niteliği `id`. Açıklamanın metni, ipliği ve etiketleri gövdede
// DEĞİL, notun `annotations` dizisinde duruyor — gövde yalnız "bu
// aralık şu açıklamaya ait" diyor.
export const Annotation = Mark.create({
  name: ANNOTATION_MARK,

  // `inclusive: false`: işaretin sonuna yazılan harf işarete GİRMİYOR.
  //
  // Varsayılan davranış tersi ve açıklamada yanlış olurdu: kullanıcı
  // açıklamalı cümlenin bittiği yere devam yazdığında yazdığı her şey
  // açıklamanın içine katılırdı. Bağlantı işareti de aynı sebeple
  // böyle.
  inclusive: false,

  // `excludes` VERİLMİYOR ve ProseMirror'ın varsayılanı tam istediğimiz
  // şey: bir işaret yalnız KENDİ TÜRÜYLE çakışıyor. Yani aynı metin
  // parçası iki açıklamaya ait olamıyor — kesişme şema seviyesinde
  // imkânsız.
  //
  // Ama bu tek başına yetmiyor: var olan bir açıklamanın üstüne yeni
  // açıklama konulursa ProseMirror eskisini sessizce SİLER. Sessiz
  // silme, reddetmekten kötü — o yüzden kesişen seçimde düğme pasif
  // kalıyor ve sebebi yazılıyor (07 design → karar 7).

  addAttributes() {
    return {
      id: {
        default: null,
        parseHTML: (el) => el.getAttribute("data-annotation-id"),
        renderHTML: (attrs) =>
          attrs.id ? { "data-annotation-id": attrs.id } : {},
      },
    };
  },

  parseHTML() {
    return [{ tag: "span[data-annotation-id]" }];
  },

  renderHTML({ HTMLAttributes }) {
    // ZEMİN YOK, ALTINA NOKTALI ÇİZGİ (07 design → karar 5).
    //
    // Zemin kullanılamıyor çünkü VURGU işareti zemini zaten kullanıyor:
    // ikisi aynı cümlede olduğunda hangisinin hangisi olduğu ayırt
    // edilemezdi. Noktalı çizgi vurgunun üstünde de okunuyor.
    //
    // Biçim CSS sınıfında (`index.css` → `.aciklama`), satır içi
    // `style` olarak değil: satır içi stil belgeye yazılmıyor ama her
    // çizimde tekrar ediyor ve temayla birlikte değişemiyor.
    return ["span", mergeAttributes(HTMLAttributes, { class: "aciklama" }), 0];
  },
});

// IMAGE_PREFIX, yüklenen dosyaların adresinin değişmeyen başı.
//
// Sunucuda `domain/file.go` içindeki `fileSrcOneki` ile AYNI olmak
// zorunda; bir test aynılığı sınıyor.
export const IMAGE_PREFIX = "/api/v1/files/";

// isOwnImage, adresin BİZİM dosya ucumuza ait olup olmadığı.
//
// Serbest adres kabul edilseydi gövde hotlink taşırdı: başka bir
// siteden çekilen her resim, o siteye "bu kullanıcı bu notu şu an
// açtı" demek olurdu. Burası gizli bir defter (ADR-0020, ADR-0033).
export function isOwnImage(src) {
  if (typeof src !== "string") return false;
  if (!src.startsWith(IMAGE_PREFIX)) return false;

  const id = src.slice(IMAGE_PREFIX.length);
  return /^[0-9a-f]{24}$/.test(id);
}

// Resmin genişlik aralığı, YÜZDE olarak.
//
// Sunucudaki `MinImageWidth`/`MaxImageWidth` ile aynı; bir test
// aynılığı sınıyor.
//
// BASAMAK YOK, serbest: kullanıcı resmin köşesinden tutup istediği
// boya çekiyor. Önce dört basamak vardı (%25/50/75/100) ve ekranda
// denenince kullanılamaz bulundu — izin verilen dört boydan birini
// seçmek, boyutlandırmak değil.
export const IMAGE_MIN = 10;
export const IMAGE_MAX = 100;

// Image, gövdeye gömülen resim düğümü.
//
// `@tiptap/extension-image` KULLANILMIYOR, elle yazılıyor. Sebebi tek
// satır: o eklenti her `img[src]` etiketini kabul ediyor, yani
// yapıştırılan bir web sayfasının dış adresli resimleri de gövdeye
// giriyor. Burada `getAttrs` onları REDDEDİYOR — ve bu, paketin
// ayarıyla kapatılamayan bir davranış.
//
// Nitelikler YALNIZ `src` ve `alt`. Boyut ekranda CSS ile veriliyor;
// nitelik olarak saklamak kullanıcıya bir yeniden boyutlandırma
// arayüzü borcu demekti (07 design → karar 16).
export const Image = Node.create({
  name: "image",

  // RESİM SATIR İÇİ, BLOK DEĞİL.
  //
  // Blok olduğunda kendi satırını kaplıyordu: yanına boşluk
  // konamıyor, imleçle sağa sola itilemiyor, önündeki harf
  // silinemiyordu. Ekranda denenince "normal not uygulamaları gibi"
  // olmadığı görüldü — ve haklı: her metin editöründe resim bir
  // KARAKTER gibi davranıyor.
  //
  // Satır içi olunca hizalama da kendiliğinden çözülüyor: resmi
  // ortalamak, içinde bulunduğu PARAGRAFI ortalamak demek. Araç
  // çubuğundaki hizalama düğmeleri zaten bunu yapıyor.
  group: "inline",
  inline: true,

  // `atom`: içine imleç girmiyor, tek parça seçiliyor ve siliniyor.
  atom: true,
  draggable: true,

  addAttributes() {
    return {
      src: { default: null },
      alt: { default: null },

      // width YÜZDE olarak saklanıyor, piksel olarak değil: gövdenin
      // genişliği ekrana göre değişiyor. Piksel saklansaydı dar bir
      // ekranda resim kolonu taşardı.
      //
      // `null` = varsayılan boyut; nitelik hiç yazılmıyor.
      width: {
        default: null,
        parseHTML: (el) => {
          const n = Number(el.getAttribute("data-width"));
          return Number.isFinite(n) && n >= IMAGE_MIN && n <= IMAGE_MAX
            ? n
            : null;
        },
        renderHTML: (attrs) =>
          attrs.width
            ? { "data-width": attrs.width, style: `width:${attrs.width}%` }
            : {},
      },
    };
  },

  parseHTML() {
    return [
      {
        tag: "img[src]",

        // `false` dönmek EŞLEŞMEYİ REDDEDİYOR: düğüm hiç kurulmuyor.
        // Yapıştırılan sayfanın resimleri tam burada ölüyor
        // (07 design → karar 14).
        getAttrs: (el) => {
          const src = el.getAttribute("src") || "";
          if (!isOwnImage(src)) return false;
          return { src, alt: el.getAttribute("alt") || null };
        },
      },
    ];
  },

  renderHTML({ HTMLAttributes }) {
    return ["img", mergeAttributes(HTMLAttributes)];
  },

  // GÖRÜNÜMÜ REACT ÇİZİYOR: resmin köşesinde sürüklenen bir tutamak
  // var ve onu düz HTML ile çizmek mümkün değil — fare olaylarını
  // dinleyen, sürüklerken oranı gösteren bir bileşen gerekiyor.
  //
  // `renderHTML` yine de duruyor: kopyalanan ve kaydedilen HTML
  // ondan üretiliyor, görünümden değil.
  addNodeView() {
    return ReactNodeViewRenderer(ImageView);
  },
});
// extensions, editörün tanıdığı biçimler.
//
// StarterKit'in getirdiklerinden BAŞLIK, ALINTI, KOD ve YATAY ÇİZGİ
// kapatılıyor: sunucunun beyaz listesinde yoklar (proposal → Kapsam
// dışı). Açık bırakılsalardı kullanıcı onları yazabilir, kayıtta
// sessizce kaybolurlardı.
export function extensions(placeholder) {
  return [
    // Yer tutucu, boş gövdede "buraya yapıştır" yazısını çiziyor.
    // Eskiden yazı kutusunun `placeholder` özelliğiydi; editörde
    // eşdeğeri bir eklenti olarak geliyor.
    Placeholder.configure({ placeholder: placeholder || "" }),

    // BAŞLIK, KOD VE ALINTI AÇIK.
    //
    // Önce kapalıydılar ve yapıştırılan makalenin başlıkları, kod
    // blokları, alıntıları düz paragrafa düşüyordu — yani yapının
    // kendisi kayboluyordu. Teknik metin okunan bir defterde kod
    // bloğunu düzleştirmek bilgi kaybı.
    //
    // YATAY ÇİZGİ hâlâ kapalı: bir makalede taşıdığı bilgi yok.
    StarterKit.configure({
      heading: { levels: [1, 2, 3] },
      horizontalRule: false,
      // Bağlantı StarterKit'te KAPALI, aşağıda ayrı yapılandırılıyor:
      // StarterKit'in `link` seçeneği `HTMLAttributes`'ı eklentiye
      // geçirmiyor ve hover ipucu çizilmiyordu.
      link: false,
    }),

    Link.configure({
      // Şema listesi sunucudakiyle aynı. Editörün varsayılan
      // davranışına güvenilmiyor: Lexical'da tam bu noktadan bir XSS
      // çıkmıştı (CVE-2023-30792).
      protocols: ["http", "https"],
      autolink: false,

      // Düz tıklama AÇMIYOR: gövde her zaman düzenlenebilir ve
      // bağlantının ortasına imleç koymak isteyen her tıklama
      // kullanıcıyı sayfadan atardı. `Ctrl` + tık açıyor; `title` bunu
      // hover'da söylüyor, yoksa kullanıcı bağlantının bozuk olduğunu
      // sanıyor.
      openOnClick: false,
      HTMLAttributes: { rel: "noopener noreferrer", target: "_blank" },
    }).extend({
      // İpucu ÇİZİM ANINDA ekleniyor, belgeye yazılmıyor.
      //
      // `title` Link işaretinin kendi niteliği ve varsayılanı `null`;
      // yapılandırmadan verilen değeri eziyordu. Nitelik olarak
      // kaydetmek de yanlış olurdu — arayüz ipucunun saklanan belgede
      // işi yok, sunucunun beyaz listesinde de yeri yok.
      renderHTML({ HTMLAttributes }) {
        return [
          "a",
          mergeAttributes(this.options.HTMLAttributes, HTMLAttributes, {
            title: "Ctrl + tık ile aç",
          }),
          0,
        ];
      },
    }),
    // Underline STARTERKIT İÇİNDE ZATEN VAR (TipTap 3). Ayrıca
    // eklendiğinde editör "Duplicate extension names" uyarısı veriyor
    // ve aynı işaret iki kere tanımlanmış oluyor.
    TextStyle,
    Color,
    FontFamily,
    FontSize,
    Highlight.configure({ multicolor: true }),

    // Yapılacaklar listesi: kutucuklu madde.
    TaskList,
    TaskItem.configure({ nested: true }),

    // Hizalama YALNIZ paragraf ve başlıkta: liste maddesini ortalamak
    // listeyi okunmaz yapıyor.
    //
    // RESİM BURADA YOK ve olmasına gerek de yok: resim satır içi, yani
    // içinde bulunduğu paragrafla birlikte hizalanıyor. Kendi
    // niteliği olsaydı iki ayrı hiza kaynağı olurdu
    // (07 design → karar 16).
    TextAlign.configure({ types: ["paragraph", "heading"] }),

    // Açıklama işareti.
    Annotation,

    // Bölüm referansı işareti (ADR-0036).
    SectionRef,

    // Resim düğümü (ADR-0033).
    Image,
  ];
}

// HEADINGS, seçilebilen başlık seviyeleri. Sunucu 1–3 arasını kabul
// ediyor; dördüncüsü bir makale parçasında ayırt edilemiyor.
export const HEADINGS = [1, 2, 3];

// ALIGNS, metin hizalaması.
export const ALIGNS = [
  { name: "Sola", value: "left" },
  { name: "Ortaya", value: "center" },
  { name: "Sağa", value: "right" },
  { name: "İki yana", value: "justify" },
];

// normalizeColor, tarayıcıdan gelen rengi `#rrggbb` biçimine çevirir.
//
// YAPIŞTIRMA YÜZÜNDEN VAR. Web sayfasından kopyalanan metin rengi
// `rgb(14, 116, 144)` olarak geliyor; sunucu yalnız `#rrggbb` kabul
// ettiği için o renk kayıt sırasında SESSİZCE ATILIYORDU — kullanıcı
// rengi görüyor, kaydedip yenileyince gitmiş oluyordu.
//
// Çevrilemeyen değer `null` dönüyor ve işaret hiç konmuyor; yanlış bir
// renge dönüştürmek, kaybetmekten beter.
export function normalizeColor(value) {
  if (typeof value !== "string") return null;

  const s = value.trim().toLowerCase();
  if (/^#[0-9a-f]{6}$/.test(s)) return s;

  // Üç haneli kısa biçim: #abc -> #aabbcc
  const short = /^#([0-9a-f])([0-9a-f])([0-9a-f])$/.exec(s);
  if (short)
    return (
      "#" +
      short
        .slice(1)
        .map((c) => c + c)
        .join("")
    );

  const rgb = /^rgba?\(\s*([\d.]+)[\s,]+([\d.]+)[\s,]+([\d.]+)/.exec(s);
  if (!rgb) return null;

  return (
    "#" +
    rgb
      .slice(1, 4)
      .map((n) => {
        const v = Math.max(0, Math.min(255, Math.round(Number(n))));
        return v.toString(16).padStart(2, "0");
      })
      .join("")
  );
}

// BOYUT_ALT ve BOYUT_UST, sunucunun kabul ettiği aralık.
export const SIZE_MIN = 8;
export const SIZE_MAX = 96;

// normalizeSize, yazı boyutunu tam sayı `px` hâline getirir.
//
// Bu da yapıştırma yüzünden: web sayfalarından `13.3333px` gibi ondalık
// değerler geliyor ve sunucunun aralık denetiminden geçmiyordu.
// Aralığın dışı KIRPILIYOR, atılmıyor — 200px yapıştıran kullanıcının
// "büyük olsun" niyeti belli.
export function normalizeSize(value) {
  if (typeof value !== "string") return null;

  const m = /^([\d.]+)px$/.exec(value.trim().toLowerCase());
  if (!m) return null;

  const n = Math.round(Number(m[1]));
  if (!Number.isFinite(n)) return null;

  return Math.max(SIZE_MIN, Math.min(SIZE_MAX, n)) + "px";
}
