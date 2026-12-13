# inline-annotations Specification

## Purpose

Gövdedeki bir metin parçasına bağlanan açıklama ipliği: işaretleme,
açılır görünüm ve halkaların eklenip değiştirilip silinmesi. Ürünün
çekirdeği — bir not uygulamasını bu ürün yapan yetenek.

## Requirements

### Requirement: Seçime açıklama bağlanması

Kullanıcı gövdede bir metin parçası seçip ona açıklama MUST bağlayabilir.
Açıklama ekleme yolu, seçim yapıldığında seçimin yanında çıkan araçtan
MUST geçer.

#### Scenario: Seçime açıklama ekleniyor

- **WHEN** kullanıcı gövdede bir metin parçası seçer ve açıklama ekler
- **THEN** o parça açıklamalı olarak işaretlenir
- **AND** parçaya bağlı boş bir iplik oluşur

#### Scenario: Seçim yoksa açıklama eklenemiyor

- **WHEN** gövdede seçili bir metin parçası yoktur
- **THEN** açıklama ekleme aracı sunulmaz

#### Scenario: Açıklama yalnız notun sahibine ait

- **WHEN** bir hesap başka bir hesaba ait notun açıklamasını okumaya ya
  da değiştirmeye çalışır
- **THEN** istek, kaydın var olup olmadığını ele vermeyen bir yanıtla
  reddedilir

### Requirement: Açıklamalı metnin işareti

Açıklamalı metin, vurgulu metinden MUST ayırt edilir. İşaret zemin MUST
boyamaz — zemin vurguya aittir; işaret metnin altına MUST çizilir. İşaretin yanına kutu, çerçeve ya da ikon konmaz.

#### Scenario: İşaret zemin boyamıyor

- **WHEN** bir metin parçası açıklamalıdır
- **THEN** parça metnin altına çizilen bir işaretle gösterilir
- **AND** parçanın zemini boyanmaz

#### Scenario: Vurgu ve açıklama aynı metinde birlikte durabiliyor

- **WHEN** bir metin parçası hem vurgulu hem açıklamalıdır
- **THEN** iki işaret birlikte görünür ve biri diğerini gizlemez

### Requirement: İpliğin açılıp kapanması

Açıklamalı parçaya tıklamak ipliği seçimin hemen altında, paragraf
akışının içinde MUST açar. Tekrar tıklamak ipliği MUST kapatır ve işaret
yerinde MUST kalır.

#### Scenario: İplik açılıyor

- **WHEN** kullanıcı açıklamalı bir parçaya tıklar
- **THEN** ipliğin halkaları o parçanın hemen altında görünür

#### Scenario: İplik kapanıyor ama işaret kalıyor

- **WHEN** açık bir iplik varken kullanıcı aynı parçaya tekrar tıklar
- **THEN** halkalar görünmez olur
- **AND** parçanın açıklama işareti yerinde kalır

### Requirement: Üst üste binen seçim reddedilir

İki açıklama aynı metni MUST paylaşmaz. Var olan bir açıklamayla kesişen
bir seçime açıklama MUST eklenemez ve kullanıcıya sebebi MUST söylenir.

#### Scenario: Kesişen seçimde ekleme sunulmuyor

- **WHEN** kullanıcının seçimi var olan bir açıklamanın metniyle kesişir
- **THEN** açıklama ekleme sunulmaz
- **AND** kesişme sebebi kullanıcıya yazıyla bildirilir

#### Scenario: Kesişmeyen seçim kabul ediliyor

- **WHEN** kullanıcı seçimini kesişme kalmayacak şekilde değiştirir
- **THEN** açıklama ekleme yeniden sunulur

#### Scenario: Sunucu da kesişmeyi reddediyor

- **WHEN** var olan bir açıklamayla kesişen bir açıklama kaydedilmek
  istenir
- **THEN** istek reddedilir

### Requirement: İplik halkalardan oluşur

