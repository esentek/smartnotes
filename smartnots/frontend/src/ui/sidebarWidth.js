// ROL:     -
//          Kenar çubuğu genişliğinin sınırları ve saklanması. Saf
//          fonksiyonlar; React bilmiyor.
// KALIP:   -

// Sınırlar. Alt sınır olmasaydı kullanıcı kenar çubuğunu sıfıra indirip
// ağacı kaybedebilirdi; üst sınır olmasaydı ekranın tamamını kaplatabilirdi.
export const MIN_WIDTH = 200;
export const MAX_WIDTH = 480;
export const DEFAULT_WIDTH = 240;

const KEY = "smartnots.sidebarWidth";

// clampWidth, genişliği sınırların içine çeker.
export function clampWidth(value) {
  const n = Math.round(Number(value));
  if (!Number.isFinite(n)) return DEFAULT_WIDTH;
  if (n < MIN_WIDTH) return MIN_WIDTH;
  if (n > MAX_WIDTH) return MAX_WIDTH;
  return n;
}

// readWidth, saklanan genişliği okur.
//
// Genişlik `localStorage`'a yazılıyor ama ağacın açık/kapalı durumu
// YAZILMIYOR (design → karar 9 ve 18). Fark şu: açık/kapalı durumu
// kullanıcının verisine bağlı — silinen başlıkların kimlikleri birikir ve
// aynı hesap başka bilgisayarda farklı görünür. Genişlik ise gerçekten o
// tarayıcıya ait bir tercih; tek bir sayı, eskiyen bir kimlik tutmuyor.
//
// Bozuk ya da eksik değer yok sayılıyor: kullanıcı `localStorage`'ı elle
// kurcalamış olabilir ve bu yüzden uygulama açılmamazlık etmemeli.
export function readWidth() {
  try {
    const raw = window.localStorage.getItem(KEY);
    if (raw === null) return DEFAULT_WIDTH;
    const n = Number(raw);
    if (!Number.isFinite(n)) return DEFAULT_WIDTH;
    return clampWidth(n);
  } catch {
    // localStorage kapalı olabilir (gizli sekme, katı gizlilik ayarı).
    return DEFAULT_WIDTH;
  }
}

// writeWidth, genişliği saklar. Saklanamazsa sessizce geçiyor: genişlik
// tercihi uğruna bir işlem kesilmemeli.
export function writeWidth(value) {
  try {
    window.localStorage.setItem(KEY, String(clampWidth(value)));
  } catch {
    // yok sayılıyor
  }
}
