# inline-annotations Specification

## Purpose
Kullanıcının gövdedeki herhangi bir parçayı seçip altına, paragrafın içinde açılıp kapanan bir açıklama ipliği bağlamasını sağlar.

## Requirements

### Requirement: Seçime bağlı açıklama
Sistem, kullanıcının gövdeden sürükleyerek seçtiği kelime, ifade veya cümleye açıklama bağlamasına MUST izin verir. Bağ, tüm cümleye değil yalnızca seçilen aralığa MUST aittir. Üst üste binen iki seçim MUST kabul edilmez.

#### Scenario: İfade seçme
- **WHEN** kullanıcı bir cümlenin ortasındaki ifadeyi seçer ve açıklama ekler
- **THEN** yalnızca o ifade işaretlenir
- **AND** cümlenin geri kalanı işaretlenmez

### Requirement: Kapalıyken renk, tıklayınca açılma
İşaretli parça kapalıyken MUST renkle ayırt edilir. Kutulu çerçeve veya zorunlu ikon MUST kullanılmaz. Parçaya tıklanınca açıklama o parçanın hemen altında, paragraf akışının içinde MUST açılır; tekrar tıklanınca MUST kapanır.

#### Scenario: Açma ve kapama
- **WHEN** kullanıcı renkli parçaya tıklar
- **THEN** açıklama kutu olmadan seçimin altında görünür
- **WHEN** kullanıcı aynı parçaya yeniden tıklar
- **THEN** açıklama gizlenir ve parça renkli kalır

### Requirement: Açıklama ipliği
Bir seçimin açıklaması tek kutu değil iplik MUST olur. Yeni içerik varsayılan olarak ipliğin altına MUST eklenir. Kullanıcı herhangi bir halkayı MUST değiştirebilir veya silebilir.

#### Scenario: Devam ekleme
- **WHEN** kullanıcı mevcut açıklamaya yeni bir parça ekler
- **THEN** yeni parça öncekinin altında durur
- **AND** önceki halka silinmez

#### Scenario: Halkayı değiştirme
- **WHEN** kullanıcı ipliğin ilk halkasını yeni içerikle değiştirir
- **THEN** o halka güncellenir
- **AND** diğer halkalar yerinde kalır

### Requirement: Zengin yazı ve video linki
Açıklama halkası birden fazla paragraf, kalın yazı, liste ve link MUST barındırabilir. Kullanıcı YouTube veya Vimeo adresini MUST yapıştırabilir; sistem bu adresi açıklamanın içinde oynatıcı olarak MUST gösterir. Video dosyası yükleme bu yetenekte MUST yoktur.

#### Scenario: Video linki
- **WHEN** kullanıcı açıklamaya geçerli bir YouTube adresi yapıştırır
- **THEN** açıklama açıkken video oynatıcı görünür

### Requirement: Boyalı metni silerken onay
Kullanıcı işaretli metni gövdeden silmeye kalkınca sistem MUST onay ister. Onaylanırsa seçim ve tüm açıklama ipliği MUST silinir. Vazgeçilirse metin ve açıklama MUST kalır.

#### Scenario: Onaylı silme
- **WHEN** kullanıcı boyalı bir parçayı silmek ister ve onaylar
- **THEN** o parça gövdeden kalkar
- **AND** bağlı açıklama ipliği de kalkar

#### Scenario: Vazgeçme
- **WHEN** kullanıcı boyalı parçayı silmek ister ve vazgeçer
- **THEN** parça ve açıklama durur
