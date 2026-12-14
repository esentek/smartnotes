# ADR-0014 — Hata yönetimi

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0007](0007-inbound-port-ve-serve.md), [ADR-0018](0018-log.md)

## Bağlam

İlk sürümde hata yönetimi dağınıktı. İki somut sorun:

Birincisi **sentinel kötüye kullanımı**: başlık bulunamadığında `io.EOF`
dönülüyordu. `io.EOF` "akış bitti" demek; "aradığın şey yok" demek değil. Çağıran
taraf bu hatayı anlamak için standart kütüphanenin bir sabitini karşılaştırmak
zorunda kalıyordu.

İkincisi **HTTP kodu eşlemesinin dağılması**: her handler kendi `writeErr`
çağrısını yapıyor ve hangi hatanın hangi koda döneceği yirmi yedi yerde ayrı
ayrı yazılı.

## Karar

**Tek hata tipi: `pkg/apperr`.**

```go
type Kind int

const (
    KindUnknown Kind = iota
    KindInvalid        // 400  istek yanlış
    KindUnauthorized   // 401  kimlik yok ya da geçersiz
    KindForbidden      // 403  kimlik var, yetki yok
    KindNotFound       // 404  yok (ya da sahibi değilsin)
    KindConflict       // 409  mevcut durumla çelişiyor
    KindUnavailable    // 503  istek doğru, sunucu şu an yapamıyor
)

type Error struct {
    Kind    Kind
    Code    string   // "note.not_found" — makine okur
    Message string   // "Not bulunamadı"  — kullanıcı okur
    err     error    // sarılan hata
}
```

Yedinci tür `KindUnavailable` sonradan eklendi ve `KindUnknown`'dan ayrı
duruyor: resim deposu kapalıyken yükleme ucunun döndüğü hata beklenmeyen bir
hata değil, bilinen bir durum ([ADR-0033](0033-resim-deposu.md)). Aynı türe
düşseydi log'a yığılır ve gerçek 500'leri gizlerdi.

**`Kind` HTTP koduna çevrilir, tek yerde:** `pkg/httpserver.WriteError`
([ADR-0007](0007-inbound-port-ve-serve.md)) içindeki `kindToHTTP`. Handler HTTP
kodu bilmez.

**`Code` ile `Message` ayrıdır.** `Code` sabit ve İngilizce — istemci ona göre
davranır. `Message` Türkçe ve kullanıcıya gösterilir
([ADR-0024](0024-kod-ve-belge-dili.md)).

**Yanıt gövdesi her hatada aynı şekildedir:**

```json
{ "code": "note.not_found", "message": "Not bulunamadı" }
```

**İki yol vardır ve ayrımı bilinçlidir:**

```
  BEKLENEN hata (apperr.Kind'ı olan)
    -> doğrudan yazılır, log'a bir şey yazılmaz
       kullanıcı yanlış veri girdiğinde log kirletmenin anlamı yok

  BEKLENMEYEN hata (zincirde apperr yok)
    -> yazılmaz, Fiber'a GERİ DÖNDÜRÜLÜR
       merkezi hata yakalayıcı devreye girer, yolu ve yöntemiyle log'a yazar,
       istemciye tek tip 500 döner
```

İkinci yol önemli: burada yanıt yazılsaydı o log hiç oluşmazdı ve 500'ler
sessizce kaybolurdu.

**Standart kütüphane hatası sentinel olarak kullanılmaz.** `io.EOF`,
`sql.ErrNoRows`, `mongo.ErrNoDocuments` dışa taşınmaz; `infrastructure/`
katmanında `apperr.NotFound(...)`'a çevrilir.

**Hata sarılır, yutulmaz.** `fmt.Errorf("... : %w", err)` ile zincir korunur;
`errors.Is` ve `errors.As` çalışır.

**Domain hataları `domain/errors.go` içinde durur** ve `apperr` import etmez —
`domain/` hiçbir şey import etmiyor ([ADR-0005](0005-katmanlar.md)). Çeviri
`application/` katmanında yapılır.

