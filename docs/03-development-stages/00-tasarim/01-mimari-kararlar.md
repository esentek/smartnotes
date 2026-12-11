# Mimari kararlar

- **Tarih:** 2026-12-07
- **Çıktısı:** 30 karar kaydı, kod değil
- **OpenSpec change:** yok (kod yazımından önceki aşama)

## Ne istendi

Kodun nasıl kurulacağının, hangi kütüphanelerin kullanılacağının ve hangi
şeylerin yasak olduğunun **kod yazılmadan önce** yazılması.

Her karar bir dosya. Dosya kararı ve gerekçesini tutar. Bu dosyalara ADR deniyor
— architecture decision record, mimari karar kaydı.

Sebep: ilk sürümde kararlar koda gömülüydü. Niçin öyle yapıldığı hiçbir yerde
yazılı olmadığı için her değişiklikte baştan tartışıldı. Bir kez de geri alındı:
`internal/adapter` klasörü kaldırılırken bütün ağaç dolaşılmak zorunda kaldı.

## Ne yapıldı

30 karar yazıldı: [docs/02-architecture/adr/tr/](../../02-architecture/adr/tr/README.md).
Hepsi **Kabul edildi** durumunda.

Sonradan beş karar daha eklendi; klasörde bugün 35 dosya var. Beşi de
kod yazılırken doğdu, yani baştan görülemeyecek olanlardı: ADR-0031
(terim değişikliği, 03), ADR-0032 (zengin metin gövde, 06), ADR-0033
(resim deposu, 07), ADR-0034 (Türkçe metin karşılaştırma, 08), ADR-0035
(arama karşılaştırması, 09).

Kararlar beş gruba düşüyor.

### 1. Kod nasıl yerleşir (ADR-0002, 0004–0009, 0026)

Mimari yaklaşım **hexagonal**: iş kuralı ortada durur, dış dünya (veritabanı,
web, dosya) kenarda durur ve ikisi arayüz üzerinden konuşur. Faydası: veritabanı
değişince iş kuralına dokunulmaz.

Dört katman ve bağımlılığın tek yönü:

```
  api  ->  application  ->  domain  <-  infrastructure
```

- `domain/` hiçbir şey import etmez. Üçüncü parti kütüphane yasak, `context`
  bile yasak — iptal ve zaman aşımı altyapı kaygısı, iş kuralı değil.
- `application/` dış dünyayı yalnız arayüzle görür: web çerçevesi, veritabanı
  sürücüsü, log buraya girmez.
- `infrastructure/` sürücüyü kullanır.

İki modül var: `identity` ve `notes`. Her modül `internal/` ile kapalı — Go'nun
kendi kuralı başka modülün içine uzanmayı derleme hatasına çeviriyor.

Her kullanım senaryosu (use case) kendi dosyasında. Veritabanına **yazıyorsa**
`command/`, yalnız **okuyorsa** `query/`. `service.go` yazılmıyor: ilk sürümde
tek bir `Services` struct'ı yedi depoyu ve otuz use case'i taşıyordu.

Bağımlılıklar elle bağlanıyor, kütüphane kullanılmıyor: her modülün `module.go`
dosyası kendi parçalarını kurar, `main.go` modülleri bağlar.

### 2. Teknoloji (ADR-0003, 0010, 0017–0019, 0025, 0028)

| Ne | Seçim | Gerekçe |
|---|---|---|
Dil | Go | Tek çalıştırılabilir dosya, bağımlılık kurulumu yok |
Web çerçevesi | Fiber v3 | Jenerik destekli sürüm; `Serve[I,O]` buna dayanıyor |
Veritabanı | MongoDB | Not = tek doküman; açıklama ve etiket gömülü duruyor |
Log | zap | Yapılandırılmış log; sır yazılmaz |
Yapılandırma | viper + `config.yaml` | Sır ortam değişkeninde, davranış dosyada |
İstemci | React (web) | Masaüstü ve mobil klasörleri boş |

