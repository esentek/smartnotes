# section-navigation Specification

## Purpose

Bir notun sayfaları arasında ve bir sayfanın içinde gezinmek. Bölüm listesinin
nerede göründüğü, bir bölüme nasıl gidildiği ve sayfa içindeki ara başlıkların
gövdeden nasıl türetildiği.

## Requirements

### Requirement: Ara başlık gövdeden türetilir

Bir sayfanın ara başlıkları, o sayfanın gövdesindeki başlık düğümlerinden MUST
türetilir. Ara başlık ayrıca MUST saklanmaz.

Gövde değişince ara başlık listesi kendiliğinden MUST değişir; ayrı bir
güncelleme isteği MUST gerekmez.

#### Scenario: Gövdeye başlık yazılınca listede çıkıyor

- **WHEN** kullanıcı sayfanın gövdesine bir başlık yazar
- **THEN** o başlık ara başlık listesinde görünür

#### Scenario: Başlık silinince listeden düşüyor

- **WHEN** kullanıcı gövdedeki bir başlığı düz paragrafa çevirir
- **THEN** ara başlık listesinden düşer

#### Scenario: Başlık yoksa liste boş

- **WHEN** sayfanın gövdesinde hiç başlık yoktur
- **THEN** ara başlık listesi boş görünür ve hata verilmez

#### Scenario: Ara başlık sırası gövdedeki sırasıdır

- **WHEN** gövdede üç başlık vardır
- **THEN** listede gövdedeki sırayla görünürler

### Requirement: Bölüme tıklamak sayfa değiştirir, ara başlığa tıklamak kaydırır

Bölüm satırına tıklamak o bölümün sayfasına MUST gider. Ara başlık satırına
tıklamak bulunulan sayfayı o başlığa MUST kaydırır ve sayfayı MUST
değiştirmez.

#### Scenario: Bölüme gidiliyor

- **WHEN** kullanıcı bir bölüm satırına tıklar
- **THEN** o bölümün sayfası açılır ve gövdesi çizilir

#### Scenario: Ara başlığa kaydırılıyor

- **WHEN** kullanıcı bulunduğu sayfanın bir ara başlığına tıklar
- **THEN** sayfa o başlığa kaydırılır
- **AND** sayfa değişmez

#### Scenario: Başka sayfanın ara başlığına tıklanıyor

- **WHEN** kullanıcı açık olmayan bir bölümün ara başlığına tıklar
- **THEN** önce o bölümün sayfası açılır, sonra başlığa kaydırılır

### Requirement: Bölüm sayfasının kendi adresi vardır

Her bölüm sayfasının kendi adresi MUST olur. Adres doğrudan açıldığında o
sayfa MUST çizilir.

Tarayıcının geri düğmesi sayfalar arasında MUST çalışır.

#### Scenario: Adres doğrudan açılıyor

- **WHEN** kullanıcı bir bölüm sayfasının adresini doğrudan açar
- **THEN** o bölümün gövdesi çizilir

#### Scenario: Geri düğmesi önceki sayfaya dönüyor

- **WHEN** kullanıcı birinci sayfadan bir bölüme gider ve geri düğmesine basar
- **THEN** birinci sayfaya döner

#### Scenario: Tanınmayan adres kaydın varlığını sızdırmıyor

- **WHEN** kullanıcı var olmayan ya da başka hesaba ait bir bölüm adresini açar
- **THEN** iki durum ayırt edilemeyecek şekilde cevaplanır

### Requirement: Not listesinde bölüm kutusu durur

Not listesi ekranında, her not satırının yanında ayrı bir kutu MUST durur ve
iki şey MUST içerir: bölüm ekleme ve bölümleri görme.

Kutu not satırının kendi tıklanabilirliğini MUST bozmaz: not satırına tıklamak
birinci sayfaya MUST gider.

#### Scenario: Kutu not satırının yanında duruyor

