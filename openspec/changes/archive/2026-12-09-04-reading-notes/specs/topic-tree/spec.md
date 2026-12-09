# Spec Delta

## ADDED Requirements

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

## REMOVED Requirements

### Requirement: Not ekleme bu fazda kapalıdır
