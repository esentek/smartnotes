# Mimari karar kayıtları

Bu klasördeki her dosya bir mimari kararı ve gerekçesini tutar. Kararlar
**bağlayıcıdır**: kod yazmadan önce ilgili ADR okunur, aykırı bir şey gerekiyorsa
kod değil karar tartışılır.

Biçim ve disiplin [ADR-0001](0001-adr-sablonu.md) içinde. Yeni karar yazarken
[sablon.md](sablon.md) kullanılır.

## Liste

| # | Karar | Özet |
|---|---|---|
| [0001](0001-adr-sablonu.md) | ADR şablonu | Nygard biçimi, kronolojik numara, yaşamış karar silinmez |
| [0002](0002-mimari-yaklasim.md) | Mimari yaklaşım | Hexagonal + clean, DDD-lite; aggregate ve domain event yok |
| [0003](0003-go-ve-fiber.md) | Go ve Fiber v3 | Dil ve web çerçevesi, v3 gerekçesi |
| [0004](0004-modul-siniri.md) | Modül sınırı | İki modül: `identity`, `notes`; `internal/` ile kapalı |
| [0005](0005-katmanlar.md) | Katmanlar | api / application / domain / infrastructure, import testiyle zorlanır |
| [0006](0006-outbound-port-yerlesimi.md) | Outbound port yerleşimi | `application/<entity>_repository.go`; `port.go` yazılmaz |
| [0007](0007-inbound-port-ve-serve.md) | Inbound port ve Serve | Tek jenerik `Handler[I,O]`, controller üretilir |
| [0008](0008-use-case-yerlesimi.md) | Use case yerleşimi | `command/` ve `query/`, bir dosya bir use case (kodda yedi dosya birden çok handler taşıyor) |
| [0009](0009-domain-modeli.md) | Domain modeli | Kural verinin yanında; aggregate root, value object yok |
| [0010](0010-veritabani.md) | Veritabanı | MongoDB + resmi sürücü, ODM yok |
| [0011](0011-dokuman-sinirlari.md) | Doküman sınırları | Not = tutarlılık sınırı; açıklama, halka, etiket gömülü |
| [0012](0012-kayit-sahipligi.md) | Kayıt sahipliği | Hiçbir sorgu yalnız `_id` ile çalışmaz; her index `userId` ile başlar |
| [0013](0013-kimlik-dogrulama-ve-oturum.md) | Kimlik ve oturum | bcrypt, sunucu tarafı oturum (jeton biçimi ve taşıma → [0029](0029-oturum-jwt-ve-doner-yenileme.md)) |
| [0014](0014-hata-yonetimi.md) | Hata yönetimi | `pkg/apperr` tek tip, Kind + Code, log yalnız kenarda |
| [0015](0015-dogrulama-yerlesimi.md) | Doğrulama yerleşimi | Biçim `api/` DTO'sunda, iş kuralı `domain/`'de — **kodda etiket kütüphanesi hiç kullanılmadı**, biçim doğrulaması da `domain/`'de |
| [0016](0016-yasam-dongusu.md) | Yaşam döngüsü | Açılış sırası, graceful shutdown, iki sağlık ucu |
| [0017](0017-yapilandirma.md) | Yapılandırma | viper + `config.yaml`; sır ortam değişkeninde, eksikse açılmaz |
| [0018](0018-log.md) | Log | zap, yapılandırılmış, sır yazılmaz |
| [0019](0019-test-stratejisi.md) | Test stratejisi | Dört seviye (kodda beş: uç testi eklendi), stdlib `testing`, testcontainers |
| [0020](0020-disa-ag-cagrisi-yasagi.md) | Dışa ağ çağrısı yasağı | Kullanıcının verdiği adrese istek atılmaz; LLM çağrısı da yok ("hiç çıkmaz" maddesi → [0037](0037-posta-gonderimi.md)) |
| [0021](0021-istemci-guvenligi.md) | İstemci güvenliği | `innerHTML` yasak (yürürlükte); jetonun yeri → [0029](0029-oturum-jwt-ve-doner-yenileme.md), ayrıştırıcı → [0032](0032-zengin-metin-govde.md) |
| [0022](0022-api-sozlesmesi.md) | API sözleşmesi | `/api/v1`, kaynak odaklı yol, uç başına tek iş (29 uç öngörüldü, 60 oldu) |
| [0023](0023-dosya-basligi-kurali.md) | Dosya başlığı kuralı | `ROL` / `KALIP`, boş satır zorunlu (kapsam → [0039](0039-dosya-basligi-kapsami.md)) |
| [0024](0024-kod-ve-belge-dili.md) | Kod ve belge dili | Kod ve test adları İngilizce, anlatım Türkçe, sözlük zorunlu |
| [0025](0025-istemci-agaclari.md) | İstemci ağaçları | React web var; desktop ve mobile boş |
| [0026](0026-manuel-dependency-injection.md) | Manuel DI | Container yok, `module.go` kurar, `main.go` bağlar |
| [0027](0027-guvenlik-tabani.md) | Güvenlik tabanı | Kuralların tek listesi |
| [0028](0028-derleme-ve-calistirma.md) | Derleme ve çalıştırma | Docker compose, tek binary, `gofmt` ve `go vet` zorunlu |
| [0029](0029-oturum-jwt-ve-doner-yenileme.md) | Oturum: JWT ve döner yenileme | 15 dk JWT erişim + 15 gün dönen yenileme, `HttpOnly` çerez |
| [0030](0030-acik-kayit-ve-eposta-dogrulama.md) | Açık kayıt ve e-posta doğrulama | Herkese açık kayıt, altı haneli kod, `dev` / `smtp` modu |
| [0031](0031-konu-basligi-terimi.md) | Konu başlığı / Topic terimi | "dizin" → konu başlığı, `Heading` → `Topic`; karar değil ad değişiyor |
| [0032](0032-zengin-metin-govde.md) | Zengin metin gövde ve beyaz liste | Gövde biçimli belge; editör TipTap; beyaz liste sunucuda ve Go tipinin kendisi |
| [0033](0033-resim-deposu.md) | Resim deposu | Resim diskte dosya, gövdede yalnız adres; yol kullanıcı yazısından üretilmez; video yüklenmez |
| [0034](0034-turkce-metin-karsilastirma.md) | Türkçe metin karşılaştırma | Harf katlaması veritabanında (`locale: "tr"`); kullanıcı metnine `ToLower` uygulanmaz; etikette harf büyüklüğü ayrımdır |
| [0035](0035-arama-karsilastirmasi.md) | Arama karşılaştırması | Aramada katlama metin dizininin dilinden gelir (`turkish`); `collation` arama yolunda sessizce yok sayılıyor; aranabilir metin ayrı koleksiyonda satır satır durur |
| [0036](0036-not-bolumleri.md) | Not bölümleri ve sayfalar | Bölüm kendi kaydı ve bir sayfa; not birinci sayfa; bölümler düz, ara başlık gövdeden türetilir; sıra saklanır, numara hesaplanır |
| [0037](0037-posta-gonderimi.md) | Posta gönderimi | Arka uç yalnız yapılandırmadan gelen tek posta sunucusuna çıkar; SMTP, HTTP API değil; ADR-0020'nin "hiç çıkmaz" maddesi düştü, geri kalanı yürürlükte |
| [0038](0038-guvenlik-basliklari-ve-tarama.md) | Güvenlik başlıkları ve bağımlılık taraması | Yanıt başlıkları Go ve nginx'te birlikte; CSP satır içi script'e izin vermiyor; `govulncheck` ve `npm audit` derleme hattında; Go yama sürümü sabit |
| [0039](0039-dosya-basligi-kapsami.md) | Dosya başlığının kapsamı | `ROL` / `KALIP` yalnız üretim dosyalarında; test dosyası düz açıklama yorumuyla başlar |

