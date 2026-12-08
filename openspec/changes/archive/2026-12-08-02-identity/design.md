# Design

## Context

`01-foundation` kabuğu kurdu: yapılandırma, log, MongoDB bağlantısı, index
kurulumu, iki sağlık ucu, jenerik `Serve`, `apperr`, mimari import testi.
`modules/` ağacı boş — bu change ilk modülü açıyor, dolayısıyla ADR-0004 ile
ADR-0008 arasındaki yerleşim kararları ilk kez gerçek kodla sınanıyor.

Bağlayıcı kararlar:
[ADR-0029](../../../docs/02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)
(oturum),
[ADR-0030](../../../docs/02-architecture/adr/tr/0030-acik-kayit-ve-eposta-dogrulama.md)
(kayıt), [ADR-0013](../../../docs/02-architecture/adr/tr/0013-kimlik-dogrulama-ve-oturum.md)
(düşmeyen maddeleri),
[ADR-0012](../../../docs/02-architecture/adr/tr/0012-kayit-sahipligi.md) (sahiplik),
[ADR-0022](../../../docs/02-architecture/adr/tr/0022-api-sozlesmesi.md) (sözleşme).
Gerekçeler orada; burada yalnız nasıl yazılacağı var.

## Goals / Non-Goals

**Goals**

- `identity` modülünün ADR-0004 ve ADR-0008'e uygun ilk örneği olması —
  sonraki modül buna bakarak yazılacak.
- JWT ve çerezin `application/` katmanına hiç sızmaması.
- Oturum sönmesinin istemcide tek yerde karşılanması.
- Zaman geçişine bağlı davranışın (jeton sönmesi, kod sönmesi) gerçek saat
  beklemeden test edilebilmesi.

**Non-Goals**

- `notes` modülü. Bu change yalnız kimliği kuruyor; korunan uçların içeriği
  sonraki fazda.
- Gerçek e-posta gönderimi.
- Mevcut ana sayfanın yeniden tasarlanması. Yalnız kayıt/giriş sayfaları ve
  oturum katmanı yazılıyor; defter ekranı olduğu gibi kalıyor.

## Decisions

### 1. Uçlar ve koruma tablosu

| Yöntem | Yol | İş | Oturum ister |
|---|---|---|---|
`POST` | `/api/v1/auth/verification-codes` | adres için kod üretir | hayır |
`POST` | `/api/v1/auth/register` | hesap açar, oturum başlatır | hayır |
`POST` | `/api/v1/auth/login` | oturum başlatır | hayır |
`POST` | `/api/v1/auth/refresh` | erişim jetonunu yeniler | hayır (yenileme çerezi ister) |
`POST` | `/api/v1/auth/logout` | oturumu kapatır | hayır (yenileme çerezi ister) |
`GET` | `/api/v1/me` | oturum sahibini döner | **evet** |

Koruma `main.go` içinde tek bir tabloda kurulur: `/api/v1/auth` öneki serbest,
`/api/v1` altındaki geri kalan her şey oturum ister. Sağlık uçları `/api/v1`
dışında olduğu için zaten kapsam dışı.

Tablonun `main.go`'da olmasının sebebi: yeni bir korunan önek eklenince
korumanın da aynı yerde görünmesi. Modülün kendi içinde kalsaydı, ikinci modül
eklendiğinde korumasız bir önek sessizce açılabilirdi.

`refresh` ve `logout` erişim jetonu istemez — ikisi de erişim jetonu süresi
dolmuşken çalışmak zorunda.

### 2. Koleksiyonlar ve index'ler

```
users
  _id           ObjectID
  email         string      kucuk harfe cevrilmis, kirpilmis
  displayName   string
  passwordHash  string
  createdAt     time

  index: { email: 1 } unique

sessions
  _id           string      SHA-256(yenileme jetonu), onaltilik
  userId        ObjectID
  familyId      string      bir girisin butun rotasyonlarinda ayni
  usedAt        time | null nil = aktif
  expiresAt     time
  createdAt     time

  index: { expiresAt: 1 } expireAfterSeconds: 0
  index: { userId: 1 }

email_verifications
  _id           string      normalize edilmis e-posta
  codeHash      string      bcrypt
  attempts      int
  expiresAt     time
  createdAt     time

  index: { expiresAt: 1 } expireAfterSeconds: 0
```

