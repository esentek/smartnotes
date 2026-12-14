// Aramanın dört kapsamı: değerleri, ekranda görünen adları ve arama
// kutusundaki yönlendirme yazıları.
//
// TEK YERDE: çipler, kutudaki yazı, adres ve uca giden parametre
// hepsi bu listeden okuyor. İki yerde yazılsaydı biri değişince öteki
// sessizce eskide kalırdı.

// MODES, dört kapsam SABİT SIRAYLA.
//
// Sıra çiplerin ekrandaki sırası. Rastgele ya da alfabetik olsaydı
// kullanıcı her açılışta farklı bir sıra görürdü.
//
// `value` DEĞERLERİ İNGİLİZCE: veritabanındaki `kind` ve ucun `mode`
// parametresi aynı sözcükler (ADR-0024, ADR-0035). Ekranda görünen
// adlar Türkçe — `label` onlar.
export const MODES = [
  {
    value: "title",
    label: "Not adı",
    hint: "Not adında ara…",
  },
  {
    value: "body",
    label: "Not",
    hint: "Notların içinde ara…",
  },
  {
    value: "annotation",
    label: "Açıklama",
    hint: "Kendi açıklamalarında ara…",
  },
  {
    // ETİKET MODU AYRI ÇALIŞIYOR: var olan `/tags` ucunu okuyup adları
    // süzüyor, `/notes/search` ucuna hiç gitmiyor (09 design → karar 6).
    value: "tag",
    label: "Etiket",
    hint: "Etiket adı ara…",
  },
];

// DEFAULT_MODE, açılışta seçili olan kapsam.
//
// Gövde: ürünün en büyük boşluğu buydu ve kullanıcı çoğu zaman
// "makalede şöyle bir şey vardı" diye arıyor (spec → "Açılışta gövde
// seçili").
export const DEFAULT_MODE = "body";

// TAG_MODE, etiket kapsamının değeri. Kodun içinde "tag" dizesini
// elle yazmamak için.
export const TAG_MODE = "tag";

// findMode, bir değerin karşılığındaki kapsamı döner; tanınmayan değer
// için varsayılanı.
//
// Adresten gelen değer DOĞRULANIYOR, olduğu gibi alınmıyor: uydurma
// bir mod adresi yazıldığında ekran boş kalmak yerine varsayılana
// düşüyor.
export function findMode(value) {
  return (
    MODES.find((m) => m.value === value) ||
    MODES.find((m) => m.value === DEFAULT_MODE)
  );
}

// modeValid, verilen değerin dört kapsamdan biri olduğunu söyler.
export function modeValid(value) {
  return MODES.some((m) => m.value === value);
}
