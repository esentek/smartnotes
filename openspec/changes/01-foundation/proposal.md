# Proposal

## Why

Yirmi sekiz mimari karar yazılı ([docs/02-architecture/adr/tr/](../../../docs/02-architecture/adr/tr/README.md)),
ama hiçbiri çalışmıyor. `domain/` katmanının üçüncü parti kütüphane import
etmemesi şu an bir temenni; ihlal edildiğinde kimse farketmez.

Mevcut kod bu kararların hiçbirine uymuyor: tek `Services` struct'ı yedi depoyu
ve otuz use case'i taşıyor, veritabanı PostgreSQL, web çerçevesi yok, yaşam
döngüsü yok. Yeniden yazım gerekiyor.

Bu değişiklik iki şey kuruyor: kodun yaşayacağı klasör yapısı, ve o yapıyı
**zorlayan** araçlar. Zorlama kısmı ilk özellikten önce gelmek zorunda, çünkü
ilk özellik yazılırken ihlal edilen bir kuralı sonradan geri almak kodun
tamamını dolaşmak demek — bu proje bunu bir kez yaşadı (0.2.1 sürümünde
`internal/adapter` klasörü kaldırılırken bütün ağaç dolaşıldı).

## What Changes

- `smartnots/` ağacı açılır: `backend/`, `frontend/`, `desktop/`, `mobile/`
  ([ADR-0025](../../../docs/02-architecture/adr/tr/0025-istemci-agaclari.md)).
  `desktop/` ve `mobile/` yalnız birer `README.md` taşır.
- `smartnots/backend/` altında Go modülü kurulur: `go.mod`, `cmd/server/main.go`,
  `pkg/`, `modules/`. Yerleşim
  [ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md)'e birebir uyar.
- Web çerçevesi **Fiber v3** olur
  ([ADR-0003](../../../docs/02-architecture/adr/tr/0003-go-ve-fiber.md)).
- `pkg/httpserver` yazılır: jenerik `Serve[I,O]` ve `WriteError`
  ([ADR-0007](../../../docs/02-architecture/adr/tr/0007-inbound-port-ve-serve.md),
  [ADR-0014](../../../docs/02-architecture/adr/tr/0014-hata-yonetimi.md)).
- `pkg/apperr`, `pkg/logger`, `pkg/config`, `pkg/mongodb`, `pkg/archcheck`
  yazılır.
- `modules/arch_test.go` yazılır. Katman kurallarını import testiyle zorlar;
  ihlal testi kırmızıya düşürür. Kural mantığı `pkg/archcheck/` içinde yaşar ve
  **kendi testine** sahiptir — hiç ihlal yakalamayan bir denetleyici, olmayan
  denetleyiciden kötüdür
  ([ADR-0005](../../../docs/02-architecture/adr/tr/0005-katmanlar.md)).
- Veritabanı **MongoDB** olur
  ([ADR-0010](../../../docs/02-architecture/adr/tr/0010-veritabani.md)).
  Bağlantı ve index kurulumu `pkg/mongodb` içinde.
- Uygulama açılış sırası ve kapanışı
  [ADR-0016](../../../docs/02-architecture/adr/tr/0016-yasam-dongusu.md)'ya göre
  kurulur: yapılandırma oku → log kur → MongoDB bağlan → index kur → modüller →
  HTTP sunucusu. Durdurma sinyalinde sıralı kapanış (graceful shutdown).
- İki sağlık kontrolü ucu açılır: `GET /health/live` ve `GET /health/ready`.
- Yapılandırma okuma kurulur
  ([ADR-0017](../../../docs/02-architecture/adr/tr/0017-yapilandirma.md)): sırlar
  ortam değişkeninden, davranış `config.yaml`'dan. Zorunlu bir ayar eksikse
  uygulama açılmaz.
- `smartnots/docker-compose.yml` yazılır (MongoDB + yeni arka uç). Kökteki
  `docker-compose.yml` ESKİ yığını ayağa kaldırmaya devam ettiği için
  değiştirilmiyor; eski ağaç silinince yeni dosya köke taşınır.
  `smartnots/.env.example` ve
  `scripts/kontrol.ps1` yazılır
  ([ADR-0028](../../../docs/02-architecture/adr/tr/0028-derleme-ve-calistirma.md)).

**BREAKING yok** — yeni ağaç mevcut `backend/` ve `web/` klasörlerinin yanında
doğuyor, ikisine dokunulmuyor. Eski ağaç son fazda silinir.

