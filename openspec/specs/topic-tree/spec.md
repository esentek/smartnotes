# topic-tree Specification

## Purpose

Kullanıcının konularını iç içe bir konu ağacında düzenlemesi: konu başlığı açma,
yeniden adlandırma, taşıma, silme koşulu ve bir konu başlığı seçildiğinde onun alt
ağacının birlikte ele alınması. Notlar bu ağaca bağlanır, dolayısıyla ağaç
notların yaşadığı yerdir.

## Requirements

### Requirement: Konu başlığı oluşturma

Sistem, oturum sahibinin ad ve üst başlık vererek konu başlığı oluşturmasına MUST izin
verir. Üst başlık verilmezse kayıt kök konu başlığı MUST olur.

Bir kullanıcının açabileceği toplam konu başlığı sayısı bu sürümde MUST sınırlanmaz.

#### Scenario: Kök konu başlığı açma

- **WHEN** kullanıcı üst başlık vermeden "Yazılım" adıyla konu başlığı oluşturur
- **THEN** konu başlığı oluşur
- **AND** ağacın kökünde görünür

#### Scenario: Alt başlık açma

- **WHEN** kullanıcı "Yazılım" konu başlığını üst başlık seçerek "Mimari" oluşturur
- **THEN** konu başlığı oluşur
- **AND** "Yazılım"ın altında görünür

#### Scenario: Var olmayan üst başlık reddedilir

- **WHEN** kullanıcı var olmayan bir üst başlık kimliği verir
- **THEN** istek reddedilir
- **AND** konu başlığı oluşmaz

### Requirement: Konu başlığı adı biçimi

Ad zorunludur; baştaki ve sondaki boşluklar MUST kırpılır ve kırpıldıktan sonra
boş kalan ad MUST reddedilir. Ortadaki boşluklara MUST dokunulmaz.

Ad kırpıldıktan sonra en fazla **100 karakter** MUST olur. Sayım karakter
üzerinden MUST yapılır, bayt üzerinden değil: Türkçe harfler birden fazla bayt
tutuyor ve bayt sayımı Türkçe adlar için sınırı sessizce daraltırdı.

Aynı kurallar yeniden adlandırmada da MUST geçerlidir.

#### Scenario: Baştaki ve sondaki boşluk kırpılır

- **WHEN** kullanıcı adı başında ve sonunda boşlukla girer
- **THEN** konu başlığı kırpılmış adla oluşur

#### Scenario: Ortadaki boşluk korunur

- **WHEN** kullanıcı "Clean Architecture" adını verir
- **THEN** konu başlığı bu adla oluşur

#### Scenario: Boş ad reddedilir

- **WHEN** kullanıcı yalnız boşluktan oluşan bir ad ile konu başlığı oluşturmak ister
- **THEN** istek reddedilir
- **AND** konu başlığı oluşmaz

#### Scenario: Yüz karakterlik ad kabul edilir

- **WHEN** kullanıcı tam yüz karakterlik bir ad ile konu başlığı oluşturur
- **THEN** konu başlığı oluşur

#### Scenario: Yüz karakterden uzun ad reddedilir

- **WHEN** kullanıcı yüz bir karakterlik bir ad ile konu başlığı oluşturmak ister
- **THEN** istek reddedilir
- **AND** konu başlığı oluşmaz

#### Scenario: Türkçe harfler sınırı daraltmaz

- **WHEN** kullanıcı tamamı Türkçe harflerden oluşan yüz karakterlik bir ad
  verir
- **THEN** konu başlığı oluşur

### Requirement: Aynı üst başlık altında ad tekildir

Sistem, aynı üst başlık altında aynı adın ikinci kez kullanılmasını MUST
reddeder. Karşılaştırma büyük-küçük harf ayrımı yapmadan MUST yapılır.

Farklı üst başlıklar altında aynı ad MUST kabul edilir.

#### Scenario: Aynı üst altında aynı ad reddedilir

- **WHEN** "Yazılım" altında zaten "Mimari" varken kullanıcı aynı üst altında
  yine "Mimari" oluşturmak ister
