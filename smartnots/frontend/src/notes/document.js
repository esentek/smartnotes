// Gövde belgesi üzerinde saf yardımcılar.

// BOS_BELGE, gövdesi olmayan notun belgesi.
export const BOS_BELGE = { type: "doc" };

// plainText, belgenin metin içeriğini döndürür.
//
// `domain/document.go` içindeki `PlainText` ile AYNI kuralı uyguluyor:
// metin düğümleri birleşiyor, blok düğümlerin arasına satır sonu
// giriyor. Sınır sayımı bunun üzerinden yapılıyor — kullanıcı yazdığı
// metni sayabiliyor, belgenin kendi ağırlığını sayamıyor.
//
// İki tarafın ayrı düşmesi, istemcinin "sığıyor" deyip sunucunun
// reddetmesi demek olurdu; o yüzden kural aynı ve ikisi aynı change
// içinde değişiyor.
export function plainText(doc) {
  if (!doc || typeof doc !== "object") return "";
  return yaz(doc.content);
}

function yaz(nodes) {
  if (!Array.isArray(nodes)) return "";

  let out = "";
  for (const n of nodes) {
    if (!n || typeof n !== "object") continue;
    if (n.type === "text") {
      out += typeof n.text === "string" ? n.text : "";
    } else if (n.type === "hardBreak") {
      out += "\n";
    } else {
      out += yaz(n.content) + "\n";
    }
  }
  return out;
}

// bosMu, belgenin hiç metni olup olmadığını söyler.
//
// `content` dizisinin boşluğuna bakmak YETMİYOR: editör boş bir
// paragrafla başlıyor, yani gövde boşken bile bir düğüm var.
export function bosMu(doc) {
  return plainText(doc).trim() === "";
}

// ayniMi, iki belgenin aynı olup olmadığını söyler.
//
// Oto-kayıt bunu kullanıyor: aynı belgeyi iki kere göndermenin anlamı
// yok. Dize karşılaştırması yerine serileştirme, çünkü belge bir ağaç.
export function ayniMi(a, b) {
  return JSON.stringify(a) === JSON.stringify(b);
}
