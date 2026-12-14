# ADR-0007 — Inbound port ve jenerik Serve

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0003](0003-go-ve-fiber.md), [ADR-0006](0006-outbound-port-yerlesimi.md), [ADR-0008](0008-use-case-yerlesimi.md), [ADR-0014](0014-hata-yonetimi.md)

## Bağlam

Klasik katmanlı projelerde her kaynak için bir controller sınıfı yazılır ve
sınıfın her metodunda aynı dört adım tekrar eder:

```
  1. İstek gövdesini oku ve bir objeye çevir
  2. İlgili use case'i çağır
  3. Hata dönerse HTTP koduna çevir
  4. Sonucu JSON'a çevirip yaz
```

Bu dört adım iş kuralı değil, taşıma işi. Otuz uç varsa otuz kez yazılır ve her
kopyada ufak farklar birikir: biri hatayı 500 döner, biri 400; biri `201`
kullanır, biri `200`.

İlk sürümde bu tam olarak yaşandı: `internal/api/server.go` içinde yirmi yedi
handler fonksiyonu var ve her biri aynı `writeErr` / `writeJSON` çiftini elle
çağırıyor.

## Karar

**Inbound port, tek jenerik arayüzdür.** `pkg/httpserver/serve.go` içinde:

```go
type Handler[I any, O any] interface {
    Handle(ctx context.Context, req *I) (*O, error)
}
```

Use case başına ayrı inbound port arayüzü **tanımlanmaz**.

**Driving adapter üretilir, yazılmaz.** `Serve[I,O]` verilen inbound port için
çalışma anında o uca özel bir `fiber.Handler` döner:

```go
func Serve[I any, O any](
    h Handler[I, O],
    successStatus int,
    timeout time.Duration,
) fiber.Handler
```

Yaptığı iş sırayla:

```
  1. c.Bind().Body(&req)     gövde      -> I
  2. c.Bind().Query(&req)    ?x=1       -> I
  3. c.Bind().URI(&req)      /:id       -> I
  4. c.Bind().Header(&req)   başlık     -> I
  5. h.Handle(ctx, &req)     inbound port'u çağır
  6. hata -> WriteError      apperr.Kind'a göre HTTP kodu
  7. başarı -> successStatus kodu ile JSON
```

Yani klasik Controller'ın bu mimarideki karşılığı `Serve`'dür — ama sınıf
yazılmıyor, üretiliyor.

**Rota tablosu modülün `api/server.go` dosyasında durur** ve yalnız eşleme
içerir:

```go
// modules/notes/internal/api/server.go
notes := r.Group("/notes")

notes.Post("", httpserver.Serve(h.Commands.CreateNote,
    fiber.StatusCreated, t))

notes.Patch("/:id/status", httpserver.Serve(h.Commands.SetNoteStatus,
    fiber.StatusOK, t))

notes.Get("/:id", httpserver.Serve(h.Queries.GetNote,
    fiber.StatusOK, t))
```

`t` o modülün istek zaman aşımı; `main.go`'dan `config.yaml`'daki
`server.request_timeout` olarak geliyor. Tip parametreleri yazılmıyor çünkü Go
onları handler'ın imzasından çıkarıyor — ADR yazıldığında `Serve[I, O](...)`
biçiminde elle yazılacağı varsayılmıştı; gerekmedi.

Bir uç eklemek: bir handler dosyası + `Handlers` struct'ında bir alan + burada
bir satır. `Serve`'e dokunulmaz — SOLID'in açık/kapalı ilkesi (O).

**`api/handler.go` ve `service.go` yazılmaz.** Tekrar eden controller kodu tek
yerde, `Serve` içinde.

**Arayüz `pkg/` içinde durması katman kuralını bozmaz.** Go'da arayüz onu
**kullanan** pakette tanımlanır ve onu kullanan `Serve`'dür. `application/`
tarafı bu arayüzü import etmez; yalnız aynı imzaya sahip olduğu için örtük
(implicit) olarak karşılar. Go'da `implements` anahtar kelimesi yok, uyum
örtüktür. Bağımlılık yönü bu sayede bozulmuyor.

**`Serve` alan bilgisi taşımaz.** Hiçbir modülü, hiçbir varlığı bilmez.

## Neden diğerleri değil

### Uç başına controller fonksiyonu

İlk sürümün yaptığı. Yirmi yedi fonksiyon, her birinde aynı dört adım.

Elenme sebebi tekrar ve kayma. İlk sürümde `delAnn` ucu `?confirm=true` sorgu
parametresini okuyor ama istemci onu her zaman `true` gönderiyor — kimse
farketmemiş, çünkü her uç kendi kodunu taşıyor ve kimse hepsini birlikte
okumuyor.

### Use case başına inbound port arayüzü

