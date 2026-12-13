# Proposal

## Why

Uygulama kiralanacak bir sunucuda çalışacak ve web üzerinden erişilecek. Bu üç
şeyi aynı anda zorunlu kılıyor:

1. **Gerçek e-posta.** [ADR-0030](../../../docs/02-architecture/adr/tr/0030-acik-kayit-ve-eposta-dogrulama.md)
   üretimde `dev` doğrulama kipini yasaklıyor — uygulama açılmıyor. `smtp`
   kipinin gövdesi hiç yazılmadı. Kararı
   [ADR-0037](../../../docs/02-architecture/adr/tr/0037-posta-gonderimi.md)
   verdi: arka uç yalnız yapılandırmadan gelen tek bir posta sunucusuna çıkar.
2. **Şifremi unuttum.** ADR-0030 bu akışı `dev` kipinde geçersiz sayıyordu;
   gerçek posta gelince dayanağı oluştu. Spec'te hiç yok.
3. **Hesabı yönetecek bir yer.** Bugün kullanıcının adını, e-postasını ve
   defterinin büyüklüğünü görebileceği bir ekran yok; şifresini de
   değiştiremiyor.

## What Changes

**Posta gönderimi**

- `smtp` kipinin gövdesi yazılır: stdlib `net/smtp` ile tek bir posta sunucusuna
  bağlanılır. Sunucu adresi, port, kullanıcı adı ve şifre yapılandırmadan gelir.
- Kimlik bilgisi ortam değişkeninden okunur; log'a yazılmaz, hata mesajında
  geçmez.
- `smtp` kipinde posta sunucusuna açılışta bağlanılır; kurulamıyorsa uygulama
  **açılmaz**. Sessizce çalışıp posta göndermemek, açılmamaktan kötüdür.
- `dev` kipi olduğu gibi kalır; üretimde yasak oluşu da.
- Doğrulama kodu artık `dev` kipinde yanıtta döner, `smtp` kipinde **dönmez** —
  posta kutusuna gider.

**Şifremi unuttum**

- Giriş sayfasından ulaşılan ayrı bir akış: adresini yaz, posta kutuna kod
  gelsin, kodla yeni şifreni belirle.
- Kod gönderme ucu adresin kayıtlı olup olmadığını **söylemez**; yanıt her
  durumda aynıdır.
- Kodun ömrü ve deneme sınırı kayıt kodundakiyle aynı kurallara tabidir.
- Şifre değişince o hesabın **bütün oturumları düşer**. Şifresi çalındığı için
  sıfırlama yapan kullanıcının hesabında hırsızın oturumu açık kalamaz.
- Bu akış `dev` kipinde kapalıdır: kod sabit olduğu için kimse adresin sahibi
  olduğunu kanıtlamıyor.

**Hesap sayfası**

- Ayarlar menüsüne **Hesap ayarları** girişi eklenir. Menüdeki **Çıkış** ayırt
  edici bir zeminle durur — geri alınamaz bir iş, diğer girişlerle aynı
  görünmemeli.
- Hesap sayfası kendi adresine sahiptir ve solunda bir menü taşır:
  - **Kullanıcı bilgileri** — ad, e-posta, şifre değiştirme.
  - **Defterim** — not sayısı, konu başlığı sayısı, açıklama sayısı, etiket
    sayısı.
- Sayılar sunucudan tek bir uçtan gelir; istemci saymaz.

**Şifre değiştirme**

- Oturumu açık kullanıcı şifresini değiştirebilir.
- **Mevcut şifre sorulur.** Sorulmazsa açık bırakılmış bir ekranın başına oturan
  biri hesabı ele geçirir.
- Yeni şifre kayıttakiyle aynı biçim kurallarına tabidir.
- Değişiklikten sonra o hesabın **diğer** oturumları düşer; işlemi yapan oturum
  açık kalır.

## Capabilities

### New Capabilities

- `account-management`: Hesap sayfası, kullanıcı bilgileri, defter özeti ve
  şifre değiştirme.

### Modified Capabilities

- `user-auth`: Doğrulama gönderim kipi artık `smtp` gövdesini de kapsıyor;
  "şifremi unuttum" akışı ekleniyor; kod `smtp` kipinde yanıtta dönmüyor.

## Impact

**Arka uç** — `identity` modülü:

- Posta göndericisi yeni bir driven adapter; `net/smtp` yalnız orada geçer.
- `module.go` kipi okuyup göndericiyi kurar; `smtp` kipinde açılışta bağlantı
  denenir.
- Şifre sıfırlama ve şifre değiştirme use case'leri, kendi uçları.
- Oturum düşürme var olan yenileme jetonu mekanizması üzerinden
  ([ADR-0029](../../../docs/02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)).

**Arka uç** — `notes` modülü:

- Defter özeti sorgusu: not, konu başlığı, açıklama ve etiket sayıları.

**Yapılandırma:**

- `smtp_host`, `smtp_port`, `smtp_username`, `smtp_password`, `smtp_from`.
  Şifre ve kullanıcı adı ortam değişkeninden.

**İstemci:**

- Ayarlar menüsüne yeni giriş, Çıkış'ın ayrı zemini.
- Hesap sayfası, sol menü, iki görünüm.
- Şifremi unuttum ekranları, şifre değiştirme formu.

**Değişmeyenler:** `http.Client` yasağı ve testi, kullanıcının verdiği adrese
istek atılmaması, kayıt akışının iki adımlılığı, çerez taşıma, kayıt sahipliği.

## Kapsam dışı

- `note-sharing`. v1'in kapsamı dışında bırakıldı; eksik değil, çizilen sınır.
- Profil resmi yükleme.
- E-posta adresini değiştirme. Adres kimliğin kendisi; değiştirmek yeni bir
  doğrulama akışı demek.
- Hesap silme.
- Gönderimin arka plana alınması. İlk sürümde istek içinde gönderiliyor.
- HTML posta gövdesi. Düz metin yeterli.
