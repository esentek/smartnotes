# Design

## Context

Yüzeyin bugünkü hâli ve bu change'in neden açıldığı `proposal.md` → Why
içinde. Burada yalnızca yaklaşımı açıklayan kısıtlar var.

Dört kısıt işin şeklini belirliyor:

1. **Liste ve not sayfası aynı kutuyu paylaşıyor.** `Desk.jsx` içinde tek
   bir `<main>` var; `noteId` varsa `NotePage`, yoksa `NoteList` çiziliyor.
   Üç kolon yok. Bu change yerleşimi değiştirmiyor, yalnızca ikisini aynı
   hizaya getiriyor.
2. **Ham HTML basmak yasak** (ADR-0021). Her şey React düğümü olarak
   kuruluyor; işaretler, çerçeveler, noktalar sınıf ve eleman işi.
3. **Arka uç bu change'de hiç değişmiyor.** Listede gösterilen alan adı
   sunucudan gelmiyor; istemci `sourceUrl`'den kendisi çıkarıyor.
4. **Vurgu rengi sabit.** `accent` (#0e7490) ağaçta, pencerelerde ve
   düğmelerde yerleşik; değiştirmek kapsam dışı bırakılan yüzeylere
   dokunmak olurdu.

## Goals / Non-Goals

**Goals:**

- Renk kademesini ikiden üçe çıkarmak ve bunu token olarak tanımlamak, tek
  tek sınıf yazarak değil.
- İçerik ile arayüzü yazı tipi düzeyinde ayırmak.
- Satırın dinlenme / imleç / açık hâllerini **birbirine karışmayan üç
  işaretle** anlatmak.
- Hiçbir durumda yerleşimin kaymaması.

**Non-Goals:**

- Karanlık kip. Palet tek tema üzerine kuruluyor; ikinci temanın maliyeti
  bu change'in kazancından büyük.
- Yazı tipi dosyası paketlemek. Sistem yığınıyla başlanıyor.
- Hareket ve geçiş efektleri. Satırın imleç tepkisi anında olur.

## Decisions

### Karar 1 — Palet camgöbeği ailesine çekildi

İlk sürüm sıcak kremdi (`paper` #f7f6f3, `card` #efece6) ve petrol mavisi
vurguyla birlikte eski bir masaüstü uygulaması gibi duruyordu: sıcak zemin
üstünde soğuk bir vurgu, ikisi birbirine sürtünüyordu.

Karar: zemin de vurgunun tarafına çekiliyor. Yedi kademe, hepsi aynı
ailede.

```
token        deger      nerede
-----------  ---------  --------------------------------------
paper        #f4f7f8    sayfa zemini
card         #e3eef2    satir ve kutu zemini
mist         #d1e5ec    agac ve dugme hover zemini
line         #bcd6de    ayirici ve cerceve
muted        #5c7079    ikincil metin
ink          #152128    ana metin
accent       #0e7490    vurgu                      DEGISMEDI
accentSoft   #cfe6ec    vurgunun zemin tonu
```

`accentSoft` ayrı duruyor çünkü `accent`'in kendisi zemin olarak çok koyu:
üstüne yazılan metin okunmuyor. Küçük etiketler (not sayısı) ve seçili
durumlar onu kullanıyor.

`muted` Tailwind'in `stone` tonlarının yerinde: `stone` nötr-soğuk ama bu
palete göre renksiz, camgöbeği zemin üstünde kirli görünüyor.

**Vurgu rengi değişmedi.** Değiştirmek ağaca, pencerelere ve giriş
ekranlarına yayılırdı; zemini vurguya yaklaştırmak aynı uyumu tek dosyada
kurdu.

**Alternatif:** sıcak paleti korumak ve yalnız vurguyu kehribara çevirmek.
Reddedildi — kullanıcı açıkça camgöbeği/turkuaz istedi ve zemini
değiştirmek tek dosyada bitiyor, vurguyu değiştirmek on üç dosyada.

Kademeler arası fark bilinçli olarak küçük tutulmadı: ilk denemede
`card` ile `paper` arasındaki fark üç basamaktı ve satırlar zeminden
ayrılmıyordu — "çok düz duruyor" geri bildirimi tam olarak buydu. Fark
yaklaşık iki katına çıkarıldı.

### Karar 2 — İki yazı tipi yığını, ikisi de sistemden

```
ui        Tailwind varsayilani (system-ui ...)     DEGISMIYOR
content   Georgia, "Iowan Old Style",
          "Palatino Linotype", "Book Antiqua",
          serif
```

Georgia Windows ve macOS'ta kurulu geliyor; indirme yok, ilk çizimde
yazı tipi değişmesi (metnin bir fontla çizilip sonra zıplaması) yok.

`content` yalnız iki yere uygulanıyor: **not adı** ve **not gövdesi**.
Liste satırındaki not adı da buna dahil — satırda okunan şey içerik.

Gövde ölçüsü de değişiyor: `1.0625rem` boyut, `1.7` satır aralığı. Şu
anki `leading-8` (2.0) serif ile birlikte satırları fazla açıyor.

**Alternatif:** gerçek bir yazı tipi dosyası paketlemek (Source Serif,
Literata). Reddedildi — şimdilik: sistem yığını ölçülebilir bir fark
yaratıyor ve sıfır ağırlıkta. Dosya işi beğenilirse sonra gelir.

### Karar 3 — Üç hâl, üç ayrı işaret

Kullanıcının istediği şey "zemin hep dolu, imleçte çerçeve". Bunun bir
sonucu var: zemin artık hâl anlatmıyor, dolayısıyla **açık olan** notu
anlatacak üçüncü bir işaret gerekiyor. Yoksa hangi notun açık olduğu
kaybolur.

```
                zemin      cerceve     sol cubuk
dinlenme        card       yok         yok
imlec ustunde   card       line        yok
acik olan not   card       yok         accent
```

Ayrımın kuralı: **çerçeve geçici olanı, çubuk kalıcı olanı anlatır.**
Çerçeve imleç gidince kayboluyor; çubuk not kapanana kadar duruyor. İkisi
aynı anda görünebiliyor ve birbirini bozmuyor.

**Alternatif:** açık notu daha koyu bir zeminle göstermek. Reddedildi:
açık tonlar arasındaki fark ekrandan ekrana değişiyor, parlaklık ayarına
takılıyor; çubuk takılmıyor.

### Karar 4 — Çerçeve dinlenme hâlinde de var, yalnızca saydam

Satıra imleçle çerçeve **eklenirse** kutu iki piksel büyür ve içindeki
metin zıplar. Bütün liste titrer.

Çözüm: çerçeve her zaman duruyor, dinlenme hâlinde rengi saydam.

```
dinlenme   border + saydam renk   -> kutu olcusu zaten cerceveli
imlec      border + line rengi    -> yalniz renk degisiyor, olcu degil
```

**Alternatif:** `box-shadow` tabanlı halka (`ring`). Ölçüyü hiç
etkilemiyor ama gölge olduğu için yuvarlak köşelerde zemin rengiyle
karışıyor ve yazdırmada kayboluyor. Saydam çerçeve daha basit.

### Karar 5 — Nokta işareti düğmenin İÇİNDE çizilir

Satır şu an `<li>` içinde bir `<button>`. Zemin ve çerçeve düğmeye ait.
Noktayı `ul`'un `list-style` özelliğiyle çizdirmek onu **düğmenin dışına**
koyuyor: nokta zeminsiz kalıyor, çerçevenin dışında duruyor.

Karar: `ul` işaretsiz kalıyor, nokta düğmenin ilk çocuğu olarak bir eleman
hâlinde çiziliyor.

Numara kullanılmamasının sebebi spec'te yazılı: sıra sunucudan geliyor ve
son dokunulana göre değişiyor. Ekranda `1.` yazıp sonra o notun ikinci
sıraya düşmesi, olmayan bir sıralamayı varmış gibi gösterirdi.

### Karar 6 — Alan adı istemcide çıkarılır, hata yutulur

Sunucu alan adı göndermiyor ve bu change arka uca dokunmuyor. İstemci
`sourceUrl`'den kendisi çıkarıyor.

```
https://medium.com/@biri/aggregate-7f3a9b   ->   medium.com
https://www.martinfowler.com/bliki/x.html   ->   martinfowler.com
```

Tarayıcının adres çözücüsü kullanılıyor; `www.` öneki atılıyor. Çözülemeyen
bir değer gelirse **hata gösterilmiyor**: satır kaynak satırı olmadan
çiziliyor. Sebep: adresi sunucu zaten `http`/`https` diye doğruladı, buraya
bozuk bir değerin gelmesi beklenmiyor; gelirse de bu, listeyi çizmeyi
durduracak bir olay değil.

Not sayfası tam adresi göstermeye devam ediyor — kısaltma yalnızca listede.

### Karar 7 — Sola yerleşim tek yerden gelir

Liste ve not sayfasının ikisi de şu an kendi içinde `mx-auto max-w-[42rem]`
taşıyor. İki dosyada iki ayrı hiza kuralı var ve biri değişince diğeri
sessizce ayrı düşüyor.

Karar: ortalama kalkıyor, genişlik sınırı (`42rem`) kalıyor, hiza **tek bir
sarmalayıcıdan** geliyor. İki sayfa aynı kuralı paylaştığı için aralarında
geçişte kayma matematiksel olarak imkânsız hâle geliyor.

`42rem` korunuyor: satırda 70-80 karakter, okuma için doğru ölçü. Sola
yerleşmek ölçüyü değiştirmiyor, yalnızca boşluğu sağa topluyor.

### Karar 8 — Ölü CSS silinir

`index.css` içinde `mark.ann` ve `.thread-block` duruyor. İkisi de ilk
sürümün açıklama koduna aitti; o kod silindi, kurallar kaldı.

Silinmelerinin sebebi yalnız temizlik değil: `06-inline-annotations`
açıklamayı sıfırdan tasarlayacak ve bu kurallar orada yanlış bir başlangıç
noktası olarak kullanılır. Sarı zemin ve sol çizgi, karar verilmiş şeyler
değil, ilk sürümün tahminleri.

### Karar 9 — İşlemler üç nokta menüsünde toplandı

Beş işlem (statü, yeniden adlandır, linki düzenle, taşı, sil) künyede yan
yana dururken sayfanın üst yarısını kaplıyordu ve adın kendisi onların
arasında kayboluyordu.

Karar: hepsi adın yanındaki tek bir menüde. Künye yalnız ada ve kaynağa
kalıyor.

```
Aggregate nedir                                    [...]
https://medium.com/@biri/aggregate-7f3a9b           |
------------------------------------------------    v
                                            +------------------+
(govde)                                     | NOT STATUSUNU... |
                                            | v Okunacaklar    |
                                            |   Okunanlar      |
                                            |   ...            |
                                            |------------------|
                                            | Yeniden Adlandir |
                                            | Linki Duzenle    |
                                            | Tasi             |
                                            |------------------|
                                            | Sil              |
                                            +------------------+
```

**Statü menünün İÇİNDE, alt menü olarak değil:** dört seçenek tek bakışta
görünüyor ve hangisinde olduğun işaretli duruyor. Alt menü dört satır
için fazladan bir tık isterdi.

**Sil ayrı bölmede:** geri alınamayan tek işlem, diğerlerinin arasında
dururken yanlışlıkla tıklanmaya en yakın olan oydu.

İkinci kazanç: işlemler büyüdükçe (paylaşım, etiket) satır taşmıyor, menü
uzuyor.

### Karar 10 — "Metni düzenle" kaldırıldı, gövde her zaman yazılabilir

Gövde iki kipli bir kutuydu: okumak için `<p>`, yazmak için `<textarea>`,
arada bir düğme. Her dokunuşta iki tık ekliyordu.

Karar: sayfanın kendisi yazı yüzeyi. Çerçeve yok, zemin yok, kaydet
düğmesi yok — Word ya da telefon not uygulaması gibi.

Boş gövde ekranı da kalktı. Kesikli çerçeveli bir kutu ve "Gövde henüz
boş" cümlesi vardı; boş gövde bir eksiklik değil, akışın normal adımı.
Yerine yer tutucu geldi ve imleç ekranın çoğunu kaplayan bir alanda yanıp
sönüyor.

**Bu kararın 06 ile bir çakışması var ve bilinerek alınıyor.** Açıklama
geldiğinde seçilen cümle renklenecek, ama bir yazı kutusunun içine renk
konamıyor. O gün iki yol var:

```
a) kipli hale don        okuma kipi renkli div, yazma kipi textarea
                         -> bugun kaldirilan dugme geri gelir

b) bindirme              saydam metinli textarea, altinda ayni
                         olculerde renkli bir katman
                         -> bugunun duygusu korunur, olcu
                            eslesmesi kilcal bir is
```

Karar 06'ya ait. Bugün (b)'nin mümkün olduğu biliniyor, o kadar.

### Karar 11 — Oto-kayıt: bekleme artı odak çıkışı

Kaydet düğmesi olmayınca kaydın ne zaman olacağı kararlaşmak zorunda.

```
yazma durdu  + 1200 ms   ->  kaydet, LISTEYI TAZELEME
odak cikti               ->  bekleyeni iptal et, HEMEN kaydet,
                             listeyi tazele
```

**Niçin 1200 ms:** her tuşta kaydetmek dakikada yüz istek demek. Çok uzun
tutmak ise sekmeyi kapatan kullanıcının son cümlesini kaybettiriyor.

**Niçin odak çıkışı da var:** kullanıcının listeden başka bir nota
tıklaması önce odağı düşürüyor, sonra sayfayı değiştiriyor. Yani son
cümle bu yolla kurtuluyor — yalnız beklemeye bırakılsa 1200 ms dolmadan
sayfa değişirse gidecekti.

**Niçin liste yalnız odak çıkışında tazeleniyor:** liste "en son dokunulan
üstte" sıralı. Her oto-kayıtta tazelenseydi ağaç, sayılar ve liste saniyede
bir yeniden çekilir, dahası satırlar kullanıcı yazarken altından kayardı.

**Aynı metin iki kere gönderilmiyor.** Sunucuya en son giden metin bir
referansta tutuluyor; odak girip çıkınca ya da bekleme dolunca metin
değişmemişse istek atılmıyor.

**Not değişirken bekleyen kayıt iptal ediliyor** ve kaydetme işlevi not
kimliğini PARAMETRE olarak alıyor, kapanıştan okumuyor: bekleyen bir kayıt
varken kullanıcı başka nota geçerse metin doğru nota gitmeli.

### Karar 12 — Kaynak linki ucu arka uca eklendi

"Linki düzenle" için sunucuda uç yoktu: link not açılırken bir kere
yazılıyor, sonra sabit kalıyordu.

```
PATCH /api/v1/notes/:id/source   {"sourceUrl": "..."}  ->  200
```

Ad, gövde, statü ve başlıktan AYRI bir uç. Tek bir `PATCH /notes/:id`
beşini de yapabilirdi ama o zaman handler her istekte hangi alanın
geldiğine bakıp hangi kural kümesini uygulayacağına karar ederdi
(ADR-0022: uç başına tek iş).

**Boş dize geçerli:** not açılırken de link zorunlu değildi, sonradan
zorunlu hâle gelmesi tutarsız olurdu. Kaynağı kaldırmak bir işlem.

**Şema listesi tek yerde:** `domain.ValidateSourceURL`, not açarken de
güncellerken de aynı fonksiyon. İstemcide ikinci bir liste tutulmuyor —
iki liste zamanla ayrı düşerdi.

Bu grup arka uca dokunuyor ve yeni change açılmadı. Arşivleme koşulu
"cümle seçme işine geçilince" diye yazılı, "herhangi bir arka uç işi" diye
değil; kaynak linkini değiştirmek yüzeyin eksik parçasıydı.

### Karar 13 — Not yüzeyi beyaz, ağaç ayrı bir rayda

İlk hâlde sayfanın tamamı `paper` zeminindeydi ve ağaç `bg-white/60`
taşıyordu. Sonuç: not satırları (`card`) ağacın zeminiyle karışıyordu ve
"ağaçla liste aynı görünüyor" geri bildirimi geldi.

Karar: ikisi yer değiştiriyor ve üçüncü bir ton giriyor.

```
agac rayi      rail    #d8e7ec    serin, belirgin
not yuzeyi     white   #ffffff    okunan alan, kagit gibi
not satiri     card    #e3eef2    beyaz uzerinde ayri duruyor
sayfa zemini   paper   #f4f7f8    yalniz kenarlarda gorunuyor
```

Üç yüzey üç ayrı tonda. `rail`'in `card`tan koyu olması zorunlu: ikisi
aynı olsaydı ağaç ile not satırları yine aynı görünürdü — yani çözülen
sorun geri gelirdi.

**Alternatif:** ağacı `card` yapmak. Reddedildi, yukarıdaki sebeple.

### Karar 14 — Hiza sarmalayıcıdan değil paylaşılan sabitten geliyor

Karar 7'de hiza tek bir sarmalayıcıya konmuştu. Künye çizgisinin tam
genişlikte olması bunu bozdu: sarmalayıcının yatay boşluğu çizgiyi iki
yandan kırpıyor.

```
sarmalayici ile:        |  ----------------  |   kirpilmis
sabit ile:              ---------------------   tam genislik
```

Karar: sarmalayıcı kalkıyor, `ui.js` içinde iki sabit duruyor ve iki
sayfa da onları kullanıyor.

```
kolon   "px-5 lg:px-12"       yatay bosluk
olcu    "max-w-[42rem]"       okuma genisligi
```

Kullanım sırası da aynı: boşluk DIŞ bantta, ölçü İÇ blokta. Böylece not
sayfası künye bandı / çizgi / gövde bandı diye üç parça kurabiliyor ve
çizgi iki bandın arasında, boşluğun dışında duruyor.

**Karar 7 düşmedi, taşındı:** garanti aynı (iki sayfa aynı hizada, geçişte
kayma yok), tek kaynak artık sarmalayıcı değil bu iki sabit. Test de bunu
sınıyor: iki sayfanın boşluk ve ölçü sınıfları birbirinin aynısı olmak
zorunda.

### Karar 15 — Yazı alanı içeriğe göre büyüyor

Alan sabit yükseklikteydi (`min-h-[60vh]`) ve içerik taşınca **kendi
içinde** kayıyordu: sayfa duruyor, metin bir pencerenin içinde akıyordu.
Bir not uygulamasında okunan şey sayfanın kendisi olmalı.

Karar: yükseklik her değişiklikte içeriğe göre ayarlanıyor ve alan
`overflow-hidden` taşıyor.

```
her degisiklikte:
  el.style.height = "auto"            <- ZORUNLU
  el.style.height = el.scrollHeight
```

`auto` ataması olmadan yükseklik yalnız büyür; kullanıcı satır silince
küçülmezdi, çünkü `scrollHeight` mevcut yüksekliğin altına inmiyor.

`min-h-[60vh]` kalıyor: boş notta imleç geniş bir alanda yanıp sönüyor,
tıklanacak küçük bir kutu değil.

**Alternatif:** `contenteditable`. Reddedildi — bu change zengin metin
yapmıyor ve `contenteditable` yalnız bunun için getirilecek bir maliyet
değil. Zengin metin 06'nın işi ve orada editör kütüphanesi tartışılacak.

### Karar 16 — Karakter sayacı kalktı, aşım uyarısı kaldı

Sayaç gövdenin altında bir çizgiyle duruyordu ve okuma yüzeyini bir forma
çeviriyordu.

Asıl sebep ileriye dönük: 06'da zengin metin gelince saklanan biçim
belgeye dönüyor ve sınır karakter üzerinden yeniden tanımlanıyor. Şimdiki
sayıyı göstermek, yakında yanlış olacak bir sayıyı göstermek demek.

Uyarı KALIYOR: sınır aşıldığında kaydedilmediği yazılı duruyor. Sessizce
kaydedilmeyen yazı en kötü sonuç.

## Risks / Trade-offs

**Georgia her yerde yok** → Yığın `serif` ile bitiyor, o da her tarayıcıda
bir karşılık buluyor. Linux ve Android'de görünüm değişiyor ama bozulmuyor.
Tek tarayıcıda tek kullanıcı olan bir uygulamada bu kabul edilebilir;
sıkıntı olursa yazı tipi dosyası paketlenir.

**`card` ile `paper` farkı bazı ekranlarda zor görünüyor** → Satırın
tıklanabilirliği yalnız renge bağlı değil: imleç çerçevesi ve açık notun
çubuğu renk farkından bağımsız çalışıyor.

**Change açık kalıyor** → Buradaki kararlar arşive kadar ana spec'e
geçmiyor. Bilinerek alınan bir borç, `proposal.md` içinde yazılı.

**Tasarım dili tek bir change'in design.md'sinde duruyor** → Yazı tipi ve
palet bütün uygulamayı bağlıyor ama şu an tek bir change'in içinde. Arşiv
sonrası bu dosya `openspec/changes/archive/` altına gidiyor ve "neden
Georgia" sorusunun cevabı orada kalıyor. Aşağıdaki açık soru bu.

## Open Questions

**Tipografi ve palet ADR olmalı mı?** CLAUDE.md'ye göre bağlayıcı kararlar
`docs/02-architecture/adr/tr/` altında yaşıyor ve kod yazmadan önce
okunuyor. Yazı tipi ayrımı ile üç kademeli palet bu tanıma uyuyor: her yeni
ekran onlara uymak zorunda.

Bu change bir ADR yazmıyor, çünkü açılırken kapsamı dört dosya olarak
anlaşıldı. Soru arşivlemeye kadar bekleyebilir: cevap "evet" olursa
ADR-0032 olarak yazılır ve bu bölüm ona işaret eder. Spec'leri, yaklaşımı
ya da görev listesini değiştirmiyor.

**Zengin metin bu change'de YOK ve 06'ya taşındı.** Gövdenin yazı tipi,
boyutu, rengi ve arka planının seçimle değiştirilebilmesi istendi. Bu
gövdenin saklanan biçimini dizeden belgeye çeviriyor, sunucuda alan ve
sınır tanımını değiştiriyor ve `inline-annotations`'ın aralık tabanlı
planını düşürüyor — editör kütüphanelerinde işaretler metne yapışık
yaşadığı için `Realign` gereksiz kalıyor.

Bu yüzden sıra şöyle: `05-not-yuzeyi` arşivlenir, `06-zengin-metin`
açılır (editör seçimi, saklama biçimi, sunucu tarafında beyaz liste
doğrulaması, yeni ADR), `inline-annotations` ondan sonra gelir. Tersi
olursa 06'nın spec'i iki kere yazılır.

ADR-0021 bu işe engel DEĞİL: kararın kendi metni "zengin yazı, React
elemanlarına ayrıştırılarak çizilir" diyor. Yasak olan `innerHTML`.