> **Ayrı bir `errors.go` yazılmadı; ilke korundu.** Domain hataları ait
> oldukları kuralın yanında, aynı dosyanın `var` bloğunda duruyor:
> `annotation.go` içinde `ErrAnnotationOverlap`, `ErrAnnotationSplit`,
> `ErrTurnEmpty`...; `user.go` içinde `ErrEmailInvalid`, `ErrPasswordTooShort`.
> Sebep [ADR-0009](0009-domain-modeli.md)'un kuralıyla aynı: kural verinin
> yanında durur, hata da kuralın yanında.
>
> Çeviri gerçekten `application/errors.go` içinde, `FromDomainError` adlı tek
> bir fonksiyonda ve `errors.Is` ile yapılıyor:
>
> ```go
> func FromDomainError(err error) error {
>     switch {
>     case errors.Is(err, domain.ErrNameEmpty):
>         return ErrNameInvalid("Başlık adı boş olamaz.")
>     case errors.Is(err, domain.ErrDepthExceeded):
>         return ErrDepthExceeded()
>     default:
>         return err   // tanınmayan hata OLDUĞU GİBİ geçiyor
>     }
> }
> ```
>
> Son satır önemli: tanınmayan bir domain hatası `apperr`'e çevrilmediği için
> `KindUnknown` kalıyor, yani 500 dönüyor ve log'a düşüyor. Sessizce 400'e
> çevrilseydi yeni bir domain kuralı eklendiğinde kullanıcı anlamsız bir
> "istek yanlış" mesajı görür, geliştirici de hiçbir şey görmezdi.

## Neden diğerleri değil

### Düz `errors.New` ve metin karşılaştırma

`if err.Error() == "not found"`. Elenme sebebi: metin değişince sessizce bozulur.

### Her katmanda kendi hata tipi

`domain.Error`, `application.Error`, `api.Error` ve aralarında çevirici.
Elenme sebebi: üç tip, iki çevirici, hiçbir kazanç. `domain/errors.go` zaten
ayrı durmak zorunda; üçüncü bir katman eklemek gereksiz.

### HTTP kodunu doğrudan handler'da döndürmek

`return fiber.NewError(404, "...")`. Kısa ve doğrudan.

Elenme sebebi: `application/` katmanı Fiber'ı import etmek zorunda kalır ve
katman kuralı kırılır ([ADR-0005](0005-katmanlar.md)). Ayrıca handler HTTP
bilmemeli — aynı use case yarın bir CLI'dan çağrılabilir.

### Panik kullanmak

`panic(apperr.NotFound(...))` ve middleware'de yakalamak. Go'da deyim dışı; akış
kontrolü için panik kullanılmaz.

## Sonuçlar

**İyi yönü**

- Hangi hatanın hangi HTTP koduna döndüğü tek yerde yazılı.
- İstemci `code` alanına göre davranabiliyor; metne bakmıyor.
- Beklenmeyen hatalar log'a düşüyor, beklenenler düşmüyor — log sinyal taşıyor.
- `domain/` hâlâ hiçbir şey import etmiyor.

**Bedeli**

- Her hata noktasında `Kind` ve `Code` seçmek gerekiyor; `Code` dizgeleri bir
  yerde listelenmezse tutarsızlaşabilir.
- `infrastructure/` katmanında sürücü hatalarını çevirmek fazladan kod.
- `domain` hatalarının `application`'da çevrilmesi bir eşleme tablosu demek.

**Koda bırakılan**

- `Code` dizgelerinin sabit olarak tanımlanıp tanımlanmayacağı. Sabit tutarlılık
  verir, dizge esneklik. Kod yazılırken karara bağlanacak.

  **Kod üçüncü bir yol buldu — sabit yerine yapıcı fonksiyon.** `Code` dizgesi
  ayrı bir `const` olarak tanımlanmadı; onun yerine her hata için
  `application/errors.go` içinde adı olan bir fonksiyon var ve dizge o
  fonksiyonun içinde tek bir yerde geçiyor:

  ```go
  func ErrTopicNotFound() error {
      return apperr.NotFound("topic.not_found", "Konu başlığı bulunamadı.")
  }
  ```

  Sabitin verdiği tutarlılık böyle sağlanıyor — handler dizgeyi hiç yazmıyor,
  fonksiyonu çağırıyor — ama ayrıca mesaj ve tür de tek yere bağlanıyor. Sabit
  tanımlansaydı dizge bir yerde, mesaj başka yerde dururdu.
