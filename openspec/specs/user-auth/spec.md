# user-auth Specification

## Purpose

Hesap açma, e-posta sahipliğinin doğrulanması, giriş, oturumun yenilenmesi,
çıkış ve korunan uçlara erişim koşulu. Defterlerin birbirinden yalıtık kalması
bu yeteneğin taşıdığı kullanıcı kimliğine dayanır.

## Requirements

### Requirement: Kayıt herkese açıktır ve iki adımdır

Sistem kayıt olmayı herkese açık MUST tutar; davet kodu, beyaz liste ya da
yönetici onayı MUST istemez.

Kayıt iki adımdır: önce verilen e-posta adresi için doğrulama kodu istenir, sonra
kodla birlikte kayıt tamamlanır. Hesap **yalnızca** ikinci adımda MUST açılır.

#### Scenario: Kod istenince hesap açılmaz

- **WHEN** bir e-posta adresi için doğrulama kodu istenir
- **THEN** istek kabul edilir
- **AND** o adres için hiçbir hesap oluşmaz

#### Scenario: Doğru kodla kayıt tamamlanır

- **WHEN** kullanıcı ismi, e-posta, şifre ve geçerli kod ile kayıt isteği gelir
- **THEN** hesap açılır
- **AND** oturum başlar ve kullanıcı korunan uçlara erişebilir

#### Scenario: Yanlış kodla hesap açılmaz

- **WHEN** kayıt isteği yanlış bir kod taşır
- **THEN** istek reddedilir
- **AND** hesap oluşmaz

#### Scenario: Kodsuz kayıt reddedilir

- **WHEN** kayıt isteği hiç kod taşımaz
- **THEN** istek reddedilir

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

### Requirement: Kod gönderme ucu adresin kayıtlı olduğunu söylemez

Kod gönderme ucunun yanıtı, adresin sistemde kayıtlı olup olmamasına göre MUST
değişmez. Hangi adresin kayıtlı olduğu bilgisi bu uçtan MUST sızmaz.

Kayıt ucu, geçerli kodu girene adresin zaten kayıtlı olduğunu söyleyebilir: o
noktada kişi posta kutusuna erişebildiğini göstermiş olur.

#### Scenario: Kayıtlı adres için kod istenir

- **WHEN** sistemde kayıtlı bir adres için kod istenir
- **THEN** yanıt, kayıtlı olmayan bir adres için dönen yanıtla aynıdır

#### Scenario: Zaten kayıtlı adresle kayıt denenir

- **WHEN** geçerli kod ile birlikte, zaten kayıtlı bir adres için kayıt denenir
- **THEN** istek reddedilir
- **AND** adresin kayıtlı olduğu bildirilir
- **AND** var olan hesabın şifresi ve bilgileri değişmez

### Requirement: Şifre ve doğrulama kodu okunabilir biçimde saklanmaz

Sistem şifreyi MUST özütler; şifrenin kendisini MUST saklamaz, log'a MUST
yazmaz, hata mesajına MUST koymaz.

Doğrulama kodu da veritabanında okunabilir biçimde MUST durmaz.

#### Scenario: Veritabanında şifre yok

- **WHEN** kayıt tamamlandıktan sonra kullanıcı kaydı okunur
- **THEN** girilen şifre hiçbir alanda okunabilir biçimde bulunmaz

#### Scenario: Veritabanında kod yok

- **WHEN** kod istendikten sonra doğrulama kaydı okunur
- **THEN** gönderilen kod okunabilir biçimde bulunmaz

### Requirement: Şifre ve kullanıcı ismi biçim kuralları

Şifre en az 10, en çok 72 bayt MUST olur. Üst sınır zorunludur: özüt
algoritması bundan uzun girdinin fazlasını sessizce atıyor, dolayısıyla uzun
şifre MUST reddedilir, kırpılmaz.

Kullanıcı ismi 2–50 karakter MUST olur ve tekil MUST değildir. Giriş e-posta ile
yapılır.

Şifre tekrarı sunucuya MUST gönderilmez; iki alanın eşitliği istemci
doğrulamasıdır.

#### Scenario: Kısa şifre reddedilir

- **WHEN** 10 bayttan kısa şifreyle kayıt denenir
- **THEN** istek reddedilir ve hesap oluşmaz

#### Scenario: Uzun şifre reddedilir

- **WHEN** 72 bayttan uzun şifreyle kayıt denenir
- **THEN** istek reddedilir
- **AND** şifre kırpılarak kabul edilmez

#### Scenario: Aynı isimli iki hesap

- **WHEN** var olan bir kullanıcı ismiyle, farklı bir e-posta adresinden kayıt
  olunur
- **THEN** kayıt tamamlanır

