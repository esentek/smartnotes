// Dil notu promptlarını üretir: kullanıcının kendi dil modeline
// vereceği metin. Uygulama bu metni ÇALIŞTIRMIYOR, yalnız kuruyor.

// ŞEMALAR BURADA, `skills/` KLASÖRÜNDE DEĞİL.
//
// İlk tasarımda şablonlar depoda `skills/dil-anlatim.md` gibi dosyalar
// olarak duruyordu ve kullanıcı onları elle kopyalıyordu. Prompt artık
// kutuda üretildiği için o dosyalar aynı soruya ikinci kez cevap
// veriyordu; kaldırıldılar (11 design → karar 14).

export const SEMA_CUMLE = "sentence";
export const SEMA_KELIME = "word";

// SEMALAR, kutuda sunulan iki şema.
export const SEMALAR = [
  {
    id: SEMA_CUMLE,
    ad: "Cümle",
    aciklama: "Anlamadığın bir cümlenin çözümlenmesi",
    metinEtiketi: "Anlamadığın cümle",
    metinYerTutucu: "aggregate is a cluster of domain objects",
  },
  {
    id: SEMA_KELIME,
    ad: "Kelime / deyim",
    aciklama: "Bir kelimenin ya da deyimin çözümlenmesi",
    metinEtiketi: "Anlamadığın kelime ya da deyim",
    metinYerTutucu: "cluster of",
  },
];

// semaBul, kimliğinden şemayı döner.
export function semaBul(id) {
  return SEMALAR.find((s) => s.id === id) || null;
}

// ORTAK_KURALLAR, iki şemada da aynı olan çıktı kuralları.
//
// "ÖNCE TÜRKÇE ANLATIM, SONRA JSON" sırası kasıtlı: kullanıcı JSON'u
// okuyamıyor, önce konuyu anlaması gerekiyor. JSON yapıştırmak için.
//
// "ÖNCEKİ KAYITLARI BİREBİR KOPYALA" kuralı tazelemenin can damarı:
// cevap kümülatif, yani her turda bütün kayıt listesi yeniden
// üretiliyor. Bu satır olmazsa dil modeli eski kayıtları özetlemeye
// başlıyor ve kullanıcının elindeki birikim kırpılıyor.
//
// "BU SOHBETTEKİ BÜTÜN CEVAPLARINDA" satırı da burada ve ayrı bir
// "takip promptu" ihtiyacını ortadan kaldırıyor. Önce öyle bir şey
// vardı: ikinci soru için kısa bir hatırlatıcı üretiliyordu. Kaldırıldı,
// çünkü problemi bu satır zaten çözüyor ve kullanıcı ikinci soruyu
// sormak için uygulamaya dönmüyor — sohbet penceresinde yazıyor
// (11 design → risk listesi).
const ORTAK_KURALLAR = `## Nasıl cevap ver

1. Önce bana Türkçe olarak anlat. Normal konuşur gibi, JSON olmadan.
2. Sonra, en altta, tek bir JSON kod bloğu ver. Uygulamaya onu
   yapıştıracağım.

## JSON kuralları

- Alan adlarını AYNEN kullan, değiştirme, Türkçeleştirme.
- Bu sohbetteki BÜTÜN cevaplarında bu biçimi kullan. Takip sorusu
  sorduğumda da aynı biçimde cevap ver.
- "entries" listesi BİRİKEREK büyür: her cevapta önceki kayıtları
  DEĞİŞTİRMEDEN, birebir kopyala ve yalnız sona yeni kaydı ekle.
  Hiçbirini kısaltma, özetleme, birleştirme.
- "question" alanına benim sorumu kısaca yaz, "answer" alanına cevabını,
  "title" alanına da o kaydı tek bakışta tanıtacak kısa bir başlık.`;

// cumleSablonu, cümle şemasının prompt gövdesi.
const CUMLE_SABLONU = `Aşağıdaki İngilizce cümleyi çözümle.

${ORTAK_KURALLAR}

## JSON biçimi

\`\`\`json
{
  "schemaId": "sentence",
  "text": "cümlenin İngilizcesi, olduğu gibi",
  "translation": "cümlenin birebir Türkçe çevirisi",
  "meaning": "cümlenin ne anlatmak istediği, Türkçe",
  "entries": [
    { "title": "kısa başlık", "question": "sorum", "answer": "cevabın" }
  ]
}
\`\`\``;

// kelimeSablonu, kelime şemasının prompt gövdesi.
const KELIME_SABLONU = `Aşağıdaki İngilizce kelimeyi ya da deyimi çözümle.

Kelime tek başına değil, GEÇTİĞİ CÜMLEYLE birlikte anlatılsın: önce
cümleyi yaz, sonra Türkçesini, sonra kelimenin anlamını.

Kelime birden çok sözcükten oluşuyorsa önce her sözcüğü TEK BAŞINA
açıkla, sonra birleşince ne anlama geldiğini yaz.

${ORTAK_KURALLAR}

## JSON biçimi

\`\`\`json
{
  "schemaId": "word",
  "sentence": "kelimenin geçtiği İngilizce cümle",
  "sentenceTranslation": "o cümlenin Türkçesi",
  "sense": "kelimenin bu cümledeki anlamı",
  "otherSenses": ["sık kullanılan diğer anlamları"],
  "examples": [
    { "text": "örnek İngilizce cümle", "translation": "Türkçesi" }
  ],
  "words": [
    { "word": "sözcük", "sense": "tek başına anlamı" }
  ],
  "combined": "sözcükler birleşince çıkan anlam",
  "entries": [
    { "title": "kısa başlık", "question": "sorum", "answer": "cevabın" }
  ]
}
\`\`\``;

const SABLONLAR = {
  [SEMA_CUMLE]: CUMLE_SABLONU,
  [SEMA_KELIME]: KELIME_SABLONU,
};

// promptUret, ilk sorunun promptunu kurar.
//
// Boş metinde BOŞ DİZGE dönüyor, hata fırlatmıyor: kutu promptu
// kullanıcı yazarken canlı gösteriyor ve her tuşta hata yakalamak
// gerekmesin.
export function promptUret(semaId, metin, soru) {
  const sablon = SABLONLAR[semaId];
  const kirpikMetin = (metin || "").trim();
  if (!sablon || !kirpikMetin) return "";

  const sema = semaBul(semaId);
  const kirpikSoru = (soru || "").trim();

  let cikti = sablon + "\n\n## " + sema.metinEtiketi + "\n\n" + kirpikMetin;
  if (kirpikSoru) {
    cikti += "\n\n## Sorum\n\n" + kirpikSoru;
  }
  return cikti;
}
