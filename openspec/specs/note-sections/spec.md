# note-sections Specification

## Purpose

Bir notu okunabilir sayfalara bölmek. Uzun bir makale notu tek bir gövdede
sonsuza uzuyor; bölüm o notu ayrı sayfalara ayırıyor ve her sayfa kendi
gövdesini, kendi açıklamalarını taşıyor.

## Requirements

### Requirement: Notun kendisi birinci sayfadır

Bir notun kendi gövdesi MUST birinci sayfadır. Birinci sayfanın adı notun adı,
gövdesi notun gövdesidir; ayrı bir bölüm kaydı MUST oluşturulmaz.

Bölümsüz bir not tek sayfalı bir not MUST sayılır.

#### Scenario: Bölümsüz not tek sayfadır

- **WHEN** kullanıcı hiç bölümü olmayan bir notu açar
- **THEN** notun gövdesi birinci sayfa olarak çizilir
- **AND** bölüm listesi boş görünür, hata verilmez

#### Scenario: Birinci sayfanın adı notun adıdır

- **WHEN** kullanıcı notun adını değiştirir
- **THEN** birinci sayfanın adı da o ad olur

### Requirement: Bölüm oluşturma

Kullanıcı bir nota bölüm MUST ekler. Bölümün adı kullanıcıdan, sırası
sistemden MUST gelir; kullanıcı sıra ya da numara MUST yazmaz.

Yeni bölüm var olan bölümlerin MUST sonuna eklenir.

#### Scenario: Bölüm ekleniyor

- **WHEN** kullanıcı bir nota ad vererek bölüm ekler
- **THEN** bölüm o notun son bölümü olarak oluşur
- **AND** sırası kendiliğinden verilir

#### Scenario: Kullanıcı numara yazmıyor

- **WHEN** kullanıcı bölüm ekleme penceresini açar
- **THEN** sıra ya da numara girilecek bir alan bulunmaz

#### Scenario: Var olmayan nota bölüm eklenemiyor

- **WHEN** istek var olmayan bir not için bölüm ekler
- **THEN** istek reddedilir ve bölüm oluşmaz

### Requirement: Bölüm adı biçimi

Bölüm adı boş MUST olamaz ve baştaki sondaki boşluklar MUST kırpılır. Uzunluk
sınırı not adıyla aynıdır.

Aynı notun iki bölümü aynı adı MUST taşıyabilir: bölüm sırayla anılıyor, adıyla
adreslenmiyor.

#### Scenario: Boş ad reddediliyor

- **WHEN** kullanıcı adı boş bırakarak bölüm ekler
- **THEN** istek reddedilir ve sebebi yazılır

#### Scenario: Baştaki boşluk kırpılıyor

- **WHEN** kullanıcı adın başına boşluk koyar
- **THEN** ad kırpılarak saklanır

#### Scenario: Aynı ad iki bölümde durabiliyor

- **WHEN** kullanıcı aynı notta aynı adla ikinci bir bölüm ekler
- **THEN** ikisi birlikte durur, istek reddedilmez

### Requirement: Bölüm gövdesi not gövdesiyle aynı biçimdedir

Bölümün gövdesi, notun gövdesiyle aynı biçimli belge tipinde MUST saklanır ve
sunucunun aynı beyaz listesinden MUST geçer. İkinci bir gövde biçimi MUST
tanımlanmaz.

Gövde uzunluk sınırı not gövdesiyle aynıdır.

#### Scenario: Bölüm gövdesi biçimlendirilebiliyor

- **WHEN** kullanıcı bölüm gövdesinde bir metni kalınlaştırır
- **THEN** biçim notun gövdesinde olduğu gibi saklanır

#### Scenario: Beyaz liste dışı düğüm atılıyor

- **WHEN** bölüm gövdesinde sunucunun tanımadığı bir düğüm gelir
- **THEN** düğüm atılır, çocukları korunur ve istek hata döndürmez

#### Scenario: Sınırı aşan gövde reddediliyor

- **WHEN** bölüm gövdesi uzunluk sınırını aşar
- **THEN** sunucu yazmayı reddeder ve kullanıcı sebebini görür

### Requirement: Bölümler düzdür

Bölüm MUST iç içe geçmez: bir bölümün alt bölümü MUST olamaz. Sayfa içindeki
derinlik ara başlıkla sağlanır.

#### Scenario: Bölüme alt bölüm eklenemiyor

- **WHEN** istek bir bölümü başka bir bölümün altına koymayı dener
- **THEN** istek reddedilir

#### Scenario: Derinlik sayfa içinde yaşıyor

- **WHEN** kullanıcı bir bölümün gövdesine başlık yazar
- **THEN** o başlık ara başlık olur, yeni bir bölüm oluşmaz

### Requirement: Bölüm yeniden adlandırılır

Kullanıcı bölümün adını MUST değiştirir. Ad değişikliği bölümün gövdesini,
açıklamalarını ve sırasını MUST etkilemez.

#### Scenario: Ad değiştiriliyor

- **WHEN** kullanıcı bir bölümün adını değiştirir
- **THEN** yeni ad listede ve sayfanın başlığında görünür
- **AND** gövde ve açıklamalar yerinde kalır

#### Scenario: Yeni ad biçim kurallarına tabi