- **THEN** istek reddedilir
- **AND** kullanıcı adın o konu başlığında zaten kullanıldığını görür

#### Scenario: Büyük-küçük harf farkı yeni ad saymaz

- **WHEN** "Yazılım" altında "Mimari" varken kullanıcı "MİMARİ" oluşturmak ister
- **THEN** istek reddedilir

#### Scenario: Farklı üst altında aynı ad kabul edilir

- **WHEN** "Yazılım" altında "Mimari" varken kullanıcı "Spor" altında da
  "Mimari" oluşturur
- **THEN** konu başlığı oluşur

#### Scenario: Yeniden adlandırma da tekilliğe uyar

- **WHEN** kullanıcı bir konu başlığını, aynı üst altındaki başka bir konu başlığının adıyla
  yeniden adlandırmak ister
- **THEN** istek reddedilir
- **AND** konu başlığının adı değişmez

### Requirement: Derinlik en fazla yirmi seviyedir

Sistem, konu ağacının yirmi seviyeden derin olmasını MUST engeller. Kök konu başlığı
birinci seviyedir.

Sınır hem oluşturmada hem taşımada MUST uygulanır: taşınan konu başlığının **en derin
torunu** da sınırın içinde kalmak zorundadır.

#### Scenario: Yirminci seviye kabul edilir

- **WHEN** kullanıcı on dokuzuncu seviyedeki bir konu başlığının altında yeni konu başlığı açar
- **THEN** konu başlığı oluşur

#### Scenario: Yirmi birinci seviye reddedilir

- **WHEN** kullanıcı yirminci seviyedeki bir konu başlığının altında yeni konu başlığı açmak
  ister
- **THEN** istek reddedilir
- **AND** kullanıcı derinlik sınırına ulaştığını görür

#### Scenario: Alt ağacı sınırı aşıracak taşıma reddedilir

- **WHEN** kullanıcı üç seviye derinliğinde bir alt ağacı, on dokuzuncu
  seviyedeki bir konu başlığının altına taşımak ister
- **THEN** istek reddedilir
- **AND** hiçbir konu başlığı yer değiştirmez

### Requirement: Yeniden adlandırma

Sistem, oturum sahibinin bir konu başlığını yeniden adlandırmasına MUST izin verir.
Yeniden adlandırma konu başlığının yerini MUST değiştirmez ve altındaki hiçbir kayda
MUST dokunmaz.

#### Scenario: Ad değişir, yer değişmez

- **WHEN** kullanıcı "Mimari" konu başlığını "Yazılım Mimarisi" olarak yeniden
  adlandırır
- **THEN** konu başlığının adı değişir
- **AND** aynı üst başlığın altında kalır
- **AND** alt başlıklarını yerinde kalır

### Requirement: Taşıma

Sistem, oturum sahibinin bir konu başlığını başka bir konu başlığının altına ya da köke
taşımasına MUST izin verir. Taşınan konu başlığının bütün alt ağacı onunla birlikte MUST
taşınır.

Bir konu başlığı kendisinin ya da kendi alt ağacındaki bir konu başlığının altına MUST
taşınamaz.

#### Scenario: Alt ağaç birlikte taşınır

- **WHEN** kullanıcı altında "DDD" bulunan "Mimari" konu başlığını "Go"nun altına
  taşır
- **THEN** "Mimari" artık "Go"nun altında görünür
- **AND** "DDD" hâlâ "Mimari"nin altındadır
- **AND** "Mimari" eski yerinde görünmez

#### Scenario: Köke taşıma

- **WHEN** kullanıcı bir alt başlığı üst başlık vermeden taşır
- **THEN** konu başlığı kök konu başlığı olur

#### Scenario: Konu başlığı kendi altına taşınamaz

- **WHEN** kullanıcı bir konu başlığını kendi altına taşımak ister
- **THEN** istek reddedilir
- **AND** hiçbir konu başlığı yer değiştirmez

#### Scenario: Konu başlığı kendi torununun altına taşınamaz

