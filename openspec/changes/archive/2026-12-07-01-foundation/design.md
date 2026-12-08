# Design

## Context

Gerekçe `proposal.md` → Why. Kararlar
[docs/02-architecture/adr/tr/](../../../docs/02-architecture/adr/tr/README.md)
altında ve bağlayıcı; bu belge onları koda çevirirken verilen somut tercihleri
yazıyor.

Kısıtlar:

- Mevcut `backend/` (Go + PostgreSQL) ve `web/` (React) çalışıyor ve bu
  değişiklikte **dokunulmuyor**. Yeni ağaç yanlarında doğuyor.
- Sürüm kontrolü yok. Geri dönülecek nokta yok
  ([ADR-0028](../../../docs/02-architecture/adr/tr/0028-derleme-ve-calistirma.md)).
- Geliştirme Windows üzerinde; betikler PowerShell.
- MongoDB tek düğüm olarak çalışacak, dolayısıyla çoklu doküman transaction'ı
  yok ([ADR-0010](../../../docs/02-architecture/adr/tr/0010-veritabani.md)).

## Goals / Non-Goals

**Goals**

- Katman kuralının **testle** zorlanması; kural ihlali `go test ./...` ile
  kırmızıya düşmeli.
- `Serve[I,O]` bir kez yazılıp bütün uçlara yetmesi.
- Açılış ve kapanış sırasının kodda tek yerde ve okunabilir olması.
- `go test ./...`, `gofmt -l .` ve `go vet ./...` temiz geçmesi.

**Non-Goals**

- Modül klasörü açmak. `modules/` yalnız `arch_test.go` taşıyor.
- Index tanımlamak. Mekanizma yazılıyor, index listesi boş.
- `openapi.yaml` yazmak.
- Mevcut istemciyi taşımak ya da eski ağacı silmek.

## Decisions

### 1. Kütüphane sürümleri

```
  go                                 1.26.0  (Fiber v3.7.0 gerektiriyor)
  github.com/gofiber/fiber/v3        v3.7.0
  github.com/spf13/viper             v1.21.0
  go.mongodb.org/mongo-driver/v2     v2.10.1
  go.uber.org/zap                    v1.28.0
```

mongo-driver **v2** seçildi, v1 değil: v2 güncel ana sürüm ve `v1` artık yalnız
bakım alıyor. İçe aktarma yolu `go.mongodb.org/mongo-driver/v2/mongo` olur.

Viper gerekçesi [ADR-0029](../../../docs/02-architecture/adr/tr/0029-yapilandirma-dosyasi-ve-viper.md)
içinde.

Doğrulama kütüphanesi (`go-playground/validator`) bu fazda **eklenmiyor** —
doğrulanacak istek tipi yok. İlk iş ucuyla birlikte gelir
([ADR-0015](../../../docs/02-architecture/adr/tr/0015-dogrulama-yerlesimi.md)).

### 2. `archcheck` kara liste tutar, beyaz liste değil

[ADR-0005](../../../docs/02-architecture/adr/tr/0005-katmanlar.md) bunu koda
bırakmıştı. Karar: **kara liste.**

```
  domain/        yasak: nokta içeren her import yolu (yani her dış paket)
                        + "context"
  application/   yasak: fiber, mongo-driver, zap
  api/           yasak: mongo-driver
```

`domain/` için kural aslında beyaz listeye yakın: Go'da standart kütüphane
paketlerinin yolunda nokta yoktur (`strings`, `errors`), üçüncü parti
paketlerinde vardır (`github.com/...`). Tek kural bu ayrımı yakalıyor;
`context` ayrıca adıyla yasaklanıyor.

Beyaz liste elendi çünkü `domain/` her yeni stdlib paketinde listeye ekleme
gerektirirdi ve eklemeyi unutmak testi yanlış yere kırmızı yapardı.

**`pkg/archcheck` alan bilgisi taşımaz**: kuralı parametre olarak alır,
`modules/arch_test.go` kuralı verir. Böylece `archcheck`'in kendi testleri
uydurma ağaçlar üzerinde koşabiliyor.

