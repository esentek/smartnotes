# Kimlik

- **Tarih:** 2026-12-08
- **Ekran:** Kayıt (`/register`), Giriş (`/login`)
- **OpenSpec change:** `02-identity` (arşiv: `2026-12-08-02-identity`)

## Ne istendi

Uygulama herkese açılıyor: kayıt ekranı internete çıkacak. Hesap açma, e-posta
sahipliğinin doğrulanması, giriş, oturum yenileme, çıkış ve korunan uçlara
erişim koşulu.

İlk sürümde kimlik vardı ama üç kusurluydu:

| Kusur | Sonucu |
|---|---|
Oturum jetonu veritabanında açık metin duruyordu | Veritabanı sızsa jetonlar doğrudan kullanılabilirdi |
Jetonun son kullanma tarihi yoktu | Kullanıcı çıkış yapmazsa jeton sonsuza kadar geçerliydi |
Jeton `localStorage`'da taşınıyordu | Aynı sürümdeki bir HTML enjeksiyonu açığı onu okuyabiliyordu |

Açık kayıt bu riskleri büyütüyor: saldırgan artık kendi hesabını açıp sisteme
içeriden içerik sokabiliyor. Bu yüzden oturum tasarımı
[ADR-0029](../../02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md),
kayıt akışı
[ADR-0030](../../02-architecture/adr/tr/0030-acik-kayit-ve-eposta-dogrulama.md)
ile yeniden kararlaştırıldı.

## Oturum nasıl çalışıyor

İki jeton var ve işleri farklı.

```
  ERİŞİM JETONU            YENİLEME JETONU
  15 dakika                15 gün
  JWT, imzalı              32 bayt rastgele, anlamsız
  sunucuda kaydı YOK       sunucuda özütü var
  her istekte gider        yalnız yenilemede gider
```

Erişim jetonu kısa ömürlü olduğu için sunucuda kaydı tutulmuyor: imzası
doğrulanıyor, bitti. Yenileme jetonu uzun ömürlü olduğu için kaydı tutuluyor —
iptal edilebilmesi gerekiyor.

**Yenileme her kullanımda dönüyor.** Kullanılan kayıt silinmiyor,
**işaretleniyor**:

```
  jeton bulunamadı        ->  reddet
  jeton İŞARETLİ          ->  HIRSIZLIK: o hesabın BÜTÜN oturumları silinir
  jeton süresi geçmiş     ->  reddet
  jeton geçerli           ->  işaretlenir, yenisi yazılır
```

İkinci satır bu tasarımın asıl amacı. Kayıt silinseydi "çalınmış jeton" ile
"hiç var olmamış jeton" birbirinden ayırt edilemezdi — oysa ayırt edilmesi
gereken tam olarak bu. Bir jeton ikinci kez gelirse ya saldırgan ya da gerçek
kullanıcı onu kullanıyor; hangisi olduğu bilinemediği için ikisi de atılıyor.

İki jeton da `HttpOnly` çerezde taşınıyor. `HttpOnly` çerezi JavaScript'in
okuyamayacağı anlamına geliyor — ilk sürümdeki açığın kapandığı yer burası.
`SameSite=Strict` ise çerezin başka siteden gelen isteklerde gönderilmemesi.

## Kayıt nasıl çalışıyor

İki adım:

```
  1. Doğrulama kodu istenir      -> altı haneli kod üretilir
                                    veritabanında yalnız ÖZÜTÜ durur
                                    10 dakika ömür, en çok 5 deneme
            |
            v
  2. Kodla birlikte kayıt        -> hesap YALNIZCA burada açılır
```

Kod gönderme ucu bir adresin kayıtlı olup olmadığını söylemiyor; yanıt her iki
durumda aynı. Söylerse bir saldırgan hangi adreslerin sistemde olduğunu
toplayabilir.

Gerçek e-posta bu aşamada gönderilmiyor. Gönderim bir arayüzün arkasında ve
yapılandırma hangisinin kullanılacağını seçiyor:

| Mod | Davranış |
|---|---|
`dev` | Kod yapılandırmadan gelir, istemci kullanıcıya hangi kodu gireceğini söyler |
`smtp` | **Uygulama açılmaz** — gövdesi henüz yazılmadı |

