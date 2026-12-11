# Spec Delta

## ADDED Requirements

### Requirement: Not silme onayı notun içindekilerini sayar

Çöp kutusu yoktur: silinen not geri gelmez. Silme onayı bu yüzden notun
NE TAŞIDIĞINI MUST sayar — açıklama, yazı, resim ve kaynak sayısı.

Sayım, kullanıcının o an ekranda gördüğü gövdeyi MUST sayar.

#### Scenario: Döküm notun içindekilerini sayıyor

- **WHEN** kullanıcı iki açıklaması, üç yazısı, bir resmi ve iki kaynağı
  olan bir notu silmek ister
- **THEN** onay bu sayıların hepsini gösterir

#### Scenario: Boş notta döküm yok

- **WHEN** kullanıcı hiç açıklaması, resmi ve kaynağı olmayan bir notu
  silmek ister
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
