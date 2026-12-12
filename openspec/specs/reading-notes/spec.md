# reading-notes Specification

## Purpose

Notun kendisi: bir konu başlığının altında yaşayan kayıt. Adı, isteğe bağlı
kaynak linki, kullanıcının yapıştırdığı gövdesi ve dört okuma statüsünden biri
var. Konu ağacı notların yaşadığı yer; bu yetenek o yerde duran şeyi tanımlar.

Notun içeriğine bağlanan açıklamalar bu yeteneğe ait değildir.

## Requirements

### Requirement: Not oluşturma

Not bir konu başlığının altında MUST oluşturulur. Konu başlığı MUST zorunludur;
başlıksız not kabul MUST edilmez.

Var olmayan ya da başka bir hesaba ait bir başlık verilirse istek MUST
reddedilir.

Statü not açılırken MUST seçilebilir; dört sabit değerden biri MUST olur.
Statü verilmezse not **Okunacaklar** statüsüyle MUST başlar. Tanınmayan bir
statü verilirse istek MUST reddedilir.

Yeni notun gövdesi boş MUST başlar.

#### Scenario: Başlık altına not açılır

- **WHEN** kullanıcı kendi başlığının kimliğiyle not oluşturur
- **THEN** not o başlığın altında oluşur
- **AND** gövdesi boştur

#### Scenario: Statü seçilerek not açılır

- **WHEN** kullanıcı not açarken Okumadıklarım statüsünü seçer
- **THEN** not o statüde oluşur

#### Scenario: Statü verilmezse Okunacaklar olur

- **WHEN** kullanıcı statü vermeden not oluşturur
- **THEN** notun statüsü Okunacaklar olur

#### Scenario: Tanınmayan statüyle not açılamaz

- **WHEN** kullanıcı dört değerden biri olmayan bir statü verir
- **THEN** istek reddedilir

#### Scenario: Başlıksız not reddedilir

- **WHEN** kullanıcı başlık vermeden not oluşturmayı dener
- **THEN** istek reddedilir

#### Scenario: Var olmayan başlık reddedilir

- **WHEN** kullanıcı var olmayan bir başlık kimliği verir
- **THEN** istek reddedilir

#### Scenario: Başka hesabın başlığı altına not açılamaz

- **WHEN** kullanıcı başka bir hesabın başlık kimliğini verir
- **THEN** istek reddedilir
- **AND** o başlığın var olup olmadığı yanıttan anlaşılmaz

### Requirement: Not adı biçimi

Not adı boş MUST olamaz. Baştaki ve sondaki boşluk MUST kırpılır, ortadaki
boşluk MUST korunur.

Ad en fazla 200 karakter MUST olur. Sayım karakter üzerinden MUST yapılır,
bayt üzerinden MUST yapılmaz.

Aynı başlık altında aynı ad MUST serbesttir: not bir içeriktir, iki ayrı
makalenin adı aynı olabilir.

#### Scenario: Boş ad reddedilir

- **WHEN** kullanıcı yalnız boşluktan oluşan bir ad gönderir
- **THEN** istek reddedilir

#### Scenario: Baştaki ve sondaki boşluk kırpılır

- **WHEN** kullanıcı başında ve sonunda boşluk olan bir ad gönderir
- **THEN** ad kırpılmış hâliyle saklanır

#### Scenario: İki yüz karakterlik ad kabul edilir

- **WHEN** kullanıcı tam iki yüz karakterlik bir ad gönderir
- **THEN** not oluşur

#### Scenario: İki yüz karakterden uzun ad reddedilir

- **WHEN** kullanıcı iki yüz bir karakterlik bir ad gönderir
- **THEN** istek reddedilir
- **AND** sınırın ne olduğu kullanıcıya söylenir

#### Scenario: Türkçe harfler sınırı daraltmaz

- **WHEN** kullanıcı iki yüz Türkçe harften oluşan bir ad gönderir
- **THEN** not oluşur

#### Scenario: Aynı başlık altında aynı ad kabul edilir

- **WHEN** kullanıcı aynı başlık altında var olan bir adla ikinci not açar
- **THEN** ikinci not da oluşur

### Requirement: Gövde biçimi

Gövde **biçimli metin** MUST olarak saklanır. İzin verilen biçimler bir
beyaz listedir ve listede olmayan hiçbir biçim MUST saklanmaz.

