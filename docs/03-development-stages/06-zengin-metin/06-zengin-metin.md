# 06 — Zengin metin gövde

- **Tarih:** 2026-12-09
- **Change:** `openspec/changes/06-zengin-metin/` — **açık**, arşivlenmedi
- **Yetenek:** `reading-notes`
- **Karar:** [ADR-0032](../../02-architecture/adr/tr/0032-zengin-metin-govde.md)

## Ne bitti

Gövde düz metin olmaktan çıktı. Ürün hedefi şuydu: **önce standart bir not
uygulaması, farkı açıklama katmanı.** Standart bir not uygulamasında metni
seçip kalınlaştırmak temel işlevdir, eklenti değil.

```
ONCE   body: "Aggregate bir tutarlilik siniridir"
       <- duz dize, hicbir bicim tasiyamiyor

SIMDI  body: { type: "doc", content: [
         { type: "paragraph", content: [
           { type: "text", text: "Aggregate",
             marks: [ {type:"bold"},
                      {type:"textStyle", attrs:{color:"#0e7490"}} ]}
         ]}]}
```

## Yerleşim önce geldi

Editörün oturacağı yer açılmadan araç çubuğu yazılamazdı.

```
+---+--------------------------------+---------------------+---+
|[=]| [...] Makale adi               | B I U S | A ▨ | ... |[=]|
|   | Kaynak: https://...            | arac cubugu         |   |
+---+----------------------------------------------------+---+
|   |                                              | # Eti- |
|   |  govde: iki rayin arasindaki alanin tamami   | ketler |
+---+----------------------------------------------------+---+
```

- **Künye daraldı**, üç nokta menüsü adın soluna geçti.
- **Çizgi künyenin ortasında ve boydan**: `items-stretch` ile başlıkla
  birlikte uzuyor. Başlık çizgiyi geçemiyor çünkü sol bölme yarıda
  sınırlı.
- **İki ray katlanabilir.** Kapanınca ince bir şeride iniyor ve ızgara
  düğmesi orada kalıyor — tamamen kaybolsaydı geri açmanın yolu başka bir
  yere taşınırdı. Genişlik geçişle değişiyor; kart unmount edilmiyor,
  yoksa animasyon çalışmaz ve ray zıplardı.
- **Yüzen kartlar:** ağaç ve not yüzeyi `paper` üstünde iki yuvarlak kart.
  Ayıran şey sert çizgi değil boşluk ve gölge.

## Araç çubuğu

```
METIN     kalin, italik, alti cizili, ustu cizili
RENK      yazi rengi, vurgu — 20 hazir kutucuk + SERBEST renk secici
YAZI      15 yazi tipi (dort grup), 13 boyut
YAPI      baslik 1-3, noktali/numarali liste, yapilacaklar, alinti
KOD       satir ici kod, kod blogu
DIGER     baglanti, hizalama, bicimi temizle, geri al, yinele
```

**Renk sabit liste değil.** Sunucu `#rrggbb` **biçimini** doğruluyor, liste
tutmuyor — yani kullanıcının seçtiği her renk geçiyor, serbest CSS
geçmiyor.

**Boyut da liste değil, aralık** (8–96 px, tam sayı). Önce altı değerlik
bir listeydi ve her genişlemede sunucu ile istemci birlikte değişmek
zorundaydı.

**Araçlar `onMouseDown` ile çalışıyor, `onClick` ile değil.** Tıklama
odağı editörden alırsa seçim kaybolur ve araç uygulanacak bir şey bulamaz.

## Beyaz liste: Go tipinin kendisi

Doğrulama ayrı bir geçiş değil; belgenin çözümlendiği tip zaten sınırı
çiziyor.

```
1. YAPI      tanimsiz alanlar cozumlenmiyor
2. TIP ADI   dugum ve isaret adlari sabit kumeye karsi
3. NITELIK   renk sadece #rrggbb, boyut aralikta, hizalama dort degerden
```

İki kural bilinçli:

**Tanınmayan düğüm atılıyor ama çocukları kurtarılıyor.** `table` gibi
bilmediğimiz bir sarmalayıcı gelirse düğüm düşüyor, içindeki metin yukarı
çıkıyor. Yoksa kullanıcının yazdığı sessizce kaybolurdu.

**Niteliği geçersiz işaret tamamen atılıyor.** `javascript:` adresli bir
bağlantıyı "niteliksiz bağlantı" olarak bırakmak, tıklandığında hiçbir
yere gitmeyen bir bağlantı demekti.

## İki biçim birlikte yaşıyor

Göç mekanizması yok (Mongo şemasız, açılışta yalnız index kuruluyor).

```
OKUMA    dize de belge de kabul ediliyor
         dize ise tek paragrafli belgeye sariliyor
YAZMA    HER ZAMAN belge
         -> bir nota ilk dokundugunda o not donusuyor
```

Okuma yolundaki dal **geçici bir borç**: veritabanında dize kalmadığı
doğrulanınca silinecek.

## Yapıştırma

Asıl akış bu: makaleyi kopyala, yapıştır. Gerçek bir makale HTML'iyle
sınandı.

```
<h2>, <table>, <pre>, <blockquote>   -> taninan yapiya oturuyor ya da
                                        paragrafa dusuyor, METIN DURUYOR
javascript: baglanti                 -> baglanti dusuyor, metin kaliyor
https baglanti                       -> duruyor
color: rgb(14,116,144)               -> #0e7490'a cevriliyor
font-size: 13.3333px                 -> 13px'e yuvarlaniyor
```

