/** @type {import('tailwindcss').Config} */

// RENKLER CSS DEĞİŞKENİNDEN OKUNUYOR, SABİT DEĞİL.
//
// Önce her ton doğrudan buraya yazılıydı (`ink: "#152128"`) ve tema
// derleme anında sabitleniyordu. Tema değiştirmek için uygulamayı
// yeniden derlemek gerekirdi.
//
// Şimdi her ton bir değişkenin adı; değerler `index.css` içinde, tema
// başına bir blok hâlinde duruyor. `<html data-tema="kagit">` yazmak
// bütün paleti değiştiriyor — tek satır, yeniden derleme yok.
//
// DEĞİŞKENLER RGB KANALI TUTUYOR ("21 33 40"), hex değil: Tailwind'in
// saydamlık ekleri (`border-line/60`, `bg-ink/35`) ancak böyle
// çalışıyor. `<alpha-value>` o eklerin yerine geçtiği yer; hex bir
// değişkenin içine saydamlık enjekte edilemiyor ve o sınıflar sessizce
// bozulurdu.
const ton = (ad) => `rgb(var(--c-${ad}) / <alpha-value>)`;

export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  theme: {
    extend: {
      colors: {
        ink: ton("ink"),
        paper: ton("paper"),
        card: ton("card"),
        mist: ton("mist"),
        line: ton("line"),
        muted: ton("muted"),
        accent: ton("accent"),

        // Vurgunun açık tonu: seçili satırın zemini ve küçük etiketler.
        // `accent`'in kendisi zemin olarak çok koyu, üstündeki yazı
        // okunmuyor.
        accentSoft: ton("accentSoft"),

        // rail, sol kenar çubuğu zemini. Not yüzeyi BEYAZ ve ağaç
        // onunla karışmasın diye ayrı bir ton aldı. `card`tan daha
        // koyu: `card` not satırlarının zemini ve ikisi aynı olsaydı
        // ağaçla liste aynı görünürdü.
        rail: ton("rail"),

        // İPLİĞİN TONLARI: gövdeden bir tık ayrı ama dikkati metinden
        // çalmayacak kadar yakın — okunan şey hâlâ makale.
        thread: ton("thread"),
        threadLine: ton("threadLine"),

        // mark, açıklamalı metnin altındaki çizgi ve (i) işareti.
        // Bağlantının rengi olan `accent`ten AYRI olmak zorunda: ikisi
        // aynı cümlede geçtiğinde ayırt edilmeleri gerekiyor.
        mark: ton("mark"),

        // markSoft, işaretin üstüne gelince beliren zemin.
        markSoft: ton("markSoft"),
      },
      fontFamily: {
        // ÜÇ AİLE, ÜÇ İŞ.
        //
        //   content  okunan şey: not adı ve gövde
        //   sans     arayüz: ağaç, düğme, pencere
        //   label    küçük başlıklar: "İŞARETLİ CÜMLE", "ETİKETLER"
        //
        // Üçü de `@fontsource` ile PAKETTEN geliyor (main.jsx):
        // dosyalar bizim sunucumuzdan iniyor, Google'a istek
        // gitmiyor.

        // Literata okumak için tasarlandı: gövde harfleri yüksek,
        // uzun metinde göz yormuyor. Georgia yedekte duruyor —
        // paket bir gün yüklenmezse sayfa yazı tipsiz kalmıyor.
        content: [
          '"Literata Variable"',
          "Georgia",
          "Iowan Old Style",
          "Palatino Linotype",
          "serif",
        ],

        // Inter arayüz için: küçük boylarda da okunuyor ve rakamları
        // eşit genişlikte duruyor.
        sans: [
          '"Inter Variable"',
          "system-ui",
          "Segoe UI",
          "sans-serif",
        ],

        // Manrope küçük başlıklar için: harfleri yuvarlak ve açık,
        // büyük harfle ve geniş harf arasıyla yazıldığında Inter
        // gibi sıkışmıyor. İpliğin "İŞARETLİ CÜMLE" / "ETİKETLER"
        // başlıkları bu ailede — okunan metnin yazı tipinden de,
        // arayüzün yazı tipinden de ayrılıyorlar, yani başlık
        // olduklarını yazı tipi de söylüyor.
        label: [
          '"Manrope Variable"',
          '"Inter Variable"',
          "system-ui",
          "sans-serif",
        ],
      },
    },
  },
  plugins: [],
};
