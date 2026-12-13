# 05 — Not yüzeyi ve tasarım dili

- **Tarih:** 2026-12-09
- **Change:** `openspec/changes/05-not-yuzeyi/` — **açık**, arşivlenmedi
- **Yetenek:** `reading-notes`

## Ne bitti

Not kaydının tamamı 04'te çalışıyordu ama yüzeyi bir okuma defterine
benzemiyordu. Bu aşama yüzeyi topladı: tasarım dili, liste sayfası, not
sayfası ve kaynak linkini değiştirmeyi sağlayan tek yeni uç.

Başlangıçtaki üç sorun:

1. **Hiç yazı tipi seçilmemişti.** `index.html` ve `index.css` içinde font
   tanımı yoktu; Tailwind'in varsayılanı devredeydi ve o da işletim
   sisteminin arayüz fontu. Uzun makale okunan bir uygulama bir ayarlar
   penceresi fontuyla yazılıyordu.
2. **Renk kademesi iki tondaydı:** sayfa zemini ve beyaz.
3. **Liste satırı tıklanabilir görünmüyordu.** Arka plan yalnız imleç
   üstüne gelince beliriyordu.

## Dört yüzey, serin palet

İlk denemede palet **sıcak krem** yapıldı (`#f7f6f3` / `#efece6`). Yanlış
çıktı: sıcak zemin üstünde petrol mavisi vurgu duruyordu ve ikisi
sürtünüyordu. İkinci denemede palet camgöbeği ailesine çekildi ama sayfanın
tamamı tek zemindeydi ve not satırları ağacın zeminiyle karışıyordu.

Üçüncü ve son hâl dört yüzey:

```
+--------+---------------------------------------+
| rail   |  BEYAZ                                |
| #d8e7ec|                                       |
|        |   +-------------------------------+   |
| agac   |   | card #e3eef2  not satiri      |   |
| burada |   +-------------------------------+   |
|        |                                       |
+--------+---------------------------------------+
   paper #f4f7f8 yalniz kenarlarda gorunuyor
```

```
token        deger      nerede
-----------  ---------  --------------------------------------
paper        #f4f7f8    sayfa zemini, kenarlar
rail         #d8e7ec    agac kenar cubugu
card         #e3eef2    not satiri ve kucuk kutular
mist         #d1e5ec    agac ve dugme hover zemini
line         #bcd6de    ayirici ve cerceve
muted        #5c7079    ikincil metin
ink          #152128    ana metin
accent       #0e7490    vurgu                      DEGISMEDI
accentSoft   #cfe6ec    vurgunun zemin tonu
```

Not yüzeyi **beyaz**: okunan alan kâğıt gibi duruyor. `rail`'in `card`tan
koyu olması zorunlu — ikisi aynı olsaydı ağaç ile not satırları yine aynı
görünürdü.

`accentSoft` ayrı duruyor çünkü `accent`'in kendisi zemin olarak çok koyu;
üstüne yazılan metin okunmuyor.

**Vurgu rengi değişmedi.** Zemin vurguya yaklaştırıldı, tersi değil: zemin
tek dosyada, vurgu on üç dosyada.
## Yazı tipi: içerik ve arayüz ayrıldı

```
ui        Tailwind varsayilani (system-ui ...)   -> agac, dugme, pencere
content   Georgia, Iowan Old Style,             -> not adi, not govdesi
          Palatino Linotype, Book Antiqua,
          serif
```

Gövde yapıştırılmış bir makale ve uzun uzun okunuyor; arayüz etiketi
okunmuyor, taranıyor. İkisi aynı yazı tipini paylaşınca uygulama okuma
yüzeyi değil form gibi duruyordu.

Georgia Windows ve macOS'ta kurulu geliyor: indirme yok, ilk çizimde yazı
tipi değişip metnin zıplaması yok. Linux ve Android'de `serif`'e düşüyor.