Bir açıklama tek kutu değil, sıralı halkalardan oluşan bir ipliktir. Yeni halka
ipliğin sonuna MUST eklenir. Her halka tek tek MUST değiştirilir ve MUST silinir;
bir halkanın silinmesi diğerlerini MUST etkilemez.

İplik üç parça hâlinde MUST çizilir: **Etiketler**, **Açıklamalar**, **Dil notu**.
Parçaların sırası kullanıcı tarafından MUST değiştirilebilir ve verilen sıra MUST
saklanır. Halkaların sıra numaraları bu işlemden MUST etkilenmez.

#### Scenario: Halka sona ekleniyor

- **WHEN** kullanıcı iki halkası olan bir ipliğe yeni halka ekler
- **THEN** yeni halka ipliğin sonunda, var olan ikisinden sonra görünür

#### Scenario: Tek halka değiştiriliyor

- **WHEN** kullanıcı üç halkalı bir ipliğin ortadaki halkasını değiştirir
- **THEN** yalnız o halkanın içeriği değişir
- **AND** diğer iki halka olduğu gibi kalır

#### Scenario: Tek halka siliniyor

- **WHEN** kullanıcı üç halkalı bir ipliğin ortadaki halkasını siler
- **THEN** iplik iki halkayla kalır ve sırası korunur

#### Scenario: Son halka silinince açıklama duruyor

- **WHEN** kullanıcı bir ipliğin tek kalan halkasını siler
- **THEN** açıklama ve işareti yerinde kalır, iplik boş olur

#### Scenario: Parça sırası değiştiriliyor ve kalıyor

- **WHEN** kullanıcı Dil notu parçasını Açıklamalar parçasının üstüne taşır
- **THEN** iplik yeni sırada çizilir
- **AND** iplik kapanıp açıldığında sıra aynı kalır

#### Scenario: Sıra değiştirmek halka numarasını kaydırmıyor

- **WHEN** kullanıcı parçaların sırasını değiştirir
- **THEN** halkaların sıra numaraları değişmez

#### Scenario: Sıra kaydı yoksa varsayılan düzene düşülüyor

- **WHEN** bir ipliğin saklanmış parça sırası yoktur ya da tanınmayan bir parça
  adı taşır
- **THEN** iplik varsayılan düzende çizilir: Etiketler, Açıklamalar, Dil notu

### Requirement: Halka biçimli metin taşır

Halkanın içeriği türüne göre MUST değişir.

**Serbest halka** biçimli metin MUST barındırır: paragraf, kalın yazı, liste ve
link. İçeriği gövdeyle aynı biçim kümesinden MUST geçer ve sunucu tarafında aynı
kuralla MUST doğrulanır.

**Dil notu** biçimli metin değil, şemasının alanlarını MUST taşır. Alanları düz
metin taşır ve gövdenin biçim kümesinden geçmez; doğrulaması şemasına göre yapılır
(`skill-forms`).

#### Scenario: Halka biçimli metin kabul ediyor

- **WHEN** kullanıcı bir serbest halkaya kalın yazı, liste ve link içeren metin
  yazar
- **THEN** halka bu biçimleri koruyarak kaydedilir

#### Scenario: Tanınmayan biçim atılıyor

- **WHEN** bir serbest halkanın içeriğinde sunucunun tanımadığı bir düğüm ya da
  biçim gelir
- **THEN** o düğüm ya da biçim atılır ve metin içeriği korunur

#### Scenario: Dil notu şema alanlarını taşıyor

- **WHEN** bir dil notu kaydedilir
- **THEN** içeriği şemasının alanları olarak saklanır
- **AND** gövdenin biçim beyaz listesinden geçirilmez

#### Scenario: Tanınmayan halka türü reddediliyor

- **WHEN** serbest halka ve dil notu dışında bir türde halka kaydedilmek istenir
- **THEN** istek reddedilir

### Requirement: Açıklamalı metin silinmeden önce onay istenir

