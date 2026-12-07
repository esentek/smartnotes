# ADR-0004 — Modül sınırı

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0002](0002-mimari-yaklasim.md), [ADR-0026](0026-manuel-dependency-injection.md)

## Bağlam

İlk sürümde modül yok: bütün iş mantığı tek `internal/app` paketinde ve tek
`Services` struct'ında duruyor. Hesap işlemleri, dizin ağacı, not, açıklama,
etiket ve paylaşım aynı dosyalarda karışık.

Use case'leri ayrı dosyalara böldüğümüzde ([ADR-0008](0008-use-case-yerlesimi.md))
yaklaşık 30 handler dosyası çıkıyor. Hepsi tek klasörde olursa o klasör
okunmaz hâle gelir, ve içlerinden üçü (kayıt, giriş, çıkış) diğer yirmi yediyle
hiç ilgisi olmayan dosyalar olur.

## Karar

**İki modül var:**

| Modül | Sorumluluğu | Yetenekler |
|---|---|---|
`identity` | Hesap, şifre, oturum. Kimin kim olduğu | `user-auth` |
`notes` | Defter: dizin, not, açıklama, etiket, paylaşım | diğer altısı |

Dikiş yeri şu gözlemden geliyor: `identity` ile `notes` arasındaki **tek** bağ,
her defter kaydının bir `userId` taşıması. Paylaşılan tablo, paylaşılan tip,
paylaşılan kural yok.

**Modül yerleşimi** her modülde aynıdır:

```
modules/<module>/
  module.go                              dışa açık TEK dosya
  internal/
    api/server.go
    application/<entity>_repository.go
    application/response.go
    application/command/<uc>_handler.go
    application/query/<uc>_handler.go
    domain/
    infrastructure/
```

**`internal/` sınırı fizikseldir.** Go'nun `internal` kuralı gereği
`modules/notes/internal/...` paketlerini yalnızca `modules/notes/` altındaki kod
import edebilir. `identity` modülü `notes`'un içine bakamaz; derleyici engeller.
Bu bir anlaşma değil, bir duvardır.

**Modüller birbirini `module.go` üzerinden görür.** `notes`, kullanıcıya dair bir
şey öğrenmek isterse `identity.Module`'ün dışa açık bir metodunu çağırır — asla
`identity`'nin koleksiyonuna sorgu atmaz.

**Pratikte `notes` kullanıcıyı hiç okumaz.** Jetonu çözen taraf `identity`'dir;
çözülen `UserID` bir middleware tarafından context'e konur ve `notes`
handler'ları onu istek alanı olarak alır. `notes` modülünün `identity`'ye
bağımlılığı yoktur.

**Ayrı `go.mod` yazılmaz.** Tek Go modülü, tek binary.

**Mikroservise bölme hedefi yoktur.** Modül sınırı okunabilirlik ve bağımlılık
disiplini içindir; dağıtık sisteme geçiş planı değildir.

## Neden diğerleri değil

### Tek modül (`notes` içinde her şey)

Kullanıcının ilk eğilimi buydu ve savunulabilir: tek kullanıcılı bir uygulamada
kimlik, defterin bir parçası sayılabilir.

Elenme sebebi dosya sayısı ve dikişin zaten görünür olması. Otuz handler tek
klasöre sığmaz; sığdırılsa bile `login_handler.go` ile `add_tag_handler.go`'nun
yan yana durmasının hiçbir açıklaması olmaz.

Ayrıca "ileride modüllere ayıracakmış gibi kur" hedefi varsa, bugün bedava olan
ayrımı yarına bırakmanın anlamı yok: bugün iki klasör açmak, yarın otuz dosyayı
dolaşmak.

### Yetenek başına modül (yedi modül)

`heading-tree`, `reading-notes`, `inline-annotations`... her biri ayrı modül.

Elenme sebebi: bu yedi yetenek **aynı veriyi** paylaşıyor. Açıklama notun
dokümanının içinde ([ADR-0011](0011-dokuman-sinirlari.md)); etiket açıklamanın
içinde. Ayrı modüllere bölünse her modül diğerinin dokümanına yazmak zorunda
kalır — yani sınır olmayan bir sınır çizilir.

Bounded context veriyi değil **kuralı** böler. Burada tek bir kural kümesi var:
defter.

### Ayrı `go.mod` ile modül başına Go modülü

Sınırı derleme düzeyinde daha da katı yapar. Ama `replace` direktifleri, sürüm
uyumu ve iki ayrı `go.sum` bakımı geliyor — iki modüllü bir proje için anlamsız.

### Mikroservis

İki servis, iki kurulum, ağ üzerinden kimlik doğrulama. Tek kullanıcılı bir
okuma defteri için hiçbir karşılığı yok ([ADR-0002](0002-mimari-yaklasim.md)).

## Sonuçlar

**İyi yönü**

- Kimlik kodu defter kodundan fiziksel olarak ayrı; birine dokunmak diğerini
  derlemeyi bozmaz.
- `module.go` dışında hiçbir dosya dışarıdan import edilemiyor; modülün yüzeyi
  bir dosyada görünüyor.
- `notes` modülü tek başına test edilebiliyor: `UserID`'yi sahte bir değer olarak
  vermek yeterli, kimlik altyapısı kurulmuyor.

**Bedeli**

- İki `module.go`, iki bağlantı kümesi, `main.go`'da iki kurulum bloğu.
- `identity` modülü küçük kalıyor: üç command, bir query. Klasör ağacı içeriğe
  göre fazla gelebilir. Yine de aynı ağaç kullanılıyor — iki modülün farklı
  yerleşimi olması daha kötü.

**Koda bırakılan**

- Jetonu çözen middleware'in hangi pakette durduğu: `pkg/` içinde ortak bir
  middleware mi, `identity` modülünün dışa verdiği bir fonksiyon mu. İkincisi
  modül sahipliğine daha uygun görünüyor; kod yazılırken karara bağlanacak.
