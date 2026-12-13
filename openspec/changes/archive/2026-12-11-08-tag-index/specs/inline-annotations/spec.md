# Spec Delta

## REMOVED Requirements

### Requirement: Açıklama metni silmeden kaldırılabilir

Bu gereksinimin "onay MUST istenmez" hükmü düştü. Kullanıcı deneyinde
şu görüldü: kaldırılan şey yalnız bir işaret değil, kutudaki bütün
yazılar ve etiketler. Çöp kutusu olmadığı için (ADR-0010) onaysız
kaldırma geri dönüşsüz kayıp demekti.

Yerine "Açıklama kaldırılmadan önce ne gideceği sorulur" geldi. Metnin
yerinde kalması ve komşu açıklamaların etkilenmemesi DEĞİŞMEDİ; o
senaryolar yeni gereksinimde aynen duruyor.

## ADDED Requirements

### Requirement: Açıklama kaldırılmadan önce ne gideceği sorulur

Kullanıcı bir açıklamayı, bağlı olduğu metni silmeden kaldırabilmelidir.
Kaldırmadan önce onay MUST istenir ve onay, kutudaki yazıların ve
etiketlerin sayısını MUST söyler. Kaldırma gerçekleşince işaret ve iplik
MUST gider, metin yerinde MUST kalır.

#### Scenario: Açıklama kaldırılıyor, metin kalıyor

- **WHEN** kullanıcı bir açıklamayı kaldırır ve onaylar
- **THEN** o parçanın açıklama işareti gider
- **AND** parçanın metni ve diğer biçimleri yerinde kalır
- **AND** ipliğin halkaları da gider

#### Scenario: Onay ne gideceğini sayıyor

- **WHEN** kullanıcı iki yazısı ve bir etiketi olan bir kutuyu kaldırmak
  ister
- **THEN** onay iki yazıyı ve bir etiketi birlikte sayar

#### Scenario: Yalnız etiketli kutuda onay etiketi söylüyor

- **WHEN** kullanıcı hiç yazısı olmayan, yalnız etiketli bir kutuyu
  kaldırmak ister
- **THEN** onay etiketlerin gideceğini söyler

#### Scenario: Etiketin başka notlarda kalacağı yazıyor

- **WHEN** etiketli bir kutunun kaldırma onayı açılır
- **THEN** aynı etiket adlarının başka notlardaki cümlelerde kalacağı
  yazılır

#### Scenario: Vazgeçilince hiçbir şey gitmiyor

- **WHEN** kullanıcı kaldırma onayından vazgeçer
- **THEN** açıklama, yazıları ve etiketleri yerinde kalır

#### Scenario: Komşu açıklamalar etkilenmiyor

- **WHEN** üç açıklaması olan bir notta biri kaldırılır
- **THEN** diğer ikisi ve iplikleri olduğu gibi kalır
