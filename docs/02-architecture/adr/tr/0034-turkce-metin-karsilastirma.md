# ADR-0034 — Türkçe metin karşılaştırma: katlama veritabanında yapılır

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-11
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0005](0005-katmanlar.md) ·
  [ADR-0010](0010-veritabani.md) ·
  [ADR-0015](0015-dogrulama-yerlesimi.md) ·
  [ADR-0024](0024-kod-ve-belge-dili.md)

> **2. madde aramada geçerli değil — [ADR-0035](0035-arama-karsilastirmasi.md).**
> "Veritabanındaki karşılaştırma collation ile yapılır" maddesi arama
> yolunu kapsamıyor: ölçüldü, `$text` ve `$regex` collation'ı sessizce
> yok sayıyor. Aramada katlama metin dizininin `default_language`
> ayarından geliyor. Eşitlik karşılaştırmalarında (konu başlığı adı
> tekilliği gibi) madde yürürlükte. Gövdeye dokunulmadı.
>
> "Koda bırakılan" başlığındaki açık soru — *aramanın gövde metnini
> hangi yoldan karşılaştıracağı* — ADR-0035 ile cevaplandı.

## Bağlam

Türkçede harf büyüklüğü diğer dillerden farklı çalışır. Dört harf iki
ayrı çift kurar:

```
  I  <->  ı        noktasiz
  İ  <->  i        noktali
```

Unicode'un dilden bağımsız varsayılanı bunu bilmez: `I` harfini `i`
yapar, `İ` harfini `i` + ayrı bir nokta işaretine böler. Go'nun
`strings.ToLower` ve `strings.EqualFold` fonksiyonları bu varsayılanı
uygular.

```
  strings.ToLower("MİMARİ")    ->  "mi̇mari̇"   ("mimari" DEGIL)
  strings.EqualFold("I", "ı")  ->  false       (Turkcede AYNI harf)
  strings.EqualFold("I", "i")  ->  true        (Turkcede FARKLI harf)
```

İkisi de sessizce yanlış cevap verir: hata vermez, log'a düşmez,
kullanıcıya yalnızca "aradığımı bulamadım" diye görünür.

Bu sorun bir kere gerçekten yaşandı. Konu başlığı adlarının tekilliği
`strings.ToLower` ile karşılaştırılıyordu ve `"MİMARİ"` ile `"mimari"`
ayrı adlar sayılıyordu — aynı üst başlık altında iki kere açılabiliyordu
(03-konu-agaci). Çözüm karşılaştırmayı veritabanına bırakmak oldu.

Bugün kodda **üç ayrı cevap** var ve hangisinin ne zaman doğru olduğu
hiçbir yerde yazılı değil:

| Nerede | Bugün ne yapıyor |
|---|---|
Konu başlığı adı tekilliği | MongoDB collation, `locale: "tr"` |
Kaynak linkinin şeması (`https://`) | `strings.EqualFold` |
Etiket adı | hiç katlanmıyor — harf büyüklüğü ayrım |
E-posta | `strings.ToLower` |

Üçü de kendi yerinde doğru ama kural yazılı olmadığı için bir sonraki
karşılaştırmayı yazan kişi hangisini seçeceğini bilmiyor. **Arama (09)**
tam da bu soruyu yeniden soracak ve orada yanlış seçim, kullanıcının
yazdığı kelimeyi bulamaması demek.

## Karar

**Kullanıcının yazdığı metinde harf büyüklüğünü yok sayan karşılaştırma
VERİTABANINA yaptırılır.** Go tarafında kullanıcı metni küçültülmez.

Dört kural:

