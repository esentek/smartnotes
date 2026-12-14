# ADR-0035 — Arama karşılaştırması: katlama metin dizininin dilinden gelir

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-11
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0034](0034-turkce-metin-karsilastirma.md) ·
  [ADR-0011](0011-dokuman-sinirlari.md) ·
  [ADR-0027](0027-guvenlik-tabani.md) ·
  [ADR-0028](0028-derleme-ve-calistirma.md) ·
  [ADR-0032](0032-zengin-metin-govde.md)

## Bağlam

ADR-0034 bu soruyu bilerek açık bıraktı: *"Aramanın (09) gövde metnini
hangi yoldan karşılaştıracağı — collation mı, metin index'i mi — o
change'de karara bağlanacak."* Bu ADR o soruyu cevaplıyor.

Cevap üç ölçülmüş olguya dayanıyor. Üçü de boş bir deneme
veritabanında, üretimdeki sürümle (MongoDB 8) sınandı.

### 1. `collation` arama yolunda sessizce yok sayılıyor

ADR-0034'ün mekanizması collation'dı. Aramada çalışmıyor:

```
$text sorgusuna {locale:"tr", strength:2} verildi
  ->  hata YOK, kabul edildi, UYGULANMADI

regex sorgusuna ayni collation verildi
  ->  hata YOK, kabul edildi, UYGULANMADI
```

Hata vermemesi, vermesinden kötü: kodu okuyan "burada Türkçe katlama
var" sanıyor.

### 2. Metin dizini Türkçe'yi DOĞRU katlıyor

`default_language: "turkish"` ile kurulan dizin, Türkçe'nin kendi
kuralını uyguluyor — `I` harfini `ı`ya, `İ` harfini `i`ye indiriyor:

```
ARANAN      SONUC      KAYITLAR: "Isık" / "ısık" / "ISIK"
"IŞIK"      bulundu    ucu birden
"ışık"      bulundu    ucu birden
"isik"      BULUNMADI  Turkce'de baska bir kelime
"cocuk"     bulundu    "Çocuk" — sapka ve noktalar onemsiz
"sehir"     bulundu    "şehir"
"mim"       BULUNMADI  dizin KELIME tutuyor, parca degil
"okuma"     "okudum"u bulmuyor — Turkce kok bulma zayif
```

### 3. `$text` tek bir alana sınırlanamıyor

```
{ title: { $text: {$search: ...} } }  ->  "unknown operator: $text"
ikinci bir metin dizini kurmak        ->  "An equivalent index already exists"
```

Bir koleksiyonda tek metin dizini olabiliyor ve o dizin kendi
alanlarının hepsinde birden arıyor. Yani dört arama kapsamını (not adı,
gövde, açıklama, etiket) ayırmak için metinler ayrı ALANLARDA değil
ayrı SATIRLARDA durmak zorunda.

Bir dördüncü kısıt da var ve o ölçülmedi, zaten biliniyordu: gövde düz
metin değil, belge olarak saklanıyor (ADR-0011, ADR-0032). Biçim değişen
her yerde cümle ayrı düğümlere bölünüyor, bu yüzden veritabanı gövdenin
içinde bir söz dizisi arayamıyor.

## Karar

**Aramada harf katlaması metin dizininin DİLİNDEN gelir. Arama yolunda
`collation` kullanılmaz.**

Beş kural:

1. **Aranabilir düz metin ayrı bir koleksiyonda, satır satır durur.**
   Her satır bir hesaba, bir nota ve bir TÜRE aittir:

   ```
   hesap   tur          not   aciklama   metin
   -----   ----------   ---   --------   --------------------------
   u1      title        n1    -          aggregate tasarimi
   u1      body         n1    -          bir aggregate tek transaction
   u1      annotation   n1    a7         burasi onemli
   ```

   Türler İngilizce ve sabittir: `title`, `body`, `annotation`
   (ADR-0024). Etiket satırı YOKTUR — etiket aramasının kendi yolu var.

