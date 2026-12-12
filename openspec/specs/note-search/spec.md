# note-search Specification

## Purpose

Defterin tamamında arama: kullanıcı okuduğu bir şeyi hangi notta
gördüğünü hatırlamadan bulabilir. Dört kapsam (gövde metni, not adı, kendi
yazdığı açıklamalar, etiket adı), sonucun biçimi ve adresi, ve Türkçe
harflerin karşılaştırma kuralı bu yetenekte yaşıyor.

## Requirements

### Requirement: Arama kutusu her ekranda durur

Oturum açmış kullanıcı için arama kutusu uygulamanın üst şeridinde, ortada
MUST durur ve hangi not açık olursa olsun MUST erişilebilir olur. Oturum
açmamış kullanıcıya MUST görünmez.

#### Scenario: Not okurken aranabilir

- **GIVEN** kullanıcı bir notu açmış ve okuyor
- **WHEN** ekranın üst şeridine bakar
- **THEN** arama kutusu orada MUST durur ve notu kapatmadan arama
  yapılabilir

#### Scenario: Giriş sayfasında yok

- **WHEN** oturum açmamış biri giriş sayfasını açar
- **THEN** arama kutusu MUST görünmez

### Requirement: Arama kapsamı dört seçenekten biridir

Arama kutusunun hemen altında dört kapsam seçeneği MUST durur: gövde
metni, not adı, açıklama, etiket adı. Seçenekler HER ZAMAN MUST görünür —
açılır bir listenin içinde saklanmaz. Seçili olan ekranda ayırt MUST
edilir. Açılıştaki seçim gövde metni MUST olur.

#### Scenario: Dördü birden görünür

- **WHEN** kullanıcı ekrana bakar
- **THEN** dört kapsam seçeneği de arama kutusunun altında MUST görünür
- **AND** hangisinin seçili olduğu MUST belli olur

#### Scenario: Açılışta gövde seçili

- **WHEN** kullanıcı uygulamayı yeni açmıştır ve hiçbir seçeneğe
  dokunmamıştır
- **THEN** seçili kapsam gövde metni MUST olur

### Requirement: Seçili kapsam arama kutusunun yazısında okunur

Arama kutusundaki yönlendirme yazısı, seçili kapsama göre MUST değişir ve
nerede arandığını kelimelerle MUST söyler. Yalnız "Ara" gibi kapsamı
söylemeyen bir yazı MUST kullanılmaz.

#### Scenario: Kapsam değişince yazı değişir

- **GIVEN** seçili kapsam gövde metnidir ve kutuda "Notların içinde ara"
  yazmaktadır
- **WHEN** kullanıcı etiket kapsamını seçer
- **THEN** kutudaki yazı etiket adında arandığını MUST söyler

### Requirement: Arama açık bir hareketle başlar

Arama yalnız kullanıcı Enter tuşuna bastığında ya da ara düğmesine
tıkladığında MUST çalışır. Kullanıcı yazarken harf başına arama MUST
yapılmaz. Sorgu boş ya da yalnız boşluktan oluşuyorsa arama MUST
çalışmaz.

#### Scenario: Yazmak tek başına aramıyor

- **WHEN** kullanıcı kutuya harf yazar ve başka hiçbir şey yapmaz
- **THEN** arama MUST çalışmaz ve sonuç listesi MUST açılmaz

#### Scenario: Enter arıyor

- **GIVEN** kullanıcı kutuya bir kelime yazmıştır
- **WHEN** Enter tuşuna basar
- **THEN** arama MUST çalışır ve sonuç listesi MUST açılır

#### Scenario: Boş sorgu aranmıyor

- **WHEN** kullanıcı kutu boşken ara düğmesine tıklar
- **THEN** arama MUST çalışmaz

### Requirement: Kapsam değişikliği aramayı yeniler

Kutuda bir sorgu varken kapsam seçeneği değiştirildiğinde arama aynı
sorguyla yeni kapsamda MUST yeniden çalışır. Kullanıcıdan Enter'a ikinci
kez basması MUST istenmez.

#### Scenario: Yanlış kapsamda arandı

