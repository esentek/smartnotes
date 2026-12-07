# Spec Delta

## MODIFIED Requirements

### Requirement: Not ekleme
Sistem, seçilen mevcut bir başlığa not eklenmesine MUST izin verir. Yeni notun okuma statüsü MUST Okunacaklar olur. Not en az bir başlığa MUST bağlıdır. Not Ekle akışı üst dizin seçimine MUST odaklanır; bu pencerede yeni dizin oluşturulmaz.

#### Scenario: Not Ekle
- **WHEN** kullanıcı Dizin / Not ekle menüsünden Not Ekle der, mevcut bir üst veya alt dizini seçer ve kaydeder
- **THEN** not o başlığın Okunacaklar statüsünde görünür

#### Scenario: Dizinsiz not yok
- **WHEN** kullanıcı Not Ekle'de dizin seçmeden kaydetmeye çalışır
- **THEN** not oluşmaz
- **AND** bir dizin seçmesi istenir
