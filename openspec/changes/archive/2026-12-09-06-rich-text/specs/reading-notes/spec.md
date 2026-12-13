# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
