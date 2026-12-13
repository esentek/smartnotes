# Spec Delta

## MODIFIED Requirements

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
