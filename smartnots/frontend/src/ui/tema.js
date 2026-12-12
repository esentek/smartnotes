// Tema seçimi: listesi, saklanması ve sayfaya uygulanması.
//
// RENKLERİN KENDİSİ BURADA DEĞİL, `index.css` içinde. Burası yalnız
// hangi temanın seçili olduğunu biliyor. İki yerde dursalardı biri
// değişince öteki sessizce eskide kalırdı.
//
// Tema `<html data-tema="...">` üzerinde yaşıyor: CSS değişkenleri
// oradan aşağı iniyor ve `bg-paper`, `text-ink` gibi bütün sınıflar
// kendiliğinden takip ediyor. Hiçbir bileşen tema bilgisi taşımıyor.

// TEMALAR, seçilebilen üç palet SABİT SIRAYLA.
//
// Sıra menüdeki sıra. `deger` CSS'teki `data-tema` değeriyle AYNI
// sözcük; `ad` ekranda görünen.
export const TEMALAR = [
  {
    deger: "deniz",
    ad: "Deniz",
    ipucu: "Camgöbeği — başlangıçtaki",
  },
  {
    deger: "kagit",
    ad: "Kâğıt",
    ipucu: "Nötr zemin, mavi vurgu",
  },
  {
    deger: "indigo",
    ad: "İndigo",
    ipucu: "Serin zemin, indigo vurgu",
  },
];

// VARSAYILAN_TEMA, hiç seçim yapılmamışken geçerli olan.
// Defterin bugüne kadarki görüntüsü: kimsenin ekranı bir gecede
// değişmiyor.
export const VARSAYILAN_TEMA = "deniz";

// ANAHTAR, tarayıcı deposundaki ad. Önek var çünkü depo aynı adres
// altındaki her şeyle paylaşılıyor.
const ANAHTAR = "smartnots.tema";

// temaGecerli, verilen değerin üç temadan biri olduğunu söyler.
//
// Depodan gelen değer DOĞRULANIYOR, olduğu gibi alınmıyor: depoya
// elle bir şey yazılmış olabilir ve tanınmayan bir değer sayfayı
// renksiz bırakırdı.
export function temaGecerli(deger) {
  return TEMALAR.some((t) => t.deger === deger);
}

// temaBul, bir değerin karşılığındaki temayı döner; tanınmayan değer
// için varsayılanı.
export function temaBul(deger) {
  return (
    TEMALAR.find((t) => t.deger === deger) ||
    TEMALAR.find((t) => t.deger === VARSAYILAN_TEMA)
  );
}

// temaOku, saklanan seçimi döner.
//
// Depo ERİŞİLEMEZ OLABİLİR: gizli sekmede ya da çerezleri kapalı bir
// tarayıcıda `localStorage` okumak hata atıyor. Tema bir tercih,
// uygulamanın açılmasına engel olmamalı — hata yutuluyor ve
// varsayılana düşülüyor.
export function temaOku() {
  try {
    const deger = window.localStorage.getItem(ANAHTAR);
    return temaGecerli(deger) ? deger : VARSAYILAN_TEMA;
  } catch {
    return VARSAYILAN_TEMA;
  }
}

// temaCiz, temayı YALNIZ SAYFAYA uygular; saklamaz. Uygulanan değeri
// döner.
//
// ÇİZMEK VE SAKLAMAK AYRI İKİ İŞ: menüde bir temaya tıklamak onu
// denemek demek, seçmek demek değil. Deneme saklansaydı menüyü açıp
// üçünü sırayla gezen kullanıcı, vazgeçip kapattığında en son
// tıkladığı temayla kalırdı.
export function temaCiz(deger) {
  const tema = temaGecerli(deger) ? deger : VARSAYILAN_TEMA;
  document.documentElement.dataset.tema = tema;
  return tema;
}

// temaKaydet, temayı sayfaya uygular VE saklar. Saklanan değeri döner.
//
// YAZMA BAŞARISIZ OLSA DA UYGULAMA SÜRÜYOR: tema şimdi değişiyor,
// yalnız bir dahaki açılışta hatırlanmıyor. Saklanamadı diye ekranı
// değiştirmemek, kullanıcının az önce tıkladığı şeyin hiç olmaması
// demek olurdu.
export function temaKaydet(deger) {
  const tema = temaCiz(deger);

  try {
    window.localStorage.setItem(ANAHTAR, tema);
  } catch {
    // Yukarıdaki not.
  }

  return tema;
}
