# Tasks

## 1. Sürüm kontrolü ve ağaç

- [ ] 1.1 (BEKLEMEDE — kullanıcı onayı) `git init` yap, `.gitignore`'u `.env` / `*.exe` / `frontend/node_modules` / `frontend/dist` kapsayacak biçimde güncelle ve `git status`'ün çalıştığını doğrula
- [ ] 1.2 (BEKLEMEDE — kullanıcı onayı) Mevcut hâli tek commit olarak kaydet ve `git log`'da göründüğünü doğrula
- [x] 1.3 `smartnots/backend/{cmd/server,modules,pkg}`, `smartnots/frontend`, `smartnots/desktop`, `smartnots/mobile` klasörlerini aç; eski `backend/` ve `web/` klasörlerinin yerinde durduğunu doğrula
- [x] 1.4 `smartnots/desktop/README.md` ve `smartnots/mobile/README.md` yaz (yüzey henüz yok, teknoloji seçilmedi, seçilince ADR yazılacak) ve dosyaların durduğunu doğrula

## 2. Go modülü ve bağımlılıklar

- [x] 2.1 `smartnots/backend/go.mod` oluştur (modül adı `smartnots`, Go 1.26 — Fiber v3.7.0 bunu gerektiriyor) ve `go build ./...` komutunun geçtiğini doğrula
- [x] 2.2 Fiber v3.7.0, mongo-driver v2.10.1 ve zap v1.28.0 bağımlılıklarını ekle; `go mod tidy` sonrası `go.sum`'ın oluştuğunu doğrula

## 3. pkg/apperr

- [x] 3.1 `pkg/apperr/apperr.go` yaz: altı `Kind`, `Error` tipi, `Code`/`Message` alanları, `Unwrap`, yapıcı fonksiyonlar (`Invalid`, `NotFound`, `Unauthorized`, `Forbidden`, `Conflict`) ve `IsNotFound` benzeri yardımcılar
- [x] 3.2 `errors.As` ile sarılan hatadan `*apperr.Error` çıkarıldığını doğrulayan test yaz ve geçtiğini doğrula

## 4. pkg/logger

- [x] 4.1 `pkg/logger/logger.go` yaz: zap tabanlı, her kayda uygulama sürümünü ekleyen kurucu, seviye yapılandırmadan
- [x] 4.2 Her kaydın sürüm alanı taşıdığını doğrulayan test yaz ve geçtiğini doğrula

## 5. pkg/config

- [x] 5.1 `pkg/config/config.go` yaz: `MongoURI` (zorunlu), `MongoDatabase` (zorunlu), `HTTPAddr`, `RequestTimeout`, `ShutdownTimeout`, `LogLevel`, `AppVersion`; tipli struct döner
- [x] 5.2 Zorunlu ayar eksikse hata döndüğünü, hangi ayarın eksik olduğunun hatada yazdığını doğrulayan test yaz
- [x] 5.3 Geçersiz süre değerinin hata döndüğünü ve ortam değişkeninin varsayılanı ezdiğini doğrulayan test yaz
- [x] 5.4 `grep` ile `os.Getenv` çağrısının yalnız `pkg/config` içinde bulunduğunu doğrula

## 6. pkg/mongodb

- [x] 6.1 `pkg/mongodb/mongodb.go` yaz: `Connect(ctx, uri, dbName)` bağlanır ve ping atar; `Ping(ctx)` ve `Close(ctx)` sunar
- [x] 6.2 `IndexSet` tipi ve `EnsureIndexes(ctx, db, sets)` yaz; boş listeyle hatasız döndüğünü ve kurulan index sayısını döndürdüğünü doğrula
- [x] 6.3 Ulaşılamayan adres verildiğinde `Connect`'in hata döndürdüğünü doğrulayan test yaz

## 7. pkg/httpserver