### Requirement: Giriş e-posta ve şifre ile yapılır

Sistem doğru e-posta ve şifre verildiğinde oturum MUST başlatır.

Başarısız girişte dönen hata, "e-posta kayıtlı değil" ile "şifre yanlış"
arasında MUST ayrım yapmaz.

#### Scenario: Doğru bilgilerle giriş

- **WHEN** kayıtlı bir hesabın e-posta ve şifresiyle giriş yapılır
- **THEN** oturum başlar
- **AND** kullanıcı korunan uçlara erişebilir

#### Scenario: Yanlış şifre ve kayıtsız adres ayrışmaz

- **WHEN** kayıtlı bir adres için yanlış şifreyle giriş denenir
- **THEN** dönen hata, kayıtlı olmayan bir adresle giriş denendiğinde dönen
  hatayla aynıdır

### Requirement: Oturum tarayıcıda çerezle taşınır

Oturum jetonları tarayıcıya `HttpOnly`, `Secure` ve `SameSite=Strict` çerez
olarak MUST verilir. Jeton yanıt gövdesinde MUST dönmez ve istemcinin
erişebileceği bir depoya MUST yazılmaz.

Yenileme çerezi yalnızca yenileme ucunun yolunda MUST gönderilir; sıradan
isteklerle birlikte ağa MUST çıkmaz.

#### Scenario: Giriş yanıtı jeton gövdesi taşımaz

- **WHEN** giriş başarılı olur
- **THEN** yanıt gövdesinde erişim ya da yenileme jetonu bulunmaz
- **AND** jetonlar `HttpOnly`, `Secure`, `SameSite=Strict` çerez olarak döner

#### Scenario: Yenileme çerezi sıradan isteğe eklenmez

- **WHEN** korunan bir uca istek yapılır
- **THEN** istek yenileme çerezini taşımaz

### Requirement: Erişim jetonu kısa ömürlüdür ve yenilenebilir

Erişim jetonunun ömrü on beş dakika MUST olur. Süresi dolduğunda korunan uçlar
MUST reddeder.

Yenileme ucu, geçerli bir yenileme jetonu karşılığında yeni bir erişim jetonu
MUST verir.

#### Scenario: Süresi geçen erişim jetonu

- **WHEN** erişim jetonunun ömrü dolduktan sonra korunan bir uca istek gelir
- **THEN** istek reddedilir

#### Scenario: Yenileme yeni erişim jetonu verir

- **WHEN** geçerli bir yenileme jetonuyla yenileme ucuna istek gelir
- **THEN** yeni bir erişim jetonu verilir
- **AND** korunan uçlar yeniden çalışır

#### Scenario: Yenileme jetonu olmadan yenileme

- **WHEN** yenileme ucuna yenileme jetonu olmadan istek gelir
- **THEN** istek reddedilir

### Requirement: Yenileme jetonu her kullanımda döner

Her yenilemede kullanılan yenileme jetonu MUST geçersiz olur ve yerine yenisi
MUST verilir.

Geçersiz kılınmış bir yenileme jetonu ikinci kez kullanılırsa o hesabın
**bütün** oturumları MUST iptal edilir. Bu durumun masum bir açıklaması yok:
jeton kopyalanmış demektir.

#### Scenario: Kullanılmış yenileme jetonu bir daha çalışmaz

- **WHEN** bir yenileme jetonuyla yenileme yapılmıştır ve aynı jeton yeniden
  gönderilir
- **THEN** istek reddedilir

#### Scenario: Yeniden kullanım bütün oturumları düşürür

- **WHEN** geçersiz kılınmış bir yenileme jetonu yeniden kullanılır
- **THEN** o hesabın bütün oturumları iptal edilir
- **AND** hesabın diğer cihazlarındaki oturumlar da yeniden giriş ister

### Requirement: Yenileme jetonunun ömrü ve saklanması

Yenileme jetonunun ömrü on beş gün MUST olur ve süresi geçen kayıt
veritabanından MUST silinir.

Yenileme jetonu veritabanında okunabilir biçimde MUST durmaz.

#### Scenario: Süresi geçen yenileme jetonu

- **WHEN** on beş günden eski bir yenileme jetonuyla yenileme denenir
- **THEN** istek reddedilir ve yeniden giriş istenir

#### Scenario: Veritabanında jeton yok

- **WHEN** oturum kaydı okunur
- **THEN** istemciye verilen yenileme jetonu okunabilir biçimde bulunmaz

### Requirement: Çıkış oturumu gerçekten kapatır

Çıkış, sunucudaki yenileme kaydını MUST siler ve oturum çerezlerini MUST
boşaltır. Aynı yenileme jetonu bir daha MUST kullanılamaz.

