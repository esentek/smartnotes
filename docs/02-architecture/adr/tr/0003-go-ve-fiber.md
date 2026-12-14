# ADR-0003 — Go ve Fiber v3

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0007](0007-inbound-port-ve-serve.md)

## Bağlam

Arka uç dili Go olarak sürdürülüyor; ilk sürüm de Go ile yazıldı ve dil
değiştirmeyi gerektiren bir sorun çıkmadı.

Web çerçevesi tarafı açık. İlk sürüm standart kütüphanenin `net/http`'ini ve Go
1.22 ile gelen desen eşlemeli `ServeMux`'ı kullandı. Çalışıyor, ama jenerik
handler kalıbının ihtiyaç duyduğu şey orada yok: isteği gövde, sorgu dizisi, yol
parametresi ve başlıktan tek seferde bir struct'a bağlama (**binding**).

Referans aldığımız iki öğretici proje (DDD01, DDD02) Fiber kullanıyor ve
ikisi de v3'ü kullanıyor.

## Karar

**Dil: Go.** Üçüncü parti bağımlılık en az tutulur; standart kütüphane bir iş
için doğru araçsa orada kalınır.

**Web çerçevesi: Fiber v3** (`github.com/gofiber/fiber/v3`).

Gerekçe tek bir yetenekte toplanıyor: `c.Bind()` zinciri.

```go
c.Bind().Body(&req)     // JSON gövde   -> req
c.Bind().Query(&req)    // ?x=1         -> req
c.Bind().URI(&req)      // /notes/:id   -> req
c.Bind().Header(&req)   // Authorization -> req
```

Dört kaynak, tek hedef struct, dört satır. `Serve[I,O]` jenerik adaptörü tam
buna dayanıyor ([ADR-0007](0007-inbound-port-ve-serve.md)); binding olmadan her
uç için elle alan okumak gerekir ve jenerik kalıbın anlamı kalmaz.

**Bind sırası en genelden en özele:** gövde → sorgu → yol → başlık. Aynı alan iki
kaynaktan gelirse sonraki kazanır; yol parametresi gövdeyi ezer, çünkü adresin
kendisi en bağlayıcı olanıdır.

Fiber'ın kullanıldığı tek yer `pkg/httpserver/` ve modüllerin `api/` katmanıdır.
`application/` ve `domain/` Fiber'ı import etmez ve bu import testiyle zorlanır
([ADR-0005](0005-katmanlar.md)).

## Neden diğerleri değil

### Standart kütüphane `net/http` + `ServeMux`

İlk sürümün yaptığı. Bağımlılık sıfır, Go 1.22 sonrası yönlendirme yeterli.

Elenme sebebi binding: `ServeMux` gövdeyi çözmez, sorgu dizisini struct'a
yazmaz, yol parametresini `r.PathValue("id")` ile tek tek verir. Jenerik
`Serve[I,O]` yazmak için bu üç işi elle yapan bir yansıma (reflection) katmanı
yazmak gerekir — yani Fiber'ın `Bind`'ını yeniden yazmak.

### Fiber v2

FullEntegre'nin kullandığı sürüm, daha olgun, örnek ve belge daha bol.

v2'de binding üç ayrı çağrı: `BodyParser`, `QueryParser`, `ParamsParser`. İş
görüyor ama başlık okuma ayrı, hata davranışı tutarsız ve v2 artık yeni özellik
almıyor.

Asıl gerekçe pratik: referans aldığımız iki öğretici proje v3 kullanıyor. Aynı
API'yi görmek öğrenmeyi kolaylaştırıyor. FullEntegre'nin v2 kodu birebir
kopyalanamayacak, ama kopyalanması da hedef değil — kalıp kopyalanıyor, kod
değil.

### Gin, Echo, Chi

Üçü de olgun ve yaygın. Gin ve Echo binding sunuyor, Chi `net/http` uyumlu kalıyor.

Elenme sebebi: hiçbiri Fiber'ın sunmadığı bir şey vermiyor ve ikisi de
referans projelerde yok. Çerçeve seçimi bu projede bir öğrenme tercihi; aynı
kalıbı öğrendiğin kaynakla aynı araçta görmek değerli.

### GraphQL

Tek bir esnek uç. İç içe ağaç ve etiket sorguları için uygun görünüyor.

Elenme sebebi: istemci tek ve sorguları sabit. GraphQL'in çözdüğü problem
(birçok istemcinin farklı veri ihtiyacı) burada yok. Buna karşılık şema, çözücü
katmanı ve N+1 sorgu riski geliyor.

## Sonuçlar

**İyi yönü**

- `Serve[I,O]` tek yerde yazılıyor ve her uç tek satırla bağlanıyor.
- Yol parametresi, gövde ve başlık aynı istek struct'ında toplanıyor; handler
  HTTP'nin hiçbir detayını görmüyor.
- Fiber'ın middleware zinciri hazır. Kullanılan iki tanesi:
  `recover.New()` bir handler panikleyince süreci ayakta tutuyor
  ([ADR-0016](0016-yasam-dongusu.md)), `securityHeaders()` ise bu projenin
  kendi yazdığı middleware ([ADR-0038](0038-guvenlik-basliklari-ve-tarama.md)).
  ADR'nin saydığı diğer ikisi kullanılmadı: istek kimliği eklenmedi
  ([ADR-0018](0018-log.md)), CORS'a ise gerek kalmadı — istemci ile API aynı
  kökenden sunuluyor ([ADR-0028](0028-derleme-ve-calistirma.md)).

**Bedeli**

- Fiber v3 görece yeni; örnek ve StackOverflow cevabı v2 kadar bol değil.
- Fiber `net/http` arayüzlerini birebir kullanmıyor (`fiber.Ctx`, `*http.Request`
  değil). `net/http` ekosistemindeki bir middleware'i takmak için `adaptor`
  köprüsü gerekiyor.
- Çerçeve değişirse `pkg/httpserver/` ve bütün `api/server.go` dosyaları
  etkilenir. Yalnız o iki yer etkilenir; bedel sınırlı.

**Koda bırakılan**

- İstek başına zaman aşımı `Serve` içinde mi yoksa middleware olarak mı
  uygulanacak. DDD02 `Serve` içinde yapıyor; middleware daha temiz olabilir.
  Kod yazılırken karara bağlanacak.
