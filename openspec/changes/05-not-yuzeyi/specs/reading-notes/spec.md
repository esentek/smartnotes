# Spec Delta

## MODIFIED Requirements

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
MUST düzenlenebilir.

Statü değiştirme, başka başlığa taşıma ve silme bu sayfada MUST bulunur.

Silme onay MUST ister.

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

## ADDED Requirements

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
taşıma ve silme — tek bir menüde MUST bulunur. Menü notun künyesinde,
adın ve kaynağın altında MUST durur.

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
