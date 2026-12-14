// Sonuç parçasında eşleşen sözü işaretlemek.
//
// METİN PARÇALARA BÖLÜNÜYOR, işaretlenmiş HTML üretilmiyor: ham HTML
// basmak bu projede yasak (ADR-0021, ADR-0027 kural 16) ve bir arama
// sonucu tam o yasağın koruduğu yer — parça kullanıcının kendi yazdığı
// metinden geliyor.
//
// Yasağın bekçisi `src/security.test.jsx`: kaynak ağacını METİN olarak
// tarıyor ve istisnası yok — yorumda bile geçmiyor, bu yüzden yasaklı
// işlevin adı burada yazılmıyor.
//
// Çıktı React'in çizebileceği düz veri: her parça kendi vurgulu olup
// olmadığını taşıyor.

// KATLAMA `toLocaleLowerCase("tr")` İLE.
//
// `toLowerCase()` KULLANILMIYOR: Türkçe'yi bilmiyor ve `I` harfini `i`
// yapıyor (ADR-0034). `toLocaleLowerCase("tr")` ise dile duyarlı —
// `localeCompare(a, b, "tr")` ile aynı aileden, ADR-0034'ün "doğru
// araç" dediği taraf.
//
// Burada katlama yapılmasının sebebi EŞLEŞME KARARI DEĞİL: notun
// eşleştiği kararını veritabanı verdi. Burada yalnız hangi harflerin
// vurgulu zemin alacağına karar veriliyor, yani süs. Kullanıcı
// "aggregate" arayıp cümle "Aggregate" ile başlıyorsa vurgunun
// kaybolması anlamsız olurdu.
const fold = (s) => s.toLocaleLowerCase("tr");

// highlightParts, metni vurgulu ve vurgusuz parçalara böler.
//
// Dönen dizi her zaman metnin TAMAMINI taşıyor: parçalar uç uca
// eklendiğinde özgün metin çıkıyor. Bir parça kaybolsaydı kullanıcı
// eksik bir cümle okurdu.
export function highlightParts(text, query) {
  const exact = text || "";
  if (!exact) return [];

  const words2 = queryWords(query);
  if (words2.length === 0) return [{ text: exact, highlight: false }];

  const folded = fold(exact);

  // Hangi harf hangi kelimenin içinde kalıyor: önce işaretleniyor,
  // sonra komşu işaretler tek parçaya birleştiriliyor. Kelime kelime
  // kesmek, iç içe geçen eşleşmelerde parçaları bölerdi.
  const mark = new Array(exact.length).fill(false);

  for (const word of words2) {
    const k = fold(word);
    if (!k) continue;

    // KATLANMIŞ METİN ÖZGÜNÜYLE AYNI UZUNLUKTA OLMAYABİLİR: Türkçe'de
    // `İ` harfi küçültülürken bazı tarayıcılarda iki kod birimine
    // dönüşüyor. Uzunluk kaydıysa vurgu yapmıyoruz — yanlış yeri
    // boyamaktansa hiç boyamamak iyidir.
    if (folded.length !== exact.length) {
      return [{ text: exact, highlight: false }];
    }

    let i = folded.indexOf(k);
    while (i !== -1) {
      for (let j = i; j < i + k.length; j++) mark[j] = true;
      i = folded.indexOf(k, i + k.length);
    }
  }

  return merge(exact, mark);
}

// queryWords, sorgudan aranacak kelimeleri çıkarır.
//
// Metin aramasının işaretleri atılıyor: tırnak bir öbeği, baştaki
// eksi bir dışlamayı anlatıyor ve ikisi de metnin içinde geçmiyor.
// Dışlanan kelime VURGULANMIYOR — kullanıcı onu istemediğini söyledi.
function queryWords(query) {
  return String(query || "")
    .replace(/"/g, " ")
    .split(/\s+/)
    .filter((k) => k && !k.startsWith("-"));
}

// merge, işaretli harfleri komşularıyla tek parçaya toplar.
function merge(exact, mark) {
  const parts = [];
  let head = 0;

  for (let i = 1; i <= exact.length; i++) {
    if (i === exact.length || mark[i] !== mark[head]) {
      parts.push({ text: exact.slice(head, i), highlight: mark[head] });
      head = i;
    }
  }
  return parts;
}