## Capabilities

### New Capabilities

**`platform/service-lifecycle`** — Arka ucun açılışı, hazır olup olmadığının
dışarıdan sorulabilmesi ve kapanışı.

```
  Index hazir olmadan istek kabul edilmemesi
  Canlilik ve hazirlik ayri sorulabilmesi
  Kapanista calisan isin bitirilmesi
  Bir handler panikleyince uygulamanin dusmemesi
```

**`platform/configuration`** — Uygulamanın ayarlarını nereden okuduğu ve eksik
ya da geçersiz ayar karşısındaki davranışı.

```
  Sirlarin diger ayarlardan ayri tutulmasi
  Ayar kaynaklarinin oncelik sirasi
  Eksik veya gecersiz ayarin acilista yakalanmasi
  Ayarlarin tek yerde okunmasi
```

Her maddenin senaryoları `specs/` altındaki dosyalarda. Bu liste
gereksinimlerin tamamı — eksik bir davranış varsa buradan görülür.

### Modified Capabilities

Yok. Mevcut yedi spec ürün davranışını tanımlıyor ve bu değişiklik ürün
davranışına dokunmuyor. Onların uçları ve kodu sonraki fazlarda yeniden
yazılacak; gereksinimleri değişmiyor.

## Impact

**Yeni kod**

```
  smartnots/backend/go.mod
  smartnots/backend/cmd/server/main.go
  smartnots/backend/pkg/apperr/ · logger/ · config/ · mongodb/ · httpserver/ · archcheck/
  smartnots/backend/modules/arch_test.go
  smartnots/desktop/README.md
  smartnots/mobile/README.md
```

**Yeni araç dosyaları**

```
  smartnots/docker-compose.yml   (MongoDB + yeni arka uç)
  smartnots/.env.example
  .gitignore           (güncellenir)
  scripts/kontrol.ps1
```

**Bağımlılıklar.** İlk kez bu kararlara uygun üçüncü parti kütüphane giriyor:
Fiber v3 ([ADR-0003](../../../docs/02-architecture/adr/tr/0003-go-ve-fiber.md)),
mongo-driver ([ADR-0010](../../../docs/02-architecture/adr/tr/0010-veritabani.md)),
zap ([ADR-0018](../../../docs/02-architecture/adr/tr/0018-log.md)). Hiçbiri
`domain/` ya da `application/` içine giremiyor; `arch_test.go` bunu denetliyor.

**Çalıştırma biçimi değişiyor.** Bu değişiklikten sonra yeni arka uç
`docker compose up` ile ayağa kalkıyor ve MongoDB compose içinde geliyor.

**Dokunulmayanlar.** Mevcut `backend/` (Go + PostgreSQL) ve `web/` (React)
klasörleri yerinde duruyor ve çalışmaya devam ediyor. `openspec/specs/`
altındaki yedi spec'e dokunulmuyor.

**Dayandığı kararlar:** ADR-0003 · ADR-0004 · ADR-0005 · ADR-0006 · ADR-0007 ·
ADR-0010 · ADR-0012 · ADR-0014 · ADR-0016 · ADR-0017 · ADR-0018 · ADR-0019 ·
ADR-0020 · ADR-0023 · ADR-0024 · ADR-0025 · ADR-0026 · ADR-0028.

**Değiştirilen karar yok.** Bu değişiklik var olan kararları uyguluyor,
hiçbirini geçersiz kılmıyor.

## Kapsam dışı

Bu değişiklikte **yapılmayacak** olanlar:

- **Hiçbir iş mantığı.** Hesap, dizin, not, açıklama, etiket, paylaşım —
  hiçbiri.
- **Modül klasörleri açılmıyor.** `modules/` yalnız kural testini taşıyor.
  `identity/` ve `notes/` klasörleri kendi fazlarıyla birlikte doğuyor.
- **Hiçbir koleksiyon ve index.** Index kurma mekanizması yazılıyor ama
  kurulacak index yok; her modül kendi index'lerini kendi fazında getiriyor.
- **Kimlik doğrulama yok.** `GET /health/*` dışında hiçbir uç açılmıyor.
- **`pkg/httpclient` açılmıyor** ve hiç açılmayacak
  ([ADR-0020](../../../docs/02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)).
- **İstemci dokunulmuyor.** `frontend/` klasörü açılıyor ama mevcut React
  uygulaması taşınmıyor; taşıma son fazda.
- **Eski ağaç silinmiyor.** `backend/` ve `web/` yerinde duruyor.
