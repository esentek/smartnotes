# Proposal

## Why

Mevcut masa turuncu vurgu, sert kare paneller ve dar ekranda üst üste binen üç sütun yüzünden not uygulamasından çok form gibi duruyor. Notion, Bear ve Linear çizgisinde sakin, yuvarlatılmış, okumaya odaklı bir kabuk ve net bir “dizin mi not mu” ekleme yolu şart.

## What Changes

- Turuncu vurgu kalkar. Tema değiştirici bu değişiklikte yok; tek sakin palet (kâğıt, mürekkep, tek nötr vurgu).
- Kare/dikdörtgen kutu yığını yerine 8px ızgara, geniş köşe yarıçapı, yumuşak gölge, satır yüksekliği bol bir yazı yüzeyi gelir.
- Masa **responsive** olur: genişte sol ağaç + yazı + etiket; daraltılınca ağaç ve etiket çekmece/alt katman, yazı tam genişlik.
- Sol üstteki **Not Ekle** yerine **Dizin / Not ekle** gelir. Tıklanınca iki seçenek listelenir: Dizin Ekle, Not Ekle.
- **Dizin Ekle** yalnızca dizin adı ve üst dizin seçimi (kök veya mevcut bir başlık) sorar.
- **Not Ekle** aynı üst/alt dizin seçimine odaklanır; not mevcut bir dizine bağlanır. Dizin yoksa kullanıcı Dizin Ekle’ye yönlenir; tek pencerede hem dizin hem not karışmaz.
- Giriş, not sayfası ve etiket sütunu aynı görsel dile uyar. Davranış (statü, açıklama, paylaşım) aynı kalır.

## Capabilities

### New Capabilities

- `desk-shell`: Masa kabuğu, palet, yuvarlak yüzeyler, responsive düzen, Dizin/Not ekle menüsü

### Modified Capabilities

- `heading-tree`: Ayrı Dizin Ekle akışı (ad + üst dizin)
- `reading-notes`: Not Ekle, dizin oluşturmayı karıştırmaz; üst dizin seçimi zorunlu odak

## Impact

- Asıl iş `web/src` (App, Tailwind paleti, layout). API’de yeni uç gerekmez; mevcut heading/note oluşturma yeter.
- Tema motoru ve çoklu skin **dışarıda** (sonraya).
- `annotated-reading-notebook` arşivlendi; bu değişiklik onun üzerine biner.