`dev` modun üretime kaçması iki katmanda engelli: açılışta uyarı düşüyor, üretim
ortamında uygulama hiç açılmıyor.

## Ne yapıldı

### Domain katmanı (`modules/identity/internal/domain/`)

- `user.go` — e-posta normalleştirme ve doğrulama, şifre uzunluk kuralları
  (en az 10, en çok 72 bayt), kullanıcı ismi kuralları (2–50 karakter)
- `session.go` — oturum kaydı; `IsExpired`, `IsUsed`, `IsUsable`
- `verification.go` — doğrulama kaydı; ömür ve deneme sınırı kontrolü

Üst sınır 72 bayt çünkü bcrypt daha uzun girdiyi **sessizce kırpar**. Kırpmaya
izin verilseydi 100 karakterlik bir şifrenin son 28 karakteri hiç sayılmazdı ve
kullanıcı bunu bilmezdi. Kod kırpmıyor, reddediyor.

### Application katmanı (`modules/identity/internal/application/`)

Arayüzler (her biri kendi dosyasında): `user_repository.go`,
`session_repository.go`, `verification_repository.go`, `token_issuer.go`,
`password_hasher.go`, `verification_sender.go`, `clock.go`.

- `response.go` — dışa dönen yanıt tipleri. Jeton alanları `json:"-"` taşıyor;
  jetonun yanıt gövdesine **düşmemesini** sağlayan yer burası
- `errors.go` — 12 hata kurucu

Durum değiştirenler (`command/`):

- `request_verification_code_handler.go` — kodu gönderir, özütünü saklar
- `register_handler.go` — biçim doğrula → kodu tüket → hesabı aç → doğrulama
  kaydını sil → oturumu başlat
- `login_handler.go` — şifre doğrula → oturumu başlat
- `refresh_session_handler.go` — döndürme ve hırsızlık tespiti
- `logout_handler.go` — yenileme kaydını sil
- `session_start.go` — üç handler'ın paylaştığı oturum başlatma

Yalnız okuyan (`query/`):

- `get_current_user_handler.go` — oturum sahibini döner

Bu handler'ın istek tipi **bilerek boş**: kimliğin yalnız context'ten
gelebilmesi için. Alan olsaydı istemci oraya başka bir kullanıcı kimliği
yazabilirdi.

`clock.go` bir arayüz çünkü süre dolmasının test edilebilmesi gerekiyor — yoksa
"15 dakika sonra ne olur" testi 15 dakika sürer.

### Infrastructure katmanı (`modules/identity/internal/infrastructure/`)

- `user_repository.go` — `email` üzerinde tekil index; çift kayıt veritabanı
  düzeyinde engelli
- `session_repository.go` — `expiresAt` üzerinde TTL index. `MarkUsed` yalnız
  işaretlenmemiş kaydı işaretliyor, böylece eşzamanlı iki yenileme ikisi de
  kazanamıyor
- `verification_repository.go` — `_id` olarak e-posta, deneme sayacı
- `token_issuer.go` — JWT üretimi ve doğrulaması. **Yalnız HS256**; imza
  algoritması jetonun kendi başlığından okunmuyor
- `password_hasher.go` — bcrypt. `golang.org/x/crypto`'yu import eden tek dosya
- `verification_sender_dev.go` / `_smtp.go` — gönderim uyarlamaları
- `rate_limiter.go` — hız sınırı
- `clock.go` — gerçek saat

JWT imzasının **yalnız** HS256 kabul etmesi şart: jetonun başlığındaki `alg`
alanına güvenilirse saldırgan oraya `none` yazıp imzasız jeton geçirebilir.

Yenileme jetonunun özütü için SHA-256, şifre için bcrypt kullanılıyor. Ayrım
girdinin tahmin edilebilirliğinden: 32 bayt rastgele jeton tahmin edilemez,
yavaşlatmaya ihtiyacı yok. Şifre ve altı haneli kod insan seçimi, yavaşlatma
gerekiyor.

### API katmanı (`modules/identity/internal/api/`)

- `server.go` — rota tablosu ve `withCookies` kabuğu
- `cookie.go` — çerez yazma/temizleme, jeton okuma
- `middleware.go` — `RequireSession`: jetonu doğrular, kullanıcıyı context'e koyar
- `rate_limit.go` — hız sınırı middleware'i