1. **`strings.ToLower` ve `strings.ToUpper`, kullanıcının yazdığı metne
   UYGULANMAZ.** Ayar değerleri, log seviyeleri, protokol dizeleri gibi
   ASCII sabitlerde serbesttir — oralarda kullanıcı metni yoktur.

   **Bu kural bugün birebir tutuyor.** Üretim kodunda `ToLower` geçen
   dokuz yer var ve hepsi kurala uyuyor: altısı yapılandırma ve log
   seviyesi çözümlemesi (`pkg/config`, `pkg/logger`), ikisi kuralı
   *anlatan* yorum satırı (`note.go`, `paste_parser.go` — "burada
   KULLANILMIYOR, çünkü..."), biri de aşağıda yazılı e-posta istisnası.
   Kullanıcının yazdığı başka hiçbir metne uygulanmıyor.

2. **Veritabanındaki karşılaştırma collation ile yapılır:**

   ```
   { locale: "tr", strength: 2 }
   ```

   `strength: 2` harf büyüklüğünü yok sayar, şapkalı harfleri ayrı
   tutar: `"Mimari"` ile `"MİMARİ"` aynı, `"Mimari"` ile `"Mîmarî"`
   ayrı. Biri yazım tercihi, öteki farklı bir kelime.

   Collation **index üzerinde** tanımlanır, yalnız sorguda değil:
   tekillik sorgu kodunun değil index'in garantisidir.

   Kodda tek yerde ve adıyla duruyor
   (`infrastructure/topic_repository.go`):

   ```go
   const (
       nameCollationLocale   = "tr"
       nameCollationStrength = 2
   )
   ...
   SetUnique(true).
   SetName("user_parent_name_unique").
   SetCollation(&options.Collation{ ... })
   ```

3. **`strings.EqualFold` yalnız bir tarafı ASCII sabit olan
   karşılaştırmada kullanılır** — şema öneki, statü değeri, başlık adı
   gibi. İki tarafı da kullanıcı metni olan yerde kullanılmaz: Türkçe
   harflerde o da yanlış cevap verir.

4. **Etiket adında harf büyüklüğü AYRIMDIR.** `Aggregate` ile
   `aggregate` iki ayrı etikettir ve birleştirilmez. Birleştirmenin
   doğru yolu yoktur: `#DDD` kısaltmasıyla `#ddd` kelimesini aynı
   saymak, kullanıcının yazdığına karışmak olur. Yazım hatası doğduğu
   yerde engellenir — etiket yazarken var olanlar önerilir.

Kural **istemcide de geçerli.** JavaScript'in `toLowerCase()`
fonksiyonu aynı Unicode varsayılanını uyguluyor ve aynı yanlışı yapıyor;
kullanıcı metnine uygulanmaz. CSS rengi, piksel değeri gibi ASCII
protokol dizelerinde serbesttir.

**Sıralama bu kuralın dışında.** `localeCompare(a, b, "tr")` — Go'da
collation'ın karşılığı — her iki tarafta da doğru araçtır ve
kullanılması beklenir. Sıralama bir eşitlik kararı vermiyor, yalnız
sıra kuruyor.

Her yeni karşılaştırma bu tabloya bakar:

```
kullanici metni, veritabaninda   ->  collation {locale:"tr", strength:2}
kullanici metni, Go/JS icinde    ->  KATLAMA YOK, oldugu gibi karsilastir
ASCII sabit, Go icinde           ->  strings.EqualFold
ayar / protokol / log / CSS      ->  ToLower / toLowerCase serbest
siralama                         ->  collation ya da localeCompare(.., "tr")
```

## Neden diğerleri değil

### Elle Türkçe harf eşlemesi yazmak

`toLowerTr(s string) string` diye bir fonksiyon yazıp dört harfi elle
çevirmek ilk akla gelen çözüm. Bedeli: bakılması gereken ikinci bir
harf tablosu doğuyor ve onu **çağırmayı unutan her yer sessizce
bozuluyor**. Derleyici "burada katlama yapman gerekiyordu" demiyor.

Dahası iş yarım kalıyor: tekillik garantisi index'in, yani
veritabanının. Go'da doğru katlayıp veritabanına yanlış soru sormak
hiçbir şeyi çözmüyor.

### `golang.org/x/text/cases` ile dile duyarlı katlama

`cases.Lower(language.Turkish)` bu işi doğru yapar ve paket zaten
dolaylı bağımlılık olarak ağaçta duruyor — yani bedeli bir satır
`go.mod` bile değil.

Elenme sebebi bu değil: o zaman Türkçe katlamanın **iki ayrı
uygulaması** olur, biri Go'da biri MongoDB'de, ve ikisinin her sürümde
aynı cevabı vermesi gerekir. Aynı fikrin iki uygulaması, aralarındaki
fark bir gün ortaya çıkana kadar görünmeyen bir hata sınıfıdır.
Karşılaştırmanın yapıldığı tek yer veritabanı olduğu sürece tek
uygulama yetiyor.

### Her şeyi veritabanına sormak

Kural "bütün karşılaştırmalar veritabanında" olsaydı, `https://` önek
kontrolü için bile sorgu atmak gerekirdi. Doğrulama `domain` katmanında
yaşıyor ve orası veritabanını hiç görmüyor (ADR-0005). Kural bu yüzden
"kullanıcı metni" ile sınırlı.

### Etiketleri de katlayıp birleştirmek

Etiket sayısını azaltır ama yanlış birleştirmeler üretir ve bunlar geri
alınamaz: iki ayrı etiket tek ada düştüğünde hangi cümlenin hangisine
ait olduğu bilgisi gider. Öneri listesi aynı sorunu, kullanıcının
yazdığına hiç dokunmadan çözüyor.

## Sonuçlar

**İyi yönü**

- Yeni bir karşılaştırma yazarken sorulacak soru tek: *bu metni
  kullanıcı mı yazdı?* Cevap evetse katlama veritabanının işi.
- Türkçe katlamanın tek bir uygulaması var ve o bizim kodumuzda değil.
- Arama (09) tasarlanırken bu soru yeniden açılmıyor; kural hazır.

**Bedeli**

- Harf büyüklüğünü yok sayan her arama bir index gerektiriyor. Collation
  taşımayan bir index, collation'lı bir sorguda **kullanılmıyor** —
  sorgu çalışır ama koleksiyonu baştan sona tarar.
- Etiketlerde `Aggregate` ve `aggregate` ayrı kalmaya devam ediyor.
  Öneri listesi bunu azaltıyor, bitirmiyor.

**Bilinen istisna**

- E-posta `strings.ToLower` ile küçültülüyor
  (`identity/internal/domain/user.go`). Kural gereği bu bir kullanıcı
  metni, ama e-posta adresi pratikte ASCII'dir ve adresin alan adı
  kısmı zaten harf büyüklüğüne duyarsızdır. Türkçe harf taşıyan bir
  adres gelirse bozulur. Kayıtlı hesaplar bu hâlde saklandığı için
  bugün değiştirilmiyor; değiştirilirse var olan kayıtların da
  dönüştürülmesi gerekir.

**Koda bırakılan**

- Aramanın (09) gövde metnini hangi yoldan karşılaştıracağı — collation
  mı, metin index'i mi — o change'de karara bağlanacak. Bu ADR'nin
  bağladığı tek şey: kullanıcının aradığı kelime Go'da küçültülmez.
