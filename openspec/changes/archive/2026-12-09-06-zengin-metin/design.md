# Design

## Context

Motivasyon `proposal.md` → Why içinde. Burada yalnız yaklaşımı belirleyen
kısıtlar var.

```
ADR-0021        ham HTML basmak yasak. ZENGIN METIN YASAK DEGIL —
                karar metni "zengin yazi React elemanlarina
                ayristirilarak cizilir" diyor. Baglanti semalari
                http/https ile sinirli.

reading-notes   "Govde duz metin MUST olarak saklanir" -> bu change
                onu degistiriyor.

goc mekanizmasi YOK. Mongo semasiz; bugune kadar yalniz acilista
                index kuruluyor. Mevcut duz metin govdeler icin
                ayri bir yol gerekiyor.

bagimlilik      proje uc paketle kosuyor: react, react-dom,
                react-router-dom. Editor dorduncu ve en buyugu.

ADR-0012        her sorgu satici/hesap kimligiyle kosuyor; bu
                change o kurala dokunmuyor.
```

## Goals / Non-Goals

**Goals:**

- Seçilen parçanın biçimini değiştirebilmek: kalın, altı çizili, yazı
  rengi, zemin rengi, boyut, yazı tipi.
- Saklanan biçimin **sunucuda doğrulanabilir** olması.
- `07-inline-annotations`'ın açıklama işaretlerini aynı mekanizmaya
  oturtabilmesi.
- Mevcut notların kaybolmaması.

**Non-Goals:**

- Kapsamlı kelime işlemci: tablo, başlık seviyeleri, kod bloğu, dipnot.
- Birlikte düzenleme. Editörün bu yeteneği var, kullanılmıyor — ürün
  tanımında paylaşım salt okunur.
- Dosya ve resim yükleme.
- Etiket verisi. Rayın kabuğu çiziliyor, içi `tag-index`'in işi.

## Decisions

### Karar 1 — Editör: TipTap

**Önceki eğilimimi değiştiriyorum.** Explore'da Lexical'ı önermiştim;
sebebi React'a yakınlığı ve `@lexical/mark` paketiydi. Sunucu tarafı
doğrulamaya bakınca karar tersine döndü.

Belirleyici olan şey **biçimin JSON'da nasıl durduğu**:

```
TipTap / ProseMirror
  {"type":"text","text":"Aggregate",
   "marks":[{"type":"bold"},
            {"type":"textStyle","attrs":{"color":"#0e7490"}}]}
  -> isaret ADLI bir nesne, nitelikleri sayilabilir

Lexical
  {"type":"text","text":"Aggregate",
   "format":1,"style":"color: #0e7490; font-size: 14px"}
  -> kalin bir BIT, renk ise serbest bir CSS DIZESI
```

Beyaz listeyi sunucuda, Go tarafında kuracağız. ProseMirror'da işaret
adları sayılabilir bir küme; Lexical'da serbest CSS dizesini doğrulamak
Go'da CSS ayrıştırmak demek. ADR-0021'in bütün ruhu "serbest geçiş yok,
beyaz liste" — Lexical'ın `style` alanı o ruha ters.

Lexical'da renk için özel düğüm tipleri yazılarak bu aşılabilir, ama o
zaman kütüphanenin hazır gelen biçimlendirmesini kullanmayıp kendimiz
yazıyoruz demektir.

Rakamlar:

| | Sürüm | Lisans | Not |
|---|---|---|---|
TipTap | 3.35.2 | MIT | Kararlı ana sürüm. Gereken bütün eklentiler (bold, underline, text-style, color, highlight, font-family) MIT ve aynı sürümde |
Lexical | 0.54.0 | MIT | Yıllardır 0.x; küçük sürümler arasında arayüz değişebiliyor |

Bağımlılık yüzeyi: `@tiptap/react` üç küçük dış paket çekiyor
(`fast-equals`, `use-sync-external-store` ve onun tipleri);
`@tiptap/starter-kit` yirmi kadar alt paket çekiyor ama hepsi `3.35.2`'ye
kilitli ve `@tiptap/pm` ProseMirror'ı tek paket hâlinde getiriyor. Yani
yirmi yabancı paket değil, iki proje.

Güvenlik notu: Lexical'da **CVE-2023-30792** var (bağlantı `href`'inde
`javascript:` şeması, 0.10.0'da kapatılmış). ProseMirror ailesinde eşdeğer
bir kayıt bulunmadı. Her iki durumda da bağlantı şemasını biz
sınırlıyoruz — kütüphanenin varsayılanına güvenilmiyor.

### Karar 2 — Go tipi beyaz listenin KENDİSİ

Doğrulama ayrı bir geçiş değil; belgenin çözümlendiği tip zaten sınırı
çiziyor.

```go
// domain/document.go  (taslak)
type Document struct {
    Type    string   // "doc"
    Content []Node
}
type Node struct {
    Type    string   // beyaz liste: paragraph | text | hardBreak | ...
    Text    string
    Marks   []Mark
    Content []Node
}
type Mark struct {
    Type  string      // beyaz liste: bold | underline | textStyle | highlight
    Attrs MarkAttrs   // tipe gore dogrulanan nitelikler
}
```