## Durum

Hepsi **Kabul edildi**. İlk otuzu 2026-12-07'de, kod yazılmadan önce
yazıldı. Dokuzu sonradan yazıldı:

| # | Tarih | Hangi aşamada |
|---|---|---|
| [0031](0031-konu-basligi-terimi.md) | 2026-12-08 | 03 — konu ağacı |
| [0032](0032-zengin-metin-govde.md) | 2026-12-09 | 06 — zengin metin |
| [0033](0033-resim-deposu.md) | 2026-12-10 | 07 — not açıklaması |
| [0034](0034-turkce-metin-karsilastirma.md) | 2026-12-11 | 08 — etiket |
| [0035](0035-arama-karsilastirmasi.md) | 2026-12-11 | 09 — arama kutusu |
| [0036](0036-not-bolumleri.md) | 2026-12-12 | 10 — not bölümleri |
| [0037](0037-posta-gonderimi.md) | 2026-12-13 | 12 — posta ve hesap |
| [0038](0038-guvenlik-basliklari-ve-tarama.md) | 2026-12-14 | yayın hazırlığı |
| [0039](0039-dosya-basligi-kapsami.md) | 2026-12-14 | yayın hazırlığı |

[0031](0031-konu-basligi-terimi.md)–[0035](0035-arama-karsilastirmasi.md) kod
yazılırken doğdu. [0036](0036-not-bolumleri.md) ise aşamanın kodu yazılmadan
önce, change'in girdisi olarak yazıldı.
[0038](0038-guvenlik-basliklari-ve-tarama.md) ve
[0039](0039-dosya-basligi-kapsami.md) yayın öncesi gözden geçirmede yazıldı:
ilki iki açık güvenlik sorusunu kapattı, ikincisi
[0023](0023-dosya-basligi-kurali.md)'ün kapsamını daralttı.