#### Scenario: Çıkıştan sonra yenileme çalışmaz

- **WHEN** kullanıcı çıkış yapar ve ardından eski yenileme jetonuyla yenileme
  denenir
- **THEN** istek reddedilir

#### Scenario: Çıkış çerezleri boşaltır

- **WHEN** kullanıcı çıkış yapar
- **THEN** yanıt oturum çerezlerini boşaltır
- **AND** sonraki istekte defter içeriği görünmez

### Requirement: Korunan uçlar oturum ister

Korunan hiçbir uç oturum olmadan MUST çalışmaz. Tek istisna sağlık
kontrolü uçlarıdır; onlar kimlik MUST istemez.

Başka bir hesaba ait bir kayıt istendiğinde sistem kaydın varlığını MUST
sızdırmaz.

#### Scenario: Oturumsuz istek

- **WHEN** oturum olmadan korunan bir uca istek gelir
- **THEN** istek reddedilir
- **AND** not, dizin veya etiket verisi dönmez

#### Scenario: Sağlık ucu kimlik istemez

- **WHEN** sağlık kontrolü uçlarına oturum olmadan istek gelir
- **THEN** istek reddedilmez

#### Scenario: Başka hesabın kaydı

- **WHEN** kullanıcı başka bir hesabın kayıt kimliğini tahmin ederek açmaya
  çalışır
- **THEN** kayıt bulunamadı yanıtı döner
- **AND** kaydın var olduğu bilgisi sızmaz

### Requirement: Oturum sahibi sorulabilir

Sistem, açık oturumun sahibini dönen bir uç MUST sunar. İstemci açılışta kim
olduğunu buradan sorar.

#### Scenario: Girişli kullanıcı sorar

- **WHEN** açık oturumla oturum sahibi ucuna istek gelir
- **THEN** kullanıcı ismi ve e-posta adresi döner

#### Scenario: Girişsiz kullanıcı sorar

- **WHEN** oturum olmadan oturum sahibi ucuna istek gelir
- **THEN** istek reddedilir

### Requirement: Tarayıcı dışı istemci başlıkla gelebilir

Sistem erişim jetonunu çerezden MUST okur; çerez yoksa `Authorization` başlığını
MUST kabul eder. Masaüstü ve mobil istemci çerez yönetmek zorunda MUST kalmaz.

#### Scenario: Başlıkla gelen istek

- **WHEN** çerez olmadan, geçerli erişim jetonunu `Authorization` başlığında
  taşıyan bir istek gelir
- **THEN** istek kabul edilir

#### Scenario: İkisi birden geldiğinde

- **WHEN** istek hem çerez hem başlık taşır
- **THEN** çerezdeki jeton kullanılır

### Requirement: Jeton içeriği ve imza doğrulaması

Erişim jetonunun içine e-posta, kullanıcı ismi ya da başka kişisel veri MUST
yazılmaz: jeton şifreli değil, yalnız imzalı.

Jeton doğrulanırken imza algoritması jetonun kendi başlığından MUST okunmaz;
yalnızca beklenen algoritma MUST kabul edilir.

İmza anahtarı yapılandırmadan okunur, en az 32 bayt MUST olur ve yoksa uygulama
MUST açılmaz.

#### Scenario: Jetonda kişisel veri yok

- **WHEN** erişim jetonunun içeriği çözülür
- **THEN** e-posta adresi ve kullanıcı ismi bulunmaz

#### Scenario: Beklenmeyen algoritma reddedilir

- **WHEN** beklenen algoritmadan farklı bir algoritmayla imzalanmış ya da imzası
  olmadığı bildirilen bir jeton gelir
- **THEN** istek reddedilir

#### Scenario: İmza anahtarı yok

- **WHEN** imza anahtarı tanımlı değilken uygulama başlatılır
- **THEN** uygulama açılmaz ve sıfırdan farklı bir çıkış koduyla sonlanır

### Requirement: Giriş ve kod gönderme uçlarında hız sınırı

Sistem giriş ve kod gönderme uçlarında hız sınırı MUST uygular. Sınır aşıldığında
istek MUST reddedilir.

Gerekçe iki tane: şifre tahmini, ve şifre özütü kasten yavaş olduğu için sınırsız
denemenin işlemciyi doldurması.

#### Scenario: Kod isteği çok sık

- **WHEN** aynı adres için altmış saniye içinde ikinci kez kod istenir
- **THEN** istek reddedilir

#### Scenario: Günlük kod isteği sınırı

- **WHEN** aynı adres için bir gün içinde beşten fazla kod istenir
- **THEN** fazla istekler reddedilir

#### Scenario: Üst üste başarısız giriş

- **WHEN** aynı adres için kısa sürede çok sayıda başarısız giriş denenir
- **THEN** sonraki denemeler bir süre reddedilir

