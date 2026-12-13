# skill-forms Specification

## Purpose

Kullanıcının kendi dil modelinde ürettiği açıklamayı defterin içine almak: promptu
uygulama hazırlar, çıktıyı kullanıcı yapıştırır, uygulama tanıdığı yapıyı dil notu
olarak çizer. Uygulama dil modeline hiç çıkmaz.

## Requirements

### Requirement: Dil notu ipliğin üst bandından açılır

Açık bir ipliğin üst bandında, etiket ekleme işleminin yanında dil notu ekleme
işlemi MUST sunulur. Seçim balonuna dil notu girişi MUST eklenmez.

#### Scenario: Üst banttan dil notu açılıyor

- **WHEN** kullanıcı açık bir iplikte dil notu eklemeyi seçer
- **THEN** dil notu akışı başlar

#### Scenario: Seçim balonu değişmiyor

- **WHEN** kullanıcı gövdede bir metin parçası seçer
- **THEN** balonda yalnız açıklama ekleme, etiket ekleme ve bölüme bağlama sunulur

### Requirement: Dil notu önce ne olduğunu anlatır

Dil notu ekleme işlemi doğrudan prompt kutusunu MUST açmaz. Önce dil notunun ne
olduğunu ve yapay zeka sohbet aracına verilecek bir prompt gerektiğini söyleyen bir
uyarı MUST gösterilir. Uyarı, prompt kutusuna götüren bir yol MUST taşır.

#### Scenario: Uyarı prompt gerektiğini söylüyor

- **WHEN** kullanıcı dil notu eklemeyi ilk kez seçer
- **THEN** prompt hazırlamanın gerektiğini söyleyen uyarı görünür
- **AND** uyarıdan prompt kutusuna geçilebilir

#### Scenario: Uyarıdan vazgeçilebiliyor

- **WHEN** kullanıcı uyarıdan vazgeçer
- **THEN** iplik olduğu gibi kalır ve dil notu oluşmaz

### Requirement: Prompt kutusu şema sordurur ve iki alan ister

Prompt kutusu önce şemayı MUST sordurur: cümle ya da kelime / deyim. Kutuda yalnız
iki alan MUST yazılabilir: incelenen **metin** ve kullanıcının **sorusu**. Metin
alanı boşken prompt MUST üretilmez.

#### Scenario: Şema seçilince kutu o şemaya göre açılıyor

- **WHEN** kullanıcı cümle şemasını seçer
- **THEN** cümle şemasının prompt kutusu açılır

#### Scenario: Seçilen metin kutuya hazır geliyor

- **WHEN** prompt kutusu bir metin seçiliyken açılır
- **THEN** seçilen metin, incelenen metin alanına yazılı olarak gelir

#### Scenario: Metin boşken prompt üretilmiyor

- **WHEN** incelenen metin alanı boştur
- **THEN** prompt üretilmez ve kullanıcıya sebebi yazıyla bildirilir

### Requirement: Üretilen prompt değiştirilemez

Üretilen prompt salt okunur MUST gösterilir ve yanında metne dokunulmaması
gerektiğini söyleyen bir uyarı MUST durur.

#### Scenario: Prompt gövdesi yazılamıyor

- **WHEN** kullanıcı üretilen prompt metnini değiştirmeye çalışır
- **THEN** metin değişmez
- **AND** değiştirilmemesi gerektiğini söyleyen uyarı görünür durumdadır

### Requirement: Prompt kutusunun tek işlemi kopyalamaktır

Prompt kutusu yalnız promptu üretir. Kutunun tek işlemi promptu panoya
kopyalamaktır ve bu işlem kutunun en altında MUST durur. Yanında, bundan sonra
ne yapılacağı MUST yazılır: promptu kendi aracına vermek ve dönen cevabı açıklama
kutusundaki dil notu parçasına yapıştırmak.

Prompt kutusu yapıştırma MUST almaz.

#### Scenario: Prompt kopyalanıyor