`sessions._id` doğrudan jetonun özütü. Böylece arama `_id` üzerinden oluyor,
ayrı bir index gerekmiyor.

`email_verifications._id` e-posta adresinin kendisi: adres başına tek açık kod
kuralı veri modeliyle zorlanıyor, kodla değil.

ADR-0012 "her index `userId` ile başlar" diyor; burada `userId` ile başlamayan
index'ler var çünkü bu koleksiyonlar kullanıcıya ait içerik değil, kimliğin
kendisi. `users.email` tekil olmak zorunda ve `sessions` araması jeton
özütünden gidiyor. ADR-0012'nin konusu kullanıcı içeriği; kural `notes`
tarafında birebir uygulanacak.

### 3. Rotasyon ve yeniden kullanım tespiti

```
  giris
    familyId = rastgele
    sessions <- { _id: ozut(R1), familyId, usedAt: nil }

  refresh (R1 ile)
    R1 bulunur, usedAt nil  -> gecerli
    R1.usedAt = simdi                       <-- SILINMEZ, isaretlenir
    sessions <- { _id: ozut(R2), familyId, usedAt: nil }
    yeni erisim jetonu + R2 verilir

  refresh (R1 ile, ikinci kez)
    R1 bulunur, usedAt dolu -> HIRSIZLIK
    o userId'nin BUTUN sessions kayitlari silinir
    401 doner
```

İşaretli kayıtlar TTL ile kalkıyor, ayrı temizlik kodu yazılmıyor.

`familyId` şu an yalnız teşhis için tutuluyor; iptal `userId` üzerinden
yapılıyor çünkü ADR-0029 "bütün oturumlar" diyor. Alan şimdi eklenmezse
ileride "yalnız bu aileyi düşür" davranışı veri olmadan yazılamaz.

### 4. Repository olmayan outbound port'ların adı

ADR-0006 depo port'ları için `<entity>_repository.go` diyor ve `port.go`,
`ports.go`, `interfaces.go` yazılmasını yasaklıyor. Depo olmayan port'lar için
ad vermiyor. Aynı ruhu izliyoruz: port başına bir dosya, adı port'un işi.

```
modules/identity/internal/application/
  user_repository.go          UserRepository
  session_repository.go       SessionRepository
  verification_repository.go  VerificationRepository
  token_issuer.go             TokenIssuer      JWT uret / dogrula
  password_hasher.go          PasswordHasher   ozut al / karsilastir
  verification_sender.go      VerificationSender
  clock.go                    Clock
```

### 5. JWT ve bcrypt `application/`'a sızmaz

`application/` yalnız arayüzü görüyor:

```go
// application/token_issuer.go
type TokenIssuer interface {
    Issue(userID string, now time.Time) (token string, expiresAt time.Time, err error)
    Verify(token string) (userID string, err error)
}
```

`golang-jwt` yalnız `infrastructure/token_issuer.go` içinde import ediliyor;
`bcrypt` yalnız `infrastructure/password_hasher.go` içinde. Mimari testine
(`modules/arch_test.go`) iki yasak satırı daha ekleniyor: `application/`
katmanı `golang-jwt/jwt/v5` ve `golang.org/x/crypto` import edemez.

Böylece "jeton nasıl üretiliyor" sorusu tek dosyada kalıyor ve imza
algoritmasını sabitleyen kod tek yerde oluyor.

### 6. Çerez yazma işi `api/` katmanında

Handler'lar çerez bilmiyor; `application.SessionResponse` dönüyor:

```go
type SessionResponse struct {
    AccessToken      string    `json:"-"`
    AccessExpiresAt  time.Time `json:"-"`
    RefreshToken     string    `json:"-"`
    RefreshExpiresAt time.Time `json:"-"`
    User             UserResponse `json:"user"`
}
```

`json:"-"` etiketleri zorunlu: jeton yanıt gövdesine **girmemeli**
(ADR-0027 kural 30). Etiket bir anlaşma değil, engel — jenerik `Serve` yanıtı
olduğu gibi serileştirdiği için etiket olmasa jeton gövdeye düşer.