- **WHEN** kullanıcı bir konu başlığının notlarını listeler
- **THEN** her notun yanında bölüm kutusu görünür

#### Scenario: Not satırı hâlâ nota gidiyor

- **WHEN** kullanıcı not satırına tıklar
- **THEN** notun birinci sayfası açılır, bölüm listesi açılmaz

#### Scenario: Bölümler aynı ekranda açılıyor

- **WHEN** kullanıcı kutudaki "Bölümler"e tıklar
- **THEN** o notun bölümleri aynı ekranda aşağı doğru listelenir

#### Scenario: Listelenen bölüme tıklanınca sayfasına gidiliyor

- **WHEN** kullanıcı aşağı açılmış listedeki bir bölüme tıklar
- **THEN** o bölümün sayfası açılır

#### Scenario: Bölümsüz notun listesi boş

- **WHEN** kullanıcı hiç bölümü olmayan bir notun "Bölümler"ine tıklar
- **THEN** boş olduğu yazılı olarak görünür

### Requirement: Konu ağacında açık notun sayfaları listelenir

Açık olan not, konu ağacında bağlı olduğu konu başlığının altında MUST
görünür. Altında bölümleri, bölümlerin altında o sayfanın ara başlıkları MUST
listelenir.

Yalnız **açık olan** notun sayfaları listelenir; diğer notlar satır olarak
kalır.

#### Scenario: Açık not ağaçta görünüyor

- **WHEN** kullanıcı bir notu açar
- **THEN** o not, konu başlığının altında adıyla görünür
- **AND** altında bölümleri listelenir

#### Scenario: Kapalı notun bölümleri listelenmiyor

- **WHEN** aynı konu başlığı altında başka notlar vardır
- **THEN** onların bölümleri listelenmez

#### Scenario: Ara başlıklar bölümün altında duruyor

- **WHEN** açık sayfanın gövdesinde ara başlıklar vardır
- **THEN** o bölümün altında listelenirler

#### Scenario: Başka nota geçince liste taşınıyor

- **WHEN** kullanıcı başka bir notu açar
- **THEN** sayfa listesi yeni notun altına geçer, eskisinden kalkar

### Requirement: Bölüm satırı konu başlığı değildir

Konu ağacındaki bölüm ve ara başlık satırları konu başlığı MUST değildir.
Onlara konu başlığı işlemleri MUST uygulanmaz: taşıma, alt başlık ekleme ve
konu başlığı silme bu satırlarda MUST bulunmaz.

Satır, konu başlığı satırlarından görsel olarak MUST ayırt edilir.

#### Scenario: Bölüm satırında konu başlığı işlemleri yok

- **WHEN** kullanıcı bir bölüm satırına bakar
- **THEN** konu başlığı taşıma ve alt başlık ekleme düğmeleri bulunmaz

#### Scenario: Bölüm satırı görsel olarak ayrışıyor

- **WHEN** ağaçta konu başlığı, not ve bölüm satırları birlikte durur
- **THEN** bölüm satırı konu başlığı satırından ayırt edilebilir

#### Scenario: Bölüm üst başlık seçicisinde çıkmıyor

- **WHEN** kullanıcı konu başlığı ekleme penceresindeki üst başlık seçicisini açar
- **THEN** listede bölüm ve ara başlık satırları bulunmaz

### Requirement: Sayfa numarası sıradan hesaplanır

Bölüm listesinde görünen numara saklanmaz; bölümün sırasından MUST
hesaplanır. Ara başlığın numarası bölümün numarasının altında MUST türetilir.

#### Scenario: Numaralar sırayla çizilir

- **WHEN** notun üç bölümü vardır
- **THEN** listede sırayla numaralanırlar

#### Scenario: Sıra değişince numaralar kayıyor

- **WHEN** bir bölüm başka sıraya taşınır
- **THEN** bütün numaralar yeni sıraya göre yeniden çizilir