2. **Metin dizini `{userId: 1, kind: 1, text: "text"}` sırasıyla
   bileşiktir ve dili `turkish`'tir.** Bu sıra bir ayrıntı değil:
   MongoDB bileşik metin dizininde önek anahtarları için EŞİTLİK şartı
   istiyor, vermeyen sorguyu reddediyor.

   ```
   hesap kimligi verilmeyen arama
     ->  "failed to use text index to satisfy $text query
          (if text index is compound, are equality predicates
           given for all prefix fields?)"
   ```

   Yani kayıt sahipliği kuralını (ADR-0027) kodun dikkatine bırakmak
   yerine veritabanı zorluyor.

3. **Go tarafında katlama YAPILMAZ.** ADR-0034'ün kuralı olduğu gibi
   yürürlükte; bu ADR yalnız veritabanı tarafındaki mekanizmayı
   söylüyor.

   İstemcide dile duyarlı katlama **iki iş** için, üç dosyada yapılıyor
   (`notes/highlight.js`, `notes/SearchBox.jsx`, `notes/SearchPage.jsx`) ve
   hepsi `toLocaleLowerCase("tr")` kullanıyor — `toLowerCase()` DEĞİL. Fark
   önemli: `toLowerCase()` Türkçe'yi bilmiyor ve ADR-0034'ün
   yasakladığı işlev o; `toLocaleLowerCase("tr")` ise dile duyarlı,
   `localeCompare(a, b, "tr")` ile aynı aileden.

   - **Eşleşen sözün vurgulanması.** Bir eşleşme KARARI değil: notun
     eşleştiği kararını veritabanı verdi. Burada yalnız hangi
     harflerin vurgulu zemin alacağı belirleniyor. Katlanmasaydı
     kullanıcı "aggregate" arayıp cümle "Aggregate" ile başladığında
     vurgu kaybolurdu.
   - **Etiket adlarının süzülmesi.** "agg" yazan `Aggregate` etiketini
     de görmeli. Etiketin KİMLİĞİ etkilenmiyor: `Aggregate` ile
     `aggregate` hâlâ iki ayrı etiket (ADR-0034 → madde 4) ve ikisi de
     sonuç listesinde ayrı ayrı görünüyor.

4. **Arama satırları notun yazıldığı yerde, depo metodunun içinde
   yazılır.** Gövde, ad ve açıklama değişen yedi yolun hepsi tek bir
   tazeleme fonksiyonundan geçer; satırın metni yedi ayrı yerde
   hesaplanmaz.

5. **Arama satırları notlardan yeniden üretilebilir.** Komut var olan
   binary'nin bir bayrağıdır, ayrı bir çalıştırılabilir dosya değil
   (ADR-0028 → tek binary):

   ```
   docker compose run --rm api -rebuild-search
   ```

   Ne yapar: bütün hesapların bütün notlarını tarar, eski arama
   satırlarını siler ve baştan üretir. Kaç satır yazdığını log'a yazar.
   Not kayıtlarına DOKUNMAZ.

   Ne zaman çalıştırılır:

   - **Bir kere, geçiş için.** 09 öncesinde yazılmış notların hiç arama
     satırı yok; komut çalışmadan o notlar aramada görünmez.
   - **Satırlar notlarla ayrı düştüğünde.** Gövde kaydedilip satır
     yazılamadığı bir durumdan sonra onarım yolu. Oto-kayıt çoğu
     durumu kendi onarıyor; onarmazsa bu komut var.

   İki kez çalıştırmak güvenli: aynı sonucu veriyor. Komut koşarken
   arama eksik sonuç veriyor — satırlar silinip baştan yazılıyor.
   Sunucu bu modda hiç açılmıyor.

### ADR-0034'te ne değişti, ne değişmedi

