# ADR-0009 — Domain modeli ve iş kuralının yeri

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0002](0002-mimari-yaklasim.md), [ADR-0005](0005-katmanlar.md), [ADR-0015](0015-dogrulama-yerlesimi.md)

## Bağlam

[ADR-0002](0002-mimari-yaklasim.md) "DDD-lite" dedi. Bu sınır yazılı olmazsa iki
yöne de kayar: ya domain boşalır ve bütün kural handler'lara dağılır (ilk
sürümün hâli), ya da kimse istemeden aggregate root tartışması başlar.

İlk sürümde `domain/model.go` yalnızca struct tanımları ve statü sabitlerini
taşıyordu; bütün kural `app/services.go` içindeydi. Bu **anemic model**: veri bir
yerde, davranış başka yerde.

## Karar

**`domain/` iş kurallarını taşır, yalnız veri taşımaz.** Kural verinin yanında
durur.

```
modules/notes/internal/domain/
  topic.go          Topic tipi + dizin kuralları: derinlik, döngü, taşıma
  note.go           Note tipi + başlık, gövde ve kaynak doğrulaması
  annotation.go     Annotation, Turn + aralık, hizalama ve etiket kuralları
  reading_status.go ReadingStatus + dört geçerli değer
  section.go        Section tipi + bölüm kuralları (ADR-0036)
  section_refs.go   bölümler arası referansın sayımı ve sökülmesi
  document.go       zengin metin ağacının beyaz listesi (ADR-0032)
  language_note.go  dil notu formu + satır kuralları
  paste_parser.go   yapıştırılan metni forma çeviren saf ayrıştırıcı
  source.go         not kaynağı (adres + başlık)
  search.go         arama satırı ve Türkçe karşılaştırma (ADR-0034, ADR-0035)
  file.go           resim dosyası kuralları: tür, boyut, ad (ADR-0033)

modules/identity/internal/domain/
  user.go           User + e-posta ve şifre kuralları
  session.go        Session + yenileme ailesi kuralları (ADR-0029)
  verification.go   doğrulama kodu + deneme sayısı (ADR-0030)
```

`errors.go` domain'de **yok**: hata tipleri `application/errors.go` içinde
duruyor, çünkü HTTP durum kodu eşlemesi taşıyorlar ve bu `domain/`'in
bilmemesi gereken bir şey ([ADR-0014](0014-hata-yonetimi.md)). Etiketin ayrı
dosyası da yok — etiket açıklamanın içinde yaşıyor
([ADR-0011](0011-dokuman-sinirlari.md)), kuralları `annotation.go`'da.

**Kural domain'de duruyorsa şu üçünden biridir:**

1. Bir tipin geçerli olup olmadığı. "Statü dört değerden biri olmalı",
   "dizin adı boş olamaz".
2. İki veri arasındaki değişmez ilişki. "Açıklama aralığı gövdenin dışına
   taşamaz", "iki açıklama üst üste binemez".
3. Veri üzerinde yapılan saf hesap. Gövde değişince açıklama aralıklarının
   yeniden hizalanması; skill çıktısının etiketlerden forma çevrilmesi.

**Kural `application/` handler'ında duruyorsa şu ikisinden biridir:**

1. Kaydın sahibi mi değil mi. Depoya sormak gerekiyor, saf hesap değil
   ([ADR-0012](0012-kayit-sahipligi.md)).
2. İş sırası. "Önce dizini oku, sahibi doğruysa notu yaz" — düzenleme kuralı,
   iş kuralı değil.

**Alınmayanlar, açıkça:**

| Alınmayan | Niçin yok |
|---|---|
Aggregate root | Tutarlılık sınırı doküman sınırıdır ([ADR-0011](0011-dokuman-sinirlari.md)); ayrıca ilan etmenin karşılığı yok |
Value object | `ReadingStatus` bir `string` türüdür, kendi tipinde doğrulama metodu vardır — yeterli. Ayrı tip hiyerarşisi kurulmaz |
Entity / value ayrımı | Yapılmaz. Her tip bir struct'tır |
Domain event | Dinleyici yok. İkinci bir modül olay beklemiyor |
Domain service | Kural ya tipin metodu olur ya handler'da durur. Üçüncü yer açılmaz |
Specification kalıbı | Filtre, repository metodunun parametresidir |
Factory | Yapıcı fonksiyon yeterli: `domain.NewNote(...)` |

**Yapıcı doğrular.** Geçersiz bir `Note` üretilemez:

```go
func NewNote(id, userID, headingID, title string) (*Note, error)
```

Doğrulama yapıcıda olduğu için, bir `Note` değeri eldeyse geçerli olduğu
bilinir. Alanlar dışa açık olabilir — ama değiştirilen alan yeniden doğrulanır.

**Veritabanından kurma ayrıdır.** Depodan okunan kayıt yapıcıdan geçmez; zaten
bir kez doğrulanmış. Bunun için ayrı bir kurucu kullanılır:

