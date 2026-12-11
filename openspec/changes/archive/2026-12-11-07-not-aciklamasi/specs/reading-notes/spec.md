# Spec Delta

## ADDED Requirements

### Requirement: Not yüzeyinin durumu adreste yaşar

Hangi konu başlığının, hangi okuma statüsünün ve hangi notun açık olduğu
tarayıcının adresinde MUST bulunur.

Sayfa yenilendiğinde kullanıcı aynı yerde MUST kalır.

Sebep: durum yalnız uygulamanın belleğinde durduğunda yenileme kullanıcıyı
başa atıyor, geri düğmesi uygulamadan çıkarıyor ve bir notun adresi
paylaşılamıyor.

#### Scenario: Yenileme aynı yerde bırakır

- **WHEN** kullanıcı bir not açıkken sayfayı yeniler
- **THEN** aynı not açık gelir
- **AND** ağaçta aynı başlık ve statü seçili kalır

#### Scenario: Liste yenilemeden sonra duruyor

- **WHEN** kullanıcı bir statü listesi açıkken sayfayı yeniler
- **THEN** aynı başlığın aynı statüdeki listesi gelir

#### Scenario: Notun adresi doğrudan açılır

- **WHEN** bir notun adresi yeni bir sekmeye yapıştırılır
- **THEN** o not açılır

### Requirement: Geri düğmesi uygulama içinde çalışır

Tarayıcının geri düğmesi uygulama içinde bir adım geri MUST gider;
uygulamadan MUST çıkarmaz.

#### Scenario: Nottan listeye dönülür

- **WHEN** kullanıcı listeden bir not açıp geri düğmesine basar
- **THEN** geldiği liste görünür
- **AND** uygulamadan çıkılmaz

#### Scenario: İleri düğmesi nota geri götürür

- **WHEN** kullanıcı geri bastıktan sonra ileri düğmesine basar
- **THEN** az önce açtığı not yeniden görünür

### Requirement: Tanınmayan adres kaydın varlığını sızdırmaz

Adreste var olmayan ya da başka bir hesaba ait bir kimlik taşındığında boş
ekran MUST gösterilir.

Kaydın var olup olmadığı MUST söylenmez ve "yetkiniz yok" benzeri bir
ayrım MUST yapılmaz: ikisinin farkı, kaydın varlığını doğrulardı
(ADR-0012).

#### Scenario: Var olmayan not kimliği

- **WHEN** adreste var olmayan bir not kimliği bulunur
- **THEN** boş ekran gösterilir
- **AND** kaydın bulunamadığı ayrıca söylenmez

#### Scenario: Başka hesabın notunun kimliği

- **WHEN** adreste başka bir hesaba ait bir not kimliği bulunur
- **THEN** boş ekran gösterilir
- **AND** o kimliğin bir nota ait olduğu anlaşılmaz

#### Scenario: Bozuk adres

- **WHEN** adres tanınmayan bir biçimdeyse
- **THEN** boş ekran gösterilir

### Requirement: Nota resim yapıştırılabilir

Kullanıcı panosundaki bir resmi gövdeye yapıştırabilir. Resmin baytları
sunucuda dosya olarak MUST saklanır; gövde yalnız adresini MUST taşır.
Dosya yolu kullanıcının yazdığı hiçbir dizeden MUST üretilmez.

#### Scenario: Resim yapıştırılıyor

- **WHEN** kullanıcı panosunda resim olan bir yapıştırma yapar
- **THEN** resim sunucuya yüklenir ve gövdeye adresiyle eklenir

#### Scenario: Gövde baytları taşımıyor

- **WHEN** resim eklenmiş bir gövde kaydedilir
- **THEN** kaydedilen belge yalnız dosyanın adresini içerir

#### Scenario: Yükleme başarısızsa gövdeye hiçbir şey konmuyor

- **WHEN** yükleme başarısız olur
- **THEN** gövde değişmez ve kullanıcıya sebep gösterilir

#### Scenario: Sınırı aşan dosya reddediliyor

- **WHEN** kullanıcı sınırdan büyük bir dosya yapıştırır
- **THEN** yükleme reddedilir ve sebebi gösterilir

#### Scenario: Resim olmayan dosya reddediliyor

- **WHEN** yapıştırılan dosya izin verilen resim tiplerinden biri
  değildir
- **THEN** yükleme reddedilir

#### Scenario: Sayfa kopyasındaki resimler gelmiyor

- **WHEN** kullanıcı bir web sayfasının tamamını kopyalayıp yapıştırır
- **THEN** metin ve biçimi gelir, resimler gelmez
- **AND** kullanıcıya resimlerin gelmediği ve nasıl ekleneceği söylenir

### Requirement: Resim dosyası yalnız sahibine açılır

Dosya ucu oturum MUST ister. Başka bir hesabın dosyası istendiğinde
kaydın varlığı MUST sızdırılmaz.