Gövde ölçüsü `1.0625rem` / `1.7` satır aralığı. Eski `2.0` aralık
Georgia'nın yüksek gövde harfleriyle satırları koparıyordu.

## Liste sayfası

```
YAZILIM / MIMARI                     <- yol, kucuk buyuk harf
Okunacaklar   ( 3 not )              <- serif, 3xl + accentSoft etiket
Bu Basliga Not Ekle                  <- notlarin USTUNDE
-------------------------------------
Notlar
  . Aggregate nedir
    medium.com
  . Event sourcing girisi
    martinfowler.com
```

- **Satırların başında nokta var, numara yok.** Sıra sunucudan geliyor ve
  son dokunulan nota göre değişiyor; `1.` yazıp o notun ikinci sıraya
  düşmesi olmayan bir sıralamayı varmış gibi gösterirdi.
- **Nokta düğmenin içinde çiziliyor.** Tarayıcının kendi madde işareti
  düğmenin *dışına* düşüyor, zeminsiz ve çerçevenin ötesinde kalıyordu.
  `ul`/`li` yapısı korundu: görsel işaret kalktı, liste olduğu bilgisi
  ekran okuyucuda kaldı.
- **"Bu Başlığa Not Ekle" notların üstünde** ve liste doluyken de
  görünüyor. Listenin altındayken yirmi notlu bir statüde ekranın dışına
  düşüyordu.
- **Kaynak kısaldı:** `https://medium.com/@biri/aggregate-7f3a9b` yerine
  `medium.com`. Tam adres not sayfasında kalıyor. Kısaltmayı istemci
  yapıyor ve elle yazılmış düzenli ifade yerine platformun adres
  çözücüsünü kullanıyor; çözülemeyen değerde kaynak satırı hiç çizilmiyor.

## Satırın üç hâli

İşin asıl kararı bu. İstenen şey "zemin hep dolu olsun, imleçte çerçeve
çıksın"dı. Bunun bir sonucu var: zemin artık **hâl anlatmıyor**, yani açık
olan notu anlatacak üçüncü bir işaret gerekiyor.

```
                zemin   cerceve     sol cubuk
dinlenme        card    saydam      yok
imlec ustunde   card    line        yok
acik olan not   card    saydam      accent
```

Kuralı: **çerçeve geçici olanı, çubuk kalıcı olanı anlatır.**

İkisi de ölçüyü değiştirmiyor:

- **Çerçeve dinlenme hâlinde de var**, yalnız rengi saydam. İmleçle çerçeve
  *eklenseydi* kutu iki piksel büyüyecek ve içindeki yazı zıplayacaktı;
  bütün liste titrerdi.
- **Çubuk akışın dışında** (`absolute`). Kenarlık kalınlığıyla yapılsaydı
  seçili satırın yazısı yana kayardı.

## Not sayfası: üç bant

```
+--------+-----------------------------------------------+
| rail   |                                               |
|        |    Aggregate nedir                            |  KUNYE
|        |    Kaynak: https://medium.com/@biri/agg...    |  BANDI
|        |    [...]                                      |
|        |      |                                        |
+--------+------|----------------------------------------+  <- TAM
|        |      v                                        |     GENISLIK
|        | +------------------+                          |
|        | | NOT STATUSUNU... |  Aggregate bir           |  GOVDE
|        | | v Okunacaklar    |  tutarlilik siniridir    |  BANDI
|        | |   Okunanlar      |  ve tek transaction'da   |
|        | |   ...            |  yazilir...              |
|        | |------------------|                          |
|        | | Yeniden Adlandir |  (imlec burada)          |
|        | | Linki Duzenle    |                          |
|        | | Tasi             |  Kaydedildi              |
|        | |------------------|                          |
|        | | Sil              |                          |
|        | +------------------+                          |
+--------+-----------------------------------------------+
```

