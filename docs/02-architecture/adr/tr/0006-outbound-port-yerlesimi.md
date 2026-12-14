# ADR-0006 — Outbound port yerleşimi ve adlandırma

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0007](0007-inbound-port-ve-serve.md), [ADR-0023](0023-dosya-basligi-kurali.md)

## Bağlam

Hexagonal architecture iki tür port tanımlar:

```
  INBOUND PORT    uygulamaya giriş arayüzü — dış dünya onu çağırır
  OUTBOUND PORT   uygulamanın dışarıya ihtiyaç duyduğu arayüz —
                  uygulama onu çağırır, altyapı karşılar
```

Bu ADR ikincisini düzenliyor; ilki [ADR-0007](0007-inbound-port-ve-serve.md)
içinde.

İki soru var. Birincisi arayüzün hangi katmanda duracağı: klasik DDD kaynakları
`domain/`'i işaret ediyor, katmanlı mimari kaynakları `application/`'ı. İlk
sürüm `domain/ports.go` ile başladı, 0.2.1'de `app/ports.go`'ya taşıdı.

İkincisi adlandırma. Kullanıcı açıkça şunu istedi: dosya adı `ports.go` gibi
doğrudan hexagonal terimi taşımasın, `repository` kavramı kullanılsın.

## Karar

**Outbound port `application/` içinde durur.**

Gerekçe Go'nun deyimi: **arayüz onu kullanan tarafta tanımlanır.**
`application/` repository'ye ihtiyaç duyuyor, dolayısıyla arayüzü o tanımlıyor.
`infrastructure/` arayüzü import etmeden, yalnız metot imzalarını karşılayarak
uyuyor.

**Dosya adı varlık başına `<entity>_repository.go`'dur.** `port.go`,
`ports.go`, `interfaces.go` yazılmaz.

```
modules/notes/internal/application/
  topic_repository.go        type TopicRepository interface { ... }
  note_repository.go         type NoteRepository interface { ... }
  section_repository.go      type SectionRepository interface { ... }
  file_repository.go         type FileRepository interface { ... }

modules/identity/internal/application/
  user_repository.go         type UserRepository interface { ... }
  session_repository.go      type SessionRepository interface { ... }
  verification_repository.go type VerificationRepository interface { ... }
```

**Tek dev `Repository` arayüzü yazılmaz.** Varlık başına ayrı arayüz —
SOLID'in arayüz ayrımı ilkesi (I). Bir handler yalnızca ihtiyaç duyduğu arayüzü
alır:

```go
type CreateTopicHandler struct {
    topics TopicRepository     // not deposuna ihtiyacı yok, almıyor
}
```

**Hexagonal terimleri yorumda yaşar.** Dosyanın başındaki `ROL` satırı o dosyanın
hexagonal eşlemesini söyler ([ADR-0023](0023-dosya-basligi-kurali.md)):

```go
// ROL:     OUTBOUND PORT
//          notes modülünün infrastructure'dan beklediği not deposu
//          sözleşmesi. Handler'lar yalnız bu arayüzü çağırır.
// KALIP:   Repository (DDD) + Strategy (GoF)

package application
```

**`domain/` arayüzsüz kalır.** Hiçbir arayüz tanımlamaz, hiçbir arayüz import
etmez.

**Veritabanı olmayan outbound port'lar da aynı kuralı izler** ve adı işine göre
olur, `...Repository` değil.

Bu ADR yazıldığında böyle bir port yoktu ve örnek olarak `application/clock.go`
içinde bir `Clock` arayüzü varsayılmıştı. Bugün o dosya gerçekten var, yanına
dokuz tane daha geldi:

| Port | Nerede | Ne soyutluyor |
|---|---|---|
`Clock` | `identity/application/clock.go` | şimdiki zaman — testte sabitleniyor |
`PasswordHasher` | `identity/application/password_hasher.go` | bcrypt |
`TokenIssuer` | `identity/application/token_issuer.go` | JWT üretme ve doğrulama |
`VerificationSender` | `identity/application/verification_sender.go` | posta gönderimi (ADR-0037) |
`NoteCounter` | `notes/application/note_counter.go` | statüye göre sayım |
`DeskSummaryReader` | `notes/application/desk_summary.go` | masa özeti tek sorguda |
`SearchIndex` | `notes/application/search.go` | arama satırı yazma ve sorgulama |
`TagIndex` | `notes/application/tag_index.go` | etiket toplama |
`SectionAnnotations` | `notes/application/section_repository.go` | bölüm açıklaması yazma |
`FileStore` | `notes/application/file_repository.go` | diskteki resim dosyası (ADR-0033) |

Hiçbirinin adında `Repository` geçmiyor, çünkü hiçbiri bir varlık deposu değil.
Toplam on yedi outbound port var; yedisi depo, onu değil.