**Değişmedi:** Kullanıcının yazdığı metin Go'da ve JavaScript'te
küçültülmez. `strings.ToLower` yalnız ASCII sabitlerde serbesttir.
`strings.EqualFold` yalnız bir tarafı ASCII sabit olan karşılaştırmada
kullanılır. Etiket adında harf büyüklüğü ayrımdır. Sıralama
`localeCompare(a, b, "tr")` ile yapılır.

**Değişti:** ADR-0034'ün 2. maddesi "veritabanındaki karşılaştırma
collation ile yapılır" diyordu. Arama yolunda bu madde geçerli değil:
`$text` collation'ı yok sayıyor, katlama `default_language: "turkish"`
ayarından geliyor. Eşitlik karşılaştırmalarında (konu başlığı adı
tekilliği gibi) collation yürürlükte kalıyor.

Her yeni karşılaştırma bu tabloya bakar:

```
kullanici metni, esitlik          ->  collation {locale:"tr", strength:2}
kullanici metni, ARAMA            ->  metin dizini, default_language turkish
kullanici metni, Go/JS icinde     ->  KATLAMA YOK
ASCII sabit, Go icinde            ->  strings.EqualFold
ayar / protokol / log / CSS       ->  ToLower / toLowerCase serbest
siralama                          ->  collation ya da localeCompare(.., "tr")
```

## Neden diğerleri değil

### Collation'lı regex ile aramak

İlk akla gelen yol: aranan sözü `$regex` ile sormak ve collation'ı
ADR-0034'ün dediği gibi vermek. Ölçüldü, çalışmıyor — regex de
collation'ı yok sayıyor. `/i` seçeneği Türkçe'ye duyarsız: `/ışık/i`
sorgusu "Işık" yazan kaydı bulmuyor.

Regex'in bir faydası vardı ve onu kaybediyoruz: kelime ortası arama.
`/stanbul/` sorgusu "İstanbul"u buluyor, metin dizini bulmuyor. Bedeli
kabul edildi; karşılığında doğru harf katlaması alındı. Yanlış
katlamayla çalışan bir arama, yarım çalışan bir aramadan kötüdür.

### Joker metin dizini (`$**`)

MongoDB'ye "bu koleksiyondaki BÜTÜN metin alanlarını, kaç kat derinde
olursa olsun dizine al" denebiliyor. Ölçüldü: gövdenin içindeki iç içe
metni gerçekten görüyor, yani düz metin saklamadan arama yapılabilirdi.

Elenme sebebi: dizin **her dizeyi** alıyor ve dışlama yolu yok. Statü
değerleri, renk kodları, bağlantı adresleri de dizine giriyor. "okundu"
diye arayan kullanıcı, statüsü okundu olan bütün notları sonuç olarak
görürdü.

### Düz metni notun içinde bir alan olarak tutmak

Daha basit görünüyordu ve ilk plan buydu: not kaydına bir `search`
alanı eklemek, gövdeyle aynı güncellemede yazmak. Ayrı koleksiyonun
getirdiği "iki yazma tek işlem değil" sorunu hiç doğmazdı.

Elenme sebebi yukarıdaki 3. olgu: `$text` alana sınırlanamıyor. Notun
içinde üç ayrı alan olsa bile arama üçünde birden arardı ve "başlıkta mı
gövdede mi bulundu" ayrılamazdı. Dört kapsam tek kapsama çökerdi.

Yan fayda olarak: ayrı koleksiyonda not kaydı büyümüyor, dolayısıyla not
okuma yolu hiç etkilenmiyor.

### Go tarafında katlayıp katlanmış metni saklamak

`golang.org/x/text/cases` ile Türkçe'ye duyarlı küçültme yapıp sonucu
saklamak, sonra sorguyu da aynı fonksiyondan geçirmek. Tek uygulama
olurdu, çünkü veritabanı hiç katlama yapmazdı.

