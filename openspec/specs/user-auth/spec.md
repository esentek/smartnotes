# user-auth Specification

## Purpose
Kullanıcının kendi okuma defterine yalnızca hesap ile girmesini ve başkasının notlarını görmemesini sağlar.

## Requirements

### Requirement: Giriş zorunludur
Sistem, not ve başlık verilerine yalnızca kimliği doğrulanmış oturumla erişim MUST sağlar. Giriş yoksa defter içeriği MUST gösterilmez.

#### Scenario: Girişsiz ziyaret
- **WHEN** oturumu olmayan bir kişi uygulamayı açar
- **THEN** not, başlık veya etiket listesi görünmez
- **AND** giriş (veya kayıt) ekranı gösterilir

#### Scenario: Giriş sonrası defter
- **WHEN** kullanıcı geçerli kimlik bilgileriyle giriş yapar
- **THEN** yalnızca kendi defteri açılır

### Requirement: Defterler birbirinden ayrıdır
Sistem her hesabın başlık, not, açıklama ve etiketlerini diğer hesaplardan MUST yalıtılır. Bir kullanıcı başka hesabın defterini hesap paylaşımı olmadan MUST göremez.

#### Scenario: Başka hesabın notu
- **WHEN** kullanıcı A, kullanıcı B'nin not kimliğini tahmin ederek açmaya çalışır
- **THEN** sistem notu göstermez
- **AND** B'nin içeriği değişmez

### Requirement: Oturum kapatılır
Sistem, kullanıcının oturumu kapatmasına MUST izin verir. Kapatınca korunan verilere erişim MUST kesilir.

#### Scenario: Çıkış
- **WHEN** kullanıcı çıkış yapar
- **THEN** sonraki istekte defter içeriği görünmez
- **AND** yeniden giriş istenir