- **GIVEN** kullanıcı gövde kapsamında "aggregate" aramış ve sonuç almıştır
- **WHEN** açıklama kapsamını seçer
- **THEN** aynı sorgu açıklamalarda MUST aranır ve liste yeni sonuçla MUST
  yenilenir

### Requirement: Gövde araması makalenin metnini bulur

Gövde kapsamı, notun **bütün sayfalarının** gövdelerindeki METNİ MUST arar:
birinci sayfanın gövdesini ve her bölümün gövdesini. Gövdenin biçimi sonucu
MUST etkilemez: kalın, renkli, başlık yapılmış ya da bağlantıya dönüşmüş
bir kelime de, biçimsiz bir kelime gibi MUST bulunur. Biçim yüzünden
parçalara bölünmüş bir söz dizisi MUST bulunur.

#### Scenario: Kalın kelime bulunur

- **GIVEN** bir notun gövdesinde "Aggregate tek **transaction** içinde
  kaydedilir" cümlesi vardır ve `transaction` kelimesi kalındır
- **WHEN** kullanıcı gövde kapsamında "transaction içinde" arar
- **THEN** o not sonuçlarda MUST görünür

#### Scenario: Resim ve biçim arada olsa da bulunur

- **GIVEN** aranan iki kelimenin arasında başlık, liste ya da resim vardır
- **WHEN** kullanıcı o kelimelerden birini arar
- **THEN** not sonuçlarda MUST görünür

#### Scenario: Bölümün gövdesindeki kelime bulunur

- **GIVEN** aranan kelime yalnız bir bölümün gövdesinde geçmektedir
- **WHEN** kullanıcı gövde kapsamında o kelimeyi arar
- **THEN** sonuç MUST döner ve o bölümü gösterir

#### Scenario: Aynı kelime iki sayfada geçiyor

- **GIVEN** aranan kelime hem birinci sayfada hem bir bölümde geçmektedir
- **WHEN** kullanıcı o kelimeyi arar
- **THEN** her sayfa için ayrı sonuç satırı MUST döner

### Requirement: Not adı araması yalnız ada bakar

Not adı kapsamı yalnız notların adlarını MUST arar; gövde, açıklama ve
etiketler bu kapsamın dışında MUST kalır.

#### Scenario: Gövdede geçen kelime ad aramasında çıkmaz

- **GIVEN** bir kelime bir notun gövdesinde geçiyor ama adında geçmiyordur
- **WHEN** kullanıcı o kelimeyi not adı kapsamında arar
- **THEN** o not sonuçlarda MUST görünmez

### Requirement: Açıklama araması kullanıcının kendi yazdığını bulur

Açıklama kapsamı, açıklama halkalarının metnini ve açıklamanın takıldığı
işaretli cümleyi MUST arar. Sonuç, işaretli cümleyi, eşleşen açıklamayı ve
kaynak notun adını MUST gösterir.

#### Scenario: Kendi yorumunda arama

- **GIVEN** kullanıcı bir cümleye "burası yanlış, aslında tersi" diye
  açıklama yazmıştır
- **WHEN** açıklama kapsamında "aslında tersi" arar
- **THEN** o açıklama, işaretli cümlesiyle ve kaynak notun adıyla birlikte
  sonuçlarda MUST görünür

### Requirement: Etiket araması etiket adlarını bulur

Etiket kapsamı, hesaptaki etiket ADLARINI MUST arar. Her sonuç etiketin
adını ve kaç eşleşmesi olduğunu MUST gösterir. Bir sonuca tıklamak, o
etiketin var olan sonuç görünümünü MUST açar; arama bu görünümün yerine
yeni bir görünüm MUST getirmez.

#### Scenario: Etiket adı aranıyor

- **GIVEN** hesapta `aggregate` adlı bir etiket vardır ve on iki eşleşmesi
  bulunmaktadır
- **WHEN** kullanıcı etiket kapsamında "aggregate" arar
- **THEN** sonuçta etiket adı ve eşleşme sayısı MUST görünür
- **AND** sonuca tıklamak etiketin bütün eşleşmelerini gösteren var olan
  görünümü MUST açar

### Requirement: Arama büyük küçük harf ayrımı yapmaz ve Türkçe katlar

