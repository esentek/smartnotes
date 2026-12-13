# Spec Delta

## MODIFIED Requirements

### Requirement: İplik halkalardan oluşur

Bir açıklama tek kutu değil, sıralı halkalardan oluşan bir ipliktir. Yeni halka
ipliğin sonuna MUST eklenir. Her halka tek tek MUST değiştirilir ve MUST silinir;
bir halkanın silinmesi diğerlerini MUST etkilemez.

İplik üç parça hâlinde MUST çizilir: **Etiketler**, **Açıklamalar**, **Dil notu**.
Parçaların sırası kullanıcı tarafından MUST değiştirilebilir ve verilen sıra MUST
saklanır. Halkaların sıra numaraları bu işlemden MUST etkilenmez.

#### Scenario: Halka sona ekleniyor

- **WHEN** kullanıcı iki halkası olan bir ipliğe yeni halka ekler
- **THEN** yeni halka ipliğin sonunda, var olan ikisinden sonra görünür

#### Scenario: Tek halka değiştiriliyor

- **WHEN** kullanıcı üç halkalı bir ipliğin ortadaki halkasını değiştirir
- **THEN** yalnız o halkanın içeriği değişir
- **AND** diğer iki halka olduğu gibi kalır

#### Scenario: Tek halka siliniyor

- **WHEN** kullanıcı üç halkalı bir ipliğin ortadaki halkasını siler
- **THEN** iplik iki halkayla kalır ve sırası korunur

#### Scenario: Son halka silinince açıklama duruyor

- **WHEN** kullanıcı bir ipliğin tek kalan halkasını siler
- **THEN** açıklama ve işareti yerinde kalır, iplik boş olur

#### Scenario: Parça sırası değiştiriliyor ve kalıyor

- **WHEN** kullanıcı Dil notu parçasını Açıklamalar parçasının üstüne taşır
- **THEN** iplik yeni sırada çizilir
- **AND** iplik kapanıp açıldığında sıra aynı kalır

#### Scenario: Sıra değiştirmek halka numarasını kaydırmıyor

- **WHEN** kullanıcı parçaların sırasını değiştirir
- **THEN** halkaların sıra numaraları değişmez

#### Scenario: Sıra kaydı yoksa varsayılan düzene düşülüyor

- **WHEN** bir ipliğin saklanmış parça sırası yoktur ya da tanınmayan bir parça
  adı taşır
- **THEN** iplik varsayılan düzende çizilir: Etiketler, Açıklamalar, Dil notu

### Requirement: Halka biçimli metin taşır

Halkanın içeriği türüne göre MUST değişir.

**Serbest halka** biçimli metin MUST barındırır: paragraf, kalın yazı, liste ve
link. İçeriği gövdeyle aynı biçim kümesinden MUST geçer ve sunucu tarafında aynı
kuralla MUST doğrulanır.

**Dil notu** biçimli metin değil, şemasının alanlarını MUST taşır. Alanları düz
metin taşır ve gövdenin biçim kümesinden geçmez; doğrulaması şemasına göre yapılır
(`skill-forms`).

#### Scenario: Halka biçimli metin kabul ediyor

- **WHEN** kullanıcı bir serbest halkaya kalın yazı, liste ve link içeren metin
  yazar
- **THEN** halka bu biçimleri koruyarak kaydedilir

#### Scenario: Tanınmayan biçim atılıyor

- **WHEN** bir serbest halkanın içeriğinde sunucunun tanımadığı bir düğüm ya da
  biçim gelir
- **THEN** o düğüm ya da biçim atılır ve metin içeriği korunur

#### Scenario: Dil notu şema alanlarını taşıyor

- **WHEN** bir dil notu kaydedilir
- **THEN** içeriği şemasının alanları olarak saklanır
- **AND** gövdenin biçim beyaz listesinden geçirilmez

#### Scenario: Tanınmayan halka türü reddediliyor

- **WHEN** serbest halka ve dil notu dışında bir türde halka kaydedilmek istenir
- **THEN** istek reddedilir

## ADDED Requirements

### Requirement: İpliğin parçaları açılıp kapanır

Açıklamalar ve Dil notu parçaları açılıp MUST kapanır ve **kapalı** MUST gelir.
Kapalı parçanın başlığı kaç halka taşıdığını MUST yazar. Boş parça hiç MUST
çizilmez. Kullanıcı ipliği belli bir iş niyetiyle açtıysa o işin parçası açık MUST
gelir.

#### Scenario: Parçalar kapalı geliyor

- **WHEN** kullanıcı işarete tıklayarak iki serbest halkası ve bir dil notu olan
  bir ipliği açar
- **THEN** Açıklamalar ve Dil notu parçaları kapalı görünür
- **AND** her kapalı başlık kaç halka taşıdığını yazar

#### Scenario: Boş parça çizilmiyor

- **WHEN** bir açıklamanın dil notu yoktur
- **THEN** Dil notu parçası hiç görünmez

#### Scenario: Niyetle açılan parça açık geliyor

- **WHEN** kullanıcı açıklama ekleme niyetiyle ipliği açar
- **THEN** Açıklamalar parçası açık gelir
- **AND** Dil notu parçası kapalı kalır

#### Scenario: Parça açılıp kapanınca içerik kaybolmuyor

- **WHEN** kullanıcı bir parçayı kapatıp tekrar açar
- **THEN** parçanın halkaları içeriğiyle ve sırasıyla yerinde durur