Açıklamalı bir metnin tamamının silinmesi ipliği de yok eder. Bu yüzden
silme işlemi, kullanıcıya kaç açıklamanın gideceği söylenmeden MUST
tamamlanmaz. Metnin bir kısmının silinmesi onay MUST gerektirmez.

#### Scenario: Tamamı silinirken onay isteniyor

- **WHEN** kullanıcı açıklamalı bir metnin işaretli son karakterini de
  silmeye çalışır
- **THEN** kaç açıklamanın silineceğini söyleyen bir onay istenir
- **AND** kullanıcı vazgeçerse metin ve açıklama olduğu gibi kalır

#### Scenario: Onaylanınca metin ve iplik birlikte gidiyor

- **WHEN** kullanıcı silme onayını verir
- **THEN** metin silinir ve o açıklamanın ipliği de silinir

#### Scenario: Kısmi silme onay istemiyor

- **WHEN** kullanıcı açıklamalı metnin yalnız bir kısmını siler
- **THEN** onay istenmez
- **AND** açıklama kalan metne bağlı olarak yaşamaya devam eder

#### Scenario: Çok açıklamalı bölgede tek onay

- **WHEN** kullanıcının sildiği bölge üç ayrı açıklamayı kapsar
- **THEN** üç açıklamanın silineceğini söyleyen TEK bir onay istenir

### Requirement: Açıklamalı metin kopyalanınca işaret düşer

Açıklamalı metin kopyalanıp yapıştırıldığında metin MUST gelir, açıklama
işareti MUST gelmez. Aynı açıklama kimliği belgede iki yerde MUST
bulunmaz.

#### Scenario: Başka nota yapıştırılıyor

- **WHEN** kullanıcı açıklamalı bir metni kopyalayıp başka bir nota
  yapıştırır
- **THEN** yapıştırılan metin açıklamasız gelir
- **AND** kaynak nottaki açıklama olduğu gibi kalır

#### Scenario: Aynı nota yapıştırılıyor

- **WHEN** kullanıcı açıklamalı bir metni kopyalayıp aynı notun başka
  bir yerine yapıştırır
- **THEN** yapıştırılan metin açıklamasız gelir

### Requirement: Çakışmada gövde doğru sayılır

Açıklama iki yerde yaşıyor: gövdedeki işaret ve notun kaydındaki iplik.
İkisi ayrı düştüğünde gövde doğru MUST sayılır. Kayıt sırasında gövdede
işareti olmayan iplik MUST atılır, ipliği olmayan işaret gövdeden MUST
silinir.

#### Scenario: İşareti olmayan iplik atılıyor

- **WHEN** kaydedilen gövdede bir açıklamanın işareti yoktur ama kayıtta
  ipliği vardır
- **THEN** o iplik kayıttan atılır

#### Scenario: İpliği olmayan işaret siliniyor

- **WHEN** kaydedilen gövdede karşılığı olmayan bir açıklama işareti
  vardır
- **THEN** o işaret gövdeden silinir ve metin içeriği korunur

### Requirement: Açıklama notla birlikte yaşar ve ölür

Açıklamalar, halkalar ve etiketler, açıklandıkları **gövdenin kaydının**
içinde MUST saklanır: notun gövdesindeki açıklamalar notun kaydında,
bölümün gövdesindeki açıklamalar o bölümün kaydında.

Not silindiğinde açıklamaları da MUST gider. Bölüm silindiğinde o bölümün
açıklamaları da MUST gider. Ayrı bir temizlik işlemi MUST gerekmez.

#### Scenario: Not silinince açıklamalar gidiyor

- **WHEN** açıklamalı bir not silinir
- **THEN** o notun açıklamaları ve halkaları da silinir

#### Scenario: Bölüm silinince açıklamaları gidiyor

- **WHEN** açıklamalı bir bölüm silinir
- **THEN** o bölümün açıklamaları ve halkaları da silinir
- **AND** notun kendi açıklamaları etkilenmez

#### Scenario: Not silinince bölümlerinin açıklamaları da gidiyor

