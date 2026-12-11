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

// resimleriSatirIciYap, eski kayıtlardaki BLOK resimleri paragrafın
// içine alır.
//
// NİÇİN VAR: resim önce blok bir düğümdü ve belgenin doğrudan çocuğu
// olarak saklandı. Satır içi hâline geçince o kayıtlar şemaya uymuyor —
// editör onları sessizce ATIYOR ve kullanıcı resimlerinin kaybolduğunu
// görüyor.
//
// Göç mekanizması yok (ADR-0010), o yüzden dönüşüm OKUMA yolunda:
// belge editöre verilmeden önce geçiyor. İlk oto-kayıtla yeni biçim
// yazılıyor ve kayıt kendiliğinden düzeliyor.
//
// Eski resmin kendi hizası VARSA paragrafa taşınıyor: ortalanmış bir
// resim ortalanmış kalıyor.
export function resimleriSatirIciYap(doc) {
  if (!doc || doc.type !== "doc" || !Array.isArray(doc.content)) return doc;

  let degisti = false;

  const icerik = doc.content.map((n) => {
    if (!n || n.type !== "image") return n;
    degisti = true;

    const { textAlign, ...kalan } = n.attrs || {};

    return {
      type: "paragraph",
      ...(textAlign ? { attrs: { textAlign } } : {}),
      content: [{ ...n, attrs: kalan }],
    };
  });

  return degisti ? { ...doc, content: icerik } : doc;
}