Gövde boş MUST olabilir ve en fazla 100.000 karakter MUST olur. Sayım
gövdenin **metin içeriği** üzerinden MUST yapılır; biçim bilgisi sayıma
MUST girmez.

#### Scenario: Boş gövde kabul edilir

- **WHEN** kullanıcı gövdesi boş bir not kaydeder
- **THEN** not oluşur

#### Scenario: Sınırdaki gövde kabul edilir

- **WHEN** kullanıcı tam 100.000 karakterlik bir gövde gönderir
- **THEN** gövde saklanır

#### Scenario: Sınırı aşan gövde reddedilir

- **WHEN** kullanıcı 100.001 karakterlik bir gövde gönderir
- **THEN** istek reddedilir
- **AND** sınırın ne olduğu kullanıcıya söylenir

#### Scenario: Biçim bilgisi sayıma girmez

- **WHEN** kullanıcı metni sınıra yakın ama biçimi yoğun bir gövde
  gönderir
- **THEN** yalnız metin içeriğinin uzunluğu sayılır
- **AND** biçim bilgisinin büyüklüğü isteği reddetmez

### Requirement: Kaynak linki yalnız künyedir

Kaynak linki isteğe bağlı MUST'tur. Sunucu bu adrese istek MUST atmaz.

Yalnız `http` ve `https` şemaları kabul MUST edilir; başka şema taşıyan bir
adres MUST reddedilir.

Sebep: başka şema taşıyan bir adres not sayfasında tıklanabilir bağlantı olarak
çizilseydi, o nota bakan kişinin tarayıcısında kod çalışabilirdi.

#### Scenario: Kaynak linki olmadan not açılır

- **WHEN** kullanıcı kaynak linki vermeden not oluşturur
- **THEN** not oluşur

#### Scenario: http ve https kabul edilir

- **WHEN** kullanıcı `https` ile başlayan bir adres verir
- **THEN** adres saklanır

#### Scenario: Başka şema reddedilir

- **WHEN** kullanıcı `javascript:` ile başlayan bir adres verir
- **THEN** istek reddedilir

#### Scenario: Sunucu adrese gitmez

- **WHEN** kullanıcı bir kaynak linkiyle not oluşturur
- **THEN** sunucu o adrese hiçbir istek göndermez
- **AND** not adı yalnız kullanıcının yazdığıdır

### Requirement: Okuma statüsü değiştirilebilir

Notun statüsü dört sabit değerden biri MUST olur. Tanınmayan bir değer MUST
reddedilir.

#### Scenario: Statü değişir

- **WHEN** kullanıcı notun statüsünü Okunanlar yapar
- **THEN** not Okunanlar statüsünde görünür

#### Scenario: Tanınmayan statü reddedilir

- **WHEN** kullanıcı dört değerden biri olmayan bir statü gönderir
- **THEN** istek reddedilir

### Requirement: Not başka başlığa taşınır

Not başka bir konu başlığının altına MUST taşınabilir. Taşıma notun statüsünü
MUST değiştirmez.

Var olmayan ya da başka hesaba ait bir hedef MUST reddedilir.

#### Scenario: Not taşınır

- **WHEN** kullanıcı notu başka bir başlığın altına taşır
- **THEN** not yeni başlığın altında görünür
- **AND** eski başlığın altında görünmez

#### Scenario: Taşıma statüyü korur

- **WHEN** Okunacaklar statüsündeki bir not başka başlığa taşınır
- **THEN** yeni başlık altında da Okunacaklar statüsündedir

#### Scenario: Var olmayan hedef reddedilir

- **WHEN** kullanıcı var olmayan bir başlığa taşımayı dener
- **THEN** istek reddedilir

### Requirement: Not silinir

Not MUST silinebilir. Silinen not listelerden MUST kalkar.

#### Scenario: Not silinir

- **WHEN** kullanıcı bir notu siler
- **THEN** not artık listede görünmez
- **AND** o notu okumaya çalışmak bulunamadı yanıtı verir

### Requirement: Bir başlık altında not ve alt başlık birlikte bulunur

Bir konu başlığının altında aynı anda hem not hem alt başlık MUST bulunabilir.
Biri diğerini MUST engellemez.

#### Scenario: Notu olan başlığa alt başlık eklenir