Jetonu çereze çeviren kod `api/cookie.go` içinde, `pkg/httpserver`'daki küçük
bir yardımcıyı kullanıyor. Bu yüzden `auth` uçları jenerik `Serve` ile değil,
`Serve`'ü sarmalayan ince bir kabukla bağlanıyor: kabuk handler'ı çağırıyor,
dönen yanıttan çerezleri yazıyor, gövdeyi yazıyor.

Alternatif, `Serve`'e çerez yeteneği eklemekti; elendi çünkü `Serve` bütün
projenin ortak parçası ve tek bir modülün ihtiyacı için genişletilmesi onu
kirletir (ADR-0007).

### 7. Kullanıcı kimliğinin `notes`'a taşınması

`identity/internal/api/middleware.go` erişim jetonunu çerezden (yoksa
`Authorization` başlığından) okuyor, doğruluyor ve kullanıcı kimliğini isteğin
context'ine koyuyor.

Kimliği okuyan taraf `notes` olacak ve `notes`, `identity`'nin `internal/`
ağacını import edemez (ADR-0004). Bu yüzden context anahtarı ve okuma
yardımcısı `pkg/authctx` içinde duruyor: iki modülün ortak olarak bildiği tek
şey bu küçük paket.

```
pkg/authctx
  WithUserID(ctx, id) context.Context
  UserID(ctx) (string, bool)
```

`application/` bu paketi import ediyor — üçüncü parti değil, fiber bilmiyor,
yalnız `context` ve `string` taşıyor. Handler'lar kullanıcı kimliğini
`ctx`'ten okuyor; istek tipine `userId` alanı koymuyoruz, çünkü istek tipi
istemciden geliyor ve istemcinin verdiği bir kimliğe güvenilmez.

### 8. Hız sınırı bellekte

`identity/internal/infrastructure/rate_limiter.go`, `golang.org/x/time/rate`
üzerine kurulu. Anahtar iki parçalı:

| Uç | Anahtar | Sınır |
|---|---|---|
kod isteme | normalize e-posta | 60 saniyede 1, günde 5 |
kod isteme | kaynak adres | dakikada 10 |
giriş | normalize e-posta | dakikada 5 |
giriş | kaynak adres | dakikada 20 |

E-posta **ve** kaynak adres birlikte gerekiyor: yalnız e-posta ile sınırlasak
bir saldırgan her denemede farklı adres yazarak sınırı geçer; yalnız kaynak
adresle sınırlasak ortak ağ arkasındaki masum kullanıcılar birbirini engeller.

Durum bellekte; tek kurulum olduğu için yeterli. Bedeli ADR-0030'da yazılı.
Kullanılmayan anahtarlar süreyle temizleniyor, yoksa yapı sınırsız büyür.

### 9. Doğrulama gönderici: iki uyarlayıcı

```
application/verification_sender.go      VerificationSender arayuzu
infrastructure/verification_sender_dev.go   e-posta GONDERMEZ, kodu doner
infrastructure/verification_sender_smtp.go  bu fazda: hata doner
```

Modu `module.go` seçiyor. `smtp` seçilirse yapıcı hata döndürüyor ve uygulama
açılmıyor — "henüz yazılmadı" durumu açılışta patlıyor, ilk kullanıcı kayıt
olmaya çalıştığında değil.

Üretim engeli `pkg/config` doğrulamasında: `app.environment` üretim değeri
taşıyor ve `auth.verification_mode` `dev` ise `Load` hata döndürüyor. Engel
yapılandırma katmanında, çünkü orası uygulamanın hiç açılmadığı tek nokta.

`dev` modda kodun kullanıcıya nasıl bildirileceği: kod gönderme ucunun yanıtı
`devCode` alanını **yalnız `dev` modda** taşıyor. Üretimde alan hiç yok.
İstemci alanı görürse açılır pencerede gösteriyor.

### 10. Saat enjekte edilir

Jeton sönmesi, kod sönmesi ve hız sınırı zaman bağımlı. Gerçek saati beklemek
testleri ya yavaş ya kırılgan yapıyor.