[ADR-0013](0013-kimlik-dogrulama-ve-oturum.md)'ün iki maddesi —
jeton biçimi ve taşıma yeri — [ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)
ile değişti; geri kalanı yürürlükte.

[ADR-0034](0034-turkce-metin-karsilastirma.md)'ün 2. maddesi —
"veritabanındaki karşılaştırma collation ile yapılır" — arama yolunda
[ADR-0035](0035-arama-karsilastirmasi.md) ile değişti: `$text`
collation'ı yok sayıyor, katlama metin dizininin dilinden geliyor.
Eşitlik karşılaştırmalarında madde yürürlükte.

Yaşamış bir ADR silinmez ve yerinde
düzeltilmez ([ADR-0001](0001-adr-sablonu.md)).

`openspec/changes/archive/2026-12-07-01-foundation` şu kararları koda çevirdi:

[0003](0003-go-ve-fiber.md) · [0004](0004-modul-siniri.md) ·
[0005](0005-katmanlar.md) · [0006](0006-outbound-port-yerlesimi.md) ·
[0007](0007-inbound-port-ve-serve.md) · [0010](0010-veritabani.md) ·
[0014](0014-hata-yonetimi.md) · [0016](0016-yasam-dongusu.md) ·
[0017](0017-yapilandirma.md) · [0018](0018-log.md) ·
[0019](0019-test-stratejisi.md) · [0023](0023-dosya-basligi-kurali.md) ·
[0024](0024-kod-ve-belge-dili.md) · [0025](0025-istemci-agaclari.md) ·
[0026](0026-manuel-dependency-injection.md) ·
[0028](0028-derleme-ve-calistirma.md)

Sonraki aşamalar şunları koda çevirdi: [0029](0029-oturum-jwt-ve-doner-yenileme.md)
ve [0030](0030-acik-kayit-ve-eposta-dogrulama.md) (02),
[0031](0031-konu-basligi-terimi.md) (03),
[0032](0032-zengin-metin-govde.md) (06),
[0033](0033-resim-deposu.md) (07),
[0034](0034-turkce-metin-karsilastirma.md) (08 — kural kodda zaten
uygulanıyordu, bu ADR onu yazıya geçirdi),
[0035](0035-arama-karsilastirmasi.md) (09).

Geri kalanı ürün yetenekleriyle birlikte koda dönecek.
