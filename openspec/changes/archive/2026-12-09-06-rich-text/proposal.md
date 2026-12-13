# Proposal

## Why

Ürün hedefi şu: **önce standart bir not uygulaması, farkı açıklama
katmanı.** Standart bir not uygulaması zengin metindir — metni seçip
kalınlaştırabilmek, rengini ve boyutunu değiştirebilmek temel işlevdir,
eklenti değil.

Bugünkü gövde düz metin. Yapıştırılan makalenin biçimi hiç değiştirilemiyor
ve 05'te kurulan yüzey, gövdeye dokunulamadığı için yarım kalıyor:

```
simdi      yapistir -> oldugu gibi durur
istenen    yapistir -> sec, kalinlastir, renklendir, boyutunu degistir
```

Yerleşim de buna hazır değil. Not sayfasının künyesi gereğinden yüksek,
biçimlendirme araçlarının oturacağı bir yer yok ve gövde sayfanın yalnız
bir bölümünü kullanıyor.

## Ne bu change'in içinde

**Tek change, iki parça.** Ayrılmadılar çünkü biri olmadan diğeri
görünmüyor: palet oturacağı yeri yerleşimden alıyor, yerleşim de
doldurulacak paleti bekliyor. Ayrıca `04-reading-notes`,
`05-not-yuzeyi` ve bir de `not-duzeni` adında üçüncü bir change, aynı
işin üç ayrı adı olarak okunuyordu.

### 1. Yerleşim

- Künye daraltılır: başlık yukarı çekilir, dikey boşluklar azaltılır.
- İşlemler menüsü (üç nokta) **başlığın soluna**, aynı satıra geçer.
- Künyenin sağına dikey bir ayırıcı girer; sağ taraf biçimlendirme
  araçlarına ayrılır.
- Künyeyi gövdeden ayıran yatay çizginin **altında, sağda** bir etiket
  rayı çizilir: `# Etiketler` başlığı ve sürüklenerek genişletilebilen bir
  kenar. **İçi bu change'de boş** — etiket verisi açıklamaya bağlı ve
  `tag-index` yeteneğine ait.
- Gövde, sol ağaç rayı ile sağ etiket rayının **arasındaki alanın
  tamamını** kaplar. `42rem` okuma ölçüsü not sayfasından kalkar.

### 2. Zengin metin

- Gövde düz metin olmaktan çıkar. Desteklenen biçimler: kalın, italik,
  altı çizili, üstü çizili, yazı rengi, vurgu
  rengi, yazı tipi, yazı boyutu, noktalı ve numaralı liste, bağlantı,
  biçimi temizle, geri al ve yinele.
- Biçimlendirme bir **editör kütüphanesiyle** yapılır (Lexical ya da
  TipTap; design.md karara bağlıyor). Elle `contenteditable` yazmak bir
  özellik değil, ayrı bir proje.
- Saklanan biçim dizeden **belgeye** döner. Arka uçta alan, doğrulama ve
  uzunluk sınırı yeniden tanımlanır.
- Belge sunucuda **beyaz listeye göre doğrulanır**: tanınmayan düğüm ve
  işaret tipleri atılır.
- Bağlantı şemaları `http` ve `https` ile sınırlı kalır — editörün kendi
  varsayılan davranışına güvenilmez (ADR-0021).
- Kararlar yeni bir ADR olarak yazılır. **BREAKING:** `Note.Body` artık
  düz metin değil.

## Kapsam dışı

- **Etiket verisi.** Ray çizilir, içi boş kalır. Etiket açıklamaya
  takılıyor (`01-kullanici-akislari` → 7) ve `tag-index` yeteneğine ait.
- **Açıklama** (`inline-annotations`). Bu change'den sonra gelir ve
  açıklama işaretlerini editörün mark sistemine oturtur; aralık tabanlı
  saklama ve `Realign` planı düşer.
- **Dosya ve resim yükleme.** Ürün tanımında kapsam dışı; video yalnız
  link olarak gömülür.
- **Tablo, başlık seviyeleri, kod bloğu.** İstenenler listelendi: kalın,
  altı çizili, renk, zemin, boyut, yazı tipi. Kapsamlı bir kelime
  işlemci hedeflenmiyor.

## Capabilities

### New Capabilities

Yok. Yetenek sayısı dokuzda kalıyor
(`docs/01-project-design/02-yetenekler/`).

### Modified Capabilities

- `reading-notes`: gövdenin biçimi değişiyor. `Gövde biçimi` maddesi
  ("düz metin MUST olarak saklanır") yürürlükten kalkıyor ve yerine
  biçimli gövdenin kuralları geliyor: izin verilen biçim kümesi, sunucu
  tarafında beyaz liste doğrulaması, uzunluk sınırının neye göre
  sayıldığı. `İstemcide not sayfası` ve `Not işlemleri tek menüde
  toplanır` maddeleri yeni yerleşime göre değişiyor.

## Impact

**Arka uç** — `modules/notes`: `Note.Body` tipi, `ValidateBody`, gövde
güncelleme ucu, belge doğrulayıcı (yeni), uzunluk sınırı.

**Mevcut veri:** şu an saklanan gövdeler düz metin. Düz metni belgeye
çeviren bir yol gerekiyor; design.md bunu karara bağlıyor.

**İstemci** — `NotePage`, `NoteActions`, `Desk`, `ui/sidebarWidth`
(ikinci ray için parametreli hâle geliyor), `security.test.js` (ikinci
depo anahtarı açık listeye eklenir, desen gevşetilmez), yeni editör
bileşeni ve araç çubuğu.

**Yeni bağımlılık:** editör kütüphanesi. Proje şu an üç paketle koşuyor.

**Belgeler:** yeni ADR, `03-sozluk` içindeki `gövde | düz metin` satırı.