```go
// application/clock.go
type Clock interface { Now() time.Time }
```

Üretimde `time.Now`'u saran bir yapı; testte ileri sarılabilen sahte bir saat.
Handler'lar `time.Now()` çağırmıyor.

### 11. Yapılandırmaya eklenenler

```yaml
app:
  environment: development        # development | production
auth:
  access_token_ttl: 15m
  refresh_token_ttl: 360h         # 15 gun
  verification_code_ttl: 10m
  verification_max_attempts: 5
  verification_mode: dev          # dev | smtp
  dev_code: "11111"
  cookie_secure: false            # gelistirmede localhost icin
  bcrypt_cost: 10
```

Sır olarak: `AUTH_JWT_SECRET`. `Secrets` bölümünde, `mapstructure:"-"`
arkasında (ADR-0017). En az 32 bayt; kısa ya da boşsa `Load` hata döndürüyor.

`cookie_secure` ayarı gerekiyor çünkü `Secure` çerez yalnız HTTPS üzerinden
gidiyor ve geliştirme `http://localhost`'ta koşuyor. Üretimde `true` olmak
zorunda; `environment: production` ile `cookie_secure: false` birleşimi de
açılışta reddediliyor.

### 12. İstemci: oturum katmanı

```
src/
  main.jsx
  routes.jsx                 react-router: /login, /register, /
  auth/AuthProvider.jsx      durum makinesi + login/logout/register
  auth/useAuth.js
  auth/RequireAuth.jsx       girissizi /login'e yonlendirir
  pages/LoginPage.jsx
  pages/RegisterPage.jsx
  api/client.js              fetch sarmalayici + 401 dali
  api/notes.js               defter uclari
  Desk.jsx                   mevcut ana sayfa
```

Durum makinesi:

```
  checking  --/me 200-->  authenticated
     |
     +-------/me 401-->  anonymous
```

`client.js` iki şey yapıyor:

1. Her isteğe `credentials: "include"` koyuyor. Jetona dokunmuyor — çerez
   `HttpOnly`, erişemiyor zaten.
2. 401 görürse **bir kez** `/auth/refresh` deniyor, başarılıysa isteği
   tekrarlıyor, değilse durumu `anonymous`'a çeviriyor.

Yenileme **tek uçuşlu**: aynı anda beş istek 401 alırsa beş yenileme isteği
gitmemeli. Sebebi mekanik: rotasyon yüzünden ilk yenileme jetonu
geçersizleştirir, ikinci istek işaretli jetonla gelir ve sistem bunu hırsızlık
sayıp **bütün oturumları düşürür**. Yani tek uçuş olmazsa normal kullanım
kendini attırır. Devam eden yenileme bir söze (promise) bağlanıyor, diğer
istekler onu bekliyor.

Sonsuz döngü engeli: `/auth/refresh` isteğinin kendisi 401 alırsa tekrar
denenmiyor.

### 13. Hata kodları

`Code` İngilizce (makine), `Message` Türkçe (insan) — ADR-0014, ADR-0024.

| Code | Kind | Nerede |
|---|---|---|
`auth.invalid_credentials` | Unauthorized | giriş — e-posta/şifre ayrımı yapmaz |
`auth.no_session` | Unauthorized | korunan uç, oturum yok |
`auth.session_expired` | Unauthorized | erişim jetonu süresi dolmuş |
`auth.refresh_invalid` | Unauthorized | yenileme jetonu yok/geçersiz |
`auth.refresh_reused` | Unauthorized | işaretli jeton yeniden kullanıldı |
`auth.email_taken` | Conflict | kayıt, adres zaten var |
`auth.code_invalid` | Invalid | kod yanlış |
`auth.code_expired` | Invalid | kod süresi dolmuş veya deneme bitti |
`auth.rate_limited` | Invalid | hız sınırı |
`user.invalid_password` | Invalid | şifre biçim kuralı |
`user.invalid_display_name` | Invalid | isim biçim kuralı |
`user.invalid_email` | Invalid | e-posta biçim kuralı |