### 3. `Serve` üç ayrı fonksiyon değil, `successStatus` parametresi

[ADR-0007](../../../docs/02-architecture/adr/tr/0007-inbound-port-ve-serve.md)
bunu koda bırakmıştı. Karar: **tek fonksiyon, parametre.**

```go
func Serve[I any, O any](h Handler[I, O], successStatus int) fiber.Handler
```

Üç fonksiyon (`Serve` / `ServeCreated` / `ServeNoContent`) rota tablosunu biraz
daha okunur yapardı ama üç kopya gövde demek. Parametre tek gövde ve rota
tablosunda `fiber.StatusCreated` yazması yeterince okunur.

### 4. İstek zaman aşımı `Serve` içinde

[ADR-0003](../../../docs/02-architecture/adr/tr/0003-go-ve-fiber.md) ve
[ADR-0007](../../../docs/02-architecture/adr/tr/0007-inbound-port-ve-serve.md)
bunu koda bırakmıştı. Karar: **`Serve` içinde**, DDD02'nin yaptığı gibi.

```go
ctx, cancel := context.WithTimeout(c.Context(), cfg.RequestTimeout)
defer cancel()
out, err := h.Handle(ctx, &req)
```

Middleware olarak yazılsa Fiber'ın `c.Context()`'ine timeout'lu bir context
yerleştirmek gerekir ve bu v3'te doğrudan desteklenmiyor. `Serve` zaten her
handler'ı sarıyor; doğal yer orası.

Süre yapılandırmadan okunur ve `Serve`'e paket düzeyinde değil **kurulurken**
verilir — global değişken kullanılmaz. Bunun için `Serve` bir yapılandırma
alanı taşıyan `Mux` tipine bağlanmaz; süre `httpserver` paketinde `SetTimeout`
ile değil, `Serve`'ün üçüncü parametresi olarak geçer:

```go
func Serve[I, O any](h Handler[I, O], successStatus int, timeout time.Duration) fiber.Handler
```

Üç parametre rota tablosunu uzatıyor. Karşılığı: gizli global yok ve her uç
kendi süresini alabilir.

### 5. Bind sırası ve `Content-Type` sorunu

Sıra: gövde → sorgu → yol → başlık
([ADR-0003](../../../docs/02-architecture/adr/tr/0003-go-ve-fiber.md)).

Fiber v3'te gövdesiz bir `GET` isteğinde `c.Bind().Body()` hata dönebiliyor.
Çözüm: gövde yalnızca gövde varsa okunur.

```go
if len(c.Body()) > 0 {
    if err := c.Bind().Body(&req); err != nil { ... }
}
```

Bu, FullEntegre'nin yaptığı. DDD02 yerine bu yol seçildi; DDD02 hatayı
`fiber.ErrUnprocessableEntity` ile karşılaştırıyor ve o karşılaştırma sürüme
bağlı.

### 6. Sağlık uçlarının yanıt şekli

```
  GET /health/live   -> 200  { "status": "ayakta", "version": "0.3.0" }
  GET /health/ready  -> 200  { "status": "hazir" }
                     -> 503  { "status": "hazir-degil", "reason": "veritabani" }
```

`/health/live` sürüm numarası taşıyor çünkü dışarıdan hangi sürümün çalıştığını
sormanın tek yolu bu.

`/health/ready` **her istekte MongoDB'ye ping atar.** Alternatif, açılışta
kurulduğunu bir bayrakta tutmaktı
([ADR-0016](../../../docs/02-architecture/adr/tr/0016-yasam-dongusu.md) bunu
koda bırakmıştı). Ping seçildi: bayrak yalnız açılışı yansıtır, oysa soru "şu
an istek alabilir miyim". MongoDB'ye bağlantı sonradan koparsa bayrak yalan
söyler.

Ping'in kendi zaman aşımı var (2 saniye), yoksa sağlık ucu askıda kalır.

### 7. Yapılandırma: viper + config.yaml

**Bu karar değişti.** İlk hâli "yalnız ortam değişkeni, `config.yaml` okuma
yazılmıyor, viper eklenmiyor" idi; gerekçesi bu fazda davranış ayarının dörtten
az olmasıydı.

