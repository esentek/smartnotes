# Tasks

design.md'deki iki açık soru (`familyId`'nin geleceği, oturum kaydında cihaz
bilgisi) yapılacak işi değiştirmiyor: alan tutuluyor, davranış ertelendi.
Dolayısıyla aşağıdaki liste varsayım taşımıyor.

## 1. Bağımlılık ve yapılandırma

- [x] 1.1 `golang-jwt/jwt/v5`, `golang.org/x/crypto`, `golang.org/x/time` paketlerini ekle; `go mod tidy` sonrası `go build ./...` geçtiğini doğrula
- [x] 1.2 `pkg/config`'e `app.environment` ve `auth` bölümünü (design → karar 11) ekle; varsayılanları `config.yaml`'a yorumlarıyla yaz
- [x] 1.3 `AUTH_JWT_SECRET` sırrını `Secrets` bölümüne `BindEnv` ile bağla; `mapstructure:"-"` arkasında olduğunu ve `config.yaml`'dan okunmadığını doğrulayan test yaz
- [x] 1.4 Doğrulama kurallarını yaz: imza anahtarı yok/32 bayttan kısa → hata; `environment: production` + `verification_mode: dev` → hata; `production` + `cookie_secure: false` → hata. Üç durumun da `Load`'dan hata döndürdüğünü doğrulayan testler yaz
- [x] 1.5 `.env.example`'a `AUTH_JWT_SECRET` satırını **değer olmadan** ekle; dosyanın hiçbir gerçek değer taşımadığını doğrula
- [x] 1.6 Her yeni ayarın ortam değişkeniyle ezilebildiğini doğrulayan testi genişlet (mevcut `TestEverySettingCanBeOverriddenByEnvironment`)

## 2. pkg/authctx

- [x] 2.1 `pkg/authctx` paketini yaz: `WithUserID`, `UserID`. ROL başlığı ekle (ADR-0023)
- [x] 2.2 Kimlik konmamış bir context'te `UserID`'nin ikinci dönüş değerinin `false` olduğunu, yanlış tipte bir değer konmuşsa da `false` döndüğünü doğrulayan test yaz

## 3. identity domain

