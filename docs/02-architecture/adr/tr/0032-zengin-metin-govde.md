# ADR-0032 — Zengin metin gövde ve beyaz liste

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-09
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi + teknoloji seçimi
- **İlgili:** [ADR-0020](0020-disa-ag-cagrisi-yasagi.md), [ADR-0021](0021-istemci-guvenligi.md), [ADR-0022](0022-api-sozlesmesi.md), [ADR-0027](0027-guvenlik-tabani.md)

## Bağlam

Not gövdesi düz metindi. `reading-notes` spec'i şöyle diyordu: *"Gövde düz
metin MUST olarak saklanır; biçimlendirme işaretlemesi MUST yorumlanmaz."*

Ürün hedefi bunu kaldırdı: **önce standart bir not uygulaması, farkı
açıklama katmanı.** Standart bir not uygulamasında metni seçip
kalınlaştırmak, rengini ve boyutunu değiştirmek temel işlevdir, eklenti
değil.

Üç kısıt seçeneği daraltıyordu:

```
ADR-0021   ham HTML basmak yasak. ZENGIN METIN YASAK DEGIL —
           kararin kendi metni "zengin yazi React elemanlarina
           ayristirilarak cizilir" diyor.

ADR-0020   sunucu disariya istek atmiyor.

goc        mekanizmasi YOK. Mongo semasiz; bugune kadar yalniz
           acilista index kuruluyor.
```

Dördüncü kısıt sonradan belirdi ve editör seçimini belirledi: **gövde
ileride paylaşım yoluyla başka bir hesabın tarayıcısında çizilecek**
(`note-sharing`). O gün kötü hazırlanmış bir belge başkasına zarar verir,
yani saklanan şeyin sunucuda doğrulanabilir olması şart.

## Karar

**Gövde biçimli bir belge olarak saklanır.** Desteklenen biçimler: kalın,
italik, altı çizili, üstü çizili, yazı rengi, vurgu rengi, yazı tipi, yazı
boyutu, başlık (1–3), noktalı ve numaralı liste, yapılacaklar listesi,
alıntı, satır içi kod, kod bloğu, hizalama, bağlantı.

**Editör TipTap'tır** (ProseMirror üstünde, MIT, 3.x kararlı ana sürüm).

**Belge Mongo'da alt belge olarak durur**, dize olarak değil.

**Beyaz liste sunucudadır ve Go tipinin kendisidir.** Üç kat:

```
1. YAPI      tanimsiz alanlar cozumlenmiyor, dusuyor
2. TIP ADI   dugum ve isaret adlari sabit kumeye karsi
3. NITELIK   her tipin nitelikleri ayri dogrulaniyor
```

**Tanınmayan düğüm atılır, hata döndürülmez** — ve çocukları kurtarılır.
İstemci sürümü ilerlediğinde sunucunun tanımadığı bir tip gelebilir;
bütün kaydı reddetmek kullanıcının yazdığını kaybettirir.

**Renk yalnız `#rrggbb`. Yazı boyutu yalnız tam sayı `px`, 8–96 arası.**
Serbest CSS kabul edilmez: `url(...)`, `expression(...)`, `var(...)`,
`calc(...)` aynı kapıdan girerdi.

**Bağlantı şeması `http` ve `https` ile sınırlıdır** ve bu sınır
editörün varsayılanına bırakılmaz.

**Uzunluk sınırı metin içeriği üzerinden sayılır**, belgenin ağırlığı
üzerinden değil. Düz metin saklanmaz, türetilir.

**Okuma yolu iki biçimi de kabul eder, yazma yolu her zaman belge yazar.**
Göç mekanizması yok; eski dize gövdeler okunurken tek paragraflı belgeye
sarılır ve nota ilk dokunulduğunda dönüşür.

## ADR-0021'den ne düşüyor, ne duruyor

**Hiçbir maddesi düşmüyor.** Yürürlükte kalanlar:

- `dangerouslySetInnerHTML` ve `innerHTML` yasağı
- Zengin yazının React elemanlarına ayrıştırılarak çizilmesi
- Bağlantı şemalarının `http`/`https` ile sınırlı olması
- Dış bağlantıların `rel="noopener noreferrer"` taşıması

Bu ADR onların üstüne **biçimli gövdenin saklanmasını** ve **sunucu
tarafı beyaz listesini** ekliyor. ADR-0021 istemcinin çizim güvenliğini
anlatıyor; bu ADR saklananın güvenliğini.

ADR-0021'in `**kalın**` işaretlemesini ayrıştıran `rich.jsx` bileşeni
silindi: editör onun yerine geçti ve o yol artık kullanılmıyor.

## Neden diğerleri değil

### Lexical (Meta)

İlk eğilim buydu: React için yazılmış, `@lexical/mark` paketi
açıklamalar için hazır. Sunucu tarafı doğrulamaya bakınca karar tersine
döndü — biçimin JSON'da nasıl durduğu belirleyici oldu:

```
TipTap / ProseMirror
  "marks":[{"type":"bold"},
           {"type":"textStyle","attrs":{"color":"#0e7490"}}]
  -> isaret ADLI bir nesne, nitelikleri sayilabilir

Lexical
  "format":1, "style":"color: #0e7490; font-size: 14px"
  -> kalin bir BIT, renk ise SERBEST CSS DIZESI
```

