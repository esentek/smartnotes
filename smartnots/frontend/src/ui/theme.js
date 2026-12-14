// Tema seçimi: listesi, saklanması ve sayfaya uygulanması.
//
// RENKLERİN KENDİSİ BURADA DEĞİL, `index.css` içinde. Burası yalnız
// hangi temanın seçili olduğunu biliyor. İki yerde dursalardı biri
// değişince öteki sessizce eskide kalırdı.
//
// Tema `<html data-tema="...">` üzerinde yaşıyor: CSS değişkenleri
// oradan aşağı iniyor ve `bg-paper`, `text-ink` gibi bütün sınıflar
// kendiliğinden takip ediyor. Hiçbir bileşen tema bilgisi taşımıyor.

// THEMES, seçilebilen üç palet SABİT SIRAYLA.
//
// Sıra menüdeki sıra. `deger` CSS'teki `data-tema` değeriyle AYNI
// sözcük; `ad` ekranda görünen.
export const THEMES = [
  {
    value: "deniz",
    name: "Deniz",
    hint: "Camgöbeği — başlangıçtaki",
  },
  {
    value: "kagit",
    name: "Kâğıt",
    hint: "Nötr zemin, mavi vurgu",
  },
  {
    value: "indigo",
    name: "İndigo",
    hint: "Serin zemin, indigo vurgu",
  },
];

// DEFAULT_THEME, hiç seçim yapılmamışken geçerli olan.
// Defterin bugüne kadarki görüntüsü: kimsenin ekranı bir gecede
// değişmiyor.
export const DEFAULT_THEME = "deniz";

// STORAGE_KEY, tarayıcı deposundaki ad. Önek var çünkü depo aynı adres
// altındaki her şeyle paylaşılıyor.
const STORAGE_KEY = "smartnots.tema";

// themeValid, verilen değerin üç temadan biri olduğunu söyler.
//
// Depodan gelen değer DOĞRULANIYOR, olduğu gibi alınmıyor: depoya
// elle bir şey yazılmış olabilir ve tanınmayan bir değer sayfayı
// renksiz bırakırdı.
export function themeValid(value) {
  return THEMES.some((t) => t.value === value);
}

// findTheme, bir değerin karşılığındaki temayı döner; tanınmayan değer
// için varsayılanı.
export function findTheme(value) {
  return (
    THEMES.find((t) => t.value === value) ||
    THEMES.find((t) => t.value === DEFAULT_THEME)
  );
}

// readTheme, saklanan seçimi döner.
//
// Depo ERİŞİLEMEZ OLABİLİR: gizli sekmede ya da çerezleri kapalı bir
// tarayıcıda `localStorage` okumak hata atıyor. Tema bir tercih,
// uygulamanın açılmasına engel olmamalı — hata yutuluyor ve
// varsayılana düşülüyor.
export function readTheme() {
  try {
    const value = window.localStorage.getItem(STORAGE_KEY);
    return themeValid(value) ? value : DEFAULT_THEME;
  } catch {
    return DEFAULT_THEME;
  }
}

// applyTheme, temayı YALNIZ SAYFAYA uygular; saklamaz. Uygulanan değeri
// döner.
//
// ÇİZMEK VE SAKLAMAK AYRI İKİ İŞ: menüde bir temaya tıklamak onu
// denemek demek, seçmek demek değil. Deneme saklansaydı menüyü açıp
// üçünü sırayla gezen kullanıcı, vazgeçip kapattığında en son
// tıkladığı temayla kalırdı.
export function applyTheme(value) {
  const theme = themeValid(value) ? value : DEFAULT_THEME;
  document.documentElement.dataset.tema = theme;
  return theme;
}

// saveTheme, temayı sayfaya uygular VE saklar. Saklanan değeri döner.
//
// YAZMA BAŞARISIZ OLSA DA UYGULAMA SÜRÜYOR: tema şimdi değişiyor,
// yalnız bir dahaki açılışta hatırlanmıyor. Saklanamadı diye ekranı
// değiştirmemek, kullanıcının az önce tıkladığı şeyin hiç olmaması
// demek olurdu.
export function saveTheme(value) {
  const theme = applyTheme(value);

  try {
    window.localStorage.setItem(STORAGE_KEY, theme);
  } catch {
    // Yukarıdaki not.
  }

  return theme;
}
