# tag-index Specification

## Purpose
Açıklamalara etiket takarak bir başlık ve altındaki notlardaki ilgili cümleleri tek sayfada toplamayı sağlar.

## Requirements

### Requirement: Açıklamaya etiket
Sistem, bir seçimin açıklama ipliğinin üstünden etiket eklenmesine, yeniden adlandırılmasına ve kaldırılmasına MUST izin verir. Bir açıklamaya birden fazla etiket MUST takılabilir. Etiket notun tamamına değil o seçime MUST bağlıdır.

#### Scenario: Etiket ekleme
- **WHEN** kullanıcı açık bir açıklamanın üstünden "Aggregate" ekler
- **THEN** o seçim bu etiketi taşır

### Requirement: Aynı ad birleşir
Aynı kullanıcı defterinde aynı yazımdaki etiket adı tek etiket MUST sayılır. Farklı notlardaki aynı ad, dizin ve sonuç sayfasında MUST birleşir.

#### Scenario: İki notta aynı etiket
- **WHEN** iki ayrı nottaki açıklamalara "Aggregate" yazılır
- **THEN** etiket listesinde Aggregate bir kez görünür
- **AND** sonuç sayfası her iki cümleyi listeler

### Requirement: Sağ liste alt ağacı tarar
Kullanıcı bir konu başlığını seçince sağ kenarda etiketler MUST listelenir. Liste, o başlıktaki ve tüm alt başlıklardaki notların açıklama etiketlerini MUST toplar. Dört statüdeki notlar MUST dahildir.

#### Scenario: Üst başlık birleştirir
- **WHEN** kullanıcı "Yazılım"ı seçer ve altındaki DDD ile Clean Architecture notlarında etiket vardır
- **THEN** sağ listede her iki alandan gelen etiketler görünür

#### Scenario: Uç başlık daraltır
- **WHEN** kullanıcı yalnızca "Domain Driven Design"i seçer
- **THEN** sağ listede o başlık ve altındakilerin etiketleri görünür
- **AND** kardeş başlıktaki etiketler bu listede yoktur

### Requirement: Etiket sonuç sayfası
Kullanıcı bir etikete tıklayınca sistem tek sayfada o kapsamdaki her eşleşmeyi MUST gösterir. Her kayıtta işaretli cümle veya paragraf, açıklama ipliğinin tamamı ve kaynak notun adı MUST durur. Not adına tıklanınca ilgili not MUST açılır ve o seçime MUST gidilir.

#### Scenario: Etiketten makaleye
- **WHEN** kullanıcı sonuç satırındaki not adına tıklar
- **THEN** o not açılır
- **AND** ilgili seçim görünür duruma gelir