- **WHEN** kullanıcı notu olan bir başlığın altına alt başlık ekler
- **THEN** alt başlık oluşur
- **AND** not yerinde kalır

#### Scenario: Alt başlığı olan başlığa not eklenir

- **WHEN** kullanıcı alt başlığı olan bir başlığın altına not ekler
- **THEN** not oluşur
- **AND** alt başlık yerinde kalır

### Requirement: Notlar bir başlık ve statü altında listelenir

Bir konu başlığının belirli bir statüsündeki notlar MUST listelenebilir.

Liste **en son güncellenen önce** MUST sıralanır.

Liste yalnız o başlığın doğrudan notlarını MUST içerir; alt başlıkların notları
MUST girmez.

#### Scenario: Başlık ve statüye göre liste döner

- **WHEN** kullanıcı bir başlığın Okunacaklar listesini sorar
- **THEN** yalnız o başlığın Okunacaklar notları döner

#### Scenario: En son güncellenen başta gelir

- **WHEN** kullanıcı bir notun gövdesini düzenler ve listeyi yeniden sorar
- **THEN** o not listenin başındadır

#### Scenario: Alt başlığın notları karışmaz

- **WHEN** bir başlığın ve alt başlığının notları varken liste sorulur
- **THEN** yalnız sorulan başlığın notları döner

#### Scenario: Hiç not yoksa boş liste döner

- **WHEN** kullanıcı not içermeyen bir başlık ve statü sorar
- **THEN** boş liste döner

### Requirement: Not sayıları tek istekte okunur

Kullanıcının notlarının başlık ve statü kırılımındaki sayısı tek bir istekte
MUST okunur. Başlık başına ayrı istek MUST gerekmez.

Sebep: ağaçtaki her statü satırı yanında sayı gösteriyor; her satır için ayrı
istek, yirmi başlıklı bir ağaçta seksen istek demek olurdu.

#### Scenario: Bütün sayılar tek yanıtta gelir

- **WHEN** kullanıcı not sayılarını sorar
- **THEN** her başlık ve statü çifti için sayı döner

#### Scenario: Hiç not yoksa boş sonuç döner

- **WHEN** hiç notu olmayan bir kullanıcı sayıları sorar
- **THEN** boş sonuç döner

### Requirement: Notlar hesaba özeldir

Hiçbir not sorgusu yalnız kimlikle MUST çalışmaz; her sorgu oturum sahibinin
kimliğiyle birlikte MUST çalışır.

Başka hesabın notu okunamaz, değiştirilemez ve silinemez. Reddin biçimi
**bulunamadı** MUST olur; yetkisiz MUST olmaz, çünkü yetkisiz yanıtı kaydın var
olduğunu söyler.

#### Scenario: Başka hesabın notu okunamaz

- **WHEN** kullanıcı başka bir hesabın not kimliğini okur
- **THEN** bulunamadı yanıtı döner

#### Scenario: Başka hesabın notu silinemez

- **WHEN** kullanıcı başka bir hesabın notunu silmeyi dener
- **THEN** bulunamadı yanıtı döner
- **AND** not silinmez

#### Scenario: Liste yalnız kendi notlarını içerir

- **WHEN** iki hesabın da notu varken kullanıcı listeyi sorar
- **THEN** yalnız kendi notları döner

### Requirement: İstemcide not ekleme penceresi

Not ekleme penceresi ad, kaynak linki ve üst başlığı MUST sorar. Üst başlık
bağlamdan geliyorsa MUST sorulmaz, yazılı MUST gösterilir.

Hiç konu başlığı yoksa kullanıcı başlık eklemeye MUST yönlendirilir.

Pencerede gövde MUST sorulmaz: gövde not sayfasında doldurulur.

#### Scenario: Pencere üç şey sorar

- **WHEN** kullanıcı üstteki düğmeden not eklemeyi açar
- **THEN** ad, kaynak linki ve üst başlık sorulur

#### Scenario: Başlıktan açılan pencere üst başlık sormaz

- **WHEN** kullanıcı bir başlığın ekleme menüsünden not eklemeyi seçer
- **THEN** pencere üst başlık sormaz
- **AND** hangi başlığın altına eklendiği yazılı görünür

#### Scenario: Hiç başlık yoksa yönlendirilir

