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
const katla = (s) => s.toLocaleLowerCase("tr");

// vurgulamaParcalari, metni vurgulu ve vurgusuz parçalara böler.
//
// Dönen dizi her zaman metnin TAMAMINI taşıyor: parçalar uç uca
// eklendiğinde özgün metin çıkıyor. Bir parça kaybolsaydı kullanıcı
// eksik bir cümle okurdu.
export function vurgulamaParcalari(metin, sorgu) {
  const tam = metin || "";
  if (!tam) return [];

  const kelimeler = sorguKelimeleri(sorgu);
  if (kelimeler.length === 0) return [{ text: tam, vurgu: false }];

  const katlanmis = katla(tam);

  // Hangi harf hangi kelimenin içinde kalıyor: önce işaretleniyor,
  // sonra komşu işaretler tek parçaya birleştiriliyor. Kelime kelime
  // kesmek, iç içe geçen eşleşmelerde parçaları bölerdi.
  const isaret = new Array(tam.length).fill(false);

  for (const kelime of kelimeler) {
    const k = katla(kelime);
    if (!k) continue;

    // KATLANMIŞ METİN ÖZGÜNÜYLE AYNI UZUNLUKTA OLMAYABİLİR: Türkçe'de
    // `İ` harfi küçültülürken bazı tarayıcılarda iki kod birimine
    // dönüşüyor. Uzunluk kaydıysa vurgu yapmıyoruz — yanlış yeri
    // boyamaktansa hiç boyamamak iyidir.
    if (katlanmis.length !== tam.length) {
      return [{ text: tam, vurgu: false }];
    }

    let i = katlanmis.indexOf(k);
    while (i !== -1) {
      for (let j = i; j < i + k.length; j++) isaret[j] = true;
      i = katlanmis.indexOf(k, i + k.length);
    }
  }

  return birlestir(tam, isaret);
}

// sorguKelimeleri, sorgudan aranacak kelimeleri çıkarır.
//
// Metin aramasının işaretleri atılıyor: tırnak bir öbeği, baştaki
// eksi bir dışlamayı anlatıyor ve ikisi de metnin içinde geçmiyor.
// Dışlanan kelime VURGULANMIYOR — kullanıcı onu istemediğini söyledi.
function sorguKelimeleri(sorgu) {
  return String(sorgu || "")
    .replace(/"/g, " ")
    .split(/\s+/)
    .filter((k) => k && !k.startsWith("-"));
}

// birlestir, işaretli harfleri komşularıyla tek parçaya toplar.
function birlestir(tam, isaret) {
  const parcalar = [];
  let bas = 0;

  for (let i = 1; i <= tam.length; i++) {
    if (i === tam.length || isaret[i] !== isaret[bas]) {
      parcalar.push({ text: tam.slice(bas, i), vurgu: isaret[bas] });
      bas = i;
    }
  }
  return parcalar;
}
