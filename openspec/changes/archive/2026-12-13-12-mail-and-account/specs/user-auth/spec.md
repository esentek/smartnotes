# Spec Delta

## MODIFIED Requirements

### Requirement: Doğrulama kodunun ömrü ve deneme sınırı

Doğrulama kodu on dakika sonra MUST geçersiz olur ve en fazla beş yanlış deneme
MUST kabul eder. Sınır aşılınca kod MUST ölür; devam etmek için yeni kod istenir.

Bir adres için yeni kod istendiğinde o adrese ait önceki kod MUST geçersiz olur.

Her kodun bir **amacı** MUST olur: kayıt ya da şifre sıfırlama. Bir amaç için
üretilen kod diğer amaçta MUST kabul edilmez. Önceki kodu geçersiz kılma da
amaç başına MUST işler: kayıt kodu istemek, duran bir şifre sıfırlama kodunu
MUST öldürmez.

#### Scenario: Süresi geçen kod

- **WHEN** kod istendikten on dakikadan fazla süre sonra kayıt denenir
- **THEN** istek reddedilir
- **AND** hesap oluşmaz

#### Scenario: Beşinci yanlış denemeden sonra kod ölür

- **WHEN** aynı kod için beş yanlış deneme yapılmıştır ve doğru kod girilir
- **THEN** istek reddedilir
- **AND** kullanıcıdan yeni kod istemesi beklenir

#### Scenario: Yeni kod eskisini geçersiz kılar

- **WHEN** aynı adres için ikinci kez kod istenir ve ardından birinci kod girilir
- **THEN** istek reddedilir

#### Scenario: Başka amaç için üretilmiş kod kabul edilmiyor

- **WHEN** kayıt için üretilmiş bir kod şifre sıfırlamada kullanılır
- **THEN** istek reddedilir

#### Scenario: Amaçlar birbirinin kodunu öldürmüyor

- **WHEN** aynı adres için şifre sıfırlama kodu istenir, ardından kayıt kodu
  istenir ve sonra şifre sıfırlama kodu girilir
- **THEN** şifre sıfırlama kodu hâlâ geçerlidir

## REMOVED Requirements

### Requirement: Doğrulama gönderim modu ve üretim koruması

**Reason**: İçindeki "Henüz yazılmamış gönderim modu" senaryosu artık doğru
değil — gerçek gönderim kipinin gövdesi bu change'de yazıldı ve o kip artık
uygulamayı açılmaktan alıkoymuyor. Senaryo MODIFIED içinde taşınamazdı: adı
("henüz yazılmamış") anlattığı şeyle birlikte geçersizleşti.

**Migration**: Yerine aşağıdaki "Doğrulama kodunun gönderimi ve üretim
koruması" gereksinimi geçiyor. Düşmeyen iki senaryo oraya aynen taşındı:
geliştirme kipinde kodun bildirilmesi ve üretimde geliştirme kipinin
uygulamayı açtırmaması.

## ADDED Requirements

### Requirement: Gönderim kipi yapılandırmadan gelir

Doğrulama kodunun gönderilme biçimi yapılandırmadan MUST okunur. Geliştirme
kipinde e-posta MUST gönderilmez ve kullanıcıya hangi kodu gireceği MUST
bildirilir. Kod koda gömülü MUST olmaz.

#### Scenario: Geliştirme modunda kod bildirilir

- **WHEN** geliştirme modunda kod istenir
- **THEN** hiçbir e-posta gönderilmez
- **AND** kullanıcıya girmesi gereken kod bildirilir

### Requirement: Gerçek gönderim kipinde kod yalnız e-posta ile gider

Gerçek gönderim kipinde kod yanıtta MUST dönmez; yalnızca e-posta ile MUST
gider.

#### Scenario: Kod yanıtta dönmüyor

- **WHEN** gerçek gönderim kipinde kod istenir
- **THEN** kod e-posta ile gönderilir
- **AND** yanıt kodu taşımaz

### Requirement: Gönderim tek bir yapılandırılmış sunucuya yapılır

Posta, yapılandırmadan gelen **tek bir sunucuya** MUST gönderilir. Bağlantının
hedefini istekten gelen hiçbir değer MUST belirlemez. Posta sunucusunun kimlik
bilgisi kullanıcıya dönen mesajda ve log'da MUST geçmez.

#### Scenario: Hedef istekten etkilenmiyor

- **WHEN** istek gövdesinde ya da adresinde sunucu adresi görünümlü bir değer
  gönderilir
- **THEN** bağlantı yine yapılandırmadaki sunucuya kurulur

#### Scenario: Posta kimlik bilgisi sızmıyor

- **WHEN** gönderim sırasında bir hata oluşur
- **THEN** kullanıcıya dönen mesaj posta sunucusunun kullanıcı adını ve
  şifresini taşımaz
- **AND** log kaydı da taşımaz

