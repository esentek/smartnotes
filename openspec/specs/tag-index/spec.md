# tag-index Specification

## Purpose

Açıklamalara takılan etiketler ve bir etiketin defterdeki bütün
eşleşmelerini bir arada görmek. Dağınık notlardaki aynı konuyu
birleştirmenin yolu.

## Requirements

### Requirement: Etiket açıklamaya takılır

Etiket nota değil açıklamaya MUST takılır. Bir açıklamaya birden fazla
etiket MUST takılabilir. Etiket bir addır, ayrı bir kayıt değil; aynı
yazımdaki etiket adı tek etiket MUST sayılır.

Kullanıcı yalnız adı MUST yazar; `#` işareti saklanan ada MUST girmez.

#### Scenario: Açıklamaya etiket takılıyor

- **WHEN** kullanıcı bir açıklamaya etiket takar
- **THEN** etiket o açıklamaya bağlanır ve notun kaydında saklanır

#### Scenario: Bir açıklamaya birden fazla etiket

- **WHEN** kullanıcı aynı açıklamaya iki ayrı etiket takar
- **THEN** ikisi birlikte o açıklamada durur

#### Scenario: Aynı etiket iki kere takılamıyor

- **WHEN** kullanıcı bir açıklamaya zaten takılı olan etiketi tekrar
  takar
- **THEN** etiket bir kez durur, ikinci kayıt oluşmaz

#### Scenario: Etiket çıkarılıyor

- **WHEN** kullanıcı bir açıklamadan etiketi çıkarır
- **THEN** etiket o açıklamadan kalkar
- **AND** aynı adın başka açıklamalardaki kullanımları etkilenmez

#### Scenario: Açıklama silinince etiketleri gidiyor

- **WHEN** etiketli bir açıklama silinir
- **THEN** o açıklamanın etiketleri de gider

#### Scenario: Başka hesabın notuna etiket takılamıyor

- **WHEN** kullanıcı başka bir hesabın notundaki açıklamaya etiket takmak
  ister
- **THEN** istek reddedilir ve cevap kaydın varlığını söylemez

### Requirement: Cümleye yalnız etiket takılabilir

Kullanıcı bir cümleye hiç yazı yazmadan yalnız etiket MUST takabilir.
Böyle bir cümle de gövdede işaretli MUST görünür ve açıldığında
açıklamalı cümleyle aynı kutuyu MUST açar.

İşaret, taşıdığı şeyi MUST belli eder: yazısı olan açıklama ile yalnız
etiketi olan açıklama ekranda ayırt MUST edilir.

#### Scenario: Yalnız etiket takılıyor

- **WHEN** kullanıcı bir cümle seçip yalnız etiket ekler
- **THEN** cümle gövdede işaretlenir ve etiket ona bağlanır

#### Scenario: Yalnız etiketli cümle açılıyor

- **WHEN** kullanıcı yalnız etiketi olan bir işarete tıklar
- **THEN** açıklamalı cümleyle aynı kutu açılır ve etiketleri görünür

#### Scenario: Sonradan yazı ekleniyor

- **WHEN** kullanıcı yalnız etiketli bir cümlenin kutusuna yazı ekler
- **THEN** aynı kayıt hem etiketi hem yazıyı taşır
- **AND** ayrı bir kayıt oluşmaz

#### Scenario: İşaret ne taşıdığını gösteriyor

- **WHEN** gövdede biri yalnız etiketli, biri yazılı iki işaret vardır
- **THEN** ikisi ekranda birbirinden ayırt edilir

### Requirement: Notun etiketleri not sayfasında görünür

Not sayfası, o nottaki bütün açıklamaların etiketlerini bir arada MUST
gösterir. Aynı ad bir kez MUST görünür. Bir etikete tıklamak o etiketin
sonucunu MUST açar.

#### Scenario: Notun etiketleri listeleniyor

- **WHEN** kullanıcı etiketli açıklamaları olan bir notu açar
- **THEN** o nottaki etiketler not sayfasında listelenir

#### Scenario: Aynı ad bir kez görünüyor

- **WHEN** aynı etiket adı o nottaki iki ayrı açıklamada vardır
- **THEN** listede bir kez görünür

#### Scenario: Etiketsiz notta hata yok

- **WHEN** kullanıcı hiç etiketi olmayan bir notu açar
- **THEN** liste boş görünür ve hata dili kullanılmaz