- **WHEN** kullanıcı kopyalama işlemini yapar
- **THEN** üretilen promptun tamamı panoya alınır

#### Scenario: Sonraki adım kutuda yazılı

- **WHEN** üretilen prompt görünür durumdadır
- **THEN** cevabın dil notu parçasına yapıştırılacağı yazıyla bildirilir

#### Scenario: Prompt kutusunda yapıştırma alanı yok

- **WHEN** prompt kutusu açıktır
- **THEN** cevabın yapıştırılacağı bir alan sunulmaz

### Requirement: Yapıştırma dil notu parçasında yapılır

Dil notu parçası, dil modelinin cevabının yapıştırılacağı bir alan ve bir ekleme
işlemi MUST taşır. Prompt kutusu kapandığında bu alan açık MUST gelir. Alan,
prompt üretilmeden de MUST açılabilir.

#### Scenario: Prompt kutusu kapanınca yapıştırma alanı açık geliyor

- **WHEN** kullanıcı promptu kopyalayıp prompt kutusunu kapatır
- **THEN** ipliğin dil notu parçasında yapıştırma alanı açık görünür

#### Scenario: Yapıştırılan cevap dil notuna dönüyor

- **WHEN** kullanıcı cevabı yapıştırıp ekler
- **THEN** dil notu ipliğe eklenir ve parçada çizilir

#### Scenario: Prompt üretmeden yapıştırılabiliyor

- **WHEN** kullanıcı elindeki hazır cevabı eklemek ister
- **THEN** prompt üretmeden yapıştırıp ekleyebilir

#### Scenario: Dil notu varken aynı alan tazeliyor

- **WHEN** dil notu olan bir açıklamada yeni bir cevap yapıştırılır
- **THEN** var olan dil notu tazelenir

### Requirement: Şemaları ürün tanımlar

İki form şeması MUST bulunur: cümle ve kelime / deyim. Kullanıcı kendi şemasını
MUST yazamaz ve var olan şemaların alanlarını MUST değiştiremez.

#### Scenario: İki şema sunuluyor

- **WHEN** kullanıcı dil notu eklemeyi seçer
- **THEN** yalnız cümle ve kelime / deyim şemaları sunulur

#### Scenario: Şema düzenleme sunulmuyor

- **WHEN** kullanıcı şema alanlarını değiştirmek ister
- **THEN** böyle bir yol sunulmaz

### Requirement: Cümle şemasının başı

Cümle şemasının baş kısmı üç alanı MUST taşır: İngilizce metnin kendisi, Türkçe
çevirisi, cümlenin ne anlattığını söyleyen Türkçe açıklama. Varsayılan sıra bu
sıradır.

#### Scenario: Baş varsayılan sırayla çiziliyor

- **WHEN** cümle şemasıyla üretilmiş bir dil notu ilk kez çizilir
- **THEN** önce İngilizce metin, sonra Türkçe çeviri, sonra Türkçe açıklama
  görünür

#### Scenario: Eksik alanla da çiziliyor

- **WHEN** yapıştırılan cümle formunda Türkçe açıklama alanı yoktur
- **THEN** kalan alanlar çizilir
- **AND** eksik alan için boş kutu gösterilmez

### Requirement: Kelime şemasının başı

Kelime şemasının baş kısmı şunları MUST taşır: kelimenin geçtiği İngilizce cümle,
o cümlenin Türkçesi, kelimenin anlamı, diğer sık anlamları ve örnek cümleler.
Kelime birden çok sözcükten oluşuyorsa her sözcüğün tek başına anlamı ve
birleşince kazandığı anlam ayrıca MUST taşınır.

#### Scenario: Tek sözcüklü kelime çiziliyor

- **WHEN** tek sözcüklü bir kelimenin dil notu çizilir
- **THEN** cümle, cümlenin Türkçesi, anlam, diğer anlamlar ve örnekler görünür
- **AND** sözcükler kutusu gösterilmez

