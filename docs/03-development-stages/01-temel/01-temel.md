# Temel

- **Tarih:** 2026-12-07
- **Ekran:** yok (arka uç iskeleti)
- **OpenSpec change:** `01-foundation` (arşiv: `2026-12-07-01-foundation`)

## Ne istendi

İki şey: kodun yaşayacağı klasör yapısı, ve o yapıyı **zorlayan** araçlar.

Zorlama kısmı ilk özellikten önce gelmek zorundaydı. İlk özellik yazılırken
ihlal edilen bir kuralı sonradan geri almak kodun tamamını dolaşmak demek —
bu proje bunu bir kez yaşadı.

Hiçbir iş mantığı bu aşamada yazılmadı: hesap, konu başlığı, not, açıklama, etiket,
paylaşım — hiçbiri. Açılan tek uç sağlık kontrolü.

## Ne yapıldı

### Ağaç

```
smartnots/
  backend/        Go modülü
  frontend/       React (mevcut uygulama henüz taşınmadı)
  desktop/        yalnız README.md
  mobile/         yalnız README.md
```

`desktop/` ve `mobile/` boş duruyor çünkü teknolojileri seçilmedi; klasörün
baştan var olması üçünün aynı arka uca konuşacağını belgeliyor.

### Paylaşılan paketler (`smartnots/backend/pkg/`)

| Paket | Ne yapar |
|---|---|
`apperr/` | Tek tip hata: `Kind` (hata sınıfı) + `Code` (makine okunur kod). HTTP durum kodu eşlemesi burada |
`logger/` | zap kurulumu. Sır yazılmaz |
`config/` | `config.yaml` + ortam değişkeni okuma. Zorunlu ayar eksikse uygulama **açılmaz** |
`mongodb/` | Bağlantı, `Ping`, index kurulumu (`EnsureIndexes`) |
`httpserver/` | Fiber kabuğu, jenerik `Serve[I,O]`, `WriteError`, iki sağlık ucu |
`archcheck/` | Katman kurallarını denetleyen motor |

`httpserver.Serve[I,O]` bu aşamanın en çok işe yarayan parçası: her uç için
tekrar eden "gövdeyi oku → handler'ı çağır → hata olursa çevir → JSON yaz"
kodunu bir kez yazıyor. Bir uç bağlamak tek satır:

```go
r.Get("/me", httpserver.Serve(handler, fiber.StatusOK, timeout))
```

### Kural zorlaması (`modules/arch_test.go`)

Bu aşamanın asıl çıktısı. Katman kurallarını gerçek dosya ağacı üzerinde
koşturan bir test:

- `domain/` üçüncü parti kütüphane ya da `context` import ederse test kırmızı
- `application/` Fiber, mongo sürücüsü, zap ya da `pkg/httpserver` import
  ederse test kırmızı
- `modules/` ağacının herhangi bir yerinde `net/http` veya `net/url` geçerse
  test kırmızı (dışa ağ çağrısı yasağı)

Kuralın **mantığı** `pkg/archcheck/` içinde ve kendi testine sahip. Sebep: hiç
ihlal yakalamayan bir denetleyici, olmayan denetleyiciden kötüdür — çünkü
koruma olduğu sanılır. `archcheck` testleri bilerek bozulmuş örnekler üzerinde
koşuyor.

### Açılış ve kapanış (`cmd/server/main.go`)

Sıra sabit ve değiştirilemez:

```
  yapılandırma oku
        |
        v
  log kur
        |
        v
  MongoDB'ye bağlan
        |
        v
  index'leri kur          <-- bunlar bitmeden istek kabul edilmiyor
        |
        v
  modülleri bağla
        |
        v
  HTTP sunucusunu başlat
```

Kapanış ters yönde: önce HTTP, sonra veritabanı. Tersi olursa çalışan bir
istek veritabanı altından çekilmiş hâlde patlar.

İki sağlık ucu ayrı sorular cevaplıyor:

| Uç | Soru |
|---|---|
`GET /health/live` | Süreç ayakta mı? |
`GET /health/ready` | İstek kabul edebilir mi? (veritabanı yanıt veriyor mu) |

### Çalıştırma

`smartnots/docker-compose.yml` — MongoDB + arka uç. `smartnots/.env.example`
hangi ortam değişkenlerinin gerektiğini sayıyor; değerler dosyada **yok**.

## Testler

Bu aşamada doğan paketlerin bugünkü test sayıları:

| Paket | Test |
|---|---|
`pkg/httpserver` | 21 |
`pkg/archcheck` | 11 |
`pkg/mongodb` | 7 |
`pkg/apperr` | 5 |
`pkg/logger` | 5 |
`modules` (katman testi) | 1 |
`pkg/config` | 32 |

`pkg/config` sayısı 02. aşamada büyüdü: oturum ayarlarının doğrulanması oraya
eklendi.

## Context ve kod

| | |
|---|---|
| Context | yok — platform katmanı |
| Koleksiyon ve index | yok. Index **kurma mekanizması** yazıldı, kurulacak index yok; her modül kendi index'ini kendi fazında getiriyor |
| Mekanizma | Fiber v3, jenerik `Serve[I,O]`, viper yapılandırma, zap log, mongo-driver, katman kuralı import testi, sıralı açılış/kapanış |

## Yetenekler

İki platform yeteneği doğdu:

- [`platform/service-lifecycle`](../../../openspec/specs/platform/service-lifecycle/spec.md) —
  açılış, hazırlık sorgusu, kapanış, panikleyen handler'ın uygulamayı
  düşürmemesi
- [`platform/configuration`](../../../openspec/specs/platform/configuration/spec.md) —
  sırların ayrı tutulması, kaynak öncelik sırası, eksik ayarın açılışta
  yakalanması

## Uygulanan kararlar

[ADR-0003](../../02-architecture/adr/tr/0003-go-ve-fiber.md) ·
[0004](../../02-architecture/adr/tr/0004-modul-siniri.md) ·
[0005](../../02-architecture/adr/tr/0005-katmanlar.md) ·
[0006](../../02-architecture/adr/tr/0006-outbound-port-yerlesimi.md) ·
[0007](../../02-architecture/adr/tr/0007-inbound-port-ve-serve.md) ·
[0010](../../02-architecture/adr/tr/0010-veritabani.md) ·
[0014](../../02-architecture/adr/tr/0014-hata-yonetimi.md) ·
[0016](../../02-architecture/adr/tr/0016-yasam-dongusu.md) ·
[0017](../../02-architecture/adr/tr/0017-yapilandirma.md) ·
[0018](../../02-architecture/adr/tr/0018-log.md) ·
[0019](../../02-architecture/adr/tr/0019-test-stratejisi.md) ·
[0023](../../02-architecture/adr/tr/0023-dosya-basligi-kurali.md) ·
[0024](../../02-architecture/adr/tr/0024-kod-ve-belge-dili.md) ·
[0025](../../02-architecture/adr/tr/0025-istemci-agaclari.md) ·
[0026](../../02-architecture/adr/tr/0026-manuel-dependency-injection.md) ·
[0028](../../02-architecture/adr/tr/0028-derleme-ve-calistirma.md)

Değiştirilen karar yok. Bu aşama var olan kararları uyguladı.

## Sırada ne var

Kimlik: hesap açma, giriş, oturum — [02-identity](../02-identity/02-identity.md).

Sebep: `user-auth` taban yetenek. Diğer altı yetenek kullanıcı kimliği olmadan
çalışmıyor, çünkü her sorgu `userId` ile çalışmak zorunda
([ADR-0012](../../02-architecture/adr/tr/0012-kayit-sahipligi.md)).
