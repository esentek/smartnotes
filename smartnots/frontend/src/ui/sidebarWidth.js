// Rayların genişliği ve açık/kapalı durumu: sınırlar ve saklanması. Saf
// fonksiyonlar; React bilmiyor.

// İKİ RAY VAR: solda konu ağacı, sağda etiketler. Dosya önce tek raya
// göre yazılmıştı (tek anahtar, tek sınır kümesi); ikinci ray için
// parametreli hâle geldi (06-zengin-metin design → karar 8).
//
// Ayarlar BURADA tanımlı, çağıranda değil: anahtar ve sınırlar birlikte
// gezmezse biri değişip diğeri kalır ve saklanan değer sınırların
// dışında kalabilir.

// TREE, sol konu ağacı rayı.
export const TREE = {
  key: "smartnots.sidebarWidth",
  collapseKey: "smartnots.sidebarCollapsed",
  min: 200,
  max: 480,
  def: 240,
};

// TAG, sağ etiket rayı. Sınırları daha dar: etiketler kısa kelimeler,
// 480 piksel boşa gidiyor.
export const TAG = {
  key: "smartnots.tagsWidth",
  collapseKey: "smartnots.tagsCollapsed",
  min: 160,
  max: 360,
  def: 220,
};

// BAND, üst şerit. GENİŞLİĞİ YOK, yalnız açık/kapalı durumu var:
// şerit ekranın tamamını kaplıyor ve sürüklenecek bir kenarı yok.
//
// Yine de buraya yazıldı: aynı cinsten bir tercih (tek değer, o
// tarayıcıya ait, eskiyen bir kimlik tutmuyor) ve deposu olan tek
// dosya burası — ikinci bir depo dosyası açmak, güvenlik testinin
// izinli listesini de ikiye bölerdi.
export const BAND = {
  collapseKey: "smartnots.headerCollapsed",
};

// clampWidth, genişliği o rayın sınırlarının içine çeker.
//
// Alt sınır olmasaydı kullanıcı rayı sıfıra indirip içeriğini
// kaybedebilirdi; üst sınır olmasaydı ekranın tamamını kaplatabilirdi.
export function clampWidth(settings, value) {
  const n = Math.round(Number(value));
  if (!Number.isFinite(n)) return settings.def;
  if (n < settings.min) return settings.min;
  if (n > settings.max) return settings.max;
  return n;
}

// readWidth, saklanan genişliği okur.
//
// Genişlik tarayıcı deposuna yazılıyor ama ağacın açık/kapalı durumu
// YAZILMIYOR (03-topic-tree design → karar 9 ve 18). Fark şu: açık/kapalı
// durumu kullanıcının verisine bağlı — silinen başlıkların kimlikleri
// birikir ve aynı hesap başka bilgisayarda farklı görünür. Genişlik ise
// gerçekten o tarayıcıya ait bir tercih; tek bir sayı, eskiyen bir
// kimlik tutmuyor.
//
// Bozuk ya da eksik değer yok sayılıyor: kullanıcı depoyu elle kurcalamış
// olabilir ve bu yüzden uygulama açılmamazlık etmemeli.
export function readWidth(settings) {
  try {
    const raw = window.localStorage.getItem(settings.key);
    if (raw === null) return settings.def;
    const n = Number(raw);
    if (!Number.isFinite(n)) return settings.def;
    return clampWidth(settings, n);
  } catch {
    // Depo kapalı olabilir (gizli sekme, katı gizlilik ayarı).
    return settings.def;
  }
}

// writeWidth, genişliği saklar. Saklanamazsa sessizce geçiyor: genişlik
// tercihi uğruna bir işlem kesilmemeli.
export function writeWidth(settings, value) {
  try {
    window.localStorage.setItem(
      settings.key,
      String(clampWidth(settings, value)),
    );
  } catch {
    // yok sayılıyor
  }
}

// readCollapsed, rayın kapalı olup olmadığını okur.
//
// Genişlikle AYNI cinsten bir tercih: tek bir değer, eskiyen bir kimlik
// tutmuyor, o tarayıcıya ait. Ağacın hangi düğümlerinin açık olduğu ise
// HÂLÂ saklanmıyor — orada silinen başlıkların kimlikleri birikirdi
// (03-topic-tree design → karar 9).
export function readCollapsed(settings) {
  try {
    return window.localStorage.getItem(settings.collapseKey) === "1";
  } catch {
    return false;
  }
}

// writeCollapsed, kapalılık durumunu saklar.
export function writeCollapsed(settings, closed) {
  try {
    window.localStorage.setItem(settings.collapseKey, closed ? "1" : "0");
  } catch {
    // yok sayılıyor
  }
}
