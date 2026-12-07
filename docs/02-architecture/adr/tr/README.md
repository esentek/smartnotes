# Mimari karar kayıtları

Bu klasördeki her dosya bir mimari kararı ve gerekçesini tutar. Kararlar
**bağlayıcıdır**: kod yazmadan önce ilgili ADR okunur, aykırı bir şey gerekiyorsa
kod değil karar tartışılır.

Biçim ve disiplin [ADR-0001](0001-adr-sablonu.md) içinde. Yeni karar yazarken
[sablon.md](sablon.md) kullanılır.

## Liste

| # | Karar | Özet |
|---|---|---|
| [0001](0001-adr-sablonu.md) | ADR şablonu | Nygard biçimi, kronolojik numara, karar silinmez |
| [0002](0002-mimari-yaklasim.md) | Mimari yaklaşım | Hexagonal + clean, DDD-lite; aggregate ve domain event yok |
| [0003](0003-go-ve-fiber.md) | Go ve Fiber v3 | Dil ve web çerçevesi, v3 gerekçesi |
| [0004](0004-modul-siniri.md) | Modül sınırı | İki modül: `identity`, `notes`; `internal/` ile kapalı |
| [0005](0005-katmanlar.md) | Katmanlar | api / application / domain / infrastructure, import testiyle zorlanır |
| [0006](0006-outbound-port-yerlesimi.md) | Outbound port yerleşimi | `application/<entity>_repository.go`; `port.go` yazılmaz |
| [0007](0007-inbound-port-ve-serve.md) | Inbound port ve Serve | Tek jenerik `Handler[I,O]`, controller üretilir |
| [0008](0008-use-case-yerlesimi.md) | Use case yerleşimi | `command/` ve `query/`, bir dosya bir use case |
| [0009](0009-domain-modeli.md) | Domain modeli | Kural verinin yanında; aggregate root, value object yok |
| [0010](0010-veritabani.md) | Veritabanı | MongoDB + resmi sürücü, ODM yok |
| [0011](0011-dokuman-sinirlari.md) | Doküman sınırları | Not = tutarlılık sınırı; açıklama, halka, etiket gömülü |
| [0012](0012-kayit-sahipligi.md) | Kayıt sahipliği | Hiçbir sorgu yalnız `_id` ile çalışmaz; her index `userId` ile başlar |
| [0013](0013-kimlik-dogrulama-ve-oturum.md) | Kimlik ve oturum | bcrypt, rastgele jeton, TTL index ile sönme |
| [0014](0014-hata-yonetimi.md) | Hata yönetimi | `pkg/apperr` tek tip, Kind + Code, log yalnız kenarda |
| [0015](0015-dogrulama-yerlesimi.md) | Doğrulama yerleşimi | Biçim `api/` DTO'sunda, iş kuralı `domain/`'de |
| [0016](0016-yasam-dongusu.md) | Yaşam döngüsü | Açılış sırası, graceful shutdown, iki sağlık ucu |
| [0017](0017-yapilandirma.md) | Yapılandırma | Sır ortam değişkeninde, davranış dosyada, eksikse açılmaz (viper & config.yaml → [0029](0029-yapilandirma-dosyasi-ve-viper.md)) |
| [0018](0018-log.md) | Log | zap, yapılandırılmış, sır yazılmaz |
| [0019](0019-test-stratejisi.md) | Test stratejisi | Dört seviye, stdlib `testing`, testcontainers (test adı → [0030](0030-test-adlari-ingilizce.md)) |
| [0020](0020-disa-ag-cagrisi-yasagi.md) | Dışa ağ çağrısı yasağı | Arka uç internete çıkmaz; LLM çağrısı da yok |
| [0021](0021-istemci-guvenligi.md) | İstemci güvenliği | `innerHTML` yasak, metin React elemanına ayrıştırılır |
| [0022](0022-api-sozlesmesi.md) | API sözleşmesi | `/api/v1`, kaynak odaklı yol, uç başına tek iş |
| [0023](0023-dosya-basligi-kurali.md) | Dosya başlığı kuralı | `ROL` / `KALIP`, boş satır zorunlu |
| [0024](0024-kod-ve-belge-dili.md) | Kod ve belge dili | Kod İngilizce, anlatım Türkçe, sözlük zorunlu |
| [0025](0025-istemci-agaclari.md) | İstemci ağaçları | React web var; desktop ve mobile boş |
| [0026](0026-manuel-dependency-injection.md) | Manuel DI | Container yok, `module.go` kurar, `main.go` bağlar |
| [0027](0027-guvenlik-tabani.md) | Güvenlik tabanı | Kuralların tek listesi |
| [0028](0028-derleme-ve-calistirma.md) | Derleme ve çalıştırma | Docker compose, tek binary, `gofmt` ve `go vet` zorunlu |
| [0029](0029-yapilandirma-dosyasi-ve-viper.md) | Yapılandırma dosyası ve viper | `config.yaml` + viper; ADR-0017'nin iki maddesini değiştirir |
| [0030](0030-test-adlari-ingilizce.md) | Test adları İngilizce | ADR-0024'ün test adı satırını değiştirir; anlatım yoruma taşınır |

## Durum

Hepsi **Kabul edildi**, tarih 2026-12-07.

[ADR-0017](0017-yapilandirma.md)'nin iki maddesi
[ADR-0029](0029-yapilandirma-dosyasi-ve-viper.md) ile değişti; geri kalanı
yürürlükte. Eski ADR silinmez, yerinde düzeltilmez
([ADR-0001](0001-adr-sablonu.md)).

`openspec/changes/01-foundation` şu kararları koda çevirdi:

[0003](0003-go-ve-fiber.md) · [0004](0004-modul-siniri.md) ·
[0005](0005-katmanlar.md) · [0006](0006-outbound-port-yerlesimi.md) ·
[0007](0007-inbound-port-ve-serve.md) · [0010](0010-veritabani.md) ·
[0014](0014-hata-yonetimi.md) · [0016](0016-yasam-dongusu.md) ·
[0017](0017-yapilandirma.md) · [0018](0018-log.md) ·
[0019](0019-test-stratejisi.md) · [0023](0023-dosya-basligi-kurali.md) ·
[0024](0024-kod-ve-belge-dili.md) · [0025](0025-istemci-agaclari.md) ·
[0026](0026-manuel-dependency-injection.md) ·
[0028](0028-derleme-ve-calistirma.md) ·
[0029](0029-yapilandirma-dosyasi-ve-viper.md)

Geri kalanı ürün yetenekleriyle birlikte koda dönecek.
