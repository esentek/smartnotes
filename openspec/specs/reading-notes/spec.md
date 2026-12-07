# reading-notes Specification

## Purpose
Kullanıcının bir başlık altında link, yapıştırılmış yazı veya ikisini birden not olarak saklamasını, statüsünü ve yerini yönetmesini sağlar.

## Requirements

### Requirement: Not ekleme
Sistem, seçilen başlığa not eklenmesine MUST izin verir. Yeni notun okuma statüsü MUST Okunacaklar olur. Not en az bir başlığa MUST bağlıdır.

#### Scenario: Not Ekle
- **WHEN** kullanıcı sol menüden Not Ekle der, bir başlık seçer (gerekirse yeni başlık oluşturur) ve kaydeder
- **THEN** not o başlığın Okunacaklar statüsünde görünür

### Requirement: Link notu
Sistem, gövdesi boş olan, yalnızca kaynak adresi olan notu MUST kabul eder. Adres verildiğinde sistem sayfa başlığını almayı MUST dener; alamazsa kullanıcı başlığı MUST girer. Açılan notta kaynak linki MUST görünür.

#### Scenario: Sadece link kaydı
- **WHEN** kullanıcı bir URL yapıştırır ve gövdeyi boş bırakır
- **THEN** not, alınan veya girilen başlıkla Okunacaklar'da durur
- **AND** not sayfasında link açılabilir

### Requirement: Gövde sonradan eklenir
Sistem, mevcut bir nota yazı yapıştırılmasına, link eklenmesine veya ikisinin güncellenmesine MUST izin verir. Link notu ile yazılı not ayrı kayıt değildir; aynı not MUST zenginleşir.

#### Scenario: Link notuna yazı
- **WHEN** kullanıcı daha önce yalnızca link kaydettiği notun gövdesine metin yapıştırır
- **THEN** aynı not hem linki hem yazıyı içerir
- **AND** yeni not oluşmaz

### Requirement: Gövde serbest düzenlenir
Sistem, not gövdesinin her an eklenip silinip değiştirilmesine MUST izin verir.

#### Scenario: Yapıştırılan makaleyi kısaltma
- **WHEN** kullanıcı gövdeden bir paragrafı siler
- **THEN** kalan metin kaydedilir

### Requirement: Statü değiştirme
Sistem, açık notun üstünde statü değiştirmeye MUST izin verir. Statü, aynı başlık altında dört değerden birine MUST geçer: Tekrar Okunacaklar, Okunacaklar, Okunanlar, Okunmayacaklar.

#### Scenario: Okunanlara alma
- **WHEN** kullanıcı Statü değiştir ile Okunanlar'ı seçer
- **THEN** not aynı başlığın Okunanlar'ında görünür
- **AND** eski statü listesinde durmaz

### Requirement: Notu taşıma statüyü korur
Sistem, notun başka bir başlığa taşınmasına MUST izin verir. Taşımada okuma statüsü MUST aynı kalır.

#### Scenario: Başlık değiştirme
- **WHEN** kullanıcı Okunacaklar'daki bir notu "Spor" başlığına taşır
- **THEN** not Spor / Okunacaklar'da durur

### Requirement: Not adı ve silme
Sistem, not başlığının güncellenmesine ve notun silinmesine MUST izin verir. Not silinince ona bağlı açıklamalar ve etiket bağları MUST kalkar.

#### Scenario: Notu yeniden adlandırma
- **WHEN** kullanıcı not başlığını değiştirir
- **THEN** ağaçta yeni ad görünür

#### Scenario: Notu silme
- **WHEN** kullanıcı bir notu siler
- **THEN** not ve açıklamaları defterden kalkar
