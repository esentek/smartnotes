# skill-forms Specification

## Purpose
Ürünün tanımladığı skill çıktısını etiketli forma çevirerek cümlenin altındaki açıklamaya, uygulama içi LLM çağrısı olmadan yapıştırmayı sağlar.

## Requirements

### Requirement: Skill ürün tarafından tanımlanır
Sistem, kullanıcının serbestçe yeni skill yazmasına ilk sürümde MUST ihtiyaç duymaz. Desteklenen form şemaları ürün tarafından MUST tanımlanır. En az serbest açıklama ve dil anlatımı (çeviri, anlatım, bilinmeyen kelimeler) MUST bulunur. Dil anlatımı zorunlu varsayılan MUST değildir.

#### Scenario: Şablon seçimi
- **WHEN** kullanıcı bir seçime açıklama ekler
- **THEN** serbest yazı veya dil anlatımı formundan birini seçebilir
- **AND** dil formu seçilmeden İngilizce metne çeviri kutusu dayatılmaz

### Requirement: Etiketli çıktı forma dönüşür
Kullanıcı skill çıktısını açıklamaya yapıştırınca sistem, çıktıdaki etiketlere göre görünümü MUST çizer. Tanınan etiketler şemanın alanlarına MUST oturur. Uygulama bir dil modeli API'si MUST çağırmaz.

#### Scenario: Dil formu yapıştırma
- **WHEN** kullanıcı çeviri, anlatım ve kelime etiketleri taşıyan bir çıktıyı yapıştırır
- **THEN** cümlenin altında çeviri, anlatım ve kelime bölümleri ayrı tasarımla görünür

#### Scenario: LLM çağrısı yok
- **WHEN** kullanıcı form yapıştırır
- **THEN** sistem dış bir model servisine istek atmaz

### Requirement: Tanınmayan yapıştırma devam halkasıdır
Yapıştırılan metin bilinen form etiketlerine uymazsa sistem onu serbest zengin yazı halkası olarak MUST ekler.

#### Scenario: Düz metin devamı
- **WHEN** kullanıcı etiket içermeyen bir metni ipliğe yapıştırır
- **THEN** metin yeni bir serbest halka olarak alta eklenir

### Requirement: Form ipliğe eklenir veya halkayı değiştirir
İlk geçerli form ipliği MUST başlatabilir. Sonraki form varsayılan olarak yeni halka MUST olur. Kullanıcı bir halkayı yeni formla MUST değiştirebilir.

#### Scenario: İkinci skill çıktısı
- **WHEN** iplikte dil formu varken kullanıcı ikinci bir çıktı yapıştırır
- **THEN** ikinci çıktı alta yeni halka olarak durur
- **AND** birinci form silinmez