- [x] 3.1 `domain/user.go`: `User` tipi, e-posta normalize etme (küçük harf, kırpma), e-posta biçim kuralı. Geçersiz biçimlerin reddedildiğini doğrulayan test yaz
- [x] 3.2 `domain/user.go`: şifre kuralı — en az 10, en çok 72 bayt. 72 bayttan uzun şifrenin **kırpılmadan reddedildiğini** doğrulayan test yaz (spec → "Uzun şifre reddedilir")
- [x] 3.3 `domain/user.go`: kullanıcı ismi kuralı 2–50 karakter. Çok kısa ve çok uzun isimlerin reddedildiğini doğrulayan test yaz
- [x] 3.4 `domain/session.go`: `Session` tipi, `familyId`, `usedAt`; `IsUsable(now)` kuralı — süresi geçmiş ya da işaretli oturumun kullanılamadığını doğrulayan test yaz
- [x] 3.5 `domain/verification.go`: `Verification` tipi, deneme sayacı, `CanAttempt(now)` kuralı. Beş denemeden sonra ve süre geçtikten sonra reddettiğini doğrulayan test yaz
- [x] 3.6 `domain/` ağacının hiçbir üçüncü parti paket ve `context` import etmediğini `go list` ile doğrula (mimari testi grup 9'da)

## 4. Application port'ları

- [x] 4.1 Port dosyalarını yaz (design → karar 4): `user_repository.go`, `session_repository.go`, `verification_repository.go`, `token_issuer.go`, `password_hasher.go`, `verification_sender.go`, `clock.go`. Her birine `ROL: OUTBOUND PORT` başlığı koy
- [x] 4.2 `application/response.go`: `SessionResponse`, `UserResponse`. Jeton alanlarının `json:"-"` taşıdığını ve serileştirilen gövdede görünmediğini doğrulayan test yaz (design → karar 6)
- [x] 4.3 Testler için elle yazılmış sahte depolar ve ileri sarılabilen sahte saat yaz (sahte kütüphanesi kullanılmaz — ADR-0019)

## 5. Application command handler'ları

- [x] 5.1 `command/request_verification_code_handler.go`: kod üretir, özütünü saklar, aynı adrese ikinci kez istenince eskisini geçersiz kılar. Hesap **oluşmadığını** doğrulayan test yaz
- [x] 5.2 5.1'e: yanıtın adresin kayıtlı olup olmamasına göre değişmediğini doğrulayan test yaz (spec → "Kayıtlı adres için kod istenir")
- [x] 5.3 `command/register_handler.go`: kodu doğrular, hesabı açar, oturum başlatır. Yanlış kod, süresi geçmiş kod, kodsuz istek ve beş denemeden sonraki doğru kod için hesabın açılmadığını doğrulayan testler yaz
- [x] 5.4 5.3'e: zaten kayıtlı adres için `auth.email_taken` döndüğünü ve var olan hesabın değişmediğini doğrulayan test yaz
- [x] 5.5 `command/login_handler.go`: şifreyi karşılaştırır, oturum başlatır. Yanlış şifre ile kayıtsız adresin **aynı** hata kodunu döndürdüğünü doğrulayan test yaz
- [x] 5.6 `command/refresh_session_handler.go`: jetonu doğrular, eskisini işaretler, yenisini yazar, yeni erişim jetonu döner. Aynı jetonun ikinci kullanımının reddedildiğini doğrulayan test yaz
- [x] 5.7 5.6'ya: işaretli jetonun yeniden kullanılmasının o kullanıcının **bütün** oturumlarını sildiğini doğrulayan test yaz (design → karar 3)
- [x] 5.8 `command/logout_handler.go`: oturum kaydını siler. Çıkıştan sonra aynı yenileme jetonunun çalışmadığını doğrulayan test yaz
- [x] 5.9 Handler'ların `time.Now()` çağırmadığını, saati `Clock` üzerinden aldığını doğrula (sahte saatle ileri sararak süre davranışını test et)

## 6. Application query handler'ı

- [x] 6.1 `query/get_current_user_handler.go`: context'teki kimlikten kullanıcıyı döner. Kimlik yoksa `auth.no_session` döndüğünü doğrulayan test yaz
- [x] 6.2 Handler'ın kullanıcı kimliğini istek tipinden **değil** context'ten okuduğunu doğrulayan test yaz (istemciden gelen kimliğe güvenilmez)

## 7. Infrastructure

- [x] 7.1 `infrastructure/user_repository.go`: Mongo deposu. `email` tekil index'inin ikinci kaydı reddettiğini testcontainers ile doğrula
- [x] 7.2 `infrastructure/session_repository.go`: oturum yazma, bulma, işaretleme, kullanıcının bütün oturumlarını silme. Sorgunun `expiresAt > now` koşulunu kendisinin taşıdığını, yani TTL temizleyicisini beklemediğini doğrulayan test yaz (design → karar 14)
- [x] 7.3 `infrastructure/verification_repository.go`: kayıt yazma, bulma, deneme arttırma, silme. Adres başına tek kaydın `_id` ile zorlandığını doğrula
- [x] 7.4 `infrastructure/token_issuer.go`: `golang-jwt` ile üretme ve doğrulama. İmza algoritmasının jetonun başlığından okunmadığını, beklenmeyen algoritma ve imzasız jetonun reddedildiğini doğrulayan testler yaz (ADR-0027 kural 31)
- [x] 7.5 7.4'e: jetonun içinde e-posta ve kullanıcı isminin bulunmadığını doğrulayan test yaz (kural 32)
- [x] 7.6 `infrastructure/password_hasher.go`: bcrypt. Özütün girilen şifreyi içermediğini ve maliyetin yapılandırmadan geldiğini doğrulayan test yaz
- [x] 7.7 `infrastructure/verification_sender_dev.go`: e-posta göndermez, kodu döner. `infrastructure/verification_sender_smtp.go`: yapıcısı hata döner. İkinci durumda uygulamanın açılmadığını doğrulayan test yaz
- [x] 7.8 `infrastructure/rate_limiter.go`: `x/time/rate` ile e-posta ve kaynak adres anahtarlı sınır (design → karar 8). Sınırın aşıldığında reddettiğini ve kullanılmayan anahtarların temizlendiğini doğrulayan testler yaz
- [x] 7.9 `infrastructure/clock.go`: `time.Now` sarmalayıcısı

## 8. api katmanı

- [x] 8.1 `api/cookie.go`: erişim ve yenileme çerezlerini yazan ve boşaltan yardımcılar. `HttpOnly`, `Secure`, `SameSite=Strict` taşıdığını ve yenileme çerezinin `Path` değerinin yenileme ucu olduğunu doğrulayan test yaz
- [x] 8.2 `api/middleware.go`: erişim jetonunu çerezden, yoksa `Authorization` başlığından okur; kimliği context'e koyar. İkisi birden geldiğinde çerezin kullanıldığını doğrulayan test yaz
- [x] 8.3 8.2'ye: jeton yoksa `auth.no_session`, süresi dolmuşsa `auth.session_expired` döndüğünü doğrulayan test yaz (istemci yalnız ikincisinde yenileme deniyor)
- [x] 8.4 `api/server.go`: rota tablosu ve `Handlers{Commands, Queries}`. Jeton döndüren uçlar için `Serve`'ü saran çerez kabuğunu yaz; `Serve`'e dokunma (ADR-0007)
- [x] 8.5 Yanıt gövdesinde hiçbir uçta jeton bulunmadığını doğrulayan test yaz (ADR-0027 kural 30)
- [x] 8.6 `api/handler.go` ve `service.go` yazılmadığını doğrula (ADR-0008)

## 9. Bağlama ve mimari testi

- [x] 9.1 `module.go`: depoları, port karşılayıcılarını ve handler'ları kurar; index setlerini döner. `main.go` `internal/` import etmediğini doğrula (ADR-0026)
- [x] 9.2 `main.go`: modülü bağla, index setlerini `EnsureIndexes`'e ver. Açılış log'unda kurulan index sayısının sıfırdan büyük olduğunu doğrula
- [x] 9.3 `main.go` koruma tablosu: `/api/v1/auth` serbest, `/api/v1` altındaki geri kalanı oturum ister (design → karar 1). `/api/v1/me`'nin oturumsuz `401` döndüğünü doğrulayan test yaz
- [x] 9.4 `modules/arch_test.go`: `application/` katmanına `golang-jwt/jwt/v5` ve `golang.org/x/crypto` yasağını ekle. Yasağı geçici olarak ihlal edip testin kırmızıya düştüğünü, kaldırınca yeşile döndüğünü doğrula
- [x] 9.5 `gofmt -l`, `go vet ./...` ve `go test ./...` üçünün de temiz geçtiğini doğrula

## 10. İstemci: oturum katmanı

- [x] 10.1 Yönlendirme kütüphanesini ekle; `routes.jsx` ile `/login`, `/register`, `/` yollarını kur. `npm run build` geçtiğini doğrula
- [x] 10.2 `api/client.js`: `credentials: "include"` taşıyan `fetch` sarmalayıcısı. Jetona hiç dokunmadığını doğrula
- [x] 10.3 `api/client.js`: 401 görürse **bir kez** yenileme dener, başarılıysa isteği tekrarlar. Yenileme isteğinin kendisi 401 alırsa tekrar denemediğini doğrulayan test yaz (sonsuz döngü engeli)
- [x] 10.4 Yenilemeyi **tek uçuşlu** yap: eşzamanlı birden fazla 401'in tek yenileme isteği ürettiğini doğrulayan test yaz. Bu olmazsa rotasyon kendi kendini hırsızlık sayıp bütün oturumları düşürüyor (design → karar 12)
- [x] 10.5 `auth/AuthProvider.jsx`: üç durumlu makine (`checking` / `authenticated` / `anonymous`), açılışta `/me` çağrısı. `checking` durumunda giriş ekranının gösterilmediğini doğrulayan test yaz
- [x] 10.6 `auth/RequireAuth.jsx`: girişsiz kullanıcıyı `/login`'e yönlendirir. Oturumsuz ziyaretçinin defter içeriğini hiç görmediğini doğrulayan test yaz
- [x] 10.7 Tarayıcı depolarına jeton ve kullanıcı bilgisi yazılmadığını doğrulayan test yaz; eski `getToken`/`setToken` fonksiyonlarını kaldır

## 11. İstemci: kayıt ve giriş sayfaları

- [x] 11.1 `pages/LoginPage.jsx`: e-posta + şifre. Mevcut tasarım dilini koru (`rounded-2xl`, `stone` paleti, `accent`/`ink`/`mist`). Hatalı girişte tek ve ayrım yapmayan mesajın gösterildiğini doğrula
- [x] 11.2 `pages/RegisterPage.jsx`: kullanıcı ismi, e-posta, şifre, şifre tekrarı alanları + doğrulama kodu gönderme düğmesi + kaydol düğmesi
- [x] 11.3 Kod gönderme düğmesine basınca kod kutusunun açıldığını ve kullanıcıya kodu nereden alacağının bildirildiğini doğrulayan test yaz
- [x] 11.4 Kod kutusu boşken ve şifre tekrarı eşleşmezken kayıt isteğinin **gönderilmediğini** doğrulayan testler yaz
- [x] 11.5 `dev` modda yanıtın taşıdığı kodu açılır uyarıda göster; üretimde alan hiç gelmediği için uyarının çıkmadığını doğrula
- [x] 11.6 Kayıt tamamlanınca kullanıcının ana sayfaya girdiğini, yeniden giriş istenmediğini doğrulayan test yaz
- [x] 11.7 Çıkış düğmesi: sunucuya çıkış isteği atar ve giriş sayfasına döner. Yalnız tarayıcı durumunu temizlemediğini (sunucuya gittiğini) doğrula
- [x] 11.8 Oturum sona erdiğinde kullanıcıya bildirildiğini, isteğin sessizce düşmediğini doğrulayan test yaz
- [x] 11.9 `App.jsx`'i böl: `Desk` mevcut hâliyle kalsın, kimlik kısmı kalksın. `dangerouslySetInnerHTML` kullanılmadığını doğrula (ADR-0021)

## 12. Uçtan uca doğrulama

- [x] 12.1 `docker compose up` ile arka uç ve MongoDB'yi ayağa kaldır; `/health/ready` 200 döndüğünü ve açılış log'unda index sayısının göründüğünü doğrula
- [x] 12.2 Tarayıcıda kayıt ekranını aç, formu doldur, kod gönder, uyarıdaki kodu gir, kaydol; ana sayfaya girildiğini doğrula
- [x] 12.3 Tarayıcı geliştirici araçlarında oturum çerezlerinin `HttpOnly` ve `SameSite=Strict` göründüğünü, `localStorage`'ın boş olduğunu ve yanıt gövdelerinde jeton olmadığını doğrula
- [x] 12.4 Sayfayı yenile: giriş ekranının bir an bile görünmediğini ve doğrudan ana sayfanın açıldığını doğrula
- [x] 12.5 Çıkış yap, giriş ekranından e-posta ve şifreyle yeniden gir; oturumun açıldığını doğrula
- [x] 12.6 Erişim jetonu ömrünü kısa bir değere çekip uygulamayı yeniden başlat; süre dolduktan sonra bir işlem yapıldığında yenilemenin sessizce çalıştığını ve kullanıcının kesintiye uğramadığını doğrula
- [x] 12.7 Oturum çerezini elle boz; isteğin 401 alınca giriş ekranına düşürüldüğünü ve kullanıcıya bildirildiğini doğrula
- [x] 12.8 `environment: production` + `verification_mode: dev` ile başlatmayı dene; uygulamanın açılmadığını ve sebebin log'da yazdığını doğrula
- [x] 12.9 İmza anahtarını kaldırarak başlatmayı dene; uygulamanın açılmadığını doğrula
- [x] 12.10 Aynı adrese üst üste kod isteyerek hız sınırının devreye girdiğini doğrula

## Workflow follow-up

- `02-identity` tamamlanınca spec'leri ana spec'lere senkronla ve change'i arşivle.
- Arşivlemeden sonra `openspec list --specs` çıktısında `user-auth` yeteneğinin göründüğünü doğrula.