Kullanıcı FullEntegre'nin kurulumunun aynısını istedi ve gerekçe de değişti:
sonraki fazlar ayar sayısını yirmiye çıkarıyor, ortam değişkeni listesi yorum
kabul etmiyor ve iç içe yapı ifade edemiyor.

Karar [ADR-0029](../../../docs/02-architecture/adr/tr/0029-yapilandirma-dosyasi-ve-viper.md)
olarak yazıldı ve [ADR-0017](../../../docs/02-architecture/adr/tr/0017-yapilandirma.md)'nin
iki maddesini değiştirdi; geri kalanı yürürlükte.

Uygulama:

```
  backend/config.yaml          davranış — sürüm kontrolünde, yorumlu
  MONGO_URI                    sır — yalnız ortam değişkeni
  <YOL>_<ADI>                  dosyadaki her ayarı ezer
```

`Config` iç içe bölümlerden oluşuyor (`app`, `server`, `database`, `log`) ve
`Secrets` bölümü `mapstructure:"-"` taşıyor — o bölüm dosyadan hiç okunmuyor.
Testle kanıtlandı: `config.yaml`'a kasten yazılan bir sır struct'a dolmuyor.

**Viper tuzağı ve çözümü.** `AutomaticEnv`, `Unmarshal` sırasında yalnız
viper'ın BİLDİĞİ anahtarları eziyor. Bir anahtar ne varsayılanda ne dosyada
yoksa viper onu tanımıyor ve ortam değişkeni **sessizce görmezden geliniyor**.

Bu, kodu yazarken üç testin kırmızıya düşmesiyle ortaya çıktı: `DATABASE_NAME`
çalışmıyordu. Çözüm, zorunlu olduğu için varsayılanı olmayan `database.name`
anahtarını **boş dizge varsayılanıyla** kaydetmek — değer vermiyor, yalnız
anahtarı viper'a tanıtıyor; doğrulama boşluğu zaten yakalıyor.

`TestHerAyarOrtamDegiskeniyleEzilebilir` bu tuzağın nöbetçisi: `setDefaults`'tan
bir anahtar düşerse testi kırmızıya düşürür.

**Doğrulama viper'ın işi değil.** Viper değerleri okuyor; "zorunlu mu",
"aralıkta mı", "geçerli log seviyesi mi" sorularını `pkg/config` cevaplıyor ve
bütün hataları birden bildiriyor.

**Dosyanın yeri `CONFIG_DIR` ile veriliyor**, varsayılanı çalışma klasörü.
Konteynerde `config.yaml` imaja kopyalanıyor ve `CONFIG_DIR=/etc/smartnots`
onu gösteriyor. Dosya bulunamazsa hata değil; bulunup da okunamıyorsa (bozuk
YAML) hata.

### 8. Kapanış sırası ve sinyal yönetimi

```go
ctx, stop := signal.NotifyContext(context.Background(),
    os.Interrupt, syscall.SIGTERM)
defer stop()

// ... sunucu goroutine'de dinler
<-ctx.Done()                                   // sinyal bekle

app.ShutdownWithTimeout(cfg.ShutdownTimeout)   // 1-2: HTTP kapanır
client.Disconnect(discCtx)                     // 3:   Mongo kapanır
```

`signal.NotifyContext` seçildi; elle `chan os.Signal` kurmak yerine. Daha az
kod ve context iptali doğal olarak akıyor.

HTTP sunucusu goroutine'de başlatılıyor ve `ListenAndServe` hatası ayrı bir
kanaldan ana akışa taşınıyor — yoksa açılış hatası sessizce kaybolur.

### 9. `EnsureIndexes` boş liste ile yazılır

Mekanizma şöyle: her modül kendi index tanımlarını `module.go` üzerinden verir,
`pkg/mongodb` onları uygular. Bu fazda modül yok, dolayısıyla liste boş.

```go
type IndexSet struct {
    Collection string
    Models     []mongo.IndexModel
}

func EnsureIndexes(ctx context.Context, db *mongo.Database, sets []IndexSet) error
```