- **WHEN** kullanıcı adı boş bırakmayı dener
- **THEN** istek reddedilir ve eski ad korunur

### Requirement: Bölümün sırası değiştirilir

Kullanıcı bir bölümü notun bölümleri arasında MUST taşır. Taşıma bölümün
gövdesini ve açıklamalarını MUST etkilemez.

Görünen numara saklanmaz; sıradan MUST hesaplanır. Sıra değişince numaralar
kendiliğinden kayar.

#### Scenario: Bölüm yukarı taşınıyor

- **WHEN** kullanıcı üçüncü bölümü birinci sıraya taşır
- **THEN** o bölüm ilk sırada görünür
- **AND** diğer bölümlerin numaraları kendiliğinden kayar

#### Scenario: Taşıma içeriğe dokunmuyor

- **WHEN** bir bölüm taşınır
- **THEN** gövdesi ve açıklamaları değişmez

#### Scenario: Başka notun bölümüne taşınamıyor

- **WHEN** istek bir bölümü başka bir notun bölümleri arasına taşımayı dener
- **THEN** istek reddedilir

### Requirement: Bölüm içi doluyken de silinir

Bölüm, gövdesi ve açıklamaları olsa da MUST silinir. Silmeden önce ne
gideceği MUST sayılarak onay istenir.

Konu başlığının "yalnız içi boşken silinir" kuralı bölüme MUST uygulanmaz:
bölümün altında başka kayıt yok, yalnız kendi metni var.

#### Scenario: Dolu bölüm siliniyor

- **WHEN** kullanıcı gövdesi ve açıklamaları olan bir bölümü siler
- **THEN** onay istenir ve onaydan sonra bölüm gider

#### Scenario: Onay ne gideceğini sayıyor

- **WHEN** silme onayı çizilir
- **THEN** gövdenin uzunluğu ve açıklama sayısı yazılı olur

#### Scenario: Silinen bölümün sırası kapanıyor

- **WHEN** aradaki bir bölüm silinir
- **THEN** kalan bölümlerin numaraları boşluk bırakmadan kayar

### Requirement: Not silinince bölümleri gider

Bir not silindiğinde bölümleri de MUST silinir. Bölüm notun dışında MUST
yaşamaz.

Not silme onayı, gidecek bölümlerin sayısını MUST yazar.

#### Scenario: Not silinince bölümleri gidiyor

- **WHEN** bölümleri olan bir not silinir
- **THEN** o notun bölümleri de erişilemez olur

#### Scenario: Not silme onayı bölümleri sayıyor

- **WHEN** bölümleri olan bir not için silme onayı çizilir
- **THEN** kaç bölümün gideceği yazılı olur

### Requirement: Bölümler hesaba özeldir

Bölüm yalnız sahibine MUST açıktır. Hiçbir bölüm sorgusu yalnız bölüm
kimliğiyle MUST çalışmaz; her sorgu kullanıcı kimliği ve notun sahipliğiyle
birlikte MUST çalışır.

Başka hesabın notuna ait bir bölüm, kimliği doğru bilinse bile MUST
erişilemez.

#### Scenario: Başka hesabın bölümü okunamıyor

- **WHEN** kullanıcı başka bir hesabın bölüm kimliğiyle istek atar
- **THEN** istek reddedilir ve bölümün içeriği dönmez

#### Scenario: Yanıt kaydın varlığını sızdırmıyor

- **WHEN** istek var olmayan ve başka hesaba ait bölüm kimlikleriyle gelir
- **THEN** iki durum ayırt edilemeyecek şekilde cevaplanır

### Requirement: Bölüm sayısı sınırlıdır

Bir notun bölüm sayısı MUST sınırlıdır. Sınıra ulaşıldığında yeni bölüm
ekleme isteği MUST reddedilir ve sebebi kullanıcıya MUST yazılır.

#### Scenario: Sınıra ulaşınca ekleme reddediliyor

- **WHEN** notun bölüm sayısı sınıra ulaşmışken kullanıcı bölüm ekler
- **THEN** istek reddedilir ve sebebi yazılır

#### Scenario: Sınır sessizce aşılmıyor

- **WHEN** sınırı aşan bir ekleme isteği gelir
- **THEN** bölüm oluşmaz ve kullanıcı bunu görür

### Requirement: Bölümün gövdesine açıklama bağlanır

Bölümün gövdesindeki bir seçime açıklama MUST bağlanabilir. Açıklama,
gövdesinin bulunduğu bölümle birlikte MUST yaşar ve ölür.

Açıklamanın davranışı notun gövdesindekiyle aynıdır: işaret, iplik, halka ve
etiket aynı kurallara tabidir.

#### Scenario: Bölüm gövdesine açıklama ekleniyor

- **WHEN** kullanıcı bölüm gövdesinde bir metni seçip açıklama ekler
- **THEN** açıklama o bölüme bağlanır ve işareti çizilir

#### Scenario: Bölüm silinince açıklamaları gidiyor

- **WHEN** açıklamaları olan bir bölüm silinir
- **THEN** o bölümün açıklamaları da gider

#### Scenario: Bölümün açıklama sayısı sınırlıdır

- **WHEN** bölümün açıklama sayısı sınıra ulaşmışken yeni açıklama eklenir
- **THEN** istek reddedilir ve sebebi yazılır
