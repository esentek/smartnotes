# note-sharing Specification

## Purpose
Bir notu başka bir hesaba salt okunur vermeyi ve alıcının bunu kendi ağacına karışmadan görmesini sağlar.

## Requirements

### Requirement: Nota göre salt okunur paylaşım
Sistem, not sahibinin notu başka bir hesaba paylaşmasına MUST izin verir. Alıcı gövdeyi, linki, açıklamaları ve etiketleri MUST okur. Alıcı sahibin içeriğini MUST değiştiremez, silemez ve başkasının paylaşımını MUST genişletemez. Defterin tamamı bu işlemle MUST paylaşılmaz.

#### Scenario: Paylaşılan notu okuma
- **WHEN** kullanıcı A bir notu kullanıcı B ile paylaşır
- **THEN** B notu okur
- **AND** B açıklama ekleyemez veya metni düzenleyemez

#### Scenario: Tüm defter gitmez
- **WHEN** A tek bir notu paylaşır
- **THEN** B, A'nın diğer notlarını ve başlık ağacını görmez

### Requirement: Bana paylaşılanlar
Paylaşılan not alıcının konu ağacına MUST karışmaz. Alıcının sol menüsünde ayrı "Bana paylaşılanlar" MUST görünür. Paylaşılan not orada MUST listelenir.

#### Scenario: Ayrı bölüm
- **WHEN** B paylaşımı alır
- **THEN** not "Bana paylaşılanlar"da durur
- **AND** B'nin Yazılım gibi kendi başlıklarının altında görünmez

### Requirement: Alıcının ayrı statüsü
Alıcı paylaşılan not için kendi okuma statüsünü MUST seçebilir. Bu seçim sahibin statüsünü MUST değiştirmez.

#### Scenario: Statüler bağımsız
- **WHEN** A notu Okunanlar'da tutarken B kendi görünümünde Okunacaklar seçer
- **THEN** A'nın notu A için Okunanlar'da kalır
- **AND** B kendi statüsünü görür

### Requirement: Paylaşımı geri alma
Sistem, sahibin paylaşımı kaldırmasına MUST izin verir. Kaldırılınca alıcı o notu MUST göremez.

#### Scenario: Paylaşımı kesme
- **WHEN** A, B ile paylaşımı kaldırır
- **THEN** not B'nin "Bana paylaşılanlar" listesinden kalkar
- **AND** A'nın notu A'da durur