ODM (object-document mapper, nesne-doküman eşleyici) kullanılmıyor — resmi
sürücü doğrudan kullanılıyor.

Test dört seviyeli ve standart kütüphaneyle yazılıyor; veritabanı testleri
gerçek MongoDB'ye karşı koşuyor (testcontainers).

### 3. Veri ve sahiplik (ADR-0011–0013, 0015)

- **Not bir tutarlılık sınırı.** Açıklama, açıklama halkası ve etiket notun
  içinde gömülü duruyor; ayrı koleksiyon değil.
- **Hiçbir sorgu yalnız `_id` ile çalışmaz.** Her sorgu kullanıcı kimliğiyle
  birlikte çalışır ve her index `userId` ile başlar. Bu, hesapların
  birbirinin defterini görmemesinin tek garantisi.
- Biçim doğrulaması `api/` katmanında, iş kuralı `domain/` katmanında.

### 4. Güvenlik (ADR-0020, 0021, 0027 ve sonraki 0029, 0030)

[ADR-0027](../../02-architecture/adr/tr/0027-guvenlik-tabani.md) kuralların tek
listesi. İki tanesi ilk sürümde yaşanmış açıklardan geliyor:

- **Dışa ağ çağrısı yasağı.** Sunucu internete çıkmaz. İlk sürümde sayfa
  başlığı çekiliyordu ve bu SSRF açığıydı. Yasak artık import testiyle
  zorlanıyor: `modules/` ağacında `net/http` ve `net/url` yasak.
- **`innerHTML` yasağı.** Kullanıcı metni HTML'e çevrilip basılmaz, React
  elemanına ayrıştırılır. İlk sürümde buradan gelen bir enjeksiyon açığı
  oturum jetonunu okuyabiliyordu.

Oturum tasarımı iki karar sonra yeniden yazıldı
([ADR-0029](../../02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md),
[ADR-0030](../../02-architecture/adr/tr/0030-acik-kayit-ve-eposta-dogrulama.md)).
Ayrıntı 02. aşamada.

### 5. Yazım disiplini (ADR-0001, 0014, 0022–0024)

- **Dosya başlığı zorunlu:** her kod dosyasının başında `ROL` ve `KALIP`
  satırları, o dosyanın hexagonal haritadaki yerini söylüyor. Klasör ve dosya
  adları "port" / "adapter" kelimelerini taşımıyor; eşleme yalnız yorumda
  yaşıyor.
- **Hata tek tipte:** `pkg/apperr`. Log yalnız kenarda yazılır.
- **Yol biçimi:** `/api/v1`, kaynak odaklı, uç başına tek iş.
- **Dil:** kod ve test adları İngilizce, anlatım Türkçe. İş teriminin İngilizce
  karşılığı kodda tek başına seçilmiyor, önce sözlüğe yazılıyor.
- **Yaşamış karar silinmez ve yerinde düzeltilmez.** Değişiklik yeni bir ADR
  olarak yazılır.

Son kural bu aşamada bir kez uygulandı:
[ADR-0013](../../02-architecture/adr/tr/0013-kimlik-dogrulama-ve-oturum.md)'ün
iki maddesi — jeton biçimi ve taşındığı yer — ADR-0029 ile değişti. ADR-0013'ün
gövdesine dokunulmadı, başına hangi maddenin nereye taşındığı yazıldı, geri
kalanı yürürlükte kaldı.

## Bu aşamanın asıl çıktısı

Kararların yazılı olması tek başına bir şey yapmıyor. `domain/` katmanının
üçüncü parti kütüphane import etmemesi bu aşamanın sonunda hâlâ bir temenniydi;
ihlal edildiğinde kimse farketmezdi.

Zorlama 01. aşamada geldi — `modules/arch_test.go`.

## Sırada ne var

Kararları zorlayan araçların ve kodun yaşayacağı ağacın kurulması —
[01-temel](../01-temel/01-temel.md).
