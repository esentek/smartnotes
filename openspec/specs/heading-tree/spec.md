# heading-tree Specification

## Purpose
Kullanıcının konuları iç içe başlıklar halinde düzenlemesini ve her başlıkta dört okuma statüsünü hazır bulundurmasını sağlar.

## Requirements

### Requirement: İç içe başlık
Sistem, kullanıcının başlık oluşturmasına, yeniden adlandırmasına ve bir başlığı başka başlığın altına taşımasına MUST izin verir. Derinlik sınırı ürünü kilitleyecek kadar dar MUST olmamalıdır; esnek iç içe yapı MUST desteklenir.

#### Scenario: Alt başlık açma
- **WHEN** kullanıcı "Yazılım" altında "Yazılım Mühendisliği" oluşturur
- **THEN** sol ağaçta Yazılım'ın altında yeni başlık görünür

#### Scenario: Başlığı taşıma
- **WHEN** kullanıcı bir alt başlığı başka bir üst başlığın altına taşır
- **THEN** taşınan başlık ve içeriği yeni yerde durur
- **AND** eski yerde kalmaz

### Requirement: Başlık hem alt başlık hem not barındırır
Bir başlığın altında aynı anda alt başlık ve not MUST bulunabilir. Notlar yalnızca en uç başlıkta durmak zorunda değildir.

#### Scenario: Genel başlığa not
- **WHEN** kullanıcı "Yazılım" altında hem alt başlık hem not ekler
- **THEN** ikisi de o başlığın altında görünür

### Requirement: Her başlıkta dört statü
Sistem her başlıkta şu dört sistem statüsünü MUST gösterir: Tekrar Okunacaklar, Okunacaklar, Okunanlar, Okunmayacaklar. Kullanıcı bu dört adı silip değiştiremez.

#### Scenario: Yeni başlıkta statüler
- **WHEN** kullanıcı yeni bir başlık oluşturur
- **THEN** o başlığın altında dört statü hazır görünür

### Requirement: Dolu başlık silinmez
Sistem, altında not veya alt başlık bulunan bir başlığın silinmesini MUST reddeder. Silme ancak içi boşken MUST kabul edilir.

#### Scenario: Dolu başlığı silme denemesi
- **WHEN** kullanıcı içinde not olan bir başlığı silmek ister
- **THEN** silme gerçekleşmez
- **AND** kullanıcı önce içini boşaltması gerektiğini görür

#### Scenario: Boş başlığı silme
- **WHEN** kullanıcı altında not ve alt başlık olmayan bir başlığı siler
- **THEN** başlık ağaçtan kalkar