- **WHEN** hiç başlığı olmayan bir kullanıcı not eklemeyi açar
- **THEN** önce başlık eklemesi gerektiği söylenir

#### Scenario: Sunucu reddi pencerede gösterilir

- **WHEN** sunucu isteği reddeder
- **THEN** red pencerede okunabilir biçimde görünür
- **AND** pencere kapanmaz

### Requirement: İstemcide not listesi

Bir statü seçilince o başlığın o statüdeki notları orta kolonda MUST
listelenir. Liste ağacın içinde MUST çizilmez.

Hangi başlık ve statünün açık olduğu listenin başında MUST yazar. Notlar
kendi başlığı altında MUST durur.

Her satır bir işaretle MUST başlar ve bu işaret MUST sıra numarası
değildir: sıra sunucudan geliyor ve son dokunulan nota göre değişiyor,
numara sabit bir sıra olduğunu söyleyip yanıltırdı.

#### Scenario: Statüye tıklayınca liste açılır

- **WHEN** kullanıcı ağaçta bir statüye tıklar
- **THEN** o başlığın o statüdeki notları orta kolonda listelenir
- **AND** hangi başlık ve statü olduğu yazar

#### Scenario: Boş liste açıklanır

- **WHEN** seçilen statüde hiç not yoksa
- **THEN** boş olduğu söylenir
- **AND** kullanıcı not eklemeye yönlendirilir

#### Scenario: Nota tıklayınca not sayfası açılır

- **WHEN** kullanıcı listedeki bir nota tıklar
- **THEN** o notun sayfası açılır

#### Scenario: Notlar kendi başlığı altında durur

- **WHEN** liste çizilir
- **THEN** statü adı ve konu başlığı yolu listenin üstünde yazar
- **AND** notlar ayrı bir başlık altında listelenir

#### Scenario: Satırlar numarasız işaretlenir

- **WHEN** liste çizilir
- **THEN** her satır bir işaretle başlar
- **AND** satırlarda sıra numarası görünmez

#### Scenario: Not ekleme bağlantısı liste doluyken de durur

- **WHEN** seçilen statüde en az bir not varken liste çizilir
- **THEN** o başlığa not eklemeye götüren bir bağlantı listede bulunur

### Requirement: İstemcide not sayfası

Not sayfası notun adını, kaynak linkini ve gövdesini MUST gösterir. Gövde
MUST düzenlenebilir ve biçimi MUST değiştirilebilir.

Statü değiştirme, başka başlığa taşıma ve silme bu sayfada MUST bulunur.

Silme onay MUST ister.

Gövde, sol konu ağacı ile sağ etiket rayının arasındaki alanın tamamını
MUST kaplar.

#### Scenario: Gövde düzenlenir

- **WHEN** kullanıcı gövdeyi değiştirir ve değişiklik kaydedilir
- **THEN** yeni gövde sayfada görünür

#### Scenario: Statü sayfadan değişir

- **WHEN** kullanıcı not sayfasından statüyü değiştirir
- **THEN** not yeni statünün listesinde görünür

#### Scenario: Taşıma ağaçtan seçtirir

- **WHEN** kullanıcı notu taşımak ister
- **THEN** hedef başlık iç içe ağaç olarak seçtirilir

#### Scenario: Silme onay ister

- **WHEN** kullanıcı notu silmek ister
- **THEN** onay sorulur
- **AND** vazgeçilirse not silinmez

#### Scenario: Gövde iki rayın arasını doldurur

- **WHEN** not sayfası açılır
- **THEN** gövde alanı konu ağacı ile etiket rayının arasındaki genişliği
  kullanır

### Requirement: Kaynak linki güvenli çizilir

İstemci kaynak linkini tıklanabilir bağlantı olarak MUST gösterir. Bağlantı
yeni sekmede MUST açılır ve açılan sayfa kaynak sayfaya MUST erişemez.

#### Scenario: Link yeni sekmede açılır

- **WHEN** kullanıcı kaynak linkine tıklar
- **THEN** adres yeni sekmede açılır
- **AND** açılan sayfa kendisini açan sayfaya erişemez

### Requirement: Satır tıklanabilir olduğunu dinlenme hâlinde gösterir

Not satırının kendi zemini, imleç üstünde olmasa da MUST dolu olur:
satırın tıklanabilir olduğu hiçbir şey yapmadan MUST anlaşılır.