#### Scenario: Çok sözcüklü deyim çiziliyor

- **WHEN** iki sözcüklü bir deyimin dil notu çizilir
- **THEN** her sözcüğün tek başına anlamı ayrı ayrı görünür
- **AND** birleşince kazandığı anlam ayrıca görünür

### Requirement: Her baş alanı ayrı kutuda çizilir

Dil notunun baş kısmındaki her alan ayrı bir kutu olarak MUST çizilir. Kutular tek
bir metin yığını olarak MUST birleştirilmez.

#### Scenario: Alanlar ayrı kutularda

- **WHEN** bir dil notu çizilir
- **THEN** her baş alanı kendi kutusunda, kendi başlığıyla görünür

### Requirement: Baş kutularının sırası değiştirilebilir ve saklanır

Kullanıcı baş kutularının sırasını MUST değiştirebilir. Verilen sıra MUST saklanır
ve dil notu yeniden yapıştırıldığında MUST korunur. Saklanan sıra eksik ya da
tanınmıyorsa şemanın varsayılan sırasına MUST düşülür.

#### Scenario: Sıra değiştiriliyor ve kalıyor

- **WHEN** kullanıcı Türkçe çeviri kutusunu İngilizce metnin üstüne taşır
- **THEN** kutular yeni sırada çizilir
- **AND** iplik kapanıp açıldığında sıra aynı kalır

#### Scenario: Tazeleme sırayı bozmuyor

- **WHEN** kutuları sıralanmış bir dil notu yeniden yapıştırılarak tazelenir
- **THEN** kullanıcının verdiği sıra korunur

#### Scenario: Tanınmayan sırada varsayılana düşülüyor

- **WHEN** saklanan sıra şemada olmayan bir alan adı taşır ya da eksiktir
- **THEN** dil notu şemanın varsayılan sırasında çizilir

### Requirement: Kuyruk soru-cevap kayıtlarından oluşur

Her dil notu, baş kısmının ardından sıralı **kayıtlar** MUST taşır. Her kayıt
kullanıcının sorusunu, dil modelinin cevabını ve kısa bir başlığı MUST taşır.
Kayıtlar soru türüne göre ayrı alanlara MUST bölünmez.

#### Scenario: Kayıtlar geldikleri sırayla çiziliyor

- **WHEN** üç kayıt taşıyan bir dil notu çizilir
- **THEN** kayıtlar geldikleri sırayla görünür
- **AND** her kayıtta soru, başlık ve cevap birlikte görünür

#### Scenario: Soru türü ayırt edilmiyor

- **WHEN** bir kayıt gramer sorusu, başka bir kayıt çeviri sorusu taşır
- **THEN** ikisi de aynı kayıt biçiminde çizilir

#### Scenario: Kayıtsız dil notu kabul ediliyor

- **WHEN** yapıştırılan formda hiç kayıt yoktur
- **THEN** dil notu yalnız baş kısmıyla kaydedilir ve çizilir

### Requirement: Yapıştırma iki kademeyle ayrıştırılır, tanınmazsa reddedilir

Yapıştırılan metin sırayla MUST denenir: önce JSON bloğu, bulunamazsa etiketli
metin. İkisi de tanınmazsa yapıştırma MUST reddedilir ve kullanıcıya sebebi MUST
söylenir. Reddedilen metin MUST kaydedilmez.

#### Scenario: JSON tanınıyor

- **WHEN** kullanıcı şemaya uyan bir JSON bloğu taşıyan metin yapıştırır
- **THEN** dil notu oluşur ve alanlar kutularında çizilir

#### Scenario: Etiketli metin tanınıyor

- **WHEN** yapıştırılan metin JSON taşımaz ama şemanın etiketlerini taşır
- **THEN** dil notu oluşur

#### Scenario: Bozuk JSON reddediliyor

- **WHEN** yapıştırılan metindeki JSON bloğu ortadan kesilmiştir
- **THEN** yapıştırma reddedilir ve sebebi kullanıcıya söylenir
- **AND** iplikte yeni bir halka oluşmaz