- [x] 7.1 `pkg/httpserver/serve.go` yaz: `Handler[I,O]` arayüzü, `Serve[I,O](h, successStatus, timeout)`, bind sırası gövde→sorgu→yol→başlık, gövde yalnız varsa okunur
- [x] 7.2 `WriteError` ve `Kind`→HTTP eşlemesini yaz; `apperr` taşımayan hatanın Fiber'a geri döndüğünü doğrula
- [x] 7.3 `Serve` için gerçek HTTP isteğiyle test yaz: gövdeli `POST`, gövdesiz `GET`, yol parametresi, sorgu dizisi, başlık — beşinin de istek struct'ına bağlandığını doğrula
- [x] 7.4 `successStatus` 204 verildiğinde gövdesiz yanıt döndüğünü, 201 verildiğinde JSON döndüğünü doğrulayan test yaz
- [x] 7.5 `pkg/httpserver/server.go` yaz: Fiber uygulamasını kurar, `recover` middleware'i takar, merkezi hata yakalayıcıyı bağlar, `Start`/`Shutdown` sunar
- [x] 7.6 `pkg/httpserver/health.go` yaz: `GET /health/live` ve `GET /health/ready`; `ready` her istekte ping atar, ping 2 sn zaman aşımına uğrar
- [x] 7.7 Panikleyen bir handler'ın `500` döndürdüğünü ve sürecin ayakta kaldığını doğrulayan test yaz
- [x] 7.8 `live`'ın veritabanına bakmadan `200` döndüğünü, `ready`'nin ping başarısızsa `503` döndüğünü doğrulayan test yaz

## 8. pkg/archcheck ve mimari testi

- [x] 8.1 `pkg/archcheck/archcheck.go` yaz: bir ağacı tarar, dosya yoluna göre katmanı belirler, yasaklı import'ları bulur, `ScannedFiles` ve `Violations` döner; kural parametre olarak verilir, alan bilgisi gömülmez
- [x] 8.2 `pkg/archcheck/archcheck_test.go` yaz: bilerek bozulmuş uydurma ağaçlarda ihlalin yakalandığını, temiz ağaçta hiç ihlal bulunmadığını doğrula
- [x] 8.3 `modules/arch_test.go` yaz: kuralı `modules/` ağacına uygular, taranan dosya sayısını log'a yazar, ihlali `t.Errorf` ile bildirir
- [x] 8.4 Kuralın gerçekten çalıştığını kanıtla: geçici bir `modules/` dosyasına yasaklı import ekle, testin kırmızıya düştüğünü gör, dosyayı geri al
- [x] 8.5 Dışa ağ çağrısı yasağını `archcheck` kuralına ekle (`net/http` istemci kullanımı `modules/` içinde yasak) ve testin geçtiğini doğrula

## 9. cmd/server/main.go

- [x] 9.1 Açılış sırasını yaz: yapılandırma → log → MongoDB bağlan → `EnsureIndexes` → HTTP sunucusu; her adım başarısızsa sıfırdan farklı çıkış kodu ve log
- [x] 9.2 HTTP sunucusunu goroutine'de başlat; `ListenAndServe` hatasını ayrı kanaldan ana akışa taşı
- [x] 9.3 `signal.NotifyContext` ile `SIGINT`/`SIGTERM` dinle; sırayla HTTP kapat → MongoDB kapat → çıkış kodu; süre dolarsa log'a yaz
- [x] 9.4 `main.go`'nun hiçbir `internal/` paketini import etmediğini doğrula

## 10. Araç dosyaları

- [x] 10.1 `smartnots/docker-compose.yml` yaz: `mongo` servisi, kalıcı birim, healthcheck, `stop_grace_period`; `api` servisi `mongo` hazır olunca başlar. Kökteki compose dosyasına DOKUNULMAZ (eski yığın çalışmaya devam ediyor)
- [x] 10.2 `smartnots/.env.example` yaz: yalnız ayar adları, hiçbir gerçek değer yok
- [x] 10.3 `smartnots/backend/Dockerfile` yaz ve `docker compose build` komutunun geçtiğini doğrula
- [x] 10.4 `scripts/kontrol.ps1` yaz: `gofmt -l`, `go vet`, `go test` sırayla, ilk hatada durur

## 11. Doğrulama

