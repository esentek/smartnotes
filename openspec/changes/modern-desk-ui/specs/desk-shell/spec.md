# Spec Delta

## Purpose

Masanın görsel kabuğunu sakin, yuvarlatılmış ve dar ekranda okunabilir tutar; dizin ile not eklemeyi tek net menüden ayırır.

## ADDED Requirements

### Requirement: Sakin yuvarlak kabuk
Sistem turuncu vurguyu MUST kullanmaz. Yüzeyler 8px ızgaraya oturur, köşeler geniş yuvarlanır, yazı alanı kutu yığını gibi durmaz. Tek nötr palet (kâğıt zemin, koyu yazı, düşük kontrastlı vurgu) MUST uygulanır.

#### Scenario: Turuncu kalkar
- **WHEN** kullanıcı masayı açar
- **THEN** birincil düğmeler ve vurgu turuncu değildir
- **AND** paneller keskin kare bloklar yerine yuvarlatılmış yüzeylerdir

### Requirement: Responsive masa
Geniş ekranda sol ağaç, yazı ve etiket sütunu yan yana MUST durur. Dar ekranda yazı tam genişlik MUST olur; ağaç ve etiket çekmece veya alt katman olarak MUST açılır, birbirinin üstüne binmez.

#### Scenario: Dar ekran
- **WHEN** kullanıcı dar bir pencerede masayı açar
- **THEN** üç sütun üst üste binmez
- **AND** not metni okunacak kadar geniş kalır

#### Scenario: Geniş ekran
- **WHEN** kullanıcı geniş pencerede masayı açar
- **THEN** sol ağaç, orta yazı ve sağ etiketler aynı anda görünür

### Requirement: Dizin veya not menüsü
Sol üstteki tek "Not Ekle" düğmesi MUST kalkar. Yerine "Dizin / Not ekle" MUST gelir. Tıklanınca iki seçenek MUST listelenir: Dizin Ekle ve Not Ekle.

#### Scenario: İki seçenek
- **WHEN** kullanıcı Dizin / Not ekle der
- **THEN** Dizin Ekle ve Not Ekle ayrı satırlar olarak görünür
- **AND** tek karışık not penceresi açılmaz
