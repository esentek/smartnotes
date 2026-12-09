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
      },
      fontFamily: {
        // content, YALNIZ içerik için: not adı ve not gövdesi. Arayüz
        // (ağaç, düğme, pencere) `sans`'ta kalıyor ve o Tailwind'in
        // varsayılanı — burada ezilmiyor.
        //
        // Hepsi sistemde kurulu geliyor: indirme yok, ilk çizimde yazı
        // tipi değişip metin zıplaması yok.
        content: [
          "Georgia",
          "Iowan Old Style",
          "Palatino Linotype",
          "Book Antiqua",
          "serif",
        ],
      },
    },
  },
  plugins: [],
};