- **WHEN** kullanıcı "Mimari"yi, kendi altındaki "DDD"nin altına taşımak ister
- **THEN** istek reddedilir
- **AND** hiçbir konu başlığı yer değiştirmez

#### Scenario: Taşıma alt ağacın okunabilirliğini bozmaz

- **WHEN** bir konu başlığı taşındıktan sonra yeni üst başlığı için alt ağaç sorulur
- **THEN** taşınan konu başlığı ve bütün torunları sonuçta yer alır

### Requirement: Konu başlığı yalnızca içi boşken silinir

Sistem, altında alt başlık ya da not bulunan bir konu başlığının silinmesini MUST
reddeder. Silme ancak içi boşken MUST kabul edilir.

Zincirleme silme MUST yoktur: bir konu başlığını silmek altındaki hiçbir kaydı MUST
silmez.

#### Scenario: Alt başlığı olan konu başlığı silinmez

- **WHEN** kullanıcı altında alt başlık bulunan bir konu başlığını silmek ister
- **THEN** silme gerçekleşmez
- **AND** kullanıcı önce içini boşaltması gerektiğini görür

#### Scenario: Notu olan konu başlığı silinmez

- **WHEN** kullanıcı altında not bulunan bir konu başlığını silmek ister
- **THEN** silme gerçekleşmez
- **AND** kullanıcı önce içini boşaltması gerektiğini görür

#### Scenario: Boş konu başlığı silinir

- **WHEN** kullanıcı altında ne alt başlık ne not bulunan bir konu başlığını siler
- **THEN** konu başlığı ağaçtan kalkar

### Requirement: Alt ağaç birlikte okunur

Sistem, bir konu başlığı verildiğinde o konu başlığının **ve bütün alt başlıklarının** birlikte
sorulmasına MUST izin verir. Sonuç, seçilen konu başlığının kendisini de MUST içerir.

Derinlik sonucu MUST etkilemez: üç seviye aşağıdaki bir torun da sonuçta yer
alır.

#### Scenario: Seçilen konu başlığı ve bütün torunları döner

- **WHEN** "Yazılım" altında "Mimari", "Mimari" altında "DDD" varken kullanıcı
  "Yazılım" için alt ağaç sorar
- **THEN** sonuç "Yazılım", "Mimari" ve "DDD" içerir

#### Scenario: Kardeş dalları sonuca girmez

- **WHEN** kullanıcı "Mimari" için alt ağaç sorar
- **THEN** sonuç "Mimari" ve altındakileri içerir
- **AND** "Yazılım"ın diğer alt başlığı "Go" sonuçta yer almaz

#### Scenario: Uç konu başlığının alt ağacı kendisidir

- **WHEN** kullanıcı altında hiçbir konu başlığı olmayan bir konu başlığı için alt ağaç sorar
- **THEN** sonuç yalnız o konu başlığını içerir

### Requirement: Ağacın tamamı tek istekte okunur

Sistem, oturum sahibinin bütün konu başlıklarını tek istekte MUST döner. Yanıt her
konu başlığının üst başlığıni MUST taşır, böylece istemci ağacı kurabilir.

İstemci ağacı çizmek için konu başlığı başına ayrı istek MUST yapmaz.

#### Scenario: Bütün konu başlıkları tek yanıtta gelir

- **WHEN** kullanıcı konu ağacını sorar
- **THEN** kendisine ait bütün konu başlıkları tek yanıtta döner
- **AND** her kayıt üst başlığıni bildirir

#### Scenario: Hiç konu başlığı yoksa boş liste döner

- **WHEN** hiç konu başlığını olmayan bir kullanıcı ağacı sorar
- **THEN** boş liste döner
- **AND** istek hata vermez

### Requirement: Konu başlıkları hesaba özeldir

Hiçbir konu başlığı işlemi yalnız konu başlığı kimliğiyle MUST çalışmaz; her işlem oturum
sahibinin kimliğiyle birlikte MUST çalışır.

Başka bir hesabın konu başlığını okunamaz, adlandırılamaz, taşınamaz ve silinemez; bu
istekler kaydın var olmadığı gibi MUST karşılanır.