Arama büyük küçük harf ayrımı MUST yapmaz. Harf katlaması TÜRKÇE
kurallarına göre MUST olur: `I` harfi `ı`ya, `İ` harfi `i`ye iner.
Karşılaştırma hiçbir yerde Türkçe'ye duyarsız bir katlamaya MUST
dayanmaz.

#### Scenario: Büyük harfle yazılan sorgu

- **GIVEN** bir notta "Işık hızı sabittir" cümlesi vardır
- **WHEN** kullanıcı "IŞIK" arar
- **THEN** o not MUST bulunur

#### Scenario: Türkçe'nin kendi kuralı korunuyor

- **GIVEN** bir notta "ışık" kelimesi, başka bir notta "ilik" kelimesi
  vardır
- **WHEN** kullanıcı "ISIK" arar
- **THEN** yalnız "ışık" geçen not MUST bulunur, çünkü Türkçe'de `I`
  harfinin küçüğü `ı`dır

### Requirement: Şapka ve noktalar yazılmadan da eşleşir

Türkçe'ye özgü harfler (`ç ğ ö ş ü`) ASCII karşılıklarıyla yazıldığında da
MUST eşleşir. Kullanıcı Türkçe klavyesi olmayan bir yerde de arama MUST
yapabilir.

#### Scenario: Noktasız yazılan sorgu

- **GIVEN** bir notta "Çocuk kitap okuyor" cümlesi vardır
- **WHEN** kullanıcı "cocuk" arar
- **THEN** o not MUST bulunur

### Requirement: Arama tam kelime üzerindedir

Arama kelime birimiyle MUST çalışır; bir kelimenin ortası ya da başı
aranmaz. Bu sınır kullanıcıdan MUST gizlenmez: sonuç çıkmadığında ne
yapabileceği MUST söylenir.

#### Scenario: Kelimenin bir parçası aranıyor

- **GIVEN** bir notta "mimari" kelimesi vardır
- **WHEN** kullanıcı "mim" arar
- **THEN** o not sonuçlarda MUST görünmez

### Requirement: Arama yalnız kendi notlarını tarar

Arama yalnız isteği yapan hesabın notlarını MUST tarar. Hiçbir sorgu
yalnız arama metniyle MUST çalışmaz; her sorgu hesap kimliğiyle birlikte
MUST çalışır. Başka bir hesabın notu hiçbir kapsamda, hiçbir sayıda,
hiçbir parçada MUST görünmez.

#### Scenario: Başkasının notu görünmüyor

- **GIVEN** iki hesap vardır ve ikisinin notlarında da aynı kelime geçiyordur
- **WHEN** biri o kelimeyi arar
- **THEN** yalnız kendi notları MUST döner
- **AND** sonuç sayısı da yalnız kendi notlarını MUST sayar

### Requirement: Arama gövdenin son hâlini görür

Kaydedilmiş bir gövde değişikliği, sonraki aramada MUST görünür. Gövdeden
silinen bir kelime sonraki aramada MUST bulunmaz.

#### Scenario: Yeni yazılan kelime bulunuyor

- **GIVEN** kullanıcı bir notun gövdesine yeni bir kelime yazmış ve not
  kaydedilmiştir
- **WHEN** o kelimeyi arar
- **THEN** not sonuçlarda MUST görünür

#### Scenario: Silinen kelime bulunmuyor

- **GIVEN** kullanıcı bir kelimeyi gövdeden silmiş ve not kaydedilmiştir
- **WHEN** o kelimeyi arar
- **THEN** not sonuçlarda MUST görünmez

### Requirement: Sonuç arama kutusunun altında açılır

Sonuçlar arama kutusunun altından inen bir listede MUST görünür. Liste en
çok sekiz satır MUST gösterir. Sonuç sayısı sekizden fazlaysa listenin
altında bütün sonuçlara giden bir satır MUST olur ve toplam sayıyı MUST
yazar.

#### Scenario: Sekizden fazla sonuç

- **GIVEN** bir sorgunun yirmi sonucu vardır
- **WHEN** kullanıcı arar
- **THEN** listede en çok sekiz satır MUST görünür
- **AND** altında toplam sayıyı yazan ve hepsine giden bir satır MUST olur

### Requirement: Sonuç satırı bulunan yeri gösterir