Üç parça: künye bandı, tam genişlikte çizgi, gövde bandı. Çizgi yatay
boşluğun **dışında** — raylın kenarından sayfanın sonuna kadar uzuyor.
Makalenin header'ı o; sağ yarısı 06'da biçimlendirme araçlarına
ayrılacak. Bugün boş bırakıldı: çalışmayan bir araç çubuğu çizmek olmayan
bir özelliği varmış gibi gösterirdi.

Künyede kaynağın önünde `Kaynak:` yazıyor. Çıplak bir adres satırı neye
ait olduğunu söylemiyordu.


### İşlemler üç nokta menüsünde

Beş işlem künyede yan yana dururken sayfanın üst yarısını kaplıyordu ve
adın kendisi onların arasında kayboluyordu. Hepsi tek menüye girdi ve o
menü künyenin ALTINDA, solda duruyor — sağda dururken künyeyi ikiye
bölüyordu. Düğme kutu biçiminde ve kutu imleçle değil her zaman görünüyor;
çıplak üç nokta tıklanabilir görünmüyordu.

Statü **menünün içinde**, alt menü olarak değil: dört seçenek tek bakışta
görünüyor ve hangisinde olduğun işaretli duruyor.

**Sil ayrı bölmede:** geri alınamayan tek işlem, diğerlerinin arasında
dururken yanlışlıkla tıklanmaya en yakın olan oydu.

Menü dışına tıklanınca ve `Escape` ile kapanıyor.

### "Metni düzenle" kalktı

Gövde iki kipli bir kutuydu: okumak için `<p>`, yazmak için `<textarea>`,
arada bir düğme. Her dokunuşta iki tık ekliyordu.

Şimdi sayfanın kendisi yazı yüzeyi. Çerçeve yok, zemin yok, kaydet düğmesi
yok — Word ya da telefon not uygulaması gibi. Boş gövde ekranı da kalktı;
kesikli çerçeveli bir kutu ve "Gövde henüz boş" cümlesi vardı, oysa boş
gövde bir eksiklik değil, akışın normal adımı. Yerine yer tutucu geldi ve
imleç ekranın çoğunu kaplayan bir alanda yanıp sönüyor.

### Oto-kayıt

Kaydet düğmesi olmayınca kaydın ne zaman olacağı kararlaşmak zorunda:

```
yazma durdu  + 1200 ms   ->  kaydet, LISTEYI TAZELEME
odak cikti               ->  bekleyeni iptal et, HEMEN kaydet,
                             listeyi tazele
```

- **Niçin 1200 ms:** her tuşta kaydetmek dakikada yüz istek demek. Çok uzun
  tutmak ise sekmeyi kapatan kullanıcının son cümlesini kaybettiriyor.
- **Niçin odak çıkışı da var:** listeden başka bir nota tıklamak önce odağı
  düşürüyor, sonra sayfayı değiştiriyor. Son cümle bu yolla kurtuluyor.
- **Niçin liste yalnız odak çıkışında tazeleniyor:** liste "en son
  dokunulan üstte" sıralı. Her oto-kayıtta tazelenseydi satırlar kullanıcı
  yazarken altından kayardı.
- **Aynı metin iki kere gönderilmiyor** ve not değişirken bekleyen kayıt
  iptal ediliyor. Kaydetme işlevi not kimliğini parametre olarak alıyor,
  kapanıştan okumuyor: bekleyen bir kayıt varken başka nota geçilirse metin
  doğru nota gitmeli.

### Yazı alanı içeriğe göre büyüyor

Alan sabit yükseklikteydi ve içerik taşınca **kendi içinde** kayıyordu:
sayfa duruyor, metin bir pencerenin içinde akıyordu. Bir not
uygulamasında okunan şey sayfanın kendisi olmalı.

```
her degisiklikte:
  el.style.height = "auto"            <- ZORUNLU
  el.style.height = el.scrollHeight
```

`auto` ataması olmadan yükseklik yalnız büyür; satır silinince küçülmezdi,
çünkü `scrollHeight` mevcut yüksekliğin altına inmiyor.