Elenme sebebi ADR-0034'ün aynı gerekçesi: Türkçe katlamanın
uygulamasını kendi kodumuza almak, bakılması gereken ikinci bir harf
tablosu doğurur. Dahası saklanan metin katlanmış hâlde olurdu ve sonuç
parçasını ondan kesmek kullanıcıya küçük harfe çevrilmiş bir cümle
göstermek demekti — ya da üçüncü bir kopya saklamak.

## Sonuçlar

**İyi yönü**

- Türkçe harf katlamasının tek bir uygulaması var ve o bizim kodumuzda
  değil. Büyük harfle yazılan sorgu çalışıyor, şapka ve noktalar
  yazılmadan da eşleşiyor.
- Kayıt sahipliğini unutan arama sorgusu **hata veriyor**, sessizce
  başkasının notunu döndürmüyor. Bu, kuralın kod incelemesine değil
  veritabanına bağlandığı ilk yer.
- Dört kapsam gerçekten ayrı: "yalnız gövdelerde ara" demek mümkün.
- Not kaydı büyümüyor; not açma yolu aramadan hiç etkilenmiyor.
- Arama bütün notları okumuyor, dizinden okuyor. Sorgu planında
  `TEXT_MATCH` ve `IXSCAN` var, `COLLSCAN` yok.

**Bedeli**

- Aranabilir metin ikinci bir kopya. En uzun notta ~200 KB; tek
  kullanıcılı bir defter için önemsiz.
- İki yazma tek işlem değil. Gövde kaydedilip satır yazılamazsa satır
  eskide kalıyor. Oto-kayıt bir sonraki geçişte onarıyor; onarmazsa
  komut var.
- Her gövde kaydında bir fazladan küçük yazma. Ölçüldü: aynı testler
  satır yazma açıkken 4,76 saniye, kapalıyken 5,33 saniye — fark
  gürültünün içinde.
- Bu koleksiyonda başka bir metin dizini kurulamaz. İhtiyaç doğması
  beklenmiyor; koleksiyonun tek işi arama.

**Bilinen sınırlar**

Üçü de kullanıcıya görünür ve üçü de teste yazıldı; biri bir gün
düzeltilirse ilgili test kırmızıya düşüyor ve kararın bilinçli
değiştiğini gösteriyor.

- **`"isik"` yazan `"ışık"`ı bulamıyor.** Türkçe açısından doğru
  davranış — `isik` başka bir kelime — ama Türkçe klavyesi olmayan
  kullanıcıyı zorluyor.
- **Kelime ortası aranamıyor.** `"mim"` sorgusu `"mimari"`yi
  bulmuyor. Çare, sonuç boşsa parça aramaya düşmek olabilir; bu
  aşamada yapılmadı.
- **Sonuç parçasında eşleşen kelime görünmeyebiliyor.** Parçayı
  kesmek için eşleşmenin metindeki YERİNİ bulmak gerekiyor ve o arama
  harf duyarlı — çünkü Go'da katlama yapılmıyor (3. kural). Kullanıcı
  `"IŞIK"` arayıp metinde `"Işık"` yazıyorsa not doğru bulunuyor
  (kararı veritabanı verdi) ama parça metnin başından kesiliyor.
  Sonucun doğruluğu etkilenmiyor, yalnız parçanın işe yararlığı.

  İstemcideki VURGU bundan etkilenmiyor: o dile duyarlı katlama
  kullanıyor (3. kural), yani söz parçanın içinde görünüyorsa
  vurgulanıyor. İki katman birbirini tamamlıyor — sunucu yeri
  şaşırabilir, istemci gördüğünü doğru boyar.

**Koda bırakılan**

- Kelime ortası arama bir gün gerekirse hangi yolla yapılacağı: sonuç
  boşsa regex'e düşmek mi, yoksa n-gram satırları mı. Bu ADR yalnız
  bugünkü aramanın kelime birimiyle çalıştığını bağlıyor.
- Sonuçların alaka sırası. Bugün MongoDB'nin kendi metin puanı
  kullanılıyor; kendi sıralamamızı yazmak gerekirse ayrı bir karar.