- [x] 11.1 `gofmt -l .` çıktısının boş olduğunu doğrula
- [x] 11.2 `go vet ./...` komutunun temiz geçtiğini doğrula
- [x] 11.3 `go test ./...` komutunun geçtiğini doğrula
- [x] 11.4 `docker compose up` ile ayağa kaldır; `/health/live` ve `/health/ready` uçlarının `200` döndüğünü doğrula
- [x] 11.5 Çalışan süreci `SIGTERM` ile durdur; log'da sıralı kapanışın göründüğünü ve çıkış kodunun `0` olduğunu doğrula
- [x] 11.6 MongoDB'yi durdurup `/health/ready`'nin `503`, `/health/live`'ın `200` döndüğünü doğrula
- [x] 11.7 `openspec validate 01-foundation --type change` komutunun geçtiğini doğrula

## 12. Eski ağacın kaldırılması

- [x] 12.1 `backend/internal/app/skill.go`, `skill_test.go` ve `services_test.go` dosyalarını `referans/eski-backend/` altına taşı; nereye gidecekleri ve niçin tutulduklarını anlatan `README.md` yaz (skill ayrıştırıcı ve `Realign` mantığı Faz 05'te domain'e taşınacak, sürüm kontrolü olmadığı için silinseler geri gelmezdi)
- [x] 12.2 `backend/` klasörünü sil ve `smartnots/backend` dışında Go kodu kalmadığını doğrula
- [x] 12.3 `.cursor/` klasörünü sil (OpenSpec'in Cursor komutları; `openspec init` ile yeniden üretilebilir)

## 13. Yapılandırma dosyası ve viper

Bu grup sonradan eklendi: kullanıcı FullEntegre'deki `config.yaml` + viper
kurulumunu istedi. Karar `design.md` → karar 7 ve
[ADR-0029](../../../docs/02-architecture/adr/tr/0029-yapilandirma-dosyasi-ve-viper.md).

- [x] 13.1 [ADR-0029](../../../docs/02-architecture/adr/tr/0029-yapilandirma-dosyasi-ve-viper.md) yaz; [ADR-0017](../../../docs/02-architecture/adr/tr/0017-yapilandirma.md)'nin başına hangi maddesinin nereye taşındığını ekle, gövdesine dokunma; ADR indeksini güncelle
- [x] 13.2 `github.com/spf13/viper@v1.21.0` bağımlılığını ekle ve `go mod tidy` sonrası derlemenin geçtiğini doğrula
- [x] 13.3 `pkg/config`'i iç içe bölümlere çevir (`app`, `server`, `database`, `log`, `secrets`) ve `mapstructure` etiketleriyle eşle
- [x] 13.4 `Secrets` bölümünü `mapstructure:"-"` yap; `config.yaml`'a yazılan bir sırrın struct'a DOLMADIĞINI testle doğrula
- [x] 13.5 Sırrı `v.BindEnv` ile açıkça bağla (`MONGO_URI`); `AutomaticEnv`'in görmediğini doğrula
- [x] 13.6 `setDefaults` içine `database.name` için boş dizge kaydı ekle — viper tuzağı: anahtarı tanımadığı için ortam değişkeni sessizce görmezden geliniyordu
- [x] 13.7 `TestHerAyarOrtamDegiskeniyleEzilebilir` yaz: yedi ayarın tamamının ortam değişkeniyle ezilebildiğini doğrula (tuzağın nöbetçisi)
- [x] 13.8 `backend/config.yaml` yaz: her ayarın yanında ne işe yaradığı yorum olarak; hiçbir sır yok
- [x] 13.9 Depodaki `config.yaml`'ın geçerli olduğunu ve sır içermediğini testle doğrula
- [x] 13.10 Bozuk YAML'ın hata döndürdüğünü, dosya bulunamamasının hata OLMADIĞINI testle doğrula
- [x] 13.11 Öncelik sırasını testle doğrula: ortam > dosya > varsayılan
- [x] 13.12 `config.Dir()` yaz (`CONFIG_DIR`, varsayılan `.`); `main.go`'yu `config.Load(config.Dir())` çağıracak biçimde güncelle
- [x] 13.13 `Dockerfile`'a `config.yaml` kopyalamasını ve `CONFIG_DIR=/etc/smartnots` ayarını ekle
- [x] 13.14 `docker-compose.yml` ve `.env.example`'ı yeni ayar adlarına çevir (`DATABASE_NAME`, `LOG_LEVEL`, `SERVER_*`); `.env.example` davranış ayarlarını `config.yaml`'a yönlendirsin
- [x] 13.15 Konteynerde doğrula: `CONFIG_DIR` yanlışken `database.name zorunlu` diyip açılmıyor, `DATABASE_NAME` ortamdan verilince açılıyor, `APP_VERSION` ve `SERVER_ADDR` dosyayı eziyor

## 14. Tanımlayıcıların İngilizceye çevrilmesi

Kullanıcı kod içinde Türkçe fonksiyon ve değişken adları gördü; CLAUDE.md'nin
dil tablosu da bunların İngilizce olmasını söylüyor
([ADR-0024](../../../docs/02-architecture/adr/tr/0024-kod-ve-belge-dili.md)).

- [x] 14.1 Yerel değişken, parametre ve yardımcı fonksiyon adlarını İngilizceye çevir; yalnız KOD satırlarına dokunan bir dönüşüm kullan (yorum satırları Türkçe kalır)
- [x] 14.2 Test yardımcılarını ve test içi tipleri çevir (`buildTree`, `captureStderr`, `setRequiredEnv`, `echoRequest`, `panickingHandler`...)
- [x] 14.3 Eski adı anan yorum satırlarını güncelle (`// eslesen,` → `// matchRule,` gibi); yorumun dili Türkçe kalır
- [x] 14.4 [ADR-0030](../../../docs/02-architecture/adr/tr/0030-test-adlari-ingilizce.md) yaz: test adları İngilizce olur, anlatım Türkçe yoruma taşınır
- [x] 14.5 [ADR-0024](../../../docs/02-architecture/adr/tr/0024-kod-ve-belge-dili.md) ve [ADR-0019](../../../docs/02-architecture/adr/tr/0019-test-stratejisi.md)'un başına hangi maddesinin ADR-0030'a taşındığını ekle; gövdelerine DOKUNMA; ADR indeksini güncelle
- [x] 14.6 Altmış beş test fonksiyon adını İngilizceye çevir
- [x] 14.7 `grep` ile kod satırlarında Türkçe tanımlayıcı kalmadığını doğrula (Türkçe metin ve yorumlar hariç)
- [x] 14.8 `gofmt`, `go vet` ve `go test ./...` komutlarının geçtiğini doğrula

## 15. Ön ucun yeni ağaca taşınması

[ADR-0025](../../../docs/02-architecture/adr/tr/0025-istemci-agaclari.md) bu
taşımayı son faza koymuştu; kullanıcı eski ağacı şimdi temizlemek istedi ve
taşıma buraya alındı.

**Taşınan yalnız dosyalar.** `api.js` hâlâ ESKİ uç adreslerine bakıyor ve yeni
arka uçla konuşamıyor; sözleşmeye uydurma işi kendi fazında
([ADR-0022](../../../docs/02-architecture/adr/tr/0022-api-sozlesmesi.md)). Bu
yüzden `frontend` servisi `docker-compose.yml`'e EKLENMEDİ — çalışmayan bir
servis eklemek yanıltıcı olurdu.

- [x] 15.1 `web/` içindeki kaynak dosyaları `smartnots/frontend/` altına taşı; `node_modules` ve `dist` taşınmaz (yeniden üretilebilir, `.gitignore`'da)
- [x] 15.2 `web/` klasörünü sil
- [x] 15.3 `.gitignore`'u yeni yollara çevir (`smartnots/frontend/node_modules`, `smartnots/frontend/dist`); ölü `web/` ve `backend/api` satırlarını kaldır
- [x] 15.4 `npm install` ve `npm run build` komutlarının yeni yerde geçtiğini doğrula
- [x] 15.5 `scripts/kontrol.ps1`'in dördüncü adımının artık atlanmayıp gerçekten koştuğunu doğrula

## Workflow follow-up

- Uygulama gözden geçirilince `/openspec-archive-change` ile arşivle.