### Requirement: Gerçek gönderim kipinde açılışta bağlantı denenir

Gerçek gönderim kipinde posta sunucusuna açılışta MUST bağlanılır. Bağlantı
kurulamıyorsa uygulama MUST açılmaz.

#### Scenario: Bağlanılamıyorsa açılmıyor

- **WHEN** gerçek gönderim kipi seçilir ve posta sunucusuna bağlanılamaz
- **THEN** uygulama açılmaz
- **AND** sebebi log'a yazılır

### Requirement: Geliştirme kipi üretimde çalışmaz

Geliştirme kipi üretim ortamında MUST çalışmaz: bu durumda uygulama MUST
açılmaz. Açılmayan bir uygulama, herkesin herhangi bir adresle hesap açabildiği
bir uygulamadan iyidir.

#### Scenario: Üretim ortamında geliştirme modu

- **WHEN** uygulama üretim ortamı ayarıyla ve geliştirme doğrulama moduyla
  başlatılır
- **THEN** uygulama açılmaz ve sıfırdan farklı bir çıkış koduyla sonlanır
- **AND** sebebi log'a yazılır

### Requirement: Şifresini unutan kullanıcı sıfırlayabilir

Oturumu olmayan kullanıcı, adresine gelen bir kodla yeni şifre MUST
belirleyebilir. Akış giriş sayfasından MUST ulaşılabilir olur.

Bu akış geliştirme gönderim modunda MUST kapalıdır: kod sabit olduğu için kimse
adresin sahibi olduğunu kanıtlamıyor.

#### Scenario: Kodla yeni şifre belirleniyor

- **WHEN** kullanıcı adresini verir, gelen kodu ve yeni şifresini girer
- **THEN** şifresi değişir
- **AND** yeni şifresiyle giriş yapabilir

#### Scenario: Eski şifre artık çalışmıyor

- **WHEN** şifre sıfırlandıktan sonra eski şifreyle giriş denenir
- **THEN** giriş reddedilir

#### Scenario: Geliştirme modunda akış kapalı

- **WHEN** geliştirme gönderim modunda şifre sıfırlama istenir
- **THEN** istek reddedilir

### Requirement: Şifre sıfırlama ucu adresin kayıtlı olduğunu söylemez

Şifre sıfırlama kodu isteyen ucun yanıtı — durum kodu ve gövdesi — adresin
kayıtlı olup olmadığına göre MUST değişmez.

Kayıtlı olmayan bir adrese e-posta MUST gönderilmez.

#### Scenario: Kayıtlı ve kayıtsız adres aynı yanıtı alıyor

- **WHEN** kayıtlı bir adres için kod istenir
- **AND** kayıtlı olmayan bir adres için kod istenir
- **THEN** iki yanıtın durum kodu ve gövdesi aynıdır

#### Scenario: Yabancı adrese posta gitmiyor

- **WHEN** kayıtlı olmayan bir adres için kod istenir
- **THEN** o adrese e-posta gönderilmez

### Requirement: Şifre sıfırlama bütün oturumları düşürür

Şifre sıfırlandığında o hesabın **bütün** oturumları MUST kapanır.

#### Scenario: Açık oturumlar kapanıyor

- **WHEN** başka bir tarayıcıda oturumu açıkken kullanıcı şifresini sıfırlar
- **THEN** o oturum artık korunan uçlara erişemez

### Requirement: Oturumu açık kullanıcı şifresini değiştirebilir

Oturumu açık kullanıcı şifresini MUST değiştirebilir. İşlem **mevcut şifreyi**
MUST sorar. Yeni şifre kayıttaki biçim kurallarına MUST uyar.

#### Scenario: Şifre değişiyor

- **WHEN** kullanıcı mevcut şifresini ve geçerli bir yeni şifre verir
- **THEN** şifresi değişir

#### Scenario: Mevcut şifre yanlışsa değişmiyor

- **WHEN** kullanıcı mevcut şifresini yanlış girer
- **THEN** istek reddedilir ve şifre değişmez

#### Scenario: Biçim kuralına uymayan yeni şifre reddediliyor

- **WHEN** kullanıcı çok kısa bir yeni şifre verir
- **THEN** istek reddedilir ve sebebi söylenir

### Requirement: Şifre değiştirmek diğer oturumları düşürür

Şifre değiştirildiğinde o hesabın **diğer** oturumları MUST kapanır; işlemi
yapan oturum açık MUST kalır.

#### Scenario: Diğer oturum kapanıyor

- **WHEN** iki tarayıcıda oturumu açıkken kullanıcı birinde şifresini
  değiştirir
- **THEN** diğer tarayıcıdaki oturum korunan uçlara erişemez

#### Scenario: İşlemi yapan oturum devam ediyor

- **WHEN** kullanıcı şifresini değiştirir
- **THEN** aynı oturumla korunan uçlara erişmeye devam eder
- **AND** yeniden giriş yapması istenmez
