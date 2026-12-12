# Spec Delta

## MODIFIED Requirements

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