İmleç satırın üstüne gelince zemin MUST değişmez; satırın çevresinde
çerçeve MUST çizilir. Açık olan notun satırı diğerlerinden MUST ayrılır.

#### Scenario: Zemin imleçten bağımsız durur

- **WHEN** liste çizilir ve imleç hiçbir satırın üstünde değildir
- **THEN** her satırın zemini sayfa zemininden ayrı görünür

#### Scenario: İmleç çerçeve çizdirir

- **WHEN** imleç bir satırın üstüne gelir
- **THEN** o satırın çevresinde çerçeve belirir
- **AND** satırın zemini değişmez

#### Scenario: Açık not işaretli durur

- **WHEN** bir notun sayfası açıkken liste çizilir
- **THEN** o notun satırı diğer satırlardan ayırt edilebilir
- **AND** bu ayrım imleç tepkisiyle karışmaz

### Requirement: Listede kaynak yalnızca alan adıyla yazar

Satırda kaynak linki tam adresiyle MUST yazılmaz; yalnızca alan adı MUST
görünür. Tam adres not sayfasında MUST kalır.

Sebep: tam adres satırın tamamını yiyor ve okunmuyor; aynı bilgi bir tık
ötede duruyor.

#### Scenario: Alan adı yazar

- **WHEN** kaynak linki olan bir not listelenir
- **THEN** satırda yalnızca adresin alan adı görünür
- **AND** adresin geri kalanı satırda görünmez

#### Scenario: Not sayfası tam adresi gösterir

- **WHEN** aynı notun sayfası açılır
- **THEN** kaynak linki tam adresiyle görünür

#### Scenario: Kaynağı olmayan not satırı bozmaz

- **WHEN** kaynak linki olmayan bir not listelenir
- **THEN** satır kaynak satırı olmadan çizilir
- **AND** boş bir alan adı yazılmaz

### Requirement: Liste ile not sayfası aynı hizada durur

Liste ve not sayfası orta kolonda MUST aynı hizada yerleşir. Biri
açılıp diğeri kapanırken içerik yatay olarak MUST kaymaz.

Sebep: ikisi aynı kutuyu paylaşıyor. Hizaları farklı olursa her not
açılışında sayfa yana zıplıyor.

#### Scenario: Nota geçiş içeriği kaydırmaz

- **WHEN** kullanıcı listeden bir nota geçer
- **THEN** içeriğin başladığı yatay hiza değişmez

#### Scenario: Nottan listeye dönüş içeriği kaydırmaz

- **WHEN** kullanıcı not sayfasından listeye döner
- **THEN** içeriğin başladığı yatay hiza değişmez

### Requirement: İçerik ve arayüz farklı yazı tipleriyle çizilir

Not adı ve not gövdesi **içerik** yazı tipiyle MUST çizilir. Ağaç,
düğmeler, etiketler ve pencereler **arayüz** yazı tipiyle MUST çizilir.

İki yığının kendisi sunum kararıdır ve `design.md` içinde durur; burada
garanti edilen şey ayrımın var olmasıdır.

Sebep: gövde yapıştırılmış bir makaledir ve uzun uzun okunur; arayüz
etiketi okunmaz, taranır. İkisi aynı yazı tipini paylaşınca uygulama
okuma yüzeyi değil form gibi duruyor.

#### Scenario: Gövde içerik yazı tipiyle çizilir

- **WHEN** gövdesi dolu bir notun sayfası açılır
- **THEN** gövde içerik yazı tipiyle çizilir

#### Scenario: Arayüz ayrı yazı tipini korur

- **WHEN** aynı ekranda ağaç ve düğmeler çizilir
- **THEN** onlar arayüz yazı tipiyle çizilir
- **AND** içerik yazı tipi onlara uygulanmaz

### Requirement: Kaynak linki değiştirilebilir

Notun kaynak linki açıldıktan sonra MUST değiştirilebilir. Boş değer MUST
kabul edilir: kaynak tamamen kaldırılabilir.

Şema listesi not açarkenki ile AYNI MUST olur: `http` ve `https` dışındaki
hiçbir şema kabul edilmez.

Değişiklik notun adına, gövdesine, statüsüne ve konu başlığına MUST
dokunmaz.

#### Scenario: Link değiştirilir

