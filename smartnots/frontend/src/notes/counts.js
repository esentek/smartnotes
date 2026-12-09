// ROL:     -
//          Sunucudan gelen düz sayı listesini ağacın soracağı biçime
//          çeviren saf fonksiyon. Ağ, React, tarayıcı — hiçbirini bilmiyor.
// KALIP:   -

// countIndex, sayı listesini "başlık + statü -> sayı" haritasına çevirir.
//
// Sunucu yalnız SIFIR OLMAYAN çiftleri gönderiyor: var olmayan bir grup
// sayılamaz. Eksik çift burada sıfır sayılıyor — boş statülerin sunucuda
// ayrıca üretilmesinden hem ucuz hem doğru.
//
// Anahtar ayracı olarak `/` kullanılıyor; kimlikler onaltılık ve statü
// değerleri kısa çizgili olduğu için ikisi de `/` içermiyor.
export function countIndex(counts) {
  const out = new Map();
  for (const row of counts || []) {
    if (!row || !row.topicId || !row.status) continue;
    out.set(row.topicId + "/" + row.status, row.count || 0);
  }
  return out;
}

// countOf, bir başlık ve statü için sayıyı döner. Bilinmiyorsa sıfır.
export function countOf(index, topicId, status) {
  if (!index) return 0;
  return index.get(topicId + "/" + status) || 0;
}