- **WHEN** bölümlerinde açıklamalar olan bir not silinir
- **THEN** bölümlerin açıklamaları da erişilemez olur

#### Scenario: Not taşınınca açıklamalar taşınıyor

- **WHEN** açıklamalı bir not başka bir konu başlığına taşınır
- **THEN** açıklamaları ve halkaları notla birlikte gider

#### Scenario: Bölüm taşınınca açıklamaları taşınıyor

- **WHEN** açıklamalı bir bölüm notun içinde başka bir sıraya taşınır
- **THEN** açıklamaları ve halkaları bölümle birlikte gider

### Requirement: Açıklama kaldırılmadan önce ne gideceği sorulur

Kullanıcı bir açıklamayı, bağlı olduğu metni silmeden kaldırabilmelidir.
Kaldırmadan önce onay MUST istenir ve onay, kutudaki yazıların ve
etiketlerin sayısını MUST söyler. Kaldırma gerçekleşince işaret ve iplik
MUST gider, metin yerinde MUST kalır.

#### Scenario: Açıklama kaldırılıyor, metin kalıyor

- **WHEN** kullanıcı bir açıklamayı kaldırır ve onaylar
- **THEN** o parçanın açıklama işareti gider
- **AND** parçanın metni ve diğer biçimleri yerinde kalır
- **AND** ipliğin halkaları da gider

#### Scenario: Onay ne gideceğini sayıyor

- **WHEN** kullanıcı iki yazısı ve bir etiketi olan bir kutuyu kaldırmak
  ister
- **THEN** onay iki yazıyı ve bir etiketi birlikte sayar

#### Scenario: Yalnız etiketli kutuda onay etiketi söylüyor

- **WHEN** kullanıcı hiç yazısı olmayan, yalnız etiketli bir kutuyu
  kaldırmak ister
- **THEN** onay etiketlerin gideceğini söyler

#### Scenario: Etiketin başka notlarda kalacağı yazıyor

- **WHEN** etiketli bir kutunun kaldırma onayı açılır
- **THEN** aynı etiket adlarının başka notlardaki cümlelerde kalacağı
  yazılır

#### Scenario: Vazgeçilince hiçbir şey gitmiyor

- **WHEN** kullanıcı kaldırma onayından vazgeçer
- **THEN** açıklama, yazıları ve etiketleri yerinde kalır

#### Scenario: Komşu açıklamalar etkilenmiyor

- **WHEN** üç açıklaması olan bir notta biri kaldırılır
- **THEN** diğer ikisi ve iplikleri olduğu gibi kalır

### Requirement: İpliğin parçaları açılıp kapanır

Açıklamalar ve Dil notu parçaları açılıp MUST kapanır ve **kapalı** MUST gelir.
Kapalı parçanın başlığı kaç halka taşıdığını MUST yazar. Boş parça hiç MUST
çizilmez. Kullanıcı ipliği belli bir iş niyetiyle açtıysa o işin parçası açık MUST
gelir.

#### Scenario: Parçalar kapalı geliyor

- **WHEN** kullanıcı işarete tıklayarak iki serbest halkası ve bir dil notu olan
  bir ipliği açar
- **THEN** Açıklamalar ve Dil notu parçaları kapalı görünür
- **AND** her kapalı başlık kaç halka taşıdığını yazar

#### Scenario: Boş parça çizilmiyor

- **WHEN** bir açıklamanın dil notu yoktur
- **THEN** Dil notu parçası hiç görünmez

#### Scenario: Niyetle açılan parça açık geliyor

- **WHEN** kullanıcı açıklama ekleme niyetiyle ipliği açar
- **THEN** Açıklamalar parçası açık gelir
- **AND** Dil notu parçası kapalı kalır

#### Scenario: Parça açılıp kapanınca içerik kaybolmuyor

- **WHEN** kullanıcı bir parçayı kapatıp tekrar açar
- **THEN** parçanın halkaları içeriğiyle ve sırasıyla yerinde durur