Üç kat koruma:

```
1. YAPI      tanimsiz alanlar cozumlenmiyor, dusuyor
2. TIP ADI   `Type` alanlari sabit kumeye karsi kontrol ediliyor
3. NITELIK   her isaret tipinin nitelikleri ayri dogrulaniyor
             (renk: sinirli bicim; yazi tipi: sinirli kume)
```

Tanınmayan düğüm **hata değil**: atılıyor, belgenin geri kalanı
saklanıyor. Sebep: istemci sürümü ilerlediğinde sunucunun tanımadığı yeni
bir tip gelebilir ve bütün kaydı reddetmek kullanıcının yazdığını
kaybettirir.

**Renk niteliği serbest CSS olarak kabul edilmiyor.** Yalnız `#rrggbb`
biçimi geçiyor. `url(...)`, `expression(...)`, `var(--...)` gibi hiçbir
şey giremiyor.

### Karar 3 — Belge Mongo'da alt belge olarak duruyor

```
secenek                      karar
---------------------------  --------------------------------------
BSON alt belgesi             SECILDI
JSON dizesi                  reddedildi
```

Sunucu belgeyi beyaz liste için **zaten dolaşmak zorunda**, yani yapılı
hâlde tutmak gerekiyor. Dize olarak saklamak her okuma ve yazmada ayrıca
çözümlemek demekti.

ProseMirror JSON'unun anahtarları (`type`, `content`, `marks`, `attrs`,
`text`) Mongo'nun alan adı kurallarına uyuyor — nokta ile başlayan ya da
`$` içeren anahtar yok. Nitelik adları da eklenti tanımlarından geliyor,
kullanıcıdan değil.

### Karar 4 — Sınır metin karakteri üzerinden sayılıyor

100.000 sınırı **metin içeriğinin** uzunluğu. Biçim bilgisi sayıma
girmiyor.

```
Sayilan:    belgedeki butun metin dugumlerinin birlestirilmis hali
Sayilmayan: isaretler, nitelikler, JSON'un kendi agirligi
```

Sebep: kullanıcı yazdığı metni sayabiliyor, JSON'un ağırlığını
sayamıyor. Biçim yüzünden "sınırı aştın" demek anlaşılmaz bir ret olurdu.

Düz metin **saklanmıyor, türetiliyor**. Saklanan ikinci bir kopya
belgeyle zamanla ayrı düşer ve düzeltme yolu olmaz — not sayılarında
verilen kararın aynısı.

### Karar 5 — Eski gövdeler okumada tolere edilir, yazmada dönüşür

Göç mekanizması yok ve Mongo şemasız. Üç seçenek vardı:

```
a) Okumada tolere et, yazmada belge yaz      SECILDI
b) Acilista hepsini donustur                 reddedildi
c) Iki alan birlikte yasasin                 reddedildi
```

Okuma yolu iki biçimi de kabul ediyor: alan dize ise tek paragraflı bir
belgeye sarılıyor. Yazma yolu **her zaman** belge yazıyor. Yani kullanıcı
bir nota ilk dokunduğunda o not dönüşüyor ve zamanla dize kalmıyor.

(b) reddedildi çünkü açılışta veri yazmak, açılışı veri bütünlüğünden
sorumlu hâle getiriyor — şu anki açılış yalnız index kuruyor ve kapanışı
sıralı (ADR-0016). (c) reddedildi çünkü iki alan "hangisi doğru"
sorusunu her okumaya taşıyor.

Okuma yolundaki dal **kalıcı değil**: dize kalmadığı doğrulandığında ayrı
bir change'de silinir. Bu bir borç ve yazılı duruyor.

### Karar 6 — Oto-kayıt belge karşılaştırmasıyla çalışıyor

05'teki oto-kayıt (1200 ms bekleme + odak çıkışı) aynen duruyor. Tek fark
"değişti mi" kontrolü:

```
once:   metin === sonYazilan            dize karsilastirmasi
simdi:  JSON.stringify(belge) === sonYazilan
```

Editörün değişiklik olayı her tuşta tetikleniyor; bekleme onu zaten
toparlıyor. Belge serileştirmesi gövde büyüdükçe pahalılaşıyor ama
bekleme sonunda bir kere koşuyor, her tuşta değil.

### Karar 7 — Yerleşim: künye daralıyor, iki ray

```
+--------+--------------------------------------------+
| AGAC   | [...] Aggregate nedir   |  B U  A  ...     |  KUNYE
|        | Kaynak: https://...     |  bicim araclari  |  (daha dar)
+--------+--------------------------------------------+
|        |                               |            |
|        |  govde                        | # Etiketler|
|        |  iki rayin ARASINDAKI         | ---------- |
|        |  alanin tamami                | (bos)      |
+--------+-------------------------------+------------+
   suruklenebilir                    suruklenebilir
```

- **Üç nokta adın soluna, aynı satıra.** Altında dururken künyeye fazladan
  bir satır yüksekliği ekliyordu.