#### Scenario: Başka hesabın konu başlığını okunamaz

- **WHEN** kullanıcı başka bir hesaba ait bir konu başlığının kimliğiyle alt ağaç sorar
- **THEN** istek "bulunamadı" ile reddedilir

#### Scenario: Başka hesabın konu başlığını silinemez

- **WHEN** kullanıcı başka bir hesaba ait bir konu başlığını silmek ister
- **THEN** istek "bulunamadı" ile reddedilir
- **AND** o konu başlığı yerinde kalır

#### Scenario: Başka hesabın konu başlığını üst başlık seçilemez

- **WHEN** kullanıcı başka bir hesaba ait bir konu başlığını üst başlık vererek konu başlığı
  oluşturmak ister
- **THEN** istek reddedilir
- **AND** konu başlığı oluşmaz

#### Scenario: Ağaç yalnız kendi konu başlıklarını içerir

- **WHEN** iki hesabın da konu başlıklarını varken biri ağacı sorar
- **THEN** yanıt yalnız kendi konu başlıklarını içerir

### Requirement: Dört sabit okuma statüsü

Sistem dört okuma statüsü MUST tanır ve bu liste sabittir: Tekrar Okunacaklar,
Okunacaklar, Okunanlar, Okunmayacaklar.

Kullanıcı bu statüleri MUST ekleyemez, silemez ve yeniden adlandıramaz.

#### Scenario: Dört statü sorulabilir

- **WHEN** istemci okuma statülerini sorar
- **THEN** dört statü sabit sırayla döner

#### Scenario: Statü listesi değiştirilemez

- **WHEN** istemci statü ekleme, silme ya da yeniden adlandırma isteği gönderir
- **THEN** böyle bir uç yoktur ve istek reddedilir

### Requirement: İstemcide konu ağacı görünümü

İstemci, oturum sahibinin konu başlıklarını iç içe bir ağaç olarak MUST
gösterir. Alt başlığı olan bir başlık MUST açılıp kapanabilir.

Başlık adına tıklamak başlığı hem MUST seçer hem de MUST açıp kapatır.
Açma işi yalnız yanındaki oka MUST bağlı değildir.

#### Scenario: İç içe ağaç çizilir

- **WHEN** kullanıcının iç içe konu başlıkları varken defter açılır
- **THEN** konu başlıkları iç içe görünür
- **AND** alt başlığı olan başlıklar açılıp kapanabilir

#### Scenario: Ada tıklamak kapalı başlığı açar

- **WHEN** kullanıcı kapalı bir başlığın adına tıklar
- **THEN** başlık açılır
- **AND** başlık seçilir

#### Scenario: Ada tıklamak açık başlığı kapatır

- **WHEN** kullanıcı açık bir başlığın adına tıklar
- **THEN** başlık kapanır

#### Scenario: Ok yalnız açıp kapatır

- **WHEN** kullanıcı başlığın yanındaki oka tıklar
- **THEN** başlık açılır ya da kapanır
- **AND** seçim değişmez

#### Scenario: Hiç konu başlığı yoksa yönlendirme yapılır

- **WHEN** hiç başlığı olmayan bir kullanıcı defteri açar
- **THEN** boş durum gösterilir
- **AND** kullanıcı başlık eklemeye yönlendirilir

### Requirement: Her başlığın altında bir Notlar düğümü vardır

Her konu başlığının altında, alt başlıklarından ÖNCE, "Notlar" adlı bir düğüm
MUST bulunur. Dört okuma statüsü bu düğümün altında MUST görünür; başlığın
kendi altında MUST görünmez.

Sebep: statüler ve alt başlıklar aynı seviyede durunca hangisinin konu
hangisinin içerik olduğu okunmuyor.

Statü adları sunucudan MUST gelir, istemcide sabit MUST yazılmaz.

#### Scenario: Notlar düğümü alt başlıklardan önce gelir

- **WHEN** kullanıcı alt başlığı olan bir başlığı açar
- **THEN** ilk satır "Notlar" düğümüdür
- **AND** alt başlıklar ondan sonra gelir