#### Scenario: Oturumsuz istek reddediliyor

- **WHEN** oturumsuz bir istek dosya ucuna gider
- **THEN** istek reddedilir ve dosya verilmez

#### Scenario: Başka hesabın dosyası görünmüyor

- **WHEN** kullanıcı başka bir hesaba ait bir dosya kimliği ister
- **THEN** cevap, o kimlikte bir dosya olup olmadığını söylemez

### Requirement: Notun birden çok kaynağı olabilir

Bir not sıfır ya da daha çok kaynak adresi MUST taşır. Her kaynağın bir
adresi ve isteğe bağlı bir adı MUST olur. Adresin şeması MUST
doğrulanır.

#### Scenario: Kaynak ekleniyor

- **WHEN** kullanıcı nota bir kaynak adresi ekler
- **THEN** kaynak notun kaynak listesine eklenir

#### Scenario: İkinci kaynak ekleniyor

- **WHEN** kullanıcı zaten bir kaynağı olan nota ikincisini ekler
- **THEN** ikisi birlikte listede durur

#### Scenario: Kaynak siliniyor

- **WHEN** kullanıcı bir kaynağı siler
- **THEN** o kaynak listeden kalkar ve diğerleri etkilenmez

#### Scenario: Geçersiz şema reddediliyor

- **WHEN** kullanıcı `http` ya da `https` olmayan bir adres ekler
- **THEN** ekleme reddedilir

#### Scenario: Kaynaklar gövdenin altında görünüyor

- **WHEN** kullanıcı kaynağı olan bir notu açar
- **THEN** kaynaklar gövdenin altındaki bölümde listelenir

#### Scenario: Kaynaksız notta bölüm sessiz duruyor

- **WHEN** kullanıcı hiç kaynağı olmayan bir notu açar
- **THEN** bölüm kaynak ekleme yolunu gösterir ve hata dili kullanmaz

### Requirement: Resim metnin içinde yaşar ve boyutlandırılabilir

Gövdedeki resim metnin akışının İÇİNDE MUST durur: yanına yazı
yazılabilir, imleçle yeri değiştirilebilir ve içinde bulunduğu
paragrafla birlikte hizalanır. Genişliği sürüklenerek MUST
değiştirilebilir ve notla birlikte MUST saklanır. Genişlik yüzde
olarak MUST saklanır; aralık dışındaki değer MUST kabul edilmez.

#### Scenario: Resmin yanına yazı yazılıyor

- **WHEN** kullanıcı resmin yanına metin yazar
- **THEN** metin ve resim aynı paragrafta yan yana durur

#### Scenario: Resim imleçle itiliyor

- **WHEN** kullanıcı resmin önüne boşluk ekler
- **THEN** resim sağa kayar
- **AND** geri tuşu onu geri çeker

#### Scenario: Resim paragrafla birlikte hizalanıyor

- **WHEN** kullanıcı resmin bulunduğu paragrafı ortaya hizalar
- **THEN** resim ortada çizilir
- **AND** sayfa yenilendiğinde hizası durur

#### Scenario: Resim sürüklenerek boyutlandırılıyor

- **WHEN** kullanıcı seçili resmin köşesinden sürükler
- **THEN** resim sürüklendiği boyda çizilir ve oranı korunur
- **AND** sayfa yenilendiğinde boyutu durur

#### Scenario: Eski kayıttaki resim kaybolmuyor

- **WHEN** resim, metnin akışına girmeden önceki biçimde saklanmış
  bir not açılır
- **THEN** resim görünür ve metnin akışına alınmış olur

#### Scenario: Aralık dışındaki genişlik kabul edilmiyor

- **WHEN** aralık dışında bir genişlik taşıyan bir gövde kaydedilir
- **THEN** genişlik saklanmaz ve resim varsayılan boyutta çizilir

#### Scenario: Yapıştırılan boyut alınmıyor

- **WHEN** kullanıcı boyut niteliği taşıyan bir resim yapıştırır
- **THEN** o boyut kullanılmaz

### Requirement: Resim tam ekran açılabilir

Gövdedeki bir resim tam ekran MUST açılabilir. Açma, resmi seçmekten
AYRI bir eylem MUST olur. Açık görünüm klavyeyle MUST kapatılabilir.

#### Scenario: Resim büyütülüyor

- **WHEN** kullanıcı resmin büyüteç düğmesine tıklar
- **THEN** resim sayfanın tamamını kaplayacak şekilde açılır

#### Scenario: Resme tıklamak büyütmüyor

- **WHEN** kullanıcı resmin kendisine tıklar
- **THEN** resim seçilir ve tam ekran açılmaz

#### Scenario: Klavyeyle kapatılıyor

- **WHEN** tam ekran açıkken kullanıcı kaçış tuşuna basar
- **THEN** görünüm kapanır ve not olduğu gibi kalır