- **Künye dikey boşlukları azalıyor.** Şu an `pt-10 pb-5` ve menü için
  ayrıca `mt-3` var.
- **Künyenin sağında dikey ayırıcı**, sağ taraf biçim araçlarına ayrılıyor.
- **Etiket rayı yatay çizginin ALTINDA**, sağda. Künyenin içinden
  geçmiyor — biçim araçları orada.
- **Gövde `olcu` sınırını bırakıyor.** `42rem` tavanı not sayfasından
  kalkıyor, liste sayfasında kalıyor: liste kısa satırlardan oluşuyor ve
  tam genişlikte germek onları okunmaz yapardı.

**Bedeli söylenerek alınıyor:** geniş monitörde satır uzunluğu artıyor.

```
1366 ekran:  1366 - 240 - 220 - 96 bosluk = 810px   ~100 karakter
1920 ekran:  1920 - 240 - 220 - 96        = 1364px  ~170 karakter
```

170 karakter okuma için uzun; göz satır sonundan başına dönerken yerini
kaybediyor. Kullanıcı tam genişliği açıkça istedi ve ekran ölçüsünü
söylemedi. Geri dönüş tek sabitle oluyor: `olcu`'yu not sayfasına geri
vermek ya da `60rem` gibi cömert bir tavan koymak.

### Karar 8 — `sidebarWidth` parametreli hâle geliyor

Dosya tek raya göre yazılmış: tek anahtar, tek sınır kümesi. İkinci ray
için parametreleniyor.

```
agac rayi      MIN 200  MAX 480  VARSAYILAN 240   smartnots.sidebarWidth
etiket rayi    MIN 160  MAX 360  VARSAYILAN 220   smartnots.tagsWidth
```

Etiket rayının sınırları daha dar: etiketler kısa kelimeler, 480 piksel
boşa gidiyor.

**Güvenlik testi gevşetilmiyor.** `security.test.js` tarayıcı deposuna
yazmayı tek dosyaya izinli kılıyor ve o dosyanın kullandığı anahtarları
tek tek sayıyor:

```js
expect([...new Set(anahtarlar)]).toEqual(['"smartnots.sidebarWidth"']);
```

İkinci anahtar bu listeye **adıyla** ekleniyor; desen genişletilmiyor.
Yani üçüncü bir anahtar eklendiğinde test yine kırmızıya düşüyor ve biri
bakmak zorunda kalıyor. ADR-0027 kural 30 jetonu yasaklıyor, depoyu
değil; ray genişliği de aynı cinsten bir tercih ve o dosya hâlâ yalnız
sayı saklıyor.

### Karar 9 — ADR yazılacak

Zengin metin kararı, editör seçimi ve beyaz listenin sunucuda olması
bağlayıcı kararlar: her yeni ekran ve her sonraki faz onlara uymak
zorunda. Yeri `docs/02-architecture/adr/tr/`.

ADR-0021 **düşmüyor**: ham HTML yasağı ve bağlantı şeması beyaz listesi
yürürlükte kalıyor, yeni ADR onların üstüne biçimli gövdeyi ekliyor.
Yeni ADR eskisinin hangi maddesini yürürlükte bıraktığını açıkça yazıyor.

05'in açık sorusu da (tipografi ve palet ADR'si) aynı ADR'ye ya da onun
komşusuna girebilir — ikisi de tasarım dili.

## Risks / Trade-offs

**Yeni ve büyük bir bağımlılık** → Proje üç paketten dörde çıkıyor ve
dördüncüsü ProseMirror'ı da getiriyor. Karşılığı: elle
`contenteditable` yazmak bir özellik değil ayrı bir proje, ve 07'nin en
zor parçası (`Realign`) bu kararla ortadan kalkıyor.

**Tam genişlik geniş monitörde okumayı zorlaştırıyor** → Tek sabitle geri
alınır, karar 7'de yazılı.

**Okuma yolunda iki biçim** → Geçici bir dal, karar 5'te borç olarak
yazılı. Dize kalmadığı doğrulanınca silinecek.

**Beyaz liste istemciden geri kalabilir** → İstemci yeni bir biçim
eklendiğinde sunucu onu tanımazsa sessizce atar ve kullanıcı biçimin
kaybolduğunu görür. Önlem: istemci ve sunucu beyaz listesinin aynı
change'de birlikte değişmesi, ve test bunu sınaması.

**TipTap 3.x ana sürüm atlaması** → Kararlı bir ana sürüm seçildi ama bir
gün 4.x gelecek. Lexical'da bu risk sürekli (0.x), TipTap'ta seyrek ve
duyurulu.

## Open Questions

**Yazı tipi listesi ne olacak?** Kullanıcı "yazı tipi" istedi. Sistemde
kurulu olanları listelemek tarayıcıdan sorulamıyor; seçilmiş bir küme
sunulması gerekiyor (örneğin üç serif, üç sans, bir daktilo). Küme
beyaz listenin parçası olacağı için sunucuyu da bağlıyor ama kümeyi
seçmek spec'i, yaklaşımı ya da görev listesini değiştirmiyor —
uygulamada karara bağlanabilir.
