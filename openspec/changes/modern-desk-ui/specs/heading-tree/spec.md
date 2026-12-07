# Spec Delta

## ADDED Requirements

### Requirement: Dizin Ekle akışı
Sistem, Dizin Ekle seçildiğinde yalnızca dizin adı ve üst dizin seçimi MUST ister. Üst dizin kök (en genel) veya mevcut bir başlık MUST olabilir. Not başlığı, link veya gövde bu akışta MUST sorulmaz.

#### Scenario: Kök dizin
- **WHEN** kullanıcı Dizin Ekle der, adı "Yazılım" yazar ve üst dizin olarak kökü seçer
- **THEN** sol ağaçta yeni kök başlık görünür
- **AND** dört statü hazırdır

#### Scenario: Alt dizin
- **WHEN** kullanıcı Dizin Ekle der, adı "Clean Architecture" yazar ve üst dizin olarak "Yazılım"ı seçer
- **THEN** başlık Yazılım'ın altında görünür