Uçlar:

```
  POST /api/v1/auth/verification-codes     hız sınırlı
  POST /api/v1/auth/register
  POST /api/v1/auth/login                  hız sınırlı
  POST /api/v1/auth/refresh
  POST /api/v1/auth/logout
  GET  /api/v1/me                          oturum ister
```

`refresh` ve `logout` erişim jetonu istemiyor — ikisi de erişim jetonunun süresi
dolmuşken çalışmak zorunda.

Çerez okuma sırası önemli: erişim jetonu önce çerezden, sonra `Authorization:
Bearer` başlığından okunuyor. Çerez kazanıyor, yoksa enjekte edilen bir başlık
çerezi ezebilirdi.

### Paylaşılan paket (`pkg/authctx/`)

Kullanıcı kimliğinin context'te taşınması. İki modülün ortak olarak bildiği tek
parça. Anahtar tipi dışa kapalı bir struct — başka bir paket aynı anahtarı
üretip context'e kimlik yazamıyor.

### Koruma tablosu (`cmd/server/main.go`)

Korunan uç önekleri burada, modülün içinde değil. Sebep: yeni bir korunan önek
eklenince korumanın da aynı yerde görünmesi gerekiyor. Modülün içinde kalsaydı
ikinci modül eklendiğinde korumasız bir önek sessizce açılabilirdi.

`/api/v1/auth` serbest, geri kalan her şey oturum istiyor.

### İstemci (`smartnots/frontend/src/`)

- `api/client.js` — bütün isteklerin tek kapısı. 401 yanıtı burada yakalanıyor:
  bir kez yenileme denenir, o da düşerse oturum kapanır
- `api/auth.js`, `api/notes.js` — uç sarmalayıcıları
- `auth/AuthProvider.jsx` — oturum durumu. **Üç değerli:** sorguluyor /
  girişli / girişsiz
- `auth/RequireAuth.jsx` — girişsizi `/login`'e yönlendirir
- `pages/LoginPage.jsx`, `pages/RegisterPage.jsx` — iki ayrı sayfa
- `routes.jsx` — `/login`, `/register`, `/`
- `rich.jsx` — kullanıcı metnini React elemanlarına ayrıştırır
- `security.test.js` — yasakları kaynak kod üzerinde tarayan test

Durumun üç değerli olması şart: iki değerli bir bayrak (girişli/girişsiz)
kullanılsaydı sayfa her yenilendiğinde, sunucudan cevap gelene kadar kullanıcı
"girişsiz" sayılır ve giriş ekranı bir kare görünürdü.

`api/notes.js` yazılırken bir uç **kaldırıldı**: `fetchTitle`. Sayfa başlığını
sunucu çekiyordu; o SSRF açığıydı.

## Yazarken bulunan üç hata

Üçü de spec'te görünmeyen, çalıştırınca ortaya çıkan hatalardı.

**1. `dev` kodu hiç çalışmazdı.** Handler rastgele kod üretip *onun* özütünü
saklıyordu, ama gönderici kullanıcıya `11111` diyordu. İkisi eşleşmediği için
hiçbir kod kabul edilmezdi. Gönderim arayüzü "saklanacak kodu da sen söyle"
diyecek şekilde değişti. Nöbetçi test:
`TestStoredHashBelongsToTheCodeTheUserIsTold`.

**2. Koruma tablosu hiç çalışmıyordu.** `main.go`'da rotalardan **sonra**
kuruluyordu; Fiber middleware'i kayıt sırasına göre koşturduğu için
`/api/v1/me` sessizce korumasızdı.

Üstelik mevcut test bunu yakalamıyordu: koruma olmasa da handler kendi
savunmasıyla 401 döndürüyor, test yeşil kalıyordu. Ayırt edici işaret
`auth.session_expired` — bu kodu yalnız middleware üretebiliyor. Yeni test o
koda bakıyor ve sıra bozulduğunda kırmızıya düştüğü doğrulandı.

**3. Tarayıcıda sessiz yenileme hiç çalışmazdı.** Erişim çerezi jetonla aynı
anda sönüyor ve söndüğü an tarayıcı onu **hiç göndermiyor** — sunucu
`session_expired` değil `no_session` diyor. İstemci yalnız birincisinde
yeniliyordu, yani kullanıcı 15 dakikada bir giriş ekranına düşerdi. Artık her
401 bir kez yenileme deniyor.

