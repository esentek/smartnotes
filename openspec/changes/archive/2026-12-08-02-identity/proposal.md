# Proposal

## Why

Uygulama herkese açılıyor: kayıt ekranı internete çıkacak. Bugün kimlik tarafında
çalışan bir şey yok — `01-foundation` yalnız açılış, yapılandırma ve sağlık
uçlarını kurdu; `identity` modülü hiç yazılmadı.

İlk sürümde kimlik vardı ama iki kusurluydu: oturum jetonu veritabanında açık
metin duruyordu ve son kullanma tarihi yoktu, yani kullanıcı çıkış yapmazsa jeton
sonsuza kadar geçerliydi. Ayrıca jeton `localStorage`'da taşınıyordu ve aynı
sürümde bulunan bir HTML enjeksiyonu açığı onu okuyabiliyordu.

Açık kayıt bu riskleri büyütüyor: saldırgan artık kendi hesabını açıp sisteme
içeriden içerik sokabiliyor. Bu yüzden oturum tasarımı
[ADR-0029](../../../docs/02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)
ile, kayıt akışı
[ADR-0030](../../../docs/02-architecture/adr/tr/0030-acik-kayit-ve-eposta-dogrulama.md)
ile yeniden kararlaştırıldı. Bu change o iki kararı koda çeviriyor.

Kimlik taban yetenektir: diğer altı yetenek onsuz çalışmıyor
([02-yetenekler](../../../docs/01-project-design/02-yetenekler/02-yetenekler.md)).
Sıradaki faz olmasının sebebi bu.

## What Changes

**Kayıt**

- Kayıt herkese açık olur. Davet kodu, beyaz liste, yönetici onayı yok.
- Kayıt formu dört alan alır: kullanıcı ismi, e-posta, şifre, şifre tekrarı.
  Şifre tekrarı sunucuya gönderilmez.
- Kayıt iki adımdır: önce doğrulama kodu istenir, sonra kodla birlikte kayıt
  tamamlanır.
- Hesap **yalnızca** kod doğrulandıktan sonra açılır. Doğrulanmamış kullanıcı
  kaydı oluşmaz.
- Doğrulama kodu altı hanedir, rastgele üretilir, veritabanında yalnız özütü
  durur, on dakika sonra söner ve en fazla beş deneme kabul eder.
- Kod gönderme ucu bir adresin kayıtlı olup olmadığını söylemez.
- Bu fazda gerçek e-posta gönderilmez. Gönderim bir arayüzün arkasındadır ve
  yapılandırmadaki mod seçer: `dev` modda kod yapılandırmadan gelir ve istemci
  kullanıcıya hangi kodu gireceğini söyler. `smtp` modu seçilirse uygulama
  açılmaz — gövdesi henüz yazılmadı.
- `dev` modun üretime kaçması engellenir: açılışta uyarı düşer, üretim ortamında
  uygulama açılmaz.
- Şifre en az 10, en çok 72 bayttır. Kullanıcı ismi 2–50 karakterdir ve tekil
  değildir.

**Oturum**

- Giriş e-posta ve şifre ile yapılır. Hata mesajı "e-posta yok" ile "şifre
  yanlış" arasında ayrım yapmaz.
- Oturum iki jetondan oluşur: on beş dakikalık JWT erişim jetonu ve on beş günlük
  opak yenileme jetonu.
- İki jeton da `HttpOnly`, `Secure`, `SameSite=Strict` çerezde taşınır. Jeton
  `localStorage`'a yazılmaz.
- Erişim jetonu tarayıcı dışı istemciler için `Authorization: Bearer` başlığından
  da kabul edilir.
- Yenileme jetonu her kullanımda döner. Silinmiş bir yenileme jetonu ikinci kez
  gelirse o hesabın bütün oturumları iptal edilir.
