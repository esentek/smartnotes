# platform/configuration Specification

## Purpose

Uygulamanın ayarlarını nereden okuduğu, sırların diğer ayarlardan nasıl ayrı
tutulduğu ve eksik ya da geçersiz ayar karşısındaki davranışı.

## Requirements

### Requirement: Sırların diğer ayarlardan ayrı tutulması

Sızdığında zarar veren ayarlar (veritabanı bağlantı dizgisi gibi) sürüm
kontrolüne giren bir dosyada MUST durmaz. Bu ayarlar ortam değişkeninden MUST
okunur.

Davranışı belirleyen ayarlar (dinlenen adres, bekleme süreleri, log seviyesi)
sürüm kontrolüne giren bir yapılandırma dosyasında MUST durabilir.

Depoda bir örnek dosya MUST bulunur ve bu dosya yalnız ayar **adlarını** MUST
listeler, değer MUST taşımaz.

#### Scenario: Sır dosyada durmaz

- **WHEN** depo içeriği incelenir
- **THEN** veritabanı bağlantı dizgisi hiçbir sürümlenen dosyada bulunmaz

#### Scenario: Örnek dosya değer taşımaz

- **WHEN** örnek ayar dosyası okunur
- **THEN** ayar adları görünür
- **AND** hiçbir gerçek değer bulunmaz

### Requirement: Ayar kaynaklarının öncelik sırası

Aynı ayar birden fazla kaynakta tanımlıysa öncelik sırası şu MUST olur: ortam
değişkeni, sonra yapılandırma dosyası, sonra kodda yazılı varsayılan.

Ortam değişkeninin kazanması gerekir, çünkü konteyner kurulumunda tek müdahale
yolu odur.

#### Scenario: Ortam değişkeni dosyayı ezer

- **WHEN** bir ayar hem ortam değişkeninde hem yapılandırma dosyasında tanımlı
- **THEN** ortam değişkenindeki değer kullanılır

#### Scenario: Dosya varsayılanı ezer

- **WHEN** bir ayar yalnız yapılandırma dosyasında tanımlı
- **THEN** dosyadaki değer kullanılır, kodda yazılı varsayılan kullanılmaz

### Requirement: Eksik veya geçersiz ayarın açılışta yakalanması

Zorunlu bir ayar eksikse ya da değeri okunamıyorsa uygulama MUST açılmaz.
Eksik ayar için sessiz bir varsayılana düşmek MUST yasaktır.

Hangi ayarın eksik ya da geçersiz olduğu log'a MUST yazılır.

Gerekçe: ilk sürümde veritabanı bağlantı dizgisi eksikse uygulama sessizce
bellek içi depoyla açılıyordu; kullanıcı not yazıyor, uygulama kapanınca hepsi
kayboluyordu ve hiçbir uyarı yoktu.

#### Scenario: Zorunlu ayar eksik

- **WHEN** veritabanı bağlantı dizgisi tanımlı değilken uygulama başlatılır
- **THEN** uygulama açılmaz ve sıfırdan farklı bir çıkış koduyla sonlanır
- **AND** hangi ayarın eksik olduğu log'a yazılır
- **AND** HTTP sunucusu hiç başlatılmaz

#### Scenario: Ayar değeri geçersiz

- **WHEN** süre bekleyen bir ayara sayıya çevrilemeyen bir değer verilir
- **THEN** uygulama açılmaz
- **AND** hangi ayarın geçersiz olduğu log'a yazılır

#### Scenario: Yedek depoya düşmez

- **WHEN** veritabanına ulaşılamaz
- **THEN** uygulama bellek içi ya da başka bir yedek depoyla açılmaz

### Requirement: Ayarların tek yerde okunması

Ayarlar tek bir yerde MUST okunur ve tipli bir yapı olarak MUST sunulur.
Uygulamanın başka hiçbir yeri ortam değişkenini doğrudan MUST okumaz.

#### Scenario: Tek okuma noktası

- **WHEN** kod ağacı incelenir
- **THEN** ortam değişkeni okuma işlemi yalnız yapılandırma paketinde bulunur
