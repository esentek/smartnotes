# account-management Specification

## Purpose

Kullanıcının kendi hesabını gördüğü ve yönettiği yer: kim olduğu, defterinin
büyüklüğü ve şifresini değiştirmesi. Oturumu kapatmak da buradan ulaşılabilir
olur.

## Requirements

### Requirement: Ayarlar menüsü hesap ayarlarına götürür

Ayarlar menüsünde hesap ayarlarına götüren bir giriş MUST bulunur. Menüdeki
çıkış girişi, diğer girişlerden görsel olarak ayırt edilebilir MUST olur.

#### Scenario: Menüden hesap ayarlarına gidiliyor

- **WHEN** kullanıcı ayarlar menüsünden hesap ayarlarını seçer
- **THEN** hesap sayfası açılır

#### Scenario: Çıkış diğer girişlerden ayrı duruyor

- **WHEN** ayarlar menüsü açıktır
- **THEN** çıkış girişi diğer girişlerle aynı zemini paylaşmaz

### Requirement: Hesap sayfasının kendi adresi vardır

Hesap sayfası kendi adresine MUST sahip olur. Adres doğrudan açıldığında sayfa
MUST gelir; sayfa yenilendiğinde kullanıcı aynı yerde MUST kalır.

#### Scenario: Adres doğrudan açılıyor

- **WHEN** kullanıcı hesap sayfasının adresini doğrudan açar
- **THEN** hesap sayfası gelir

#### Scenario: Yenilemede yer kaybolmuyor

- **WHEN** kullanıcı hesap sayfasındayken sayfayı yeniler
- **THEN** yine hesap sayfasındadır

#### Scenario: Oturumsuz erişilemiyor

- **WHEN** oturumu olmayan biri hesap sayfasının adresini açar
- **THEN** giriş sayfasına yönlendirilir

### Requirement: Hesap sayfası iki görünüm taşır

Hesap sayfası solunda bir menü MUST taşır ve iki görünüm MUST sunar: kullanıcı
bilgileri ve defter özeti. Açılışta kullanıcı bilgileri görünümü MUST gelir.

#### Scenario: İki görünüm arasında geçiliyor

- **WHEN** kullanıcı soldaki menüden defter özetini seçer
- **THEN** özet görünümü gelir
- **AND** kullanıcı bilgileri görünümü yerini ona bırakır

#### Scenario: Açılışta kullanıcı bilgileri geliyor

- **WHEN** hesap sayfası açılır
- **THEN** kullanıcı bilgileri görünümü görünür

### Requirement: Kullanıcı bilgileri görünümü kimliği gösterir

Kullanıcı bilgileri görünümü hesabın adını ve e-posta adresini MUST gösterir.

E-posta adresi bu sayfadan MUST değiştirilemez.

#### Scenario: Ad ve adres görünüyor

- **WHEN** kullanıcı bilgileri görünümü açıktır
- **THEN** hesabın adı ve e-posta adresi görünür

#### Scenario: Adres değiştirme sunulmuyor

- **WHEN** kullanıcı bilgileri görünümü açıktır
- **THEN** e-posta adresini değiştiren bir yol sunulmaz

### Requirement: Görünen ad bu sayfadan değiştirilebilir

Kullanıcı kendi görünen adını MUST değiştirebilir. Yeni ad kayıttaki biçim
kurallarına MUST uyar.

Ad değişikliği mevcut şifreyi MUST sormaz ve oturumları MUST düşürmez.

Ekranda görünen ad, sunucunun döndüğü değer MUST olur.

#### Scenario: Ad değişiyor

- **WHEN** kullanıcı yeni bir ad verir
- **THEN** adı değişir
- **AND** yeni ad sayfada görünür

#### Scenario: Biçim kuralına uymayan ad reddediliyor

- **WHEN** kullanıcı çok kısa bir ad verir
- **THEN** istek reddedilir ve sebebi söylenir
- **AND** düzenleme açık kalır

#### Scenario: Ad değişimi oturumu düşürmüyor

- **WHEN** kullanıcı adını değiştirir
- **THEN** aynı oturumla korunan uçlara erişmeye devam eder

#### Scenario: Başka hesabın adı değişmiyor

- **WHEN** bir hesap adını değiştirir
- **THEN** yalnız kendi adı değişir

### Requirement: Şifre kuralları form açılır açılmaz görünür

Şifre isteyen formlar, geçerli bir şifrenin taşıması gereken koşulları istek
gönderilmeden ÖNCE MUST gösterir.

Şifre alanları, kullanıcının yazdığını okunur hâle getirebileceği bir yol MUST
sunar. Alanlar varsayılan olarak gizli MUST başlar.

#### Scenario: Kurallar baştan okunuyor

- **WHEN** kullanıcı şifre değiştirme formunu açar
- **THEN** şifrenin uyması gereken koşullar görünür

#### Scenario: Yazılan şifre okunur yapılabiliyor

- **WHEN** kullanıcı şifre alanının göster düğmesine basar
- **THEN** yazdığı şifre okunur hâle gelir

#### Scenario: Alanlar gizli başlıyor

- **WHEN** şifre isteyen bir form açılır
- **THEN** şifre alanları gizlidir

### Requirement: Defter özeti sayıları sunucudan gelir

Defter özeti not sayısını, konu başlığı sayısını, açıklama sayısını ve etiket
sayısını MUST gösterir. Sayılar sunucudan MUST gelir; istemci kendi elindeki
listeden MUST saymaz.

#### Scenario: Dört sayı görünüyor

- **WHEN** kullanıcı defter özetini açar
- **THEN** not, konu başlığı, açıklama ve etiket sayıları görünür

#### Scenario: Sayılar defterin tamamını kapsıyor

- **WHEN** kullanıcının birden çok konu başlığı altında notları vardır ve
  yalnız biri ekranda açıktır
- **THEN** özetteki not sayısı defterin tamamını sayar

#### Scenario: Boş defterde sıfır görünüyor

- **WHEN** hiç notu olmayan bir kullanıcı özeti açar
- **THEN** sayılar sıfır olarak görünür

#### Scenario: Özet yalnız kendi defterini sayıyor

- **WHEN** bir hesap özeti ister
- **THEN** yalnız kendi kayıtları sayılır

### Requirement: Şifre değiştirme kullanıcı bilgileri görünümünden yapılır

Şifre değiştirme kullanıcı bilgileri görünümünden MUST ulaşılabilir olur. Form
mevcut şifreyi ve yeni şifreyi MUST ister.

Şifre tekrarı sunucuya MUST gönderilmez; iki alanın eşitliği istemcide MUST
denetlenir.

#### Scenario: Form mevcut şifreyi istiyor

- **WHEN** kullanıcı şifre değiştirmeyi açar
- **THEN** mevcut şifre alanı ve yeni şifre alanı görünür

#### Scenario: Başarılı değişiklik bildiriliyor

- **WHEN** kullanıcı şifresini başarıyla değiştirir
- **THEN** değişikliğin olduğu kullanıcıya söylenir

#### Scenario: Yanlış mevcut şifre sebebiyle birlikte bildiriliyor

- **WHEN** kullanıcı mevcut şifresini yanlış girer
- **THEN** sebebi yazıyla bildirilir
- **AND** form açık kalır

#### Scenario: Şifre tekrarı eşleşmezse gönderilmez

- **WHEN** yeni şifre ile tekrarı farklıdır
- **THEN** istek sunucuya gönderilmez
- **AND** kullanıcıya iki alanın eşleşmediği söylenir