Her sonuç satırı, kullanıcının o satıra tıklamadan önce doğru sonucu
tanımasına yeter kadar bilgi MUST taşır: kaynak notun adı, notun hangi
konu başlığı altında olduğu, eşleşmenin **hangi sayfada** geçtiği ve
eşleşmenin geçtiği metin parçası. Eşleşen kelime parçanın içinde ayırt
MUST edilir.

#### Scenario: Parça ve vurgu

- **WHEN** gövde kapsamında bir arama sonuç döner
- **THEN** her satır notun adını, konu başlığını ve eşleşmenin geçtiği
  metin parçasını MUST gösterir
- **AND** eşleşen kelime o parçanın içinde ayırt MUST edilir

#### Scenario: Bölümde bulunan sonuç bölümün adını yazar

- **WHEN** eşleşme bir bölümün gövdesinde geçmektedir
- **THEN** satır o bölümün adını MUST gösterir

#### Scenario: Birinci sayfada bulunan sonuç bölüm adı yazmaz

- **WHEN** eşleşme notun kendi gövdesinde geçmektedir
- **THEN** satır bölüm adı göstermez ve notun adı sayfanın adı olarak okunur

### Requirement: Sonuçtan nota gidilir

Bir sonuç satırına tıklamak eşleşmenin bulunduğu **sayfayı** MUST açar ve
sonuç listesi MUST kapanır. Eşleşme bir bölümdeyse o bölümün sayfası, notun
kendi gövdesindeyse birinci sayfa MUST açılır.

#### Scenario: Satıra tıklanıyor

- **WHEN** kullanıcı bir sonuç satırına tıklar
- **THEN** o notun sayfası MUST açılır
- **AND** sonuç listesi MUST kapanır

#### Scenario: Bölümdeki sonuçtan o bölüme gidiliyor

- **WHEN** kullanıcı bir bölümde bulunan sonuç satırına tıklar
- **THEN** o bölümün sayfası MUST açılır

#### Scenario: Silinmiş bölümün sonucu açılamıyor

- **WHEN** kullanıcı, arada silinmiş bir bölümün sonuç satırına tıklar
- **THEN** kaydın varlığı hakkında bir şey söylenmeden bulunamadı yanıtı
  verilir

### Requirement: Sonuç yoksa başka kapsam önerilir

Sorgu seçili kapsamda hiçbir şey bulmazsa, bunu söyleyen bir ileti MUST
görünür ve kullanıcı diğer kapsamları aynı yerden MUST deneyebilir.
Kullanıcı sorguyu yeniden yazmak zorunda MUST kalmaz.

#### Scenario: Yanlış kapsamda arandı

- **GIVEN** kullanıcı bir kelimeyi gövde kapsamında aramış ve sonuç
  çıkmamıştır
- **WHEN** sonuç listesine bakar
- **THEN** bulunamadığını söyleyen bir ileti MUST görünür
- **AND** diğer kapsamlar aynı yerden tek hareketle MUST denenebilir

### Requirement: Bütün sonuçların kendi adresi olur

Bütün sonuçları gösteren görünümün adresi MUST olur; adres aranan sözü ve
kapsamı MUST taşır. Sayfa yenilendiğinde aynı görünüm MUST gelir ve geri
düğmesi kullanıcıyı geldiği yere MUST döndürür.

#### Scenario: Sayfa yenileniyor

- **GIVEN** kullanıcı bütün sonuçlar görünümünü açmıştır
- **WHEN** sayfayı yeniler
- **THEN** aynı sorgu aynı kapsamda MUST görünür

#### Scenario: Geri dönülüyor

- **GIVEN** kullanıcı bir nottan arama yapıp bütün sonuçlar görünümüne
  geçmiştir
- **WHEN** geri düğmesine basar
- **THEN** okuduğu nota MUST döner

### Requirement: Sonuç listesi klavyeyle kapatılır ve gezilir

Sonuç listesi açıkken Esc tuşu listeyi MUST kapatır ve kutudaki yazı MUST
korunur. Liste dışına tıklamak da listeyi MUST kapatır.

#### Scenario: Esc kapatıyor

- **GIVEN** sonuç listesi açıktır
- **WHEN** kullanıcı Esc tuşuna basar
- **THEN** liste MUST kapanır
- **AND** kutudaki sorgu MUST silinmez