#### Scenario: Dört statü Notlar düğümünün altındadır

- **WHEN** kullanıcı "Notlar" düğümünü açar
- **THEN** dört okuma statüsü görünür
- **AND** başlığın kendi altında statü görünmez

#### Scenario: Notlar düğümü seçime bağlı değildir

- **WHEN** kullanıcı hiçbir başlık seçmeden bir başlığı açar
- **THEN** "Notlar" düğümü yine görünür

#### Scenario: Hiç statü gelmezse Notlar düğümü boş görünür

- **WHEN** statü ucu yanıt vermez
- **THEN** ağaç yine çizilir
- **AND** "Notlar" düğümünün altında boş etiketli satır gösterilmez

### Requirement: Notlar düğümü konu başlığı değildir

"Notlar" düğümü gerçek bir konu başlığı DEĞİLDİR: veritabanında karşılığı
yoktur. Yeniden adlandırma, taşıma, silme ve ekleme işlemleri bu düğümde
MUST sunulmaz.

Üst başlık seçicilerinde MUST görünmez.

Konu başlıklarından görsel olarak MUST ayrılır ve ne olduğunu açıklayan bir
bilgi ipucu MUST taşır.

#### Scenario: Notlar düğümünde işlem menüsü yok

- **WHEN** kullanıcı "Notlar" düğümünün satırına bakar
- **THEN** yeniden adlandırma, taşıma, silme ve ekleme düğmeleri bulunmaz

#### Scenario: Notlar düğümü üst başlık olarak seçilemez

- **WHEN** kullanıcı üst başlık seçicisini açar
- **THEN** seçenekler arasında "Notlar" bulunmaz

#### Scenario: Notlar düğümü kendini açıklar

- **WHEN** kullanıcı "Notlar" yanındaki bilgi işaretine bakar
- **THEN** bu düğümün o başlığa ait notları tuttuğu okunabilir

### Requirement: Kenar çubuğunun genişliği değiştirilebilir

Kullanıcı kenar çubuğunun sağ kenarını sürükleyerek genişliğini MUST
değiştirebilir. Genişlik alt ve üst sınır arasında MUST kalır.

Seçilen genişlik sayfa yenilendiğinde MUST korunur.

Sebep: konu adları uzun olabiliyor ve girinti her seviyede yer yiyor; sabit
genişlikte derin başlıkların adı okunamıyor.

#### Scenario: Sürükleyerek genişletilir

- **WHEN** kullanıcı kenarı sağa sürükler
- **THEN** kenar çubuğu genişler
- **AND** konu ağacı yeni genişliği kullanır

#### Scenario: Sınırların dışına çıkmaz

- **WHEN** kullanıcı kenarı çok sola ya da çok sağa sürükler
- **THEN** genişlik alt ya da üst sınırda durur

#### Scenario: Genişlik yenilemeden sonra korunur

- **WHEN** kullanıcı genişliği değiştirip sayfayı yeniler
- **THEN** kenar çubuğu aynı genişlikte açılır

### Requirement: Ağaç satırı okunabilir boyuttadır

Konu başlığı adı gövde metni boyutunda MUST gösterilir; ağaç satırları yardımcı metin
boyutunda MUST yazılmaz.

Satır işlem düğmeleri de aynı ölçekte MUST büyür: dokunma hedefi simgenin
kendisinden MUST büyüktür.

#### Scenario: Ad yardımcı metin boyutunda değildir

- **WHEN** ağaç çizilir
- **THEN** konu başlığı adı gövde metni boyutundadır

#### Scenario: İşlem düğmesinin dokunma hedefi simgeden büyüktür

- **WHEN** ağaç çizilir
- **THEN** her satırın ekleme ve işlem düğmesi simgeden geniş bir alana tıklanır

### Requirement: Satır işlem düğmeleri adın yerini almaz

Satır işlem düğmeleri satırın yatay yerinden pay MUST almaz: ad satırın
tamamını kullanır, düğmeler satırın sağ kenarında adın üstünde durur.