Son iki satır bir **hatanın düzeltmesi**: web sayfasından gelen renkler
`rgb(...)` biçiminde, boyutlar ondalıklı. Sunucunun beyaz listesinden
geçemedikleri için kullanıcı rengi görüyor, kaydedip yenileyince gitmiş
oluyordu. Çevrilemeyen değer **atılıyor, uydurulmuyor** — yanlış bir
renge dönüştürmek kaybetmekten beter.

### "Düz metin olarak yapıştır"

Yapıştırmadan **önce** soru sorulmuyor: her yapıştırmada pencere açmak, en
sık yapılan işi en yavaş iş hâline getirirdi. Yapıştırdıktan sonra bir
şerit beliriyor ve tek tıkla düze çeviriyor. `Ctrl+Shift+V` de zaten düz
metin yapıştırıyor.

Burada ikinci bir hata bulundu: düz metin **dize** olarak eklendiğinde
ProseMirror onu tek metin parçası sayıyor, satır sonları gidiyor ve bütün
paragraflar **tek bloğa çöküyordu**. Sonrasında alıntıya basmak o dev
bloğu sarmalıyordu — ekranda "bütün sayfa etkilendi" diye görünen şey
buydu. Düzeltme: düz metin paragraf düğümlerine çevriliyor.

## Bağlantı

`contenteditable` içinde tarayıcı her zaman metin imleci gösteriyor ve düz
tıklama bağlantıyı açmıyor, imleci yerleştiriyor. Bu tarayıcının kuralı:
yoksa bağlantının ortasına girip harf düzeltilemezdi.

İki çözüm birlikte duruyor:

```
Ctrl (Cmd) + tik    ->  yeni sekmede acar; tus basiliyken imlec
                        el isaretine doner
Baglanti kutusu     ->  imlec baglantidayken ustunde beliriyor:
                        adres NORMAL BOYUTTA ve tiklanabilir,
                        Duzenle, Kaldir
```

Kutu asıl çözüm: tuş kombinasyonu **bilmek zorunda kalmayı** kaldırıyor.

## Dosyalar

| Dosya | Ne oldu |
|---|---|
`backend/.../domain/document.go` | **yeni** — belge tipi, beyaz liste, `PlainText` |
`backend/.../domain/note.go` | `Body` artık `Document` |
`backend/.../infrastructure/note_repository.go` | ham okuma, `noteWrite` ayrıldı |
`backend/.../application/response.go`, `errors.go` | belge taşıyor, yeni hata kodu |
`backend/.../command/update_body_handler.go` | `ValidateDocument` |
`frontend/src/notes/editorSchema.js` | **yeni** — eklentiler, paletler, normalleştirme |
`frontend/src/notes/BodyEditor.jsx` | **yeni** — editör, yapıştırma, bağlantı tıklaması |
`frontend/src/notes/EditorToolbar.jsx` | **yeni** — 19 denetim |
`frontend/src/notes/ColorPicker.jsx` | **yeni** — kutucuklar + serbest renk |
`frontend/src/notes/LinkBubble.jsx` | **yeni** — bağlantı kutusu |
`frontend/src/notes/pasteNormalize.js` | **yeni** — yapıştırma düzeltmesi |
`frontend/src/notes/TagRail.jsx`, `ui/RailToggle.jsx` | **yeni** — etiket rayı, ızgara |
`frontend/src/ui/sidebarWidth.js` | iki ray: ayrı anahtar, ayrı sınır, katlanmışlık |
`frontend/src/rich.jsx` | **silindi** — editör yerine geçti |

## Kapsam dışında iki temizlik

**İstemci dosyalarından `ROL` / `KALIP` başlıkları kalktı.** Hexagonal
eşlemesi arka ucun mimarisi; ADR-0023 zaten yalnız Go'dan bahsediyor
(`package` satırı, Go yolları). İstemciye alışkanlıkla taşınmıştı. 56
dosyadan etiketler alındı, açıklama cümleleri korundu. `CLAUDE.md`'ye tek
satır eklendi ki geri gelmesin.

**`npm audit` altı açık bildiriyor** (2 kritik): `tinypool`, `vitest`,
`esbuild`, `vite`. Hepsi önceden vardı, hepsi `devDependencies` ve
yayınlanan pakete girmiyor. Düzeltmek `vite 8` ve `vitest 5`'e atlamak
demek — ayrı bir iş.

## Testler

```
15 dosya, 269 test     (06 oncesi 255)
backend butun paketler yesil, infrastructure gercek MongoDB ile
npm run build          gecti
security.test.js       9 test temiz
```

Beş kural **kırarak** doğrulandı:

- `gecerliRenk` hep `true` yapıldı → serbest CSS testi kırmızı
- Sunucudan bir yazı tipi silindi → istemci/sunucu parite testi kırmızı
- Okuma yolundaki dize dalı `EmptyDocument()` yapıldı → eski gövde testi
  kırmızı (`"eski düz metin" kayboldu: ""`)
- `NoteList`'e ayrı bir hiza sınıfı verildi → hiza testi kırmızı
- Menü başlığın sağına alındı → `order-*` testi kırmızı

Son maddenin hikâyesi ayrıca not edilmeli: ilk hâlinde test yalnız DOM
sırasına bakıyordu ve CSS `order` onu sessizce ters çevirebiliyordu. Kırma
denemesi testin **kendi açığını** buldu.

## Bilinen sınır

**jsdom contenteditable düzenlemeyi uygulamıyor.** Tuş olayları gidiyor
ama DOM değişmiyor; ProseMirror'a testten metin yazdırmak mümkün değil.
Oto-kayıt bu yüzden "boşaltma" ile sınanıyor — aynı yolu geçiyor (belge
değişti → odak çıktı → kayıt gitti). Yazarak kaydetme tarayıcı
doğrulamasına bırakıldı.