- **WHEN** kullanıcı bir notun kaynak linkini yeni bir adresle değiştirir
- **THEN** notun kaynak linki yeni adres olur
- **AND** adı, gövdesi, statüsü ve konu başlığı değişmez

#### Scenario: Link kaldırılır

- **WHEN** kullanıcı kaynak linkini boş bırakır
- **THEN** notun kaynak linki boşalır
- **AND** istek reddedilmez

#### Scenario: Yasak şema güncellerken de reddedilir

- **WHEN** kullanıcı `javascript:`, `data:`, `file:` ya da `ftp:` ile
  başlayan bir adres gönderir
- **THEN** istek reddedilir
- **AND** saklanan link değişmez

#### Scenario: Başka hesabın notunun linki değiştirilemez

- **WHEN** bir hesap başka bir hesabın notunun linkini değiştirmeye çalışır
- **THEN** not bulunamadı yanıtı döner
- **AND** o notun linki değişmez

### Requirement: Gövde doğrudan yazılır ve kendiliğinden kaydedilir

Not sayfası açıldığında gövde MUST yazılabilir durumda olur. Düzenlemeye
geçmek için bir adım MUST gerekmez ve kaydetmek için bir düğme MUST
bulunmaz.

Yazılan, yazma durduktan sonra ve odak gövdeden çıktığında MUST kaydedilir.
Kaydın durumu kullanıcıya MUST görünür.

Sebep: gövde yapıştırılmış bir makale ve üzerinde sürekli çalışılıyor.
Araya giren "düzenle" adımı her dokunuşta iki tık ekliyordu.

#### Scenario: Gövde tıklanınca yazılabilir

- **WHEN** bir notun sayfası açılır
- **THEN** gövde doğrudan yazılabilir
- **AND** düzenlemeye geçiren bir düğme bulunmaz

#### Scenario: Yazmak her tuşta istek göndermez

- **WHEN** kullanıcı gövdeye yazarken
- **THEN** her tuş için ayrı bir kayıt isteği gönderilmez

#### Scenario: Odak çıkınca kaydedilir

- **WHEN** kullanıcı gövdeye yazıp odağı başka bir yere taşır
- **THEN** yazdığı kaydedilir
- **AND** kaydedildiği kullanıcıya gösterilir

#### Scenario: Değişmemiş gövde gönderilmez

- **WHEN** kullanıcı gövdeye girip hiçbir şey değiştirmeden çıkar
- **THEN** kayıt isteği gönderilmez

#### Scenario: Boş gövde hata gibi gösterilmez

- **WHEN** gövdesi boş bir not açılır
- **THEN** yazmaya çağıran bir yer tutucu görünür
- **AND** boş olmak bir eksiklik olarak yazılmaz

### Requirement: Not işlemleri tek menüde toplanır

Notun işlemleri — statü değiştirme, yeniden adlandırma, linki düzenleme,
taşıma ve silme — tek bir menüde MUST bulunur. Menü notun **adının
solunda, aynı satırda** MUST durur.

Dört okuma statüsü menünün içinde MUST listelenir ve içinde bulunulan statü
MUST işaretli olur.

Menü dışına tıklanınca ve `Escape` ile MUST kapanır.

#### Scenario: Menü işlemleri taşır

- **WHEN** kullanıcı not sayfasındaki işlemler menüsünü açar
- **THEN** statü değiştirme, yeniden adlandırma, linki düzenleme, taşıma ve
  silme bulunur

#### Scenario: İçinde bulunulan statü işaretli

- **WHEN** menü açılır
- **THEN** notun şu anki statüsü işaretli görünür

#### Scenario: Menü Escape ile kapanır

- **WHEN** menü açıkken `Escape` tuşuna basılır
- **THEN** menü kapanır

#### Scenario: Statü menüden değişir

- **WHEN** kullanıcı menüden başka bir statü seçer
- **THEN** notun statüsü değişir
- **AND** menü kapanır

#### Scenario: Menü adın solunda durur

- **WHEN** not sayfası açılır
- **THEN** işlemler menüsü notun adıyla aynı satırda, adın solunda görünür

### Requirement: Kaynak linki ne olduğu yazılı olarak gösterilir

Not sayfasında kaynak linkinin önünde onun kaynak olduğunu söyleyen bir
etiket MUST bulunur. Çıplak bir adres satırı neye ait olduğunu MUST
söylemez.