`CreateNoteUseCase`, `GetNoteUseCase` gibi tek metotlu arayüzler. "Her use case
kendi port'unu tanımlar" okunuşu daha saf hexagonal görünüyor.

Elenme sebebi: Go'da tek uygulayıcısı olan arayüz genellikle gereksiz. Her
handler için bir arayüz, bir struct ve bir bağlama satırı demek. Jenerik
`Handler[I,O]` aynı işi tek tanımla yapıyor.

### Inbound port arayüzünü `api/` içine koymak

İlk bakışta doğru görünüyor: giriş kapısı `api/` katmanı.

Çağrı yönüne aykırı. Inbound port'u somut handler karşılıyor, handler
`application/` içinde. Arayüz `api/` içinde dursa `application/` kendisini
tanımlayan arayüzü görmek için `api/`'yi import etmek zorunda kalır ve katman
kuralı kırılır ([ADR-0005](0005-katmanlar.md)).

### Reflection ile tam otomatik yönlendirme

Handler'ları tarayıp rotaları isimden türetmek. Rota tablosu hiç yazılmaz.

Elenme sebebi: hangi adresin hangi handler'a gittiği kodda görünmez hâle gelir.
Rota tablosu okunabilir kalmalı — `api/server.go` dosyası bir modülün dış
yüzeyinin tek bakışta görüldüğü yerdir.

### FullEntegre'nin `Serve`'ünü birebir kopyalamak

Olgun ve denenmiş. Ama Fiber v2 için yazılmış: `BodyParser` / `QueryParser` /
`ParamsParser` kullanıyor, başlık okumuyor, istek zaman aşımı yok. Bu proje
v3 kullanıyor ([ADR-0003](0003-go-ve-fiber.md)). Kalıp alınıyor, kod yeniden
yazılıyor.

## Sonuçlar

**İyi yönü**

- Tekrar eden dört adım tek yerde; davranış bütün uçlarda aynı.
- Yeni uç eklemek `Serve`'e dokunmuyor.
- İstek ve yanıt tipleri derleme anında bağlanıyor:
  `Serve[command.CreateNoteRequest, application.NoteResponse]` satırı sözleşmeyi
  gösteriyor. `any` taşımaya ve tip dönüştürmeye gerek kalmıyor.
- Handler HTTP'yi hiç görmüyor; testi `Handle(ctx, &req)` çağırmaktan ibaret.

**Bedeli**

- Jenerik `Handler[I,O]` yalnızca istek/cevap biçimindeki uçlara uyuyor. Akış
  (stream), dosya indirme, sunucu olayları bu kalıba girmiyor ve ayrı yazılması
  gerekiyor.

  Bu ADR "bu projede öyle bir uç yok" diyordu; resim deposu gelince
  ([ADR-0033](0033-resim-deposu.md)) iki tane oldu ve beklendiği gibi ayrı
  yazıldı. İkisi de `pkg/httpserver/binary.go` içinde:
  `ServeUpload[I,O]` çok parçalı (multipart) yüklemeyi alıyor,
  `ServeBlob[I]` dosyayı JSON'a sarmadan gövde olarak yazıyor. İkisi de
  `Serve`'ün bind/hata/zaman aşımı adımlarını tekrarlıyor — jenerik kalıbın
  sınırı tam burada görünüyor.
- Bir uç eklerken tip parametrelerini elle yazmak gerekiyor; yanlış tip
  verilirse derleme hatası okunması zor olabiliyor.
- `Serve` içindeki bind sırası bütün uçlar için aynı; bir uç farklı sıra
  isterse istisna yazılamıyor.

**Koda bırakılan**

- İstek başına zaman aşımının `Serve` içinde mi middleware'de mi uygulanacağı
  ([ADR-0003](0003-go-ve-fiber.md)).

  **Kod şöyle bağladı — `Serve` içinde.** `pkg/httpserver/serve.go` her uç için
  `context.WithTimeout(c.Context(), timeout)` çağırıyor. Middleware'de
  yapılsaydı bütün uçlar aynı süreyi paylaşırdı; parametre olunca yavaş bir uç
  kendi süresini alabiliyor.

- `successStatus` parametresi mi yoksa `Serve` / `ServeCreated` / `ServeNoContent`
  gibi üç ayrı fonksiyon mu. Parametre daha az kod, üç fonksiyon daha okunabilir
  rota tablosu demek.

  **Kod şöyle bağladı — parametre.** Rota satırı
  `httpserver.Serve(h.Commands.CreateNote, fiber.StatusCreated, t)` biçiminde.
  Üç ayrı fonksiyon yazılsaydı `ServeUpload` ve `ServeBlob` ile birlikte beş
  giriş noktası olurdu ve hangi durumun hangi fonksiyonda olduğu ezberlenecek
  bir şey hâline gelirdi.
