/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  theme: {
    extend: {
      colors: {
        // Palet SERİN. Önceki sürüm sıcak kremdi (#f7f6f3 / #efece6) ve
        // petrol mavisi vurguyla birlikte eski bir masaüstü uygulaması
        // gibi duruyordu. Zemin vurguyla aynı tarafa çekildi: camgöbeği
        // ailesi içinde yedi kademe.
        ink: "#152128",
        paper: "#f4f7f8",
        card: "#e3eef2",
        mist: "#d1e5ec",
        line: "#bcd6de",
        muted: "#5c7079",
        accent: "#0e7490",

        // Vurgunun açık tonu: seçili satırın zemini ve küçük etiketler.
        // `accent`'in kendisi zemin olarak çok koyu, üstündeki yazı
        // okunmuyor.
        accentSoft: "#cfe6ec",

        // rail, sol kenar çubuğu zemini. Not yüzeyi BEYAZ oldu
        // ve ağaç onunla karışmasin diye ayrı bir ton aldı.
        // `card`tan daha koyu: `card` not satırlarının zemini ve
        // ikisi aynı olsaydı ağaçla liste aynı görünürdü.
        rail: "#d8e7ec",

        // İPLİĞİN TONLARI: gövdeden bir tık GRİ.
        //
        // Önce sıcak kâğıt tonuydu ve not yüzeyinin yanında sarıya
        // kaçıyordu. Gri, gövdenin beyazından ayrılmaya yetiyor ama
        // dikkati metinden çalmıyor — okunan şey hâlâ makale.
        thread: "#f3f6f7",
        threadLine: "#dbe5e9",

        // mark, açıklamalı metnin altındaki çizgi ve (i) işareti.
        //
        // AÇIK CAMGÖBEĞİ. Önce kırmızıydı (okunan metinde bir
        // işaretten çok bir HATA gibi duruyordu), sonra koyu turkuaz
        // (#0d9488 — ağır kalıyordu). Bu ton bağlantının koyu
        // camgöbeğinden (#0e7490) daha açık, yani ikisi aynı cümlede
        // ayırt ediliyor.
        mark: "#06b6d4",

        // markSoft, işaretin üstüne gelince beliren zemin.
        markSoft: "#ecfbfe",
      },
      fontFamily: {
        // ÜÇ AİLE, ÜÇ İŞ.
        //
        //   content  okunan şey: not adı ve gövde
        //   sans     arayüz: ağaç, düğme, pencere
        //   label    küçük başlıklar: "İŞARETLİ CÜMLE", "ETİKETLER"
        //
        // İkisi de `@fontsource` ile PAKETTEN geliyor (main.jsx):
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