#### Scenario: Kaynak etiketiyle gösterilir

- **WHEN** kaynak linki olan bir notun sayfası açılır
- **THEN** adresin önünde kaynak olduğunu söyleyen bir etiket görünür
- **AND** adres tam hâliyle görünür

### Requirement: Gövde kendi içinde kaymaz

Gövdenin yazı alanı içeriğe göre MUST büyür. Alanın kendi kaydırma
çubuğu MUST bulunmaz; uzun metinde **sayfa** MUST kayar.

Sebep: sabit yükseklikli bir alan uzun makalede kendi içinde kayıyor,
sayfa duruyor ve metin bir pencerenin içinde akıyor. Okunan şey sayfanın
kendisi olmalı.

#### Scenario: Uzun metin sayfayı kaydırır

- **WHEN** gövdeye alanın yüksekliğini aşan bir metin yapıştırılır
- **THEN** alan içeriğe göre büyür
- **AND** alanın kendi kaydırma çubuğu belirmez

#### Scenario: Satır silinince alan küçülür

- **WHEN** kullanıcı gövdeden satır siler
- **THEN** alanın yüksekliği de küçülür

### Requirement: Gövdenin biçimi seçimle değiştirilir

Kullanıcı gövdede bir parça seçip biçimini MUST değiştirebilir.
Değişiklik **seçilen parçaya** MUST uygulanır, gövdenin tamamına MUST
uygulanmaz.

Biçim araçları not sayfasının künyesinde, adın ve kaynağın sağında MUST
bulunur.

#### Scenario: Desteklenen biçimler bulunur

- **WHEN** biçim araçları çizilir
- **THEN** metin biçimleri bulunur: kalın, italik, altı çizili, üstü
  çizili
- **AND** renk araçları bulunur: yazı rengi ve vurgu rengi
- **AND** yazı tipi ve yazı boyutu seçicileri bulunur
- **AND** noktalı ve numaralı liste araçları bulunur
- **AND** bağlantı, biçimi temizle, geri al ve yinele bulunur

#### Scenario: Seçilen parça kalınlaşır

- **WHEN** kullanıcı gövdede bir parça seçip kalın aracını kullanır
- **THEN** yalnız o parça kalın görünür
- **AND** gövdenin geri kalanı değişmez

#### Scenario: Biçim kaydedilir ve geri okunur

- **WHEN** biçim değiştirilip kayıt tamamlanır ve sayfa yeniden açılır
- **THEN** biçim aynı parçada görünür

#### Scenario: Biçim aracı seçim yokken bir şey yapmaz

- **WHEN** hiçbir parça seçili değilken biçim aracı kullanılır
- **THEN** gövdenin görünümü değişmez

### Requirement: Sunucu gövdeyi beyaz listeye göre doğrular

Sunucu, gelen gövde belgesini tanıdığı düğüm ve biçim tiplerine göre MUST
doğrular. Tanımadığı tipler MUST atılır ve geri kalanı MUST saklanır.

Doğrulama **sunucuda** MUST yapılır; istemcinin gönderdiğine MUST
güvenilmez.

Sebep: belge ileride paylaşım yoluyla başka bir hesabın tarayıcısında
çizilecek. Kötü hazırlanmış bir belge o gün başkasına zarar verir.

#### Scenario: Tanınmayan tip atılır

- **WHEN** gövde belgesinde beyaz listede olmayan bir düğüm tipi gelir
- **THEN** o düğüm saklanmaz
- **AND** belgenin geri kalanı saklanır

#### Scenario: Bağlantı şeması sınırlı kalır

- **WHEN** gövdede `http` ya da `https` dışında şemalı bir bağlantı gelir
- **THEN** o bağlantı bağlantı olarak saklanmaz

#### Scenario: İstemcinin doğrulaması yeterli sayılmaz

- **WHEN** istemciyi atlayan bir istek doğrudan sunucuya gönderilir
- **THEN** aynı beyaz liste uygulanır

### Requirement: İstemcide etiket rayı

Not sayfasının sağında, künyeyi gövdeden ayıran çizginin **altında** bir
etiket rayı MUST bulunur. Rayın başlığı etiketleri temsil eden bir işaret
ve `Etiketler` sözcüğünü MUST taşır.