### Requirement: Bütün etiketler bir arada listelenir

Kullanıcı hesabındaki bütün etiketleri tek listede MUST görebilir. Liste
her etiketin kaç eşleşmesi olduğunu MUST gösterir ve yalnız o hesabın
notlarını MUST tarar.

#### Scenario: Bütün etiketler listeleniyor

- **WHEN** kullanıcı bütün etiketler görünümünü açar
- **THEN** hesabındaki her etiket adı bir kez listelenir

#### Scenario: Eşleşme sayısı görünüyor

- **WHEN** bir etiket üç ayrı açıklamada kullanılmıştır
- **THEN** listede o etiketin yanında üç yazar

#### Scenario: Başka hesabın etiketleri listede yok

- **WHEN** etiketler listelenir
- **THEN** yalnız isteği yapan hesabın notları taranır

### Requirement: Etiketin bütün eşleşmeleri bir arada görünür

Bir etikete tıklamak, o etiketin kullanıcının defterindeki BÜTÜN
eşleşmelerini gösteren bir görünüm MUST açar. Kapsam konu başlığı
ağacından BAĞIMSIZ MUST olur: hangi başlığın altında olursa olsun her
eşleşme MUST gelir.

Her eşleşme işaretli metni, açıklamanın tamamını ve kaynak notun adını
MUST gösterir. Kaynak notun adına tıklamak o notu MUST açar.

Görünümün adresi MUST olur: sayfa yenilendiğinde aynı görünüm MUST gelir
ve geri düğmesi kullanıcıyı geldiği yere MUST döndürür.

#### Scenario: Eşleşmeler listeleniyor

- **WHEN** kullanıcı iki ayrı nottaki açıklamalara takılı bir etikete
  tıklar
- **THEN** görünüm iki eşleşmeyi birlikte listeler

#### Scenario: Kapsam konu başlığından bağımsız

- **WHEN** aynı etiket ağacın ayrı dallarındaki notlarda kullanılmıştır
- **THEN** hepsi birlikte listelenir

#### Scenario: Dört statü de kapsamda

- **WHEN** eşleşmeler farklı okuma statülerindeki notlardadır
- **THEN** dördündeki eşleşmeler de listelenir

#### Scenario: Eşleşmenin gösterdiği üç şey

- **WHEN** görünümde bir eşleşme çizilir
- **THEN** işaretli metin, açıklamanın tamamı ve kaynak notun adı
  birlikte görünür

#### Scenario: Kaynak nota gidiliyor

- **WHEN** kullanıcı bir eşleşmedeki kaynak notun adına tıklar
- **THEN** o not açılır

#### Scenario: Yalnız etiketli eşleşme de geliyor

- **WHEN** eşleşmelerden biri hiç yazısı olmayan, yalnız etiketli bir
  cümledir
- **THEN** o da listede görünür

#### Scenario: Görünüm adresinde yaşıyor

- **WHEN** kullanıcı bir etiketin görünümünü açıp sayfayı yeniler
- **THEN** aynı görünüm açık gelir

#### Scenario: Eşleşmesi olmayan etiket boş sonuç veriyor

- **WHEN** hiç eşleşmesi olmayan bir etiket adı istenir
- **THEN** sonuç boş döner ve kaydın varlığı hakkında bir şey söylenmez

#### Scenario: Başka hesabın eşleşmeleri görünmüyor

- **WHEN** eşleşmeler toplanır
- **THEN** yalnız isteği yapan hesabın notları taranır

### Requirement: Etiket yazarken var olanlar önerilir

Etiket kutusu, kullanıcı yazarken hesabındaki var olan etiketlerden
eşleşenleri MUST önerir. Öneriyi seçmek o etiketi MUST takar; kullanıcı
yazmaya devam ederek yeni bir etiket de MUST açabilir.

#### Scenario: Yazarken öneri çıkıyor

- **WHEN** kullanıcı etiket kutusuna bir ad parçası yazar
- **THEN** o parçayı içeren var olan etiketler listelenir

#### Scenario: Öneri seçiliyor

- **WHEN** kullanıcı önerilen bir etikete tıklar
- **THEN** o etiket açıklamaya takılır

#### Scenario: Yeni etiket açılabiliyor

- **WHEN** kullanıcı var olan hiçbir etiketle eşleşmeyen bir ad yazıp
  onaylar
- **THEN** yeni etiket açılır ve açıklamaya takılır