## Neden diğerleri değil

### Arayüzü `domain/` içinde tutmak

Klasik DDD yerleşimi; ilk sürümün yaptığı ve 0.2.1'de geri alınan.

Kavramsal sorun: `domain/` kalıcılığın var olduğunu bilmek zorunda kalıyor.
`Save`, `FindByID` gibi isimler bir depolama kavramı taşıyor ve iş kuralı
depolamayı bilmemeli.

Pratik sorun daha belirleyici: `domain/` hiçbir şey import etmiyor
([ADR-0005](0005-katmanlar.md)). Arayüz orada durursa `context.Context`
parametresi domain'e giriyor. Ayrıca sayfalama, sıralama ve filtre parametreleri
repository imzasına girdiğinde bunlar da domain'e sızıyor — hiçbiri iş kuralı
değil.

### Ayrı `ports/` paketi

Bütün arayüzlerin tek klasörde toplanması. Bulunması kolay.

İki sebeple elendi. Birincisi: onları kullanan koddan ayrı duruyor; bir use
case'i okumak için iki klasör arasında gidip gelmek gerekiyor. İkincisi: klasör
adı mimari terimi taşıyor ve bu projede klasör adları alan terimleri taşıyor
([ADR-0005](0005-katmanlar.md)).

### Tek `port.go` dosyası (FullEntegre'nin yaptığı)

Modülün bütün outbound port'larını tek dosyada toplamak. FullEntegre böyle
yapıyor ve orada çalışıyor, çünkü modül başına genelde bir ana varlık var.

Bu projede elendi, iki sebeple. Birincisi kullanıcının açık isteği: dosya adı
hexagonal terimi taşımasın. İkincisi `notes` modülünün dört deposu ve altı
depo olmayan port'u var; tek dosyada toplanırsa hangi handler hangisine ihtiyaç
duyuyor okunmaz hâle gelir.

### Tek büyük `Repository` arayüzü

Bütün defter işlemlerini tek arayüzde toplamak. İlk sürüme yakın hâli: yedi ayrı
arayüz vardı ama hepsi tek `Services` struct'ına enjekte ediliyordu, dolayısıyla
her use case hepsini görüyordu.

Elenme sebebi arayüz ayrımı ilkesi: `create_topic_handler.go`'nun resim
deposunu görmesi için hiçbir sebep yok. Gördüğünde testinde onu da sahtelemek
zorunda kalıyor.

## Sonuçlar

**İyi yönü**

- Arayüz onu kullanan dosyanın yanında; use case'i okumak için tek klasör
  yeterli.
- `infrastructure/` arayüzü hiç import etmiyor. Sonucu: `application/` tek başına
  derleniyor ve test edilebiliyor; adapter değişse ya da silinse `application/`
  dosyalarına dokunulmuyor.
- Her handler'ın bağımlılığı yapıcısında görünüyor; testinde yalnız onu
  sahtelemek gerekiyor.
- Dosya adı ne olduğunu söylüyor: `note_repository.go` açıldığında ne bulunacağı
  belli.

**Bedeli**

- MongoDB'de açıklama notun dokümanına gömülü olduğu için
  ([ADR-0011](0011-dokuman-sinirlari.md)) ayrı bir `AnnotationRepository`
  yok; açıklama işlemleri `NoteRepository`'ye biniyor ve o arayüz büyüyor.
  Bu ADR yazıldığında on iki metot bekleniyordu; **bugün on dokuz metot var**
  (`TopicRepository` sekiz, `SectionRepository` on bir ile karşılaştırılabilir).
  Arayüz ayrımı ilkesiyle gerilim var ve bilinçli olarak doküman sınırı tercih
  edildi: veri tutarlılığı arayüz zarafetinden önce gelir.
- Varlık başına dosya, modül başına üç-beş küçük dosya demek.

**Koda bırakılan**

- `NoteRepository` on iki metodu aşarsa okuma ve yazma arayüzlerine bölünmesi
  düşünülecek (`NoteReader` / `NoteWriter`). Şimdiden bölmek erken; sınır kod
  yazılırken görülecek.

  **Sınır aşıldı, bölünme yapılmadı.** Arayüz on dokuz metoda çıktı ve hâlâ
  tek parça. Bölünmemesinin sebebi kodda görünüyor: komut handler'larının çoğu
  hem okuyup hem yazıyor — sahipliği doğrulamak için okuyor, sonra yazıyor
  (`move_note_handler.go`, `update_body_handler.go`). İkiye bölünse o
  handler'lar iki arayüzü birden alırdı ve arayüz ayrımı ilkesi kâğıt üstünde
  sağlanıp pratikte sağlanmazdı. **Bu madde hâlâ açık:** bölünme ertelendi,
  reddedilmedi.