#### Scenario: Düz yazı reddediliyor ve doğru yol söyleniyor

- **WHEN** kullanıcı hiçbir yapı taşımayan düz bir yazı yapıştırır
- **THEN** yapıştırma reddedilir
- **AND** serbest yazı için açıklama eklemenin kullanılacağı söylenir

#### Scenario: Tanınmayan alanlar atılıyor

- **WHEN** yapıştırılan JSON, şemada olmayan alanlar taşır
- **THEN** o alanlar atılır ve şemanın alanları kaydedilir

### Requirement: Dil notu alanları düz metin taşır

Dil notunun alanları düz metin MUST taşır. Satır sonları MUST korunur; kalın yazı,
liste ve link MUST taşınmaz. Alan içeriği hiçbir durumda HTML olarak MUST
çizilmez.

#### Scenario: Satır sonu korunuyor

- **WHEN** bir cevap alanı birden çok satır taşır
- **THEN** satır sonları çizimde korunur

#### Scenario: İşaretleme metin olarak kalıyor

- **WHEN** yapıştırılan bir alanın içinde HTML ya da işaretleme görünümlü metin
  vardır
- **THEN** o metin düz yazı olarak görünür ve çizime dönüşmez

### Requirement: Bir açıklamada tek dil notu bulunur

Bir açıklamanın ipliğinde en fazla bir dil notu MUST bulunur. Aynı açıklamaya
ikinci bir cevap yapıştırıldığında var olan dil notu MUST tazelenir, yenisi MUST
eklenmez.

#### Scenario: İkinci yapıştırma dil notunu tazeliyor

- **WHEN** üç kayıtlı bir dil notu olan açıklamaya beş kayıtlı yeni bir cevap
  yapıştırılır
- **THEN** iplikte yine tek dil notu bulunur
- **AND** içeriği beş kayıtlı hâline geçer

#### Scenario: Tazeleme ipliğin sırasını değiştirmiyor

- **WHEN** dil notu tazelenir
- **THEN** ipliğin blok sırası değişmez

### Requirement: Tazeleme serbest halkalara dokunmaz

Dil notunun tazelenmesi ipliğin serbest halkalarını MUST etkilemez. Kullanıcının
kendi yazdığı halkalar yerinde ve sırasında MUST kalır.

#### Scenario: Kullanıcının notu tazelemede duruyor

- **WHEN** bir dil notu ve kullanıcının yazdığı iki serbest halka varken dil notu
  tazelenir
- **THEN** iki serbest halka içeriğiyle ve sırasıyla yerinde kalır

### Requirement: Dil notu silinebilir

Kullanıcı dil notunu tek başına MUST silebilir. Silinmesi açıklamanın kendisini,
işaretini, etiketlerini ve diğer halkalarını MUST etkilemez.

#### Scenario: Dil notu siliniyor

- **WHEN** kullanıcı bir dil notunu siler
- **THEN** dil notu iplikten kalkar
- **AND** açıklamanın işareti, etiketleri ve serbest halkaları yerinde kalır

### Requirement: Dil notunun metin sınırı serbest halkadan yüksektir

Dil notunun bütün alanlarının toplam metin uzunluğu için serbest halkanınkinden
yüksek bir sınır MUST uygulanır. Sınırı aşan yapıştırma MUST reddedilir ve
kullanıcıya sebebi MUST söylenir.

#### Scenario: Sınır içindeki uzun dil notu kabul ediliyor

- **WHEN** serbest halka sınırını aşan ama dil notu sınırının altında kalan bir
  cevap yapıştırılır
- **THEN** dil notu kaydedilir

#### Scenario: Sınırı aşan dil notu reddediliyor

- **WHEN** dil notu sınırını aşan bir cevap yapıştırılır
- **THEN** istek reddedilir ve kullanıcıya metnin çok uzun olduğu söylenir