```go
func RestoreNote(...) *Note      // doğrulamaz, hata dönmez
```

Sebep: veritabanındaki eski bir kayıt bugünün kuralına uymayabilir ve okunamaz
hâle gelmesi veri kaybından kötüdür.

> **Kod bu iki maddeyi izlemedi.** `NewNote` ve `RestoreNote` yazılmadı.
> Doğrulama yapıcıda değil, **alan başına serbest fonksiyonlarda** duruyor ve
> handler onları sırayla çağırıyor:
>
> ```go
> // domain/note.go
> func ValidateTitle(title string) (string, error)
> func ValidateBody(body string) (string, error)
> func ValidateSourceURL(raw string) (string, error)
> func ValidateStatus(s ReadingStatus) error
> ```
>
> Sonucu: "elinde bir `Note` varsa geçerlidir" güvencesi **yok** — `Note{}`
> boş başlıkla da kurulabiliyor. Yerine geçen güvence şu: notu veritabanına
> yazan tek yol `NoteRepository` ve ona giden tek yol handler, handler da her
> alanı yazmadan önce doğruluyor. Zayıf ama çalışan bir sınır.
>
> `RestoreNote`'un çözdüğü sorun da farklı çözüldü: depo okuma yolunda hiç
> doğrulama çağrılmıyor, dolayısıyla eski kayıt zaten okunabiliyor.
>
> Bu bir karar değişikliği; yukarıdaki iki madde yürürlükten kalkmış sayılmaz,
> yalnız kodun onları izlemediği kayda geçiyor.

## Neden diğerleri değil

### Anemic model (ilk sürümün hâli)

`domain/` yalnız struct, kural `application/`'da. Yazması hızlı.

Elenme sebebi: aynı kural iki yerde tekrar ediyor ve ayrışıyor. İlk sürümde
statü doğrulaması `domain.ReadingStatus.Valid()` içinde var, ama `UpdateNote`
handler'ı bazı yollarda onu çağırmıyor.

### Tam DDD aggregate modeli

`Note` aggregate root, `Annotation` ve `Turn` içindeki entity'ler, alanlar kapalı,
her değişiklik root üzerinden.

Kısmen zaten böyle olacak çünkü doküman sınırı aynı yere çıkıyor
([ADR-0011](0011-dokuman-sinirlari.md)). Elenen şey terminoloji ve ritüel: alanları
kapatmak, her alan için getter yazmak, `PopEvents()` çağırmak. Karşılığı olmayan
emek.

### Kuralları veritabanı şemasına koymak

MongoDB'nin JSON Schema doğrulaması ile. Veritabanı seviyesinde garanti.

Elenme sebebi: kural kodda görünmez olur, test edilemez ve hata mesajı Türkçe
olmaz. Ayrıca MongoDB şema doğrulaması "üst üste binen aralık" gibi ilişkisel
kuralları ifade edemiyor.

## Sonuçlar

**İyi yönü**

- Kural tek yerde; handler onu çağırıyor, yeniden yazmıyor.
- `domain/` testleri hiçbir kurulum istemiyor — ne veritabanı, ne mock. İlk
  sürümün en değerli iki parçası (skill ayrıştırıcı ve hizalama mantığı) saf
  fonksiyon oldukları için doğrudan taşınabiliyor.
- Geçerli olmayan bir değer üretilemiyor; "bu `Note` doğru mu" sorusu
  sorulmuyor.

**Bedeli**

- Alan modeli zayıf olduğu için bazı kurallar handler'da duruyor ve sınır
  bazen tartışmalı. Bu ADR'deki üç-iki listesi o tartışmayı kesmek için var.
- `RestoreNote` ile `NewNote` ayrımı iki kurucu demek; biri yanlış kullanılırsa
  doğrulama atlanır.

**Koda bırakılan**

- `ReadingStatus` dışında tip güvenliği için ayrı tür tanımlanacak alan var mı
  (`HeadingID`, `NoteID` gibi). FullEntegre bunu yapıyor ve karıştırmayı
  engelliyor; bedeli her yerde dönüştürme. Kod yazılırken karara bağlanacak.

  **Kod şöyle bağladı — tanımlanmadı.** Bütün kimlikler düz `string`.
  `ReadingStatus` tek istisna olarak kaldı ve onun sebebi tip güvenliği değil,
  sabit kümesinin olması. Kimlikler için ayrı tür açılsaydı her depo
  çağrısında ve her BSON dönüştürmesinde `string(...)` yazmak gerekirdi;
  karşılığında engellenecek hata — not kimliğini dizin kimliği sanmak — sahiplik
  sorgusu zaten iki alanı birlikte kontrol ettiği için pratikte çıkmıyor
  ([ADR-0012](0012-kayit-sahipligi.md)).