Alan `overflow-hidden` taşıyor, yani kendi kaydırma çubuğu matematiksel
olarak imkânsız. `min-h` kalıyor: boş notta imleç geniş bir alanda yanıp
sönüyor, tıklanacak küçük bir kutu değil.

### Karakter sayacı kalktı

Sayaç gövdenin altında bir çizgiyle duruyordu ve okuma yüzeyini bir forma
çeviriyordu.

Asıl sebep ileriye dönük: 06'da zengin metin gelince saklanan biçim
belgeye dönüyor ve sınır yeniden tanımlanıyor. Şimdiki sayıyı göstermek,
yakında yanlış olacak bir sayıyı göstermek demek.

Aşım uyarısı **kaldı**: sınır geçilince kaydedilmediği yazılı duruyor.
Sessizce kaydedilmeyen yazı en kötü sonuç.

## Arka uçtaki tek iş: kaynak linki ucu

"Linki Düzenle" için sunucuda karşılık yoktu; link not açılırken bir kere
yazılıyor, sonra sabit kalıyordu.

```
PATCH  /api/v1/notes/:id/source   {"sourceUrl": "..."}   ->  200
```

**Bu uç 07'de düştü.** Notun tek `sourceUrl` alanı yerine `sources[]`
listesi geldi; yerini `POST /notes/:id/sources` ve `DELETE
/notes/:id/sources/:sourceId` aldı. Aşağıdaki gerekçeler — ayrı uç, boş
dize, tek şema listesi, sahiplik sırası — yeni uçlarda da aynen geçerli
(07 → Kaynaklar).

- Ad, gövde, statü ve başlıktan **ayrı bir uç**. Tek bir `PATCH
  /notes/:id` beşini de yapabilirdi ama o zaman handler her istekte hangi
  alanın geldiğine bakıp hangi kural kümesini uygulayacağına karar ederdi
  (ADR-0022: uç başına tek iş).
- **Boş dize geçerli:** not açılırken de link zorunlu değildi.
- **Şema listesi tek yerde:** `domain.ValidateSourceURL`, not açarken de
  güncellerken de aynı fonksiyon. İstemcide ikinci bir liste tutulmuyor.
- Sahiplik güncellemeden **önce** doğrulanıyor; başka hesabın notu
  `note.not_found` dönüyor (ADR-0012).

Not: link yalnızca künye. Sunucu o adrese hiçbir istek atmıyor ve
içeriğini çekmiyor (ADR-0020), dolayısıyla linki değiştirmek dış dünyaya
dokunan hiçbir iş tetiklemiyor. Pencerede bu kullanıcıya da yazıyor.

## Hiza: sarmalayıcı değil paylaşılan sabit

Liste ve not sayfası orta kolonda **aynı kutuyu paylaşıyor**: `Desk.jsx`
içinde tek bir `<main>` var, `noteId` varsa not sayfası, yoksa liste
çiziliyor. Hizaları ayrı düşerse nota her geçişte içerik yana zıplıyor.

İlk çözüm hizayı `Desk.jsx`'teki tek bir sarmalayıcıya koymaktı. Künye
çizgisinin tam genişlikte olması bunu bozdu — sarmalayıcının yatay
boşluğu çizgiyi iki yandan kırpıyordu:

```
sarmalayici ile:    |  ----------------  |   kirpilmis
sabit ile:          ---------------------   tam genislik
```

Sarmalayıcı kalktı, `ui.js` içinde iki sabit kaldı:

```
kolon   "px-5 lg:px-12"       yatay bosluk
olcu    "max-w-[42rem]"       okuma genisligi (satirda 70-80 karakter)
```

Kullanım sırası da bağlayıcı: boşluk DIŞ bantta, ölçü İÇ blokta. Böylece
not sayfası üç bant kurabiliyor ve çizgi iki bandın arasında, boşluğun
dışında duruyor.