`auth.session_expired` ile `auth.no_session` ayrı: istemci yalnız birincisinde
yenileme deniyor.

### 14. Test düzeni

| Seviye | Ne | Nasıl |
|---|---|---|
domain | şifre/isim kuralları, e-posta normalize | saf fonksiyon testi |
application | her handler | elle yazılmış sahte depo + sahte saat |
infrastructure | depolar, index'ler, TTL | testcontainers ile gerçek MongoDB |
api | uç sözleşmesi, çerez başlıkları, koruma | Fiber test isteği |
mimari | katman import kuralları | `modules/arch_test.go` |

TTL index'in gerçekten sildiğini beklemek dakikalar sürüyor (MongoDB
temizleyicisi ~60 saniyede bir koşuyor). Bu yüzden testte TTL'in **kurulduğu**
doğrulanıyor, sönme davranışı ise sahte saatle `expiresAt` geçmişe alınarak
sorgu seviyesinde doğrulanıyor. Depo sorguları `expiresAt > now` koşulunu
kendileri taşıyor — yani sönme TTL'e bağlı değil; TTL yalnız yer temizliyor.

Bu önemli bir ayrıntı: TTL'e güvenip sorguya koşul koymasak, süresi geçmiş bir
oturum temizleyici koşana kadar geçerli kalırdı.

## Risks / Trade-offs

**Erişim jetonu 15 dakika iptal edilemez** → Kabul ediliyor (ADR-0029).
Pencere dar ve alternatifi istek başına veritabanı sorgusu. Acil iptal
gerekirse imza anahtarı değiştirilir; bütün oturumlar düşer.

**Hız sınırı bellekte; yeniden başlatma sıfırlıyor** → Tek kurulumda kabul
edilebilir. İki kopya çalıştırılırsa sınır kopya başına uygulanır; o gün
sınırın ortak bir yere taşınması gerekir.

**`dev` modun üretime kaçması** → İki engel: açılışta uyarı, üretim
ortamında açılmama. İkincisi mekanik, dikkate dayanmıyor.

**Tek uçuşlu yenileme yazılmazsa normal kullanım oturumu attırıyor** →
Yukarıda açıklandı. Bu davranışın testi yazılıyor: eşzamanlı iki 401'in tek
yenileme ürettiği doğrulanıyor.

**bcrypt maliyeti giriş ucunu yavaşlatıyor** (~100 ms) → Hız sınırı bunu
sınırlıyor. `bcrypt_cost` yapılandırmadan okunuyor, testlerde düşük tutuluyor
(yoksa test paketi dakikalarca sürer).

**`Secure` çerez geliştirmede çalışmıyor** → `cookie_secure` ayarı. Yanlış
birleşim (`production` + `secure: false`) açılışta reddediliyor.

**Sahiplik kuralı bu change'de sınanamıyor** → Korunan içerik yok; `/api/v1/me`
dışında korunan uç yok. ADR-0012'nin gerçek sınavı `notes` fazında. Bu change
yalnız kimliğin context'e doğru konduğunu test ediyor.

## Migration Plan

Veri taşıma yok: `users`, `sessions`, `email_verifications` koleksiyonları ilk
kez oluşuyor ve mevcut kurulumda kullanıcı kaydı bulunmuyor.

Eski `/api/auth/*` ve `/api/me` uçları hiç yazılmadı (yeni arka uçta yok);
istemci bu change'de yeniden yazıldığı için kırılan bir çağrı kalmıyor.

Geri alma: change'in kodu geri alınırsa üç koleksiyon yetim kalır, elle
düşürülür. Şema taşıma adımı olmadığı için geri alma başka iş gerektirmiyor.

## Open Questions

- `familyId` ileride "yalnız bu aileyi düşür" davranışına mı dönecek, yoksa
  teşhis alanı olarak mı kalacak. Veri şimdi tutuluyor; davranış kararı
  erteleniyor ve bu change'in spec'ini etkilemiyor.
- Oturum kaydında kullanıcı aracısı ve adres tutulup tutulmayacağı
  (ADR-0029'un "koda bırakılan" maddesi). Şimdilik tutulmuyor; "cihazlarım"
  özelliği istenirse ayrı change.
