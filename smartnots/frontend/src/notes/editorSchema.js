// Gövdenin izin verilen biçimleri: editör eklentileri ve seçicilerin
// kümeleri.

import { mergeAttributes } from "@tiptap/core";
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

// BU DOSYA SUNUCUNUN BEYAZ LİSTESİNİN EŞİ.
//
// `domain/document.go` içindeki küme ile aynı olmak zorunda: istemci
// sunucunun tanımadığı bir biçim üretirse o biçim kayıt sırasında
// sessizce atılıyor ve kullanıcı yazdığı şeyin kaybolduğunu görüyor.
// İkisi AYNI change içinde değişiyor ve bir test aynılığı sınıyor.

// YAZI_TIPLERI, seçilebilen yazı tipleri.
//
// Hepsi SİSTEMDE KURULU gelen aileler. İndirilen bir yazı tipi
// kullanılmıyor: Google Fonts gibi bir dağıtım ağından çekmek, her not
// sayfası açılışında kullanıcının tarayıcısının o siteye istek atması
// demek. Burası gizli bir defter — hangi notu ne zaman açtığı dışarı
// sızmamalı.
//
// Değerler CSS yığını olarak duruyor ki yazı tipi bulunamazsa aynı
// aileden bir karşılığa düşsün. Sunucudaki küme ile AYNI; bir test
// aynılığı sınıyor.
export const YAZI_TIPLERI = [
  { ad: "Georgia", deger: "Georgia, serif", grup: "Tırnaklı" },
  {
    ad: "Times New Roman",
    deger: '"Times New Roman", serif',
    grup: "Tırnaklı",
  },
  { ad: "Palatino", deger: '"Palatino Linotype", serif', grup: "Tırnaklı" },
  { ad: "Book Antiqua", deger: '"Book Antiqua", serif', grup: "Tırnaklı" },

  { ad: "Arayüz", deger: "system-ui, sans-serif", grup: "Tırnaksız" },
  { ad: "Segoe UI", deger: '"Segoe UI", sans-serif', grup: "Tırnaksız" },
  { ad: "Arial", deger: "Arial, Helvetica, sans-serif", grup: "Tırnaksız" },
  { ad: "Verdana", deger: "Verdana, sans-serif", grup: "Tırnaksız" },
  { ad: "Tahoma", deger: "Tahoma, sans-serif", grup: "Tırnaksız" },
  { ad: "Trebuchet", deger: '"Trebuchet MS", sans-serif', grup: "Tırnaksız" },
  {
    ad: "Lucida Sans",
    deger: '"Lucida Sans Unicode", sans-serif',
    grup: "Tırnaksız",
  },

  { ad: "Daktilo", deger: "ui-monospace, monospace", grup: "Eş aralıklı" },
  { ad: "Courier New", deger: '"Courier New", monospace', grup: "Eş aralıklı" },

  { ad: "Comic Sans", deger: '"Comic Sans MS", cursive', grup: "Diğer" },
  { ad: "Impact", deger: "Impact, fantasy", grup: "Diğer" },
];

// BOYUTLAR, hazır yazı boyutları.
//
// Sunucu artık sabit liste değil ARALIK doğruluyor (8–96 px), yani bu
// liste sunucuya dokunmadan genişleyebiliyor. Hazır değerler kelime
// işlemcilerin alıştırdığı basamaklar.
export const BOYUTLAR = [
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

// RENKLER, hazır renk kutucukları.
//
// Hazır kutucuklar hızlı seçim için; bunların dışında kullanıcı KENDİ
// rengini seçebiliyor. Sunucu sabit bir liste değil `#rrggbb` BİÇİMİ
// doğruluyor, yani her renk geçiyor ve serbest CSS geçmiyor.
export const RENKLER = [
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

// VURGULAR, zemin için hazır renkler. Yazı renklerinden AYRI ve daha
// açık: koyu bir zemin üstündeki metin okunmuyor.
export const VURGULAR = [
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

// eklentiler, editörün tanıdığı biçimler.
//
// StarterKit'in getirdiklerinden BAŞLIK, ALINTI, KOD ve YATAY ÇİZGİ
// kapatılıyor: sunucunun beyaz listesinde yoklar (proposal → Kapsam
// dışı). Açık bırakılsalardı kullanıcı onları yazabilir, kayıtta
// sessizce kaybolurlardı.
export function eklentiler(yerTutucu) {
  return [
    // Yer tutucu, boş gövdede "buraya yapıştır" yazısını çiziyor.
    // Eskiden yazı kutusunun `placeholder` özelliğiydi; editörde
    // eşdeğeri bir eklenti olarak geliyor.
    Placeholder.configure({ placeholder: yerTutucu || "" }),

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
    TextAlign.configure({ types: ["paragraph", "heading"] }),
  ];
}

// BASLIKLAR, seçilebilen başlık seviyeleri. Sunucu 1–3 arasını kabul
// ediyor; dördüncüsü bir makale parçasında ayırt edilemiyor.
export const BASLIKLAR = [1, 2, 3];

// HIZALAR, metin hizalaması.
export const HIZALAR = [
  { ad: "Sola", deger: "left" },
  { ad: "Ortaya", deger: "center" },
  { ad: "Sağa", deger: "right" },
  { ad: "İki yana", deger: "justify" },
];

// renkNormalle, tarayıcıdan gelen rengi `#rrggbb` biçimine çevirir.
//
// YAPIŞTIRMA YÜZÜNDEN VAR. Web sayfasından kopyalanan metin rengi
// `rgb(14, 116, 144)` olarak geliyor; sunucu yalnız `#rrggbb` kabul
// ettiği için o renk kayıt sırasında SESSİZCE ATILIYORDU — kullanıcı
// rengi görüyor, kaydedip yenileyince gitmiş oluyordu.
//
// Çevrilemeyen değer `null` dönüyor ve işaret hiç konmuyor; yanlış bir
// renge dönüştürmek, kaybetmekten beter.
export function renkNormalle(deger) {
  if (typeof deger !== "string") return null;

  const s = deger.trim().toLowerCase();
  if (/^#[0-9a-f]{6}$/.test(s)) return s;

  // Üç haneli kısa biçim: #abc -> #aabbcc
  const kisa = /^#([0-9a-f])([0-9a-f])([0-9a-f])$/.exec(s);
  if (kisa)
    return (
      "#" +
      kisa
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
export const BOYUT_ALT = 8;
export const BOYUT_UST = 96;

// boyutNormalle, yazı boyutunu tam sayı `px` hâline getirir.
//
// Bu da yapıştırma yüzünden: web sayfalarından `13.3333px` gibi ondalık
// değerler geliyor ve sunucunun aralık denetiminden geçmiyordu.
// Aralığın dışı KIRPILIYOR, atılmıyor — 200px yapıştıran kullanıcının
// "büyük olsun" niyeti belli.
export function boyutNormalle(deger) {
  if (typeof deger !== "string") return null;

  const m = /^([\d.]+)px$/.exec(deger.trim().toLowerCase());
  if (!m) return null;

  const n = Math.round(Number(m[1]));
  if (!Number.isFinite(n)) return null;

  return Math.max(BOYUT_ALT, Math.min(BOYUT_UST, n)) + "px";
}