Beyaz listeyi Go tarafında kuruyoruz. Lexical'da bu, serbest bir CSS
dizesini Go'da ayrıştırmak demek — ADR-0021'in bütün ruhu "serbest geçiş
yok, beyaz liste" ve o alan tam tersi. Özel düğüm tipleri yazarak
aşılabilirdi, ama o zaman kütüphanenin hazır biçimlendirmesini
kullanmayıp kendimiz yazıyoruz demektir.

İkincil sebep: Lexical yıllardır `0.x`. Ayrıca `CVE-2023-30792` geçmişi
var — bağlantı `href`'inde `javascript:` şemasının geçmesi, `0.10.0`'da
kapatılmış. Dersi zaten ADR-0021'de yazılı.

### Elle `contenteditable` yazmak

Bir özellik değil, ayrı bir proje: imleç yönetimi, seçim, geri alma,
yapıştırma, tarayıcı farkları. Kütüphanenin çözdüğü şey tam olarak bu.

### Markdown işaretlerini metnin içinde saklamak

`rich.jsx`'in yolu buydu. Yazı boyutu ve renk için işaret yok; kullanıcı
`**14px kırmızı**` gibi bir şey yazmak zorunda kalırdı. Dahası açıklama
aralıkları işaret karakterlerini de sayardı ve metin içine giren her
işaret o sayımı kaydırırdı.

### Belgeyi JSON dizesi olarak saklamak

Sunucu belgeyi beyaz liste için zaten dolaşmak zorunda, yani yapılı
hâlde tutmak gerekiyor. Dize olarak saklamak her okuma ve yazmada
ayrıca çözümlemek demekti.

### Açılışta bütün eski gövdeleri dönüştürmek

Açılışı veri bütünlüğünden sorumlu hâle getirirdi. Şu anki açılış yalnız
index kuruyor ve kapanışı sıralı (ADR-0016).

## Sonuçlar

**İyi yönü**

- Ürün "standart not uygulaması" eşiğini geçti.
- Saklanan belge sunucuda doğrulanabilir; `note-sharing` geldiğinde
  başka bir hesabın tarayıcısına güvenilmeyen içerik gitmiyor.
- Açıklamaların (`inline-annotations`) aralık tabanlı saklanması ve
  `Realign` gereksiz kaldı: editörde işaretler metne yapışık yaşıyor ve
  düzenleme sırasında kendiliğinden kayıyor.

**Bedeli**

- Projenin bağımlılık sayısı üçten **on yediye** çıktı (ADR yedi öngörmüştü;
  eklenen her biri TipTap ailesinden bir uzantı ya da paketlenen bir yazı
  tipi). Hepsi aynı ailede,
  sürümleri sabitlenmiş). İstemci paketi 224 KB'tan ~650 KB'a çıktı.
- İstemci ve sunucu beyaz listesi **aynı anda** değişmek zorunda. Bir
  test ikisini karşılaştırıyor; biri tek tarafta değişirse kırmızıya
  düşüyor.
- Okuma yolunda iki biçim var. Geçici bir borç; veritabanında dize
  kalmadığı doğrulanınca o dal silinecek.
- `rich.jsx` ve 11 testi silindi.

**Koda bırakılan**

- Yazı tipi kümesinin içeriği. İNDİRİLEN yazı tipi kullanılmıyor:
  bir dağıtım ağından çekmek, her not açılışında kullanıcının
  tarayıcısının o siteye istek atması demek ve bu gizli bir defterde
  kabul edilemez. Kendi sunucumuzdan servis etmek mümkün, ayrı karar.

  **Kod şöyle bağladı — paketlendi.** Üç yazı tipi `@fontsource-variable`
  paketleriyle geliyor (Inter, Literata, Manrope) ve istemciyle birlikte
  derleniyor. Dağıtım ağına istek gitmiyor; dosyalar uygulamanın kendi
  sunucusundan iniyor. `domain/document.go` içindeki `allowedFontFamilies`
  beyaz listesinde iki paketlenmiş aile, bir de işletim sisteminde kurulu
  gelen aileler var.
- Yapıştırılan biçimlerin normalleştirilmesi: `rgb(...)` → `#rrggbb`,
  ondalık `px` → tam sayı. Çevrilemeyen değer atılır, uydurulmaz.

  **Kod şöyle bağladı — yazıldı, istemci tarafında.**
  `notes/editorSchema.js` içindeki `normalizeColor`, `#abc`, `#aabbcc` ve
  `rgb()`/`rgba()` biçimlerini `#rrggbb`'ye çeviriyor; çeviremediğinde `null`
  dönüyor ve işaret hiç konmuyor — yanlış bir renge dönüştürmek, kaybetmekten
  beter.

  Niçin istemcide: sunucu yalnız `#rrggbb` kabul ediyor ve web sayfasından
  kopyalanan metnin rengi tarayıcıdan `rgb(14, 116, 144)` olarak geliyordu.
  Dönüştürme olmadan renk **kayıt sırasında sessizce atılıyordu** — kullanıcı
  rengi ekranda görüyor, kaydedip yenileyince gitmiş oluyordu.