## Testler

| Paket | Test |
|---|---|
`application/command` | 51 |
`infrastructure` | 50 |
`api` | 26 |
`domain` | 19 |
`cmd/server` | 10 |
`application/query` | 6 |
`pkg/authctx` | 5 |
`application` | 3 |
İstemci (vitest) | 56 |

Veritabanı testleri gerçek MongoDB'ye karşı koşuyor (testcontainers). Bu
makinede testcontainers'ın temizlik konteyneri (Ryuk) kalkmadığı için devre
dışı; bedeli, test `Ctrl-C` ile kesilirse MongoDB konteynerinin ayakta kalması.
Alternatifi bütün depo testlerinin sessizce atlanmasıydı.

## Canlı doğrulama

Tarayıcıda ve `curl` ile doğrulananlar:

- Çerezlerde `HttpOnly` ve `SameSite=Strict`, `localStorage` boş
- Hiçbir yanıt gövdesinde jeton yok
- JWT içeriği yalnız `sub`, `exp`, `iat`, `jti`
- Yenileme döndürmesi ve hırsızlık tespitinin bütün oturumları düşürmesi
- Çıkışın yenileme jetonunu geçersiz kılması
- Süresi dolmuş jetonla yapılan işlemde yenilemenin sessizce çalışması
- Üç açılış reddi: üretim + `dev` modu, üretim + güvensiz çerez, kısa ya da
  eksik imza anahtarı — üçü de sıfırdan farklı kodla çıkıyor ve sırrı log'a
  yazmıyor
- Hız sınırı: beşinci istek geçiyor, altıncı `auth.rate_limited` dönüyor

## Context ve kod

| | |
|---|---|
| Context | Identity |
| Koleksiyon ve index | `users` (`email` tekil), `sessions` (`expiresAt` TTL), `email_verifications` (`expiresAt` TTL) |
| Mekanizma | 15 dk HS256 JWT + 15 gün dönen opak yenileme jetonu, `HttpOnly`/`SameSite=Strict` çerez, bcrypt, SHA-256, altı haneli e-posta kodu, hız sınırı, üç değerli istemci oturum durumu |

## Yetenek

[`user-auth`](../../../openspec/specs/user-auth/spec.md) — 21 gereksinim,
54 senaryo.

## Uygulanan kararlar

[ADR-0005](../../02-architecture/adr/tr/0005-katmanlar.md) ·
[0006](../../02-architecture/adr/tr/0006-outbound-port-yerlesimi.md) ·
[0007](../../02-architecture/adr/tr/0007-inbound-port-ve-serve.md) ·
[0008](../../02-architecture/adr/tr/0008-use-case-yerlesimi.md) ·
[0010](../../02-architecture/adr/tr/0010-veritabani.md) ·
[0012](../../02-architecture/adr/tr/0012-kayit-sahipligi.md) ·
[0013](../../02-architecture/adr/tr/0013-kimlik-dogrulama-ve-oturum.md) ·
[0015](../../02-architecture/adr/tr/0015-dogrulama-yerlesimi.md) ·
[0017](../../02-architecture/adr/tr/0017-yapilandirma.md) ·
[0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md) ·
[0021](../../02-architecture/adr/tr/0021-istemci-guvenligi.md) ·
[0022](../../02-architecture/adr/tr/0022-api-sozlesmesi.md) ·
[0027](../../02-architecture/adr/tr/0027-guvenlik-tabani.md) ·
[0029](../../02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md) ·
[0030](../../02-architecture/adr/tr/0030-acik-kayit-ve-eposta-dogrulama.md)

Bu aşamada **iki kural eklendi** `arch_test.go`'ya: `application/` katmanı
`github.com/golang-jwt/jwt/v5` ve `golang.org/x/crypto` import edemiyor. Sebep:
jetonun nasıl üretildiği ve şifrenin nasıl özütlendiği o katmanın işi değil.
Yasak olmasaydı imza algoritmasını sabitleyen kod birden çok yere dağılabilir ve
biri gözden kaçabilirdi.

## Sırada ne var

Konu ağacı — `topic-tree`. Not en az bir konu başlığına bağlı olduğu için ağaç
olmadan not eklenemiyor.
