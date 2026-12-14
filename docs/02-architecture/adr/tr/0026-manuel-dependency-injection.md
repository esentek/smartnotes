# ADR-0026 — Manuel dependency injection

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0004](0004-modul-siniri.md), [ADR-0006](0006-outbound-port-yerlesimi.md), [ADR-0016](0016-yasam-dongusu.md)

## Bağlam

**Dependency injection** (bağımlılık enjeksiyonu) şu demek: bir nesne ihtiyaç
duyduğu şeyi kendisi yaratmaz, dışarıdan alır. Handler kendi MongoDB
bağlantısını açmaz; depoyu yapıcısında parametre olarak alır.

```go
  KÖTÜ:   func (h *Handler) Handle(...) {
              db := mongo.Connect(...)     // kendi bağlantısını açıyor
          }

  İYİ:    func NewCreateNoteHandler(notes NoteRepository) *CreateNoteHandler
          //                        ^^^^^^^^^^^^^^^^^^^^ dışarıdan alıyor
```

Fayda: handler somut MongoDB'ye değil arayüze bağlı kalıyor ve testte sahte bir
depo verilebiliyor ([ADR-0006](0006-outbound-port-yerlesimi.md)).

Soru bu bağlamanın **nasıl** yapılacağı. İlk sürümde tek bir `Services`
struct'ının alanları elle doldurulıyordu ve bir alan (`CreateTag`) arayüzün yanı
sıra ayrıca fonksiyon olarak atanıyordu — bir kalıbın yarısının uygulandığı hâl.

## Karar

**DI container kullanılmaz.** Bağımlılıklar elle, açık kodla bağlanır.

**Üç katmanlı kurulum:**

```
  cmd/server/main.go
    |  yapılandırmayı okur, MongoDB'ye bağlanır, log'u kurar
    |  modüllere veritabanını, router'ı ve o modülün AYARLARINI verir
    v
  modules/<module>/module.go
    |  depoları kurar (infrastructure)
    |  her use case handler'ını kurar (application)
    |  rotaları api/ katmanına bağlar
    v
  modules/<module>/internal/api/server.go
       rota tablosu: hangi yol -> hangi handler
```

**`main.go` `internal/`'ı import edemez.** Go'nun `internal` kuralı bunu
engelliyor ([ADR-0004](0004-modul-siniri.md)). Dolayısıyla handler'ları
`main.go` kuramaz — `module.go` kurmak zorunda. Kural kendini zorluyor.

**`module.go` modülün tek dışa açık dosyasıdır** ve Facade kalıbıdır:

```go
type Deps struct {
    DB  *mongo.Database
    Log *zap.Logger
}

func New(d Deps) *Module          // kurar
func (m *Module) RegisterRoutes(r fiber.Router)
```

> **Kodda üç şey farklı çıktı:**
>
> ```go
> // modules/notes/module.go — bugünkü hâli
> type Options struct {
>     DB             *mongo.Database
>     Router         fiber.Router      // <-- router da içeride
>     RequestTimeout time.Duration
>     FilesRoot      string
>     FilesMaxBytes  int64
> }
>
> func New(opts Options) (*Module, error)
> ```
>
> 1. Adı `Deps` değil **`Options`**, ve router'ı da taşıyor. Dolayısıyla
>    **ayrı bir `RegisterRoutes` metodu yok** — rotalar `New` içinde bağlanıyor.
>    Sebep: iki adım olsaydı `New`'i çağırıp `RegisterRoutes`'u unutmak mümkün
>    olurdu ve uygulama sessizce rotasız açılırdı.
> 2. `Log` **yok**. `application/` ve `domain/` log yazmıyor
>    ([ADR-0018](0018-log.md)); modülün içinde log'a ihtiyaç duyan bir yer
>    çıkmadı, bu yüzden parametre de hiç eklenmedi.
> 3. `New` **hata dönüyor**. Ayar geçersizse (örnek: posta kipi `smtp` ama
>    sunucu adresi boş) modül kurulmuyor ve uygulama açılmıyor
>    ([ADR-0016](0016-yasam-dongusu.md)).
>
> `Module` struct'ı da bir metot taşımıyor; dışa verdiği şey **alan**:
>
> ```go
> type Module struct {
>     Indexes        []mongodb.IndexSet              // ikisinde de
>     RequireSession fiber.Handler                   // yalnız identity
>     RebuildSearch  func(context.Context) (int, error)  // yalnız notes
> }
> ```
>
> Üçü de `main.go`'nun `internal/`'ı import edemediği için var: index listesi,
> koruma middleware'i ve bakım işi modülün içinde kuruluyor, dışarıya değer
> olarak veriliyor.