### Requirement: İstemcide oturum durumu üç değerlidir

İstemci oturum durumunu üç değerle MUST tutar: sorguluyor, girişli, girişsiz.
"Henüz bilmiyorum" ayrı bir durum MUST olur.

Gerekçe: iki değerli bir bayrak, sunucudan yanıt gelmeden "girişsiz" kararı
veriyor ve her sayfa yenilemesinde giriş ekranı bir an görünüyor.

#### Scenario: Açılışta giriş ekranı titremez

- **WHEN** açık oturumu olan bir kullanıcı sayfayı yeniler
- **THEN** oturum sorgulanırken giriş ekranı gösterilmez
- **AND** sorgu bitince doğrudan ana sayfa görünür

#### Scenario: Oturumu olmayan ziyaretçi

- **WHEN** oturumu olmayan biri uygulamayı açar
- **THEN** not, dizin veya etiket listesi görünmez
- **AND** giriş sayfası gösterilir

### Requirement: İstemci oturum sönmesini tek yerde karşılar

İstemci, korunan bir isteğin oturum geçersizliği yüzünden reddedilmesini tek
merkezde MUST yakalar, bir kez yenileme MUST dener ve yenileme de başarısız
olursa oturumu MUST kapatır.

Kullanıcıya oturumun sona erdiği MUST bildirilir; istek sessizce MUST düşmez.

#### Scenario: Oturum sönerken yenileme başarılı

- **WHEN** erişim jetonunun ömrü dolmuşken kullanıcı bir kayıt işlemi yapar
- **THEN** istemci yenilemeyi dener ve isteği tekrarlar
- **AND** işlem kullanıcı fark etmeden tamamlanır

#### Scenario: Yenileme de başarısız

- **WHEN** yenileme de reddedilir
- **THEN** oturum kapatılır ve giriş sayfası gösterilir
- **AND** kullanıcıya oturumun sona erdiği bildirilir

### Requirement: İstemci jetonu ve kullanıcı bilgisini saklamaz

İstemci oturum jetonunu MUST saklamaz ve MUST okumaz. Kullanıcı bilgisi de
tarayıcıda MUST saklanmaz; her açılışta sunucudan MUST sorulur.

Gerekçe: tarayıcıda tutulan kopya yalan söyleyebiliyor — oturum sunucuda
silinmişse orada hâlâ "girişli" yazıyor olur.

#### Scenario: Tarayıcı deposunda jeton yok

- **WHEN** giriş yapıldıktan sonra tarayıcının yerel ve oturum depoları incelenir
- **THEN** oturum jetonu bulunmaz

#### Scenario: Kullanıcı bilgisi sunucudan gelir

- **WHEN** sayfa yenilenir
- **THEN** kullanıcı ismi ve e-posta sunucudan sorulur
- **AND** tarayıcıda saklanmış bir kopyadan okunmaz

### Requirement: Kayıt ve giriş ayrı sayfalardır

Kayıt ve giriş ayrı adreslerde ayrı sayfalar MUST olur.

Kayıt formu kullanıcı ismi, e-posta, şifre ve şifre tekrarı alanlarını, bir
doğrulama kodu gönderme düğmesini, düğmeye basınca açılan bir kod kutusunu ve bir
kaydol düğmesini MUST içerir.

Kayıt tamamlanınca kullanıcı doğrudan ana sayfaya MUST girer.

#### Scenario: Kod gönderilince kutu açılır

- **WHEN** kullanıcı doğrulama kodu gönderme düğmesine basar
- **THEN** kod girilecek kutu görünür hâle gelir
- **AND** kullanıcıya kodu nereden alacağı bildirilir

#### Scenario: Kod girilmeden kaydol çalışmaz

- **WHEN** kod kutusu boşken kaydol düğmesine basılır
- **THEN** kayıt isteği gönderilmez
- **AND** kullanıcıya kodun gerektiği bildirilir

#### Scenario: Şifre tekrarı eşleşmezse gönderilmez

- **WHEN** şifre ve şifre tekrarı alanları farklıyken kaydol düğmesine basılır
- **THEN** kayıt isteği gönderilmez
- **AND** kullanıcıya iki alanın eşleşmediği bildirilir

#### Scenario: Kayıttan sonra ana sayfa

- **WHEN** kayıt başarıyla tamamlanır
- **THEN** kullanıcı ana sayfaya girer
- **AND** yeniden giriş yapması istenmez

#### Scenario: Çıkıştan sonra giriş sayfası

- **WHEN** kullanıcı çıkış yapar
- **THEN** giriş sayfası gösterilir
- **AND** e-posta ve şifre ile yeniden giriş yapılabilir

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