### Requirement: Kullanıcı kayıtları gruplayabilir

Kullanıcı bir **başlık** açıp kayıtları o başlığın altında MUST toplayabilir. Bir
kayıt en fazla bir grupta MUST bulunur. Hiçbir gruba konmamış kayıtlar gruplardan
sonra, düz liste olarak MUST durur.

#### Scenario: Kayıtlar gruba toplanıyor

- **WHEN** kullanıcı "Gramer" başlıklı bir grup açar ve iki kaydı altına alır
- **THEN** o iki kayıt başlığın altında birlikte görünür
- **AND** kalan kayıtlar gruplardan sonra düz liste olarak görünür

#### Scenario: Grup başlığı değiştirilebiliyor

- **WHEN** kullanıcı bir grubun başlığını değiştirir
- **THEN** yeni başlık görünür ve grubun kayıtları değişmez

#### Scenario: Grup kaldırılınca kayıtlar duruyor

- **WHEN** kullanıcı bir grubu kaldırır
- **THEN** grubun kayıtları gruplanmamış listeye döner ve hiçbiri silinmez

### Requirement: Gruplar sıralanır, grup içi kronolojik kalır

Grupların sırası kullanıcı tarafından MUST değiştirilebilir. Bir grubun içindeki
kayıtlar geldikleri kronolojik sırada MUST kalır ve grup içinde MUST sıralanmaz.

#### Scenario: Grup sırası değiştiriliyor

- **WHEN** kullanıcı ikinci grubu birincinin üstüne taşır
- **THEN** gruplar yeni sırada görünür

#### Scenario: Grup içinde sıralama sunulmuyor

- **WHEN** kullanıcı bir grubun içindeki iki kaydın yerini değiştirmek ister
- **THEN** böyle bir yol sunulmaz

### Requirement: Gruplama tazelemede soru metnine göre korunur

Gruplama, kayıtların **soru metinlerine** bağlanarak MUST saklanır. Dil notu
yeniden yapıştırıldığında soru metni eşleşen kayıtlar gruplarında MUST kalır;
eşleşmeyenler gruplanmamış listeye MUST düşer ve yanlış grupta MUST görünmez.

#### Scenario: Tazeleme gruplamayı koruyor

- **WHEN** iki gruba ayrılmış bir dil notu, iki yeni kayıt eklenmiş hâliyle
  yeniden yapıştırılır
- **THEN** eski kayıtlar gruplarında kalır
- **AND** iki yeni kayıt gruplanmamış listede görünür

#### Scenario: Eşleşmeyen kayıt gruptan düşüyor

- **WHEN** tazelenen dil notunda bir grubun kaydının soru metni artık yoktur
- **THEN** o grup kalan kayıtlarıyla durur
- **AND** eksik kaydın yerine başka bir kayıt gruba alınmaz

### Requirement: Dil notuna ad verilebilir

Kullanıcı dil notuna bir **ad** MUST verebilir. Ad, dil notu parçasının başlığında
MUST görünür. Ad verilmemişse başlıkta şema ve kayıt sayısı MUST görünür.

Ad kullanıcının kendi verisidir: dil notu yeniden yapıştırıldığında MUST korunur
ve açıklama aramasında MUST bulunur.

#### Scenario: Ad başlıkta görünüyor

- **WHEN** kullanıcı dil notuna "cluster kalıbı" adını verir
- **THEN** parçanın başlığında o ad görünür

#### Scenario: Ad yokken şema ve sayı görünüyor

- **WHEN** dil notunun adı yoktur
- **THEN** başlıkta şema ve kaç soru sorulduğu görünür

#### Scenario: Tazeleme adı silmiyor

- **WHEN** adı verilmiş bir dil notu yeniden yapıştırılarak tazelenir
- **THEN** ad korunur

#### Scenario: Ad aranabiliyor

- **WHEN** kullanıcı verdiği adla açıklama kapsamında arama yapar
- **THEN** o dil notunun açıklaması sonuçta görünür
