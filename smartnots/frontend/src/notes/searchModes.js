// Aramanın dört kapsamı: değerleri, ekranda görünen adları ve arama
// kutusundaki yönlendirme yazıları.
//
// TEK YERDE: çipler, kutudaki yazı, adres ve uca giden parametre
// hepsi bu listeden okuyor. İki yerde yazılsaydı biri değişince öteki
// sessizce eskide kalırdı.

// MODLAR, dört kapsam SABİT SIRAYLA.
//
// Sıra çiplerin ekrandaki sırası. Rastgele ya da alfabetik olsaydı
// kullanıcı her açılışta farklı bir sıra görürdü.
//
// `value` DEĞERLERİ İNGİLİZCE: veritabanındaki `kind` ve ucun `mode`
// parametresi aynı sözcükler (ADR-0024, ADR-0035). Ekranda görünen
// adlar Türkçe — `label` onlar.
export const MODLAR = [
  {
    value: "title",
    label: "Not adı",
    ipucu: "Not adında ara…",
  },
  {
    value: "body",
    label: "Not",
    ipucu: "Notların içinde ara…",
  },
  {
    value: "annotation",
    label: "Açıklama",
    ipucu: "Kendi açıklamalarında ara…",
  },
  {
    // ETİKET MODU AYRI ÇALIŞIYOR: var olan `/tags` ucunu okuyup adları
    // süzüyor, `/notes/search` ucuna hiç gitmiyor (09 design → karar 6).
    value: "tag",
    label: "Etiket",
    ipucu: "Etiket adı ara…",
  },
];

// VARSAYILAN_MOD, açılışta seçili olan kapsam.
//
// Gövde: ürünün en büyük boşluğu buydu ve kullanıcı çoğu zaman
// "makalede şöyle bir şey vardı" diye arıyor (spec → "Açılışta gövde
// seçili").
export const VARSAYILAN_MOD = "body";

// ETIKET_MODU, etiket kapsamının değeri. Kodun içinde "tag" dizesini
// elle yazmamak için.
export const ETIKET_MODU = "tag";

// modBul, bir değerin karşılığındaki kapsamı döner; tanınmayan değer
// için varsayılanı.
//
// Adresten gelen değer DOĞRULANIYOR, olduğu gibi alınmıyor: uydurma
// bir mod adresi yazıldığında ekran boş kalmak yerine varsayılana
// düşüyor.
export function modBul(value) {
  return (
    MODLAR.find((m) => m.value === value) ||
    MODLAR.find((m) => m.value === VARSAYILAN_MOD)
  );
}

// modGecerli, verilen değerin dört kapsamdan biri olduğunu söyler.
export function modGecerli(value) {
  return MODLAR.some((m) => m.value === value);
}
