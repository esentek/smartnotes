# ADR-0015 — Doğrulama yerleşimi

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0009](0009-domain-modeli.md), [ADR-0014](0014-hata-yonetimi.md)

## Bağlam

Doğrulama iki farklı şeyi birden anlatıyor ve karıştırıldığında ya iki kez
yazılıyor ya hiç yazılmıyor:

```
  BİÇİM     "e-posta alanı boş değil, @ içeriyor, 200 karakterden kısa"
            isteğin şekliyle ilgili

  İŞ KURALI "statü dört değerden biri olmalı"
            "açıklama aralığı gövdenin dışına taşamaz"
            "üst üste binen iki seçim kabul edilmez"
            alanın anlamıyla ilgili
```

İlk sürümde ayrım yoktu; ikisi de `app/services.go` içinde karışık duruyordu ve
bazı yollarda atlanıyordu.

## Karar

**Biçim doğrulaması `api/` katmanının istek tipinde yapılır**, etiketle:

```go
type CreateHeadingRequest struct {
    Name     string `json:"name"     validate:"required,max=200"`
    ParentID string `json:"parentId" validate:"omitempty,len=32"`
}
```

Araç: `github.com/go-playground/validator`. Çalıştığı yer `Serve[I,O]` içinde,
bind'dan hemen sonra, handler çağrılmadan önce
([ADR-0007](0007-inbound-port-ve-serve.md)). Hata `apperr.Invalid`'e çevrilir.

> **Kod bu maddeyi izlemedi.** `go-playground/validator` hiç kullanılmadı ve
> `go.mod`'a bağımlılık olarak bile girmedi. Hiçbir istek tipinde `validate:`
> etiketi yok:
>
> ```go
> // application/command/create_topic_handler.go — bugünkü hâli
> type CreateTopicRequest struct {
>     Name     string `json:"name"`
>     ParentID string `json:"parentId"`
> }
> ```
>
> Biçim doğrulaması **kayboldu değil, yer değiştirdi**: `domain/` içindeki
> `Validate*` fonksiyonlarına gitti ve orada iş kuralıyla aynı yerde duruyor
> (`ValidateName`, `ValidateTitle`, `ValidateBody`). Yani aşağıdaki üçlü
> tablonun ilk satırı pratikte ikinci satıra karıştı.
>
> Bunun bir kazancı oldu: `application/` hiçbir doğrulama kütüphanesine bağlı
> değil ve aşağıdaki "Koda bırakılan" maddesindeki katman sorunu hiç doğmadı.
> Bedeli de var: "alan boş mu" ile "bu alanın anlamı geçerli mi" aynı
> fonksiyonda duruyor, yani bu ADR'nin kesmek istediği tartışma kesilmedi.

**İş kuralı `domain/` içinde yapılır.** Tipin yapıcısı ya da metodu doğrular:

```go
func NewNote(...) (*Note, error)              // boş ad reddedilir
func (s ReadingStatus) Valid() bool            // dört değerden biri mi
func (n *Note) AddAnnotation(a Annotation) error  // çakışma reddedilir
```

> **Kodda bu üçü de serbest fonksiyon oldu, metot değil:**
>
> ```go
> func ValidateTitle(title string) (string, error)
> func ValidateStatus(s ReadingStatus) error
> func ValidateAnnotationMarks(d Document) error
> ```
>
> Gerekçesi [ADR-0009](0009-domain-modeli.md) içinde. Doğrulanan değerin
> **temizlenmiş hâlini geri döndürmeleri** eklenmiş bir davranış:
> `ValidateTitle` başlığın baştaki ve sondaki boşlukları alınmış hâlini
> veriyor, böylece handler "doğrula, sonra temizle" diye iki adım yazmıyor.

**Sahiplik doğrulaması `application/` katmanındadır** — depoya sormak gerekiyor,
saf hesap değil ([ADR-0012](0012-kayit-sahipligi.md)).

Üç yerin özeti:

