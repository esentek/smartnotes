// ROL:     -
//          Kaynak adresinden listede yazılacak alan adını çıkaran saf
//          fonksiyon. Ağ yok, React yok, durum yok.
// KALIP:   -

// domainOf, kaynak adresinden yalnız alan adını döndürür.
//
// Sunucu alan adı GÖNDERMİYOR ve 05-not-yuzeyi arka uca dokunmuyor
// (design → karar 6); kısaltmayı istemci kendisi yapıyor.
//
//   https://medium.com/@biri/aggregate-7f3a9b   ->  medium.com
//   https://www.martinfowler.com/bliki/x.html   ->  martinfowler.com
//
// Elle yazılmış bir düzenli ifade yerine PLATFORMUN adres çözücüsü
// kullanılıyor: kullanıcı adı, port, sorgu dizesi, IPv6 köşeli parantezi
// gibi şeyleri doğru ayırmak düzenli ifadeyle sürekli yanlış yapılıyor.
//
// Çözülemeyen değerde HATA ATILMIYOR, boş dize dönüyor: adresi sunucu
// zaten `http`/`https` diye doğruladı, buraya bozuk bir değerin gelmesi
// beklenmiyor. Gelirse de bu, listeyi çizmeyi durduracak bir olay değil —
// satır kaynak satırı olmadan çiziliyor.
export function domainOf(raw) {
  if (typeof raw !== "string" || raw === "") return "";

  let host;
  try {
    // hostname, host'un aksine portu İÇERMİYOR. Listede okunan şey
    // kaynağın kim olduğu; `:8080` o bilgiye bir şey katmıyor.
    host = new URL(raw).hostname;
  } catch {
    return "";
  }

  // `www.` atılıyor: aynı siteyi bazen `www`'lu bazen `www`'suz
  // yapıştırdığında listede iki ayrı kaynak varmış gibi görünüyordu.
  return host.startsWith("www.") ? host.slice(4) : host;
}