Garanti değişmedi, tek kaynak değişti. Test de bunu sınıyor: iki sayfanın
boşluk ve ölçü sınıfları birbirinin aynısı olmak zorunda.

## Sırada ne var: zengin metin 06'ya gitti

Bu aşamanın sonunda şu istendi: yapıştırılan metnin yazı tipi, boyutu,
rengi ve arka planı seçimle değiştirilebilsin — yani standart bir not
uygulaması gibi.

Bu 05'in içine girmedi, çünkü:

```
saklanan bicim        Body string  ->  belge (JSON)
                      arka ucta alan, dogrulama ve sinir
                      tanimi degisiyor

inline-annotations    aralik + Realign  ->  editorun mark sistemi
                      editorlerde isaretler metne YAPISIK yasiyor,
                      yani Realign gereksiz kaliyor
                      -> 06'nin plani daha yazilmadan dustu
```

Yeni sıra:

```
05  not yuzeyi            ARSIVLENDI
      |
      v
06  zengin metin          editor secimi, saklama bicimi, yeni ADR,
                          sunucu tarafinda beyaz liste dogrulamasi
      |
      v
07  inline-annotations    aciklama = editorun mark'i
```

**ADR-0021 bu işe engel değil.** Kararın kendi metni "zengin yazı, React
elemanlarına ayrıştırılarak çizilir" diyor; yasak olan `innerHTML`. Engel
olan tek şey `reading-notes` spec'indeki bir cümleydi ("Gövde düz metin
MUST olarak saklanır") ve o 06'da `MODIFIED` olarak değişecek.

Editör adayları araştırıldı ve rakamlar 06'nın design'ına yazılacak:

| | Sürüm | Not |
|---|---|---|
Lexical (Meta) | 0.54.0 | React için yazılmış, `@lexical/mark` hazır. Hâlâ 0.x — küçük sürümler arasında arayüz değişebiliyor |
TipTap | 3.35.2 | Kararlı ana sürüm, altında ProseMirror. Daha büyük bağımlılık ağacı, bazı eklentileri ücretli |

Güvenlik tarafında bulunan şey: Lexical'da **CVE-2023-30792** var —
bağlantı `href`'inde `javascript:` şemasının geçmesi, 0.10.0'da
kapatılmış. Dersi zaten ADR-0021'de yazılı (şema beyaz listesi), yani
editörün varsayılan bağlantı davranışına güvenilmeyecek.

Asıl güvenlik meselesi kütüphane değil **paylaşım**: bugün her hesap kendi
notunu çiziyor, kötü bir belge yazan kendine zarar veriyor. Faz 10'da not
başka bir hesabın tarayıcısında çizilecek — belgenin sunucuda beyaz
listeye göre doğrulanması o günden önce yapılmalı. Bu 06'nın ADR'sine
yazılacak.

## Dosyalar

| Dosya | Ne oldu |
|---|---|
`frontend/tailwind.config.js` | serin palet, `rail`, `accentSoft`, `fontFamily.content` |
`frontend/src/index.css` | ölü kurallar silindi, zemin ve metin rengi |
`frontend/src/ui.js` | `line`/`muted` tonları, `kolon` ve `olcu` sabitleri |
`frontend/src/notes/source.js` | **yeni** — `domainOf` |
`frontend/src/notes/source.test.js` | **yeni** — 7 test |
`frontend/src/notes/NoteActions.jsx` | **yeni** — üç nokta menüsü |
`frontend/src/notes/NoteList.jsx` | baştan yazıldı, `NoteRow` ayrıldı |
`frontend/src/notes/NotePage.jsx` | üç bant, menü, yazı yüzeyi, oto-kayıt, `EditSourceDialog` |
`frontend/src/api/notes.js` | `updateSource` |
`frontend/src/Desk.jsx` | beyaz yüzey, `rail` zeminli ağaç, üst bantta renk geçişi |
`frontend/src/notes/notes.test.jsx` | 21 → 55 test |
`backend/.../application/note_repository.go` | `UpdateSourceURL` portu |
`backend/.../infrastructure/note_repository.go` | port karşılığı |
`backend/.../command/update_source_handler.go` | **yeni** |
`backend/.../api/server.go` | `PATCH /notes/:id/source` |
`backend/.../notes/module.go` | handler bağlandı |