**Modüller arası bağ `module.go` metotları üzerinden kurulur**, asla doğrudan
koleksiyon erişimiyle değil ([ADR-0004](0004-modul-siniri.md)).

**Kurulum sırası açılış sırasının parçasıdır** ve
[ADR-0016](0016-yasam-dongusu.md) içinde yazılı.

**Tek `Services` struct'ı yazılmaz.** Her handler yalnız ihtiyaç duyduğu depoyu
alır ([ADR-0008](0008-use-case-yerlesimi.md)).

## Neden diğerleri değil

### DI container (`wire`, `dig`, `fx`)

Bağımlılıkları otomatik çözüyor; `module.go` içindeki kurulum kodu kayboluyor.

Elenme sebebi iki tane. Birincisi: `wire` kod üretiyor, `dig` ve `fx` çalışma
anında yansıma (reflection) kullanıyor. Üretilmiş kod bir `go:generate` adımı
demek; yansıma ise bağımlılık hatasının derleme yerine **çalışma anında**
çıkması demek — uygulama açılırken patlıyor.

İkincisi ve daha önemlisi: iki modül ve otuz handler var. Elle kurulum
`module.go` içinde kırk satır. Kırk satırı kaldırmak için bir çerçeve eklemek
ters hesap.

Ayrıca bu proje öğrenme amaçlı: bağlamanın elle görünmesi, nasıl çalıştığını
gösteriyor.

### `main.go`'da her şeyi kurmak

Tek dosyada bütün bağlama. İlk sürümün yaptığı.

Elenme sebebi: `main.go` `internal/` paketlerini import edemiyor
([ADR-0004](0004-modul-siniri.md)). İmport edebilse bile modülün içini bilmek
zorunda kalırdı ve modül sınırı anlamını yitirirdi.

### Global değişkenler / singleton

`var db *mongo.Database` paket düzeyinde. En az kod.

Elenme sebebi: test edilemiyor. İki test farklı veritabanı isteyemiyor, testler
birbirini etkiliyor. Ayrıca bağımlılık kodda görünmüyor — bir fonksiyonun neye
ihtiyaç duyduğu imzasından okunamıyor.

### Service locator

`registry.Get[NoteRepository]()`. Container'ın hafif hâli.

Elenme sebebi: bağımlılık yine imzada görünmüyor ve hata çalışma anına kayıyor.
Enjeksiyonun çözdüğü problemi geri getiriyor.

## Sonuçlar

**İyi yönü**

- Bir handler'ın neye ihtiyaç duyduğu yapıcısında yazıyor; tahmin yok.
- Eksik bağımlılık **derleme** hatası; çalışma anında patlamıyor.
- Testte sahte depo vermek bir satır.
- Kurulum akışı okunabilir: `main.go` → `module.go` → `api/server.go`.
- Çerçeve bağımlılığı yok.

**Bedeli**

- `module.go` içinde her handler için bir satır. ADR otuz handler öngörmüştü;
  **altmış oldu** ve `notes/module.go` buna göre uzadı. Yine de tek bir dosyada
  ve yukarıdan aşağı okunuyor: önce depolar, sonra handler'lar, en sonda
  rotalar.
- Yeni bir handler eklemek üç yere dokunmak demek: handler dosyası, `module.go`
  kurulumu, `api/server.go` rotası.
- Bağımlılık grafiği büyürse elle sıralama hata yapmaya açık hâle gelir. Bu
  ölçekte risk yok.

**Koda bırakılan**

- `Deps` struct'ının MongoDB `*mongo.Database` mi yoksa `*mongo.Client` mi
  taşıyacağı. Veritabanı adı yapılandırmadan geldiği için `*mongo.Database`
  daha dar bir yüzey; kod yazılırken kesinleşecek.

  **Kod şöyle bağladı — `*mongo.Database`.** `main.go` `store.DB()` ile
  veritabanını veriyor, istemciyi değil. Dar yüzey tercih edildi: modül
  veritabanı adını seçemiyor, başka bir veritabanına geçemiyor ve bağlantıyı
  kapatamıyor. Bağlantının ömrü `main.go`'nun işi
  ([ADR-0016](0016-yasam-dongusu.md)); modülün onu kapatabilmesi, sıralı
  kapanışı bozabilecek bir yetki olurdu.
