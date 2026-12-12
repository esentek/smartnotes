# section-references Specification

## Purpose

Bir sayfanın gövdesinden aynı notun başka bir bölümüne bağlantı vermek.
Okurken "bir önceki bölümde" diye yazılan yerin tıklanabilir olması, kullanıcı
adresi elle yazmadan.

## Requirements

### Requirement: Seçili metne bölüm referansı bağlanır

Kullanıcı gövdede bir metni seçip aynı notun bir bölümüne referans MUST
bağlar. Referans seçili metni MUST sarar; metnin kendisi MUST değişmez.

Referans, açıklama ve bağlantı gibi gövdenin bir biçim işareti olarak MUST
saklanır.

#### Scenario: Seçime referans bağlanıyor

- **WHEN** kullanıcı "bir önceki bölümde" metnini seçip bölüm referansı ekler
- **THEN** metin tıklanabilir olur ve yazısı değişmez

#### Scenario: Seçim yoksa referans eklenemiyor

- **WHEN** kullanıcı hiçbir metin seçmeden referans eklemeyi dener
- **THEN** işlem başlamaz ve sebebi görünür

#### Scenario: Referans kaldırılıyor

- **WHEN** kullanıcı referanslı metinden referansı kaldırır
- **THEN** metin yerinde kalır, yalnız tıklanabilirliği gider

### Requirement: Seçici yalnız aynı notun bölümlerini listeler

Referans seçicisi yalnız bulunulan notun bölümlerini MUST listeler. Başka
notun bölümü MUST listelenmez ve MUST seçilemez.

Bulunulan sayfanın kendisi de seçenek olarak MUST listelenmez.

#### Scenario: Aynı notun bölümleri listeleniyor

- **WHEN** kullanıcı referans seçicisini açar
- **THEN** yalnız bulunduğu notun bölümleri listelenir

#### Scenario: Başka notun bölümü listelenmiyor

- **WHEN** kullanıcının başka notlarında da bölümler vardır
- **THEN** seçicide görünmezler

#### Scenario: Bulunulan sayfa kendine referans vermiyor

- **WHEN** kullanıcı bir bölüm sayfasında seçiciyi açar
- **THEN** o bölüm listede bulunmaz

#### Scenario: Bölümsüz notta seçici boş

- **WHEN** notun hiç bölümü yoktur
- **THEN** seçici boş olduğunu yazar ve referans eklenmez

### Requirement: Referansa tıklamak o bölümün sayfasına gider

Referanslı metne tıklamak, referansın hedeflediği bölümün sayfasına MUST
gider.

#### Scenario: Referanstan bölüme gidiliyor

- **WHEN** kullanıcı referanslı metne tıklar
- **THEN** hedef bölümün sayfası açılır

#### Scenario: Geri düğmesi referanstan dönüyor

- **WHEN** kullanıcı referansla gittiği sayfadan geri düğmesine basar
- **THEN** referansın bulunduğu sayfaya döner

### Requirement: Bölüm silinmeden önce ona bağlananlar gösterilir

Bir bölüm silinirken, o bölüme referans veren SAYFALAR kullanıcıya MUST
gösterilir. Her satır sayfanın adını MUST taşır; birden çok bağ varsa
sayısı da MUST yazılır.

Notun kendi gövdesi de referans verebilir; o satır birinci sayfa olarak
MUST işaretlenir.

Bağ listesi okunamazsa silme MUST engellenmez.

#### Scenario: Bağlanan sayfalar listeleniyor

- **WHEN** kullanıcı kendisine referans verilen bir bölümü silmek ister
- **THEN** onayda o sayfaların adları listelenir

#### Scenario: Birinci sayfa ayrıca işaretleniyor

- **WHEN** referans notun kendi gövdesindedir
- **THEN** satır o sayfanın notun ilk sayfası olduğunu yazar

#### Scenario: Birden çok bağ sayılıyor

- **WHEN** bir sayfada aynı bölüme iki ayrı yerden bağlanılmıştır
- **THEN** o satırda bağ sayısı yazar

#### Scenario: Bağı olmayan bölümde liste çizilmiyor

- **WHEN** silinecek bölüme hiç referans yoktur
- **THEN** bağ listesi gösterilmez
- **AND** geri alınamazlık uyarısı yine yazar

#### Scenario: Liste okunamazsa silme yine yapılabiliyor

- **WHEN** bağ listesi alınamaz
- **THEN** onay yine açılır ve silme düğmesi çalışır

### Requirement: Bölüm silinince ona verilen referanslar sökülür

Bir bölüm silindiğinde, notun BÜTÜN sayfalarında o bölüme verilen
referans işaretleri MUST sökülür. Referansın sardığı METİN MUST silinmez;
yalnız tıklanabilirliği MUST kalkar.

BAŞKA bölümlere verilen referanslar MUST etkilenmez.

Sökme silmeden SONRA MUST yapılır: önce sökülüp silme başarısız olursa
duran bir bölümün bağları kopmuş olurdu.

#### Scenario: Silinen bölümün bağları kalkıyor

- **WHEN** kendisine referans verilen bir bölüm silinir
- **THEN** o referansların işaretleri gövdelerden kalkar
- **AND** sardıkları metin yerinde kalır

#### Scenario: Başka bölümlerin bağları duruyor

- **WHEN** aynı sayfada başka bir bölüme de referans vardır
- **THEN** o referans işareti yerinde kalır

#### Scenario: Notun kendi gövdesindeki bağ da sökülüyor

- **WHEN** notun birinci sayfası silinen bölüme bağlıdır
- **THEN** o bağ da kalkar

### Requirement: Hedefi bulunamayan referans düz metin olarak çizilir

Hedef bölüm bulunamıyorsa referanslı metin düz metin olarak MUST çizilir.
Hata MUST gösterilmez ve metin MUST silinmez.

Bu durum artık BEKLENEN bir hâl değil, SON SAVUNMA: silme bağları
söküyor, dolayısıyla hedefsiz referans ancak temizlik yarıda kalırsa
kalıyor.

#### Scenario: Hedefi bulunamayan referans

- **WHEN** referansın hedeflediği bölüm bulunamaz
- **THEN** metin düz metin olarak çizilir ve tıklanamaz
- **AND** kullanıcıya hata gösterilmez

#### Scenario: Yazı kaybolmuyor

- **WHEN** hedefsiz referanslı bir gövde yeniden kaydedilir
- **THEN** metin olduğu gibi durur

### Requirement: Sunucu referansın biçimini doğrular, varlığını doğrulamaz

Sunucu referansın yalnız **biçimini** MUST doğrular. Hedef bölümün var olup
olmadığını MUST doğrulamaz.

Biçimi geçersiz bir referans işareti MUST atılır ve sardığı metin MUST
korunur; istek hata MUST döndürmez.

#### Scenario: Geçersiz biçim atılıyor

- **WHEN** gövdede biçimi geçersiz bir bölüm referansı gelir
- **THEN** referans işareti atılır, metin korunur ve istek başarılı olur

#### Scenario: Var olmayan hedef kabul ediliyor

- **WHEN** gövdede biçimi geçerli ama hedefi var olmayan bir referans gelir
- **THEN** sunucu kaydı kabul eder ve kırıklık çizimde ele alınır

#### Scenario: Referans dışa ağ çağrısı doğurmuyor

- **WHEN** referanslı bir gövde kaydedilir
- **THEN** sunucu hiçbir dış adrese istek atmaz