## Testler

```
on uc dosya, 227 test     (05 oncesi 198)
backend: butun paketler yesil, notes infrastructure 29s (gercek MongoDB)
npm run build             gecti
security.test.js          9 test, temiz
```

Kaynak linki ucu ayrıca **gerçek bir hesapla** denendi ve veriler silindi:

| Deneme | Sonuç |
|---|---|
Boşluklu geçerli adres | 200, kırpılmış |
`javascript:alert(1)` | 400 `note.source_url_invalid` |
Boş dize | 200, kaynak kalktı |
Başka hesabın notu | 404 `note.not_found`, link yazılmamış |

Dört kural **kırarak** doğrulandı:

- `NoteList`'e ayrı bir yatay boşluk verildi → "iki sayfanın hizası
  birbirinin aynısı" testi kırmızıya döndü, geri alınınca yeşile.
- `NoteList`'e `mx-auto max-w-[42rem]` geri konuldu → hiza testi kırmızı.
- Satırda alan adı yerine tam adres yazdırıldı → "satırda yalnız alan adı
  yazar" testi kırmızı.
- Oto-kayıt testleri iki kere kendi kurgusu yüzünden kırmızı kaldı: sahte
  sunucu hem okumaya hem yazmaya aynı gövdeyi döndürüyordu, yani kullanıcı
  "değişmemiş metin" yazmış oluyordu ve kayıt haklı olarak atlanıyordu.
  Testin kurgusu düzeltildi, kodun davranışı değil.

## Kapsam dışında bir düzeltme

`identity` tarafında bir test düzeltildi: `token_issuer_test.go` içindeki
`TestIssuedTokenVerifiesBackToTheSameUser`, elle yazılmış sabit bir tarihle
(`2026-12-08 12:00`) jeton üretip onu doğruluyordu. `Verify` gerçek saati
okuyor ve ona zaman enjekte edilemiyor, dolayısıyla jeton **ertesi gün
süresi dolmuş** sayılıyordu. Test takvim ilerledikçe kendiliğinden
kırmızıya dönmüştü.

Düzeltme: son kullanma hesabı sabit anla sınanmaya devam ediyor, doğrulama
ise gerçek saatle üretilmiş jetonla yapılıyor.

05'in kapsamında değildi ama bütün testlerin geçmesini engelliyordu.

## Change niçin uzun açık kaldı

Arka uç değişmediği sürece her tasarım düzeltmesi için ayrı change açmak,
işin kendisinden uzun sürüyor. Bu yüzden `05-note-surface` arşivlenmeden
duruyordu ve yüzeye ait her yeni iş oraya görev olarak eklendi — on iki
grup, 63 görev.

Kaynak linki ucu arka uca dokundu ama yeni change açılmadı: arşivleme
koşulu "cümle seçip açıklama ekleme işine geçilince" diye yazılıydı,
"herhangi bir arka uç işi" diye değil.

Zengin metin işi o eşiği geçti — gövdenin saklanan biçimini değiştiriyor
ve sonraki fazın planını düşürüyor. Change orada kapandı.

## Açık kalan soru

Yazı tipi ayrımı ve palet **bütün uygulamayı** bağlıyor ama tek bir
change'in `design.md`'sinde duruyor. Arşivlenince o dosya
`openspec/changes/archive/` altına gidiyor ve "niçin Georgia", "niçin
camgöbeği" sorularının cevabı orada kalıyor.

Bağlayıcı kararların yeri ADR. Bu muhtemelen **ADR-0032** olmalı ve 06'nın
zengin metin ADR'siyle birlikte yazılmak için iyi bir an.