Düğmeler imleç satırın üzerindeyken, satır içinde klavye odağı varken ve satır
seçili olduğunda MUST görünür. İmleci olmayan cihazda her satırda MUST görünür.

Sebep: kenar çubuğu dardır ve girinti her seviyede yer yer. Düğmeler sürekli
yer tutarsa derin konu başlıklarının adı okunamaz hâle gelir.

#### Scenario: Düğmeler adın genişliğini daraltmaz

- **WHEN** derin bir konu başlığı çizilir
- **THEN** ad satırın sağ kenarına kadar uzanabilir

#### Scenario: Seçili satırın düğmeleri imleç olmadan görünür

- **WHEN** kullanıcı bir konu başlığını seçer
- **THEN** o satırın ekleme ve işlem düğmeleri görünür

#### Scenario: Klavyeyle gezen kullanıcı düğmelere ulaşır

- **WHEN** kullanıcı klavyeyle satır içindeki düğmeye odaklanır
- **THEN** düğme görünür hâle gelir

### Requirement: Ekleme iki yerden başlar

İstemci ekleme işini iki yerden MUST başlatır: kenar çubuğunun üstündeki düğme
ve her ağaç satırındaki ekleme düğmesi. İkisi de "Konu başlığı Ekle" ve "Not Ekle"
seçeneklerini MUST sunar.

Satırdan başlayan ekleme o satırın konu başlığını üst başlık olarak MUST alır.
Üstteki düğmeden başlayan eklemenin üst başlığı yoktur.

#### Scenario: Üstteki düğme iki seçenek sunar

- **WHEN** kullanıcı kenar çubuğunun üstündeki ekleme düğmesine basar
- **THEN** "Konu başlığı Ekle" ve "Not Ekle" seçenekleri görünür

#### Scenario: Satırdaki düğme iki seçenek sunar

- **WHEN** kullanıcı bir konu başlığının ekleme düğmesine basar
- **THEN** "Konu başlığı Ekle" ve "Not Ekle" seçenekleri görünür

#### Scenario: Satırdan başlayan ekleme o konu başlığını üst alır

- **WHEN** kullanıcı bir konu başlığının ekleme düğmesinden "Konu başlığı Ekle"yi seçer
- **THEN** yeni konu başlığı o konu başlığının altına eklenir

### Requirement: İstemcide konu başlığı ekleme penceresi

İstemci konu başlığı eklemek için adı MUST sorar.

Üst başlık bağlamdan geliyorsa üst başlık MUST sorulmaz; hangi konu başlığının altına
eklendiği yazılı olarak MUST gösterilir.

Üst başlık bağlamdan gelmiyorsa üst başlık MUST seçtirilir ve seçenekler kökü de
MUST içerir.

Bu pencerede not MUST oluşturulmaz.

#### Scenario: Satırdan açılan pencere üst başlık sormaz

- **WHEN** kullanıcı bir konu başlığının ekleme düğmesinden konu başlığı eklemeyi açar
- **THEN** pencere yalnız ad sorar
- **AND** hangi konu başlığının altına eklendiği yazılı görünür

#### Scenario: Üstten açılan pencere üst başlık sorar

- **WHEN** kullanıcı kenar çubuğunun üstündeki düğmeden konu başlığı eklemeyi açar
- **THEN** ad ve üst başlık sorulur
- **AND** üst başlık seçenekleri arasında kök yer alır
- **AND** pencerede not alanı bulunmaz

#### Scenario: Eklenen konu başlığı ağaçta görünür

- **WHEN** kullanıcı pencereyi doldurup kaydeder
- **THEN** yeni konu başlığı ağaçta doğru yerde görünür
- **AND** sayfa yeniden yüklenmeden görünür

#### Scenario: Sunucu reddi kullanıcıya gösterilir

- **WHEN** kullanıcı aynı üst altında var olan bir adı girip kaydeder
- **THEN** sunucunun reddi pencerede okunabilir biçimde gösterilir
- **AND** pencere kapanmaz

### Requirement: Üst başlık seçici ağaç biçimindedir