| Nerede | Neyi | Örnek |
|---|---|---|
`api/` istek tipi | biçim | alan boş mu, uzunluk, e-posta şekli |
`domain/` | iş kuralı | statü geçerli mi, aralık çakışıyor mu |
`application/` | sahiplik ve sıra | bu dizin bu kullanıcının mı |

**Aynı kural iki yerde yazılmaz.** Biçim kuralı domain'de tekrar edilmez; iş
kuralı etikete gömülmez. Örnek: statünün dört değerden biri olması bir **iş
kuralıdır**, `validate:"oneof=..."` etiketiyle yazılmaz — yoksa dört değer iki
yerde listelenir ve biri değişince diğeri eskir.

**İstemci doğrulaması güvenlik sınırı değildir.** React tarafındaki kontroller
kullanıcı deneyimi içindir; sunucu her şeyi yeniden doğrular.

## Neden diğerleri değil

### Her şeyi etiketle yapmak

`validate:"required,oneof=to-read read ..."`. Tek yer, az kod.

Elenme sebebi: iş kuralı etikete sığmıyor. "Açıklama aralığı gövdenin dışına
taşamaz" bir alanın değerine değil **iki alanın ilişkisine** bakıyor. Sığanlar
sığdırılsa kural iki yere bölünür ve hangisi nerede olduğu belirsizleşir.

### Her şeyi domain'de yapmak

Etiket hiç kullanmamak, `NewX` yapıcılarında her şeyi kontrol etmek.

Elenme sebebi: biçim doğrulaması domain'e girerse `domain/` istek şeklini bilmek
zorunda kalıyor. "E-posta `@` içeriyor mu" bir iş kuralı değil; taşıma
katmanının işi.

### Ayrı bir doğrulama katmanı

`application/validation/` altında her istek için doğrulayıcı.

Elenme sebebi: üçüncü yer açmak. Zaten iki yer var ve ayrımı net; üçüncüsü
"hangisi nerede" sorusunu yeniden açar.

### Doğrulamayı MongoDB şema doğrulamasıyla yapmak

Veritabanı seviyesinde garanti. Elenme sebebi
[ADR-0009](0009-domain-modeli.md) içinde: kural kodda görünmez olur, test
edilemez, hata mesajı Türkçe olmaz.

## Sonuçlar

**İyi yönü**

- Biçim hatası handler'a hiç ulaşmıyor; handler geçerli bir istekle başlıyor.
- İş kuralı tek yerde ve veritabanından bağımsız test ediliyor.
- `Serve` doğrulamayı da üstlendiği için her uçta aynı davranış.

**Bedeli**

- İki yer var ve sınır bazen tartışmalı. Bu ADR'deki tablo o tartışmayı kesmek
  için.
- Etiketler istek tipinde durduğu için `api/` katmanı doğrulama kütüphanesine
  bağımlı.

**Koda bırakılan**

- İstek tiplerinin `api/` içinde mi `application/command|query` içinde mi
  duracağı. [ADR-0008](0008-use-case-yerlesimi.md) `<UseCase>Request`'i
  handler'ın yanında tutuyor; o durumda `validate` etiketi de orada olur ve
  `application/` doğrulama kütüphanesine bağımlı hâle gelir. İki seçenek var:
  etiketleri kabul etmek, ya da `api/` içinde ayrı bir DTO tutup dönüştürmek.
  Kod yazılırken karara bağlanacak — bu, katman kuralını etkileyen tek açık
  nokta.

  **Soru kendiliğinden kapandı.** Doğrulama kütüphanesi hiç kullanılmadığı için
  seçim yapmak gerekmedi: istek tipleri `application/command|query` içinde,
  handler'ın yanında duruyor ve yalnız `json:` / `uri:` / `query:` etiketleri
  taşıyorlar. Bunlar bir kütüphane bağımlılığı değil, Fiber'ın `Bind`'ının
  okuduğu alan adları ([ADR-0003](0003-go-ve-fiber.md)). `application/`
  katmanı doğrulama kütüphanesine bağlı değil ve `modules/arch_test.go` bunu
  ayrıca denetliyor.
