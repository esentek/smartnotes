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
  heading.go        Heading tipi + dizin kuralları
  note.go           Note tipi + not kuralları
  annotation.go     Annotation, Turn + aralık ve hizalama kuralları
  status.go         ReadingStatus + geçerli değerler
  skill_form.go     skill çıktısı ayrıştırıcı (saf fonksiyon)
  tag.go            Tag + ad normalleştirme
  errors.go         domain hataları
```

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