Boş listeyle çağrılması hata değil; başarıyla döner ve log'a "0 index kuruldu"
yazar. Sayının log'a yazılması bilinçli: boş geçtiği görünür olsun
([ADR-0005](../../../docs/02-architecture/adr/tr/0005-katmanlar.md)'deki
`arch_test.go` ile aynı mantık — hiçbir şey yapmayan bir adımın sessiz kalması
kötü).

### 10. `pkg/apperr` sadece bu fazda gerekli olan Kind'ları taşır

Altı `Kind` tanımlanıyor (`Unknown`, `Invalid`, `Unauthorized`, `Forbidden`,
`NotFound`, `Conflict`) ve hepsinin HTTP eşlemesi yazılıyor, ama bu fazda yalnız
`Invalid` kullanılıyor (bind hatası).

Tamamının şimdi yazılması tercih edildi: eşleme tablosunun parça parça büyümesi,
her fazda `WriteError`'a dokunmak demek.

## Risks / Trade-offs

**Sürüm kontrolü yok** → Bu fazın ilk görevi `git init` ve mevcut hâlin bir kez
commit edilmesi. Yeni ağaç eski ağaca dokunmadığı için en kötü durumda
`smartnots/` klasörü silinip baştan başlanabilir.

**Fiber v3 görece yeni; `Bind()` davranışı sürümler arasında değişti** →
Sürüm `go.mod`'da sabitleniyor. `Serve` için gerçek HTTP isteğiyle test
yazılıyor: gövdeli `POST`, gövdesiz `GET`, yol parametresi, sorgu dizisi ve
başlık ayrı ayrı doğrulanıyor. Davranış değişirse test yakalar.

**`archcheck` yanlış yazılırsa sessizce hiçbir şeyi denetlemez** → Kendi
testleri var ve bilerek bozulmuş uydurma ağaçlarda ihlali yakaladığını
kanıtlıyor. Ayrıca `arch_test.go` taradığı dosya sayısını log'a yazıyor; sıfır
dosya taradığı görünür oluyor.

**MongoDB tek düğüm; transaction yok** → Bu fazda yazma işlemi yok, risk
doğmuyor. Sonraki fazlar için doküman sınırları buna göre seçildi
([ADR-0011](../../../docs/02-architecture/adr/tr/0011-dokuman-sinirlari.md)).

**İki ağaç bir süre yan yana duracak** → Kafa karışıklığı riski. Eski ağaç
(`backend/`, `web/`) son fazda siliniyor; o zamana kadar yeni ağaçta çalışılıyor
ve eskisine dokunulmuyor.

**`Serve`'ün üç parametresi rota tablosunu uzatıyor** → Kabul edildi; gizli
global değişkene tercih edildi (karar 4).

## Migration Plan

Bu faz veri taşımıyor; eski veritabanıyla yeni kod arasında bir ilişki yok.

```
  1. git init + mevcut hâlin ilk commit'i
  2. smartnots/ ağacı açılır, eski ağaca dokunulmaz
  3. go.mod + bağımlılıklar
  4. pkg/ paketleri (bağımlılık sırasıyla: apperr -> logger -> config
     -> mongodb -> httpserver -> archcheck)
  5. modules/arch_test.go
  6. cmd/server/main.go
  7. araç dosyaları (compose, .env.example, kontrol.ps1)
  8. dört adımlı denetim: gofmt, vet, test, build
```

**Geri dönüş:** `smartnots/` klasörünü silmek yeterli. Eski ağaç çalışmaya
devam ediyor.

## Open Questions

- `frontend/` klasörünün içinin nasıl düzenleneceği (bileşen başına dosya mı,
  özellik başına klasör mü). Bu faz klasörü açmıyor, içini doldurmuyor; karar
  son faza ait ve bu fazın görev listesini değiştirmiyor
  ([ADR-0025](../../../docs/02-architecture/adr/tr/0025-istemci-agaclari.md)).
- Çok aşamalı Docker derlemesi kullanılacak mı. Derleme boyutunu etkiliyor,
  davranışı etkilemiyor; `Dockerfile` yazılırken kararlaşır.