- Yenileme jetonunun veritabanında yalnız özütü durur ve TTL index ile söner.
- Çıkış yenileme kaydını siler ve çerezleri boşaltır.
- Oturum sahibini dönen bir uç olur; istemci açılışta kim olduğunu oradan sorar.
- Korunan hiçbir uç oturum olmadan çalışmaz. Sağlık uçları istisnadır.
- Giriş ve kod gönderme uçlarında hız sınırı vardır.

**İstemci**

- Kayıt ve giriş iki ayrı sayfa olur. Bugün tek bir form kip değiştirerek ikisini
  yapıyor; ayrılır. Yönlendirme (router) girer.
- Oturum durumu üç değerlidir: sorguluyor, girişli, girişsiz. "Henüz bilmiyorum"
  ayrı bir durumdur; iki değerli bir bayrak her yenilemede giriş ekranını bir an
  gösteriyor.
- Jeton istemci kodunda hiç görünmez.
- Kullanıcı bilgisi tarayıcıda saklanmaz; her açılışta sunucudan sorulur.
- 401 yanıtı tek merkezde yakalanır: bir kez yenileme denenir, o da düşerse
  oturum kapanır. Oturum artık sönebildiği için bu dal zorunlu.
- Kayıt tamamlanınca kullanıcı mevcut ana sayfaya girer. Mevcut tasarım dili
  korunur.

**BREAKING** — eski `/api/auth/*` ve `/api/me` uçları kalkıyor; yerine
`/api/v1/auth/*` ve `/api/v1/me` geliyor
([ADR-0022](../../../docs/02-architecture/adr/tr/0022-api-sozlesmesi.md)). Eski
istemci bu uçlarla konuşamaz.

## Capabilities

### New Capabilities

- `user-auth`: Hesap açma, e-posta doğrulama, giriş, oturum yenileme, çıkış ve
  korunan uçlara erişim koşulu.

Bu yetenek adı daha önce vardı ama spec'i ilk sürümün davranışını anlatıyordu ve
bu change kapsamında silindi. Sıfırdan yazılıyor, dolayısıyla yeni yetenek olarak
ele alınıyor.

### Modified Capabilities

Yok. Diğer yeteneklerin spec'leri bu change'de değişmiyor.

## Impact

**Yeni kod**

- `modules/identity/` — modülün tamamı: `module.go`, `internal/api`,
  `internal/application/{command,query}`, `internal/domain`,
  `internal/infrastructure`. JWT üretimi, şifre özütü ve hız sınırı bu modülün
  `infrastructure` katmanında kalır; ortak paket açılmaz, çünkü başka modül
  bunlara ihtiyaç duymuyor
- `pkg/authctx` — kullanıcı kimliğinin context'te taşınması; iki modülün ortak
  olarak bildiği tek parça

**Değişen kod**

- `cmd/server/main.go` — modülün bağlanması, index'lerin verilmesi
- `pkg/config` — oturum, jeton ve doğrulama ayarları; imza anahtarı sırrı
- `pkg/httpserver` — çerez yazma yardımcıları
- `smartnots/frontend/src/` — `api.js` yeniden yazılır, `App.jsx` bölünür, kayıt
  ve giriş sayfaları eklenir

**Veritabanı**

- `users` koleksiyonu + `email` üzerinde tekil index
- `sessions` koleksiyonu + `expiresAt` TTL index
- `email_verifications` koleksiyonu + `expiresAt` TTL index

**Bağımlılık**

- `github.com/golang-jwt/jwt/v5`
- `golang.org/x/crypto/bcrypt`
- `golang.org/x/time/rate`
- istemci tarafında bir yönlendirme kütüphanesi

**Dışarıda kalan**

- Gerçek e-posta gönderimi (SMTP istemcisi, gönderim hatası davranışı)
- Şifre sıfırlama
- "Beni hatırla", cihaz listesi, bütün cihazlardan çıkış
- Hesap silme ve e-posta değiştirme