Üst başlık seçtirilen her yerde seçenekler iç içe ağaç olarak MUST gösterilir.
Konu başlığının kökten itibaren yolu tek satırda ayraçla MUST yazılmaz.

Taşıma seçicisinde taşınan konu başlığı ve bütün torunları MUST bulunmaz.

Sebep: "Yazılım / Mimari / DDD" biçimi her satırda ataları tekrar eder,
satırlar uzar ve göz aynı adı birden çok yerde arar. Girinti aynı bilgiyi
tekrarsız verir.

#### Scenario: Seçenekler iç içe çizilir

- **WHEN** üst başlık seçicisi açılır
- **THEN** konu başlıkları iç içe girintili görünür
- **AND** bir konu başlığının yolu satırda ayraçla tekrarlanmaz

#### Scenario: Taşımada taşınan dal seçicide yok

- **WHEN** kullanıcı bir konu başlığını taşımak için seçiciyi açar
- **THEN** taşınan konu başlığı seçeneklerde bulunmaz
- **AND** onun torunları da bulunmaz

### Requirement: İstemcide konu başlığı silme onayı

Silme onayı uygulama içi bir pencerede MUST sorulur; tarayıcının kendi onay
kutusu MUST kullanılmaz.

Pencere silinecek konu başlığının adını ve işlemin geri alınamaz olduğunu MUST söyler.

#### Scenario: Silme onay ister

- **WHEN** kullanıcı bir konu başlığını silmek ister
- **THEN** uygulama içi onay penceresi açılır
- **AND** pencerede konu başlığının adı ve işlemin geri alınamadığı yazar

#### Scenario: Vazgeçilirse silinmez

- **WHEN** kullanıcı onay penceresinde vazgeçer
- **THEN** pencere kapanır
- **AND** silme isteği gönderilmez

### Requirement: İstemcide dolu konu başlığı reddi

Sunucunun reddi AYNI pencerede MUST gösterilir ve pencere MUST kapanmaz.
Reddin ardından silme düğmesi MUST kalkar: aynı işlemi tekrar denemek aynı
sonucu verir.

Red, ne yapılması gerektiğini MUST söyler: önce içindekilerin taşınması ya da
silinmesi.

#### Scenario: Dolu konu başlığı reddi açıklanır

- **WHEN** kullanıcı dolu bir konu başlığını silmeyi onaylar
- **THEN** konu başlığı silinmez
- **AND** red aynı pencerede okunabilir biçimde görünür
- **AND** önce içini boşaltması gerektiği yazar

#### Scenario: Reddin ardından silme düğmesi kalkar

- **WHEN** sunucu silmeyi reddeder
- **THEN** pencerede silme düğmesi bulunmaz
- **AND** pencere kapatılabilir

### Requirement: Statü satırları not sayısını gösterir ve tıklanabilir

Notlar düğümünün altındaki her statü satırı, o başlıktaki o statüye ait not
sayısını MUST gösterir.

Satır MUST tıklanabilir: tıklanınca o statünün not listesi açılır. Notlar
ağacın içinde MUST listelenmez.

Sebep: kenar çubuğu dar ve girinti her seviyede yer yiyor; yirmi notlu bir
statü ağacı okunamaz hâle getirirdi.

#### Scenario: Statü satırı not sayısını gösterir

- **WHEN** bir başlığın Okunacaklar statüsünde üç not varken ağaç çizilir
- **THEN** o statü satırının yanında üç sayısı görünür

#### Scenario: Notu olmayan statü sıfır gösterir

- **WHEN** bir statüde hiç not yokken ağaç çizilir
- **THEN** o satır sıfır gösterir
- **AND** satır yine tıklanabilir

#### Scenario: Statüye tıklamak listeyi açar

- **WHEN** kullanıcı bir statü satırına tıklar
- **THEN** o başlığın o statüdeki notları orta kolonda listelenir
- **AND** ağaçta not satırı belirmez

#### Scenario: Sayılar tek istekten gelir

- **WHEN** ağaç çizilir
- **THEN** bütün statü sayıları tek bir istekten okunur
- **AND** başlık başına ayrı istek gönderilmez