Ray sürüklenerek MUST genişletilip daraltılabilir ve genişliği o tarayıcıda
MUST hatırlanır.

Etiket **içeriği** bu yetenekte MUST yok: etiket açıklamaya takılıyor ve
`tag-index` yeteneğine ait.

#### Scenario: Ray başlığıyla görünür

- **WHEN** not sayfası açılır
- **THEN** sağda etiket rayı ve başlığı görünür
- **AND** ray künye çizgisinin altında başlar

#### Scenario: Ray genişliği hatırlanır

- **WHEN** kullanıcı rayı sürükleyip genişliğini değiştirir ve sayfayı
  yeniden açar
- **THEN** ray aynı genişlikte görünür

#### Scenario: Ray boş olduğunu söyler

- **WHEN** etiket verisi henüz yokken ray çizilir
- **THEN** rayda etiket listelenmez
- **AND** boş olmak hata olarak gösterilmez

### Requirement: Liste biçimleri gövdede saklanır

Noktalı ve numaralı listeler gövdenin **yapısına** MUST girer; görsel bir
işaretleme olarak MUST taklit edilmez.

Sunucunun beyaz listesi liste düğümlerini MUST tanır; tanımadığı bir
düğümü atması listenin tamamını MUST düşürmez.

#### Scenario: Liste yapı olarak saklanır

- **WHEN** kullanıcı seçili satırları noktalı listeye çevirir ve kayıt
  tamamlanır
- **THEN** sayfa yeniden açıldığında satırlar liste olarak görünür

#### Scenario: Numaralı liste sırasını koruyor

- **WHEN** numaralı liste kaydedilip geri okunur
- **THEN** satırların sırası değişmez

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

### Requirement: Not silme onayı notun içindekilerini sayar

Çöp kutusu yoktur: silinen not geri gelmez. Silme onayı bu yüzden notun
NE TAŞIDIĞINI MUST sayar — açıklama, yazı, resim, kaynak ve **bölüm** sayısı.

Sayım notun bütün sayfalarını MUST kapsar: birinci sayfanın gövdesini ve
bölümlerin gövdelerini birlikte MUST sayar.

Sayım, kullanıcının o an ekranda gördüğü gövdeyi MUST sayar.

#### Scenario: Döküm notun içindekilerini sayıyor

- **WHEN** kullanıcı iki açıklaması, üç yazısı, bir resmi ve iki kaynağı
  olan bir notu silmek ister
- **THEN** onay bu sayıların hepsini gösterir

#### Scenario: Döküm bölümleri de sayıyor

- **WHEN** kullanıcı üç bölümü olan bir notu silmek ister
- **THEN** onay kaç bölümün gideceğini yazar

#### Scenario: Bölümlerin içindekiler de sayılıyor

- **WHEN** silinecek notun bölümlerinde açıklamalar ve resimler vardır
- **THEN** onay onları da sayıma katar

#### Scenario: Boş notta döküm yok

- **WHEN** kullanıcı hiç açıklaması, resmi, kaynağı ve bölümü olmayan bir
  notu silmek ister
- **THEN** döküm gösterilmez
- **AND** işlemin geri alınamayacağı yine yazar

#### Scenario: Kaydedilmemiş gövde de sayılıyor

- **WHEN** kullanıcı nota resim yapıştırır ve kayıt gitmeden silme
  onayını açar
- **THEN** o resim de sayımda görünür

### Requirement: Silme onayı etiketleri adlarıyla yazar

Silme onayında etiketler sayıyla değil ADLARIYLA MUST yazılır ve aynı ad
bir kez MUST görünür. Etiketlerin yalnız bu nottan gideceği, aynı adların
başka notlardaki cümlelerde kalacağı MUST yazılır.

#### Scenario: Etiketler adlarıyla yazılıyor

- **WHEN** silinecek notun açıklamalarında etiketler vardır
- **THEN** onay etiketleri adlarıyla listeler

#### Scenario: Aynı ad bir kez görünüyor

- **WHEN** aynı etiket adı notun iki ayrı açıklamasında vardır
- **THEN** onayda bir kez görünür

#### Scenario: Etiketin başka notlarda kalacağı yazıyor

- **WHEN** etiketli bir notun silme onayı açılır
- **THEN** aynı etiket adlarının başka notlardaki cümlelerde kalacağı
  yazılır
