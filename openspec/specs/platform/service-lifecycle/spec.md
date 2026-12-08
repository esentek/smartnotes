# platform/service-lifecycle Specification

## Purpose

Arka ucun ayağa kalkması, hazır olup olmadığının dışarıdan sorulabilmesi ve
durdurulması. Hangi koşulda açılmayı reddediyor, kapanırken çalışan işlere ne
oluyor, bir istek beklenmedik biçimde çökünce uygulama ayakta kalıyor mu.

## Requirements

### Requirement: Index hazır olmadan istek kabul edilmemesi

Arka uç, veritabanı index'leri kurulmadan hiçbir istemci isteği kabul MUST
etmez. Index kurulumu açılış sırasında otomatik uygulanır ve HTTP sunucusu
istek almaya başlamadan önce MUST tamamlanır.

Gerekçe: index'ler kurulmadan `unique` kısıtı ve süre aşımına dayalı silme
çalışmıyor, sorgular tarama yapıyor. Açılmayan bir uygulama, yanlış cevap veren
bir uygulamadan iyidir.

#### Scenario: Index kurulumu başarılı

- **WHEN** arka uç başlatılır ve index kurulumu başarıyla tamamlanır
- **THEN** HTTP sunucusu istek almaya başlar

#### Scenario: Index kurulumu başarısız

- **WHEN** index kurulumu hata verir
- **THEN** uygulama açılmaz ve sıfırdan farklı bir çıkış koduyla sonlanır
- **AND** hangi adımda başarısız olduğu log'a yazılır
- **AND** HTTP sunucusu hiç başlatılmaz

#### Scenario: Veritabanına ulaşılamıyor

- **WHEN** arka uç başlatılır ve veritabanına bağlanılamaz
- **THEN** uygulama açılmaz ve sıfırdan farklı bir çıkış koduyla sonlanır
- **AND** HTTP sunucusu hiç başlatılmaz

### Requirement: Canlılık ve hazırlık ayrı sorulabilmesi

Arka uç iki ayrı sağlık kontrolü ucu MUST sunar: süreç ayakta mı, ve istek
alabilir durumda mı. İkisi ayrı MUST olmalıdır, çünkü "ayakta ama hazır değil"
gerçek bir durumdur — açılışta index'ler kurulurken süreç ayaktadır ama istek
kabul etmemelidir.

Bu uçlar kimlik doğrulaması MUST istemez ve istemci sözleşmesinin sürümlenen
parçası MUST değildir.

#### Scenario: Süreç ayakta

- **WHEN** canlılık ucuna istek gelir ve süreç çalışıyorsa
- **THEN** `200` döner
- **AND** cevap veritabanına ya da başka bir dış servise bağımlı değildir

#### Scenario: Hazır

- **WHEN** hazırlık ucuna istek gelir, veritabanı erişilebilir ve index'ler
  kuruluysa
- **THEN** `200` döner

#### Scenario: Ayakta ama hazır değil

- **WHEN** hazırlık ucuna istek gelir ama veritabanı erişilemez
- **THEN** `503` döner
- **AND** canlılık ucu aynı anda yine `200` döndürmeye devam eder

#### Scenario: Sağlık ucu kimlik istemez

- **WHEN** her iki sağlık ucuna kimlik bilgisi olmadan istek gelir
- **THEN** istek reddedilmez

### Requirement: Kapanışta çalışan işin bitirilmesi

Arka uç bir durdurma sinyali aldığında yeni istek almayı MUST bırakır, çalışan
istekleri MUST bitirir ve sonra MUST sonlanır. Kullanıcı bir kaydetme işlemi
sırasında uygulama kapanırsa kaydın olup olmadığını bilemez; bu durum
engellenmelidir.

Bekleme süresiz MUST olmaz: tanımlı bir süre sonunda süreç yine sonlanır ve bu
durum log'a MUST yazılır.

Kapanış sırası değiştirilemez: HTTP sunucusu veritabanı bağlantısından ÖNCE
MUST kapanır.

#### Scenario: Çalışan istek bitirilir

- **WHEN** bir istek işlenirken durdurma sinyali gelir
- **THEN** o istek tamamlanır ve yanıtı döner
- **AND** süreç ondan sonra sonlanır

#### Scenario: Yeni istek alınmaz

- **WHEN** durdurma sinyali geldikten sonra yeni bir istek gelir
- **THEN** istek kabul edilmez

#### Scenario: Bekleme süresi dolar

- **WHEN** çalışan bir istek tanımlı bekleme süresi içinde bitmez
- **THEN** süreç yine sonlanır
- **AND** sürenin dolduğu log'a yazılır

#### Scenario: Veritabanı bağlantısı sonra kapanır

- **WHEN** durdurma sinyali gelir
- **THEN** HTTP sunucusu veritabanı bağlantısından önce kapanır

### Requirement: Bir handler panikleyince uygulamanın düşmemesi

Bir istek işlenirken beklenmeyen bir çökme olursa süreç MUST sonlanmaz. O istek
hata yanıtı MUST alır ve çökme log'a MUST yazılır.

#### Scenario: Handler panikler

- **WHEN** bir istek işlenirken handler panikler
- **THEN** o istek `500` alır
- **AND** süreç ayakta kalır ve sonraki istekleri karşılamaya devam eder
- **AND** çökmenin yolu ve yığın izi log'a yazılır
