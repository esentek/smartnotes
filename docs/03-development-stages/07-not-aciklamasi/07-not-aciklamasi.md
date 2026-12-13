# 07 — Not açıklaması

Change: `07-inline-annotations` · arşivlendi (2026-12-11).

Ürünün çekirdeği: gövdede bir cümle seçiliyor, altına bir açıklama
bağlanıyor, açıklamanın içine istenildiği kadar yazı yazılıyor. Not
uygulaması olmaktan çıkıp bu ürün olmasını sağlayan şey bu.

## Ne bitti

```
grup 1-4   adres durumu   BITTI
grup 5     aciklama       BITTI
grup 6     resim          BITTI
grup 7     kaynaklar      BITTI
```

**Etiket bu change'den çıktı** ve `08-tag-index` oldu. Kuralları (etiket
adının normalleştirilmesi, sınırlar) 07'de yazıldı ve yerinde duruyor;
08 onların üstüne biniyor.

**Video yüklenmiyor**, bağlantı olarak gömülüyor (ADR-0033). Skill
formu ayrı bir change'e kaldı.

Ekranda çalışan hâli:

```
cumleyi sec       -> ustunde balon: "Aciklama ekle"
ekle              -> cumlenin alti camgobegi cizili, sonunda (i)
(i) ya da cizgi   -> cumlenin HEMEN ALTINDA iplik acilir
"Aciklama ekle"   -> zengin metin kutusu; Ekle ile kaydedilir
"Kaldir"          -> onay seridi; cumle kalir, aciklama gider
resme sag tik     -> kopyala; nota sag tik -> yapistir; resim gelir
govdenin altinda  -> Kaynaklar bolumu: adres ekle, kaldir
```

## Önce adres durumu geldi, açıklama değil

07 açıklamayla başlamadı. Bütün uygulama tek bir yolda yaşıyordu:

```
sayfa yenilenince   ana ekrana donuyordu
geri dugmesi        bir adim geri gitmiyor, UYGULAMADAN CIKIYORDU
baglanti paylasma   herkesin adresi ayni
```

Üç yol açıldı — `/`, `/t/<başlıkId>/<statü>`, `/n/<notId>` — ve
`Desk`'teki üç durum (seçili başlık, statü, açık not) adresten
**türetiliyor**; artık `useState` ile tutulmuyorlar. Tek yön: tıklama
adrese yazıyor, ekran adresi okuyor.

Geçersiz kimlik **boş ekrana** düşüyor. "Bulunamadı" ile "senin değil"
ayrımı yapılmıyor ve iki ekran **aynı bileşen** (`BosEkran`): ayrı
yazılsalardı zamanla ayrı düşerler ve ayrımı ekranın şekli ele verirdi
(ADR-0012).

## İşaret metne yapışık yaşıyor

Açıklamanın gövdedeki yeri **aralık olarak saklanmıyor** (ADR-0032).
Editörde bir *işaret* olarak duruyor ve metin düzenlendiğinde onunla
birlikte kayıyor:

```
once:   [Aggregate bir tutarlilik siniridir]
        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ isaret
yaz:    "DDD'de " basina eklendi
sonra:  DDD'de [Aggregate bir tutarlilik siniridir]
        isaret METINLE BIRLIKTE kaydi, hesaplayan kod YOK
```

Aralık saklansaydı her düzenlemeden sonra bütün açıklamaların yerini
yeniden hesaplayan bir kod gerekirdi (`Realign`). O plan düştü.

Gövdede duran tek şey **kimlik**:

```html
<span data-annotation-id="6512a1b2...">Aggregate bir ...</span>
```

Açıklamanın metni, yazıları ve etiketleri gövdede değil, notun
`annotations` dizisinde.

## Gövde kazanır

İki yer var ve ikisi ayrı anda yazılıyor: gövde (oto-kayıt) ve açıklama
kayıtları. Tutarsızlık ihtimali gerçek. Kural tek cümle:

> Gövde kaydedilirken, **gövdedeki işaretler doğrudur**.

```
isareti olmayan kayit   -> kayit DUSER
kaydi olmayan isaret    -> isaret GOVDEDEN SILINIR
```

Kendi kendini onarıyor: öksüz kayıt imkânsız, transaction gerekmiyor
(bu projede transaction yok — ADR-0010).

**Açıklama silmenin ucu yok ve olmayacak.** Kullanıcı "Kaldır" deyince
istemci yalnız işareti söküyor; gövde kaydı kaydı da düşürüyor. Ayrı bir
silme ucu iki yere birden dokunmak demekti.

## Saklama

Açıklamalar notun İÇİNDE, gömülü dizi olarak (ADR-0011). Ayrı koleksiyon
yok, JOIN yok, not silinince beraber gidiyorlar.

```
notes
  _id, userId, title, body, ...
  annotations: [
    { id, selectedText, tags: [...],
      turns: [ { id, seq, kind, payload } ] }
  ]
```

`selectedText` kaydın içinde ve işi **gösterim**: iplik kendi başlığını
yazıyor, etiket sonuç sayfası işaretli cümleyi gösterecek. Konum bulmaya
yaramıyor — o iş gövdedeki işaretin kendisinde.

**Dizi bir bütün olarak yeniden yazılmıyor, `$pull` kullanılıyor.**
Yeniden yazılsaydı oto-kayıt (1,2 saniye gecikmeli) ile açıklama ekleme
yarışırdı: kayıt eklenmeden önce okunan dizi, eklendikten sonra geri
yazılınca yeni kaydı sessizce siler.

## Uçlar

```
POST   /api/v1/notes/:id/annotations                    201
POST   /api/v1/notes/:id/annotations/:aid/turns         201
PATCH  /api/v1/notes/:id/annotations/:aid/turns/:tid    200
DELETE /api/v1/notes/:id/annotations/:aid/turns/:tid    200

POST   /api/v1/notes/:id/images                         201  multipart
GET    /api/v1/files/:id                                200  baytlar

POST   /api/v1/notes/:id/sources                        201
DELETE /api/v1/notes/:id/sources/:sourceId              200
```

Resim uçları JSON taşımıyor, o yüzden `Serve` değil ikizlerini
kullanıyorlar: `ServeUpload` ve `ServeBlob` (`pkg/httpserver`).
İmzaları yalnız stdlib tipi taşıyor — application katmanı web
çerçevesini göremiyor (ADR-0005).

Dosya okuma ucu **kendi kökünde** (`/files/:id`), notun altında
değil: adres gövdenin içine yazılıyor ve orada notun kimliğini
taşımak gereksiz bir bağ olurdu — resim başka bir nota taşınsa adres
bozulurdu. Sahiplik dosyanın kendi künyesinden okunuyor.

Eski `PATCH /:id/source` ucu KALKTI: tek bir adresi değiştiren bir
uç, listeye eklemeyi ve listeden çıkarmayı anlatamıyor.

Dördü de **notun tamamını** döndürüyor: istemcinin gövdeye işareti
koyabilmesi için yeni kimliği, ipliği çizebilmesi için kayıtların son
hâlini bilmesi gerekiyor.

Kimliği **sunucu üretiyor**. İstemci üretseydi aynı kimliği iki kere
gönderebilir ya da başka bir açıklamanın kimliğini tahmin edebilirdi.
Sıra bu yönde olmak zorunda: kayıt önce doğuyor, işaret sonra konuyor.

Korunan önek `/api/v1` olduğu için koruma tablosuna satır eklenmedi;
testle doğrulandı.

## Ekranda

**Balon** — metin seçilince seçimin üstünde beliriyor. Araç çubuğunda bir
düğme değil: açıklama her zaman bir seçime ait, seçim yokken o düğme
"önce metin seç" demek zorunda kalırdı.

Kesişen seçimde düğme **pasif ve sebebi yazılı**. Gizlenseydi "neden
olmuyor" sorusunun cevabı ekranda olmazdı. Kesişme zaten şema
seviyesinde imkânsız — üstüne yazmak eskisini **sessizce** silerdi.

**İşaret** — camgöbeği alt çizgi, zemin yok. Zemin kullanılamıyor çünkü
zemin 06'dan beri **vurgunun**; ikisi aynı cümlede olunca ayırt
edilemezdi. İşaretin sonunda **(i)** duruyor: dolu = iplik kapalı, boş =
açık. İkon belgenin parçası değil, bir dekorasyon — kaydedilen metne
girmiyor, kopyalanan metinde çıkmıyor.

**İplik** — cümlenin bulunduğu bloğun hemen altında, **akışın içinde**
açılıyor: altındaki metin aşağı kayıyor, iplik metnin üstüne binmiyor.
Sağda yüzen bir panel ya da üstte açılan bir pencere, okunan cümleyle
iplik arasındaki bağı koparırdı.

**Açıklama kutuları** — her biri gövdeyle aynı zengin metin kümesini
kullanıyor, yani aynı beyaz listeden geçiyor. Başlıklarına tıklayınca
katlanıyorlar ve katlıyken ilk satırları kapakta görünüyor.

Araç çubuğu kutunun **üstünde, akışta** duruyor. Önce yüzüyordu ve
üstündeki metni kapatıyordu.

## İki ayrı silme, iki ayrı davranış

```
tek bir aciklama kutusu silinir  ->  ONAY YOK
                                     giden sey bir kutu

govdeden aciklamali metin silinir -> ONAY VAR
                                     giden sey ipligin tamami

"Kaldir" dugmesi                 ->  ONAY VAR (kirmizi serit)
                                     cumle kalir, aciklama gider
```

Gövdedeki silme **tek yerde** yakalanıyor: ProseMirror'ın bütün
işlemlerinin geçtiği süzgeç. Kullanıcının bir açıklamayı yok edebileceği
yol bir değil — seçimi silmek, üstüne yazmak, kesmek, yapıştırmak, geri
almak. Her yolu kendi yerinde yakalamak her yeni yolda bir boşluk
bırakırdı.

**Kısmi silme onay istemiyor:** işaretin bir harfi silindiğinde açıklama
gövdede duruyor. Her harfte pencere açmak yazmayı imkânsız yapardı.

Onaylanan işlem **yeniden veriliyor** — silme kodu ikinci kere yazılmıyor,
kullanıcının yaptığı işlemin kendisi koşuyor.

## Yapıştırmada işaret düşüyor

Açıklamalı bir cümle kopyalanıp başka yere yapıştırılınca **metin
geliyor, işaret gelmiyor**. İşaret bir kayda bağlı ve o kayıt metinle
birlikte gelmiyor:

```
baska nota    -> o notta o kimlik yok, ilk govde kaydinda duserdi
ayni nota     -> ayni kimlik IKI araliga duserdi; sunucu bolunmus
                 aciklama sayip kaydi reddederdi
```

## Resim

Gövde 06'dan beri biçimli bir belge ama resim taşıyamıyordu. Artık
taşıyor ve yolu tek: **yapıştırma**.

### Akış

```
1  KAYNAK SAYFADA   resme sag tik -> Kopyala
2  NOT SAYFASINDA   sag tik -> Yapistir   (ya da Ctrl+V)
3  TARAYICI         panoda METIN degil DOSYA var:
                      event.clipboardData.files
4  ISTEMCI          olayi yakalar, tarayicinin kendi yapistirmasini
                    DURDURUR ve dosyayi yukler:
                      POST /api/v1/notes/<notId>/images   (multipart)
5  SUNUCU           baytlarin BASINA bakip tipi okur
                    diske yazar, kunyeyi Mongo'ya atar, doner:
                      { id, src: "/api/v1/files/<dosyaId>", mime, size }
6  ISTEMCI          govdeye bir RESIM DUGUMU koyar:
                      <img src="/api/v1/files/<dosyaId>" alt="...">
7  OTO-KAYIT        govdeyi 1,2 sn sonra kaydeder
                    -> belgede yalniz ADRES var, bayt yok
8  SAYFA ACILINCA   tarayici o adresi ister
                      GET /api/v1/files/<dosyaId>   (oturum gerekli)
```

**Özel sağ tık menüsü yazılmadı.** Tarayıcının kendi menüsü zaten
orada ve kullanıcı onu biliyor; kendi menümüz hem öğrenilecek ikinci
bir şey hem de klavyeyle yapıştırmayı (`Ctrl+V`) bozmamak için yine
aynı yolu çağırmak zorunda kalırdı.

### Baytlar belgede değil, adres belgede

```
SECILMEYEN YOL 1   resmi base64 olarak govdeye gommek
                   oto-kayit belgenin TAMAMINI gonderiyor:
                   5 MB'lik resim -> her 1,2 saniyede 5 MB yukari
                   Mongo'nun 16 MB belge siniri iki uc resimde dolar
                   saklama bicimi ayrica %33 sisiriyor

SECILMEYEN YOL 2   hotlink: resmi kaynak siteden cekmek
                   her not acilisinda o siteye istek gider
                   kaynak site kullanicinin o notu ne zaman actigini
                   gorur -> "gizli defter" iddiasi coker (ADR-0020)
                   kaynak resmi silerse not bozulur

SECILMEYEN YOL 3   GridFS: resmi Mongo'ya koymak
                   veritabanini dosya sunucusu olarak kullanmak demek;
                   ADR-0010 Mongo'yu BELGE deposu olarak secti

SECILEN YOL        diskte dosya, govdede adres
```

Uygulamanın artık **iki saklama yeri** var: Mongo ve disk. Yedekleme
ikisini birden kapsamak zorunda — bu, seçilen yolun bedeli.

### Dosya nerede duruyor

```
<kok>/<kullaniciId>/<dosyaId>.<uzanti>
 ^     ^             ^          ^
 |     |             |          dosyanin ICERIGINDEN okunan tipten
 |     |             sunucunun urettigi ObjectID
 |     oturumdan gelen kimlik
 yapilandirmadan (FILES_ROOT)
```

**Yola kullanıcının yazdığı hiçbir dize girmiyor.** Not başlığını
klasör adı yapmak yol aşımının (path traversal) klasik kapısı: başlık
değişiyor, içinde `/` ve `..` olabiliyor, aynı ad iki kere konabiliyor.
Her iki parça da üretilmiş kimlik olunca o kapı hiç açılmıyor.

**Depo konteynerin İÇİNDE DEĞİL.** Konteyner her derlemede siliniyor;
içeride olsaydı yüklenen resimler de giderdi. `docker-compose.yml` bind
mount ile makinenin diskine bağlıyor (`smartnots/.data/files`), yani
dosyalar görünür bir klasörde duruyor ve yedeklenebiliyor.

Yazma **önce geçici ada** yapılıp sonra taşınıyor: yazma yarıda
kalırsa (disk doldu, süreç öldü) hedef yolda yarım bir dosya kalmıyor.
Yarım dosya en kötüsü — tarayıcı onu bozuk resim olarak çiziyor ve
sebebi hiçbir yerde yazmıyor.

### Tip istemciye sorulmuyor

`Content-Type` başlığı ve dosya adı istemciden geliyor; ikisi de
serbestçe yazılabiliyor. Bir betik dosyası `image/png` diye
gönderilip diske yazılabilirdi.

Tip baytların başındaki **imzadan** okunuyor:

```
PNG    89 50 4E 47 0D 0A 1A 0A
JPEG   FF D8 FF
GIF    "GIF87a" / "GIF89a"
WEBP   "RIFF" + dort bayt uzunluk + "WEBP"
```

Uzantı da bu tipten üretiliyor, dosya adından değil.

**SVG bilerek yok.** SVG bir resim değil: içinde betik çalıştırabilen
bir belge. Beyaz listeye girseydi, yüklenen her dosya tarayıcıda kod
çalıştırma ihtimali taşırdı.

### Beyaz liste hotlink'e açılmıyor

`image` düğümü beyaz listeye girdi ama `src` **serbest adres kabul
etmiyor**: yalnız kendi dosya ucumuzun biçimi geçiyor
(`/api/v1/files/` + 24 onaltılık karakter).

Serbest bırakılsaydı sunucu şunu taşıyan bir gövdeyi kabul ederdi:

```html
<img src="https://baskasite/takip.gif">
```

ve her not açılışında o siteye istek giderdi. Denetim **iki yerde**:
istemcide düğüm hiç kurulmuyor (`getAttrs` eşleşmeyi reddediyor),
sunucuda gövde kaydında düşüyor.

Bu yüzden **sayfa kopyasındaki resimler gelmiyor**: panodaki HTML
resimleri dış adreslerle taşıyor, indirmek dışa istek, adres olarak
bırakmak hotlink — üçüncü yol yok. Word de aynısını yapıyor. Şerit
bunu söylüyor, yoksa "resimlerim kayboldu" diye okunuyor.

### Sıra: önce yükle, sonra düğümü koy

```
1  dosyayi yukle      <- burada basarisiz olabilir
2  govdeye dugum koy
```

Tersi sıra — önce yer tutucu koyup sonra yüklemek — daha hızlı
görünürdü ama başarısızlıkta gövdede kırık bir resim bırakırdı ve o
gövde oto-kayıtla sunucuya giderdi. Yükleme olmazsa gövde hiç
değişmiyor; sebep şeritte yazılı.

### Resim metnin İÇİNDE yaşıyor

Resim bir **karakter** gibi davranıyor: paragrafın içinde duruyor.

```
once [resim] sonra        <- ayni paragrafta, metinle yan yana
```

Doğrudan sonuçları:

```
yanina bosluk konabiliyor      -> imlecle saga sola itiliyor
onundeki harf silinebiliyor    -> geri tusu resmi geri cekiyor
hizasi PARAGRAFIN hizasi       -> arac cubugu zaten hizaliyor
```

**İlk hâli blok bir düğümdü** ve ekranda denenince kullanılamaz
bulundu: resim kendi satırını kaplıyor, yanına hiçbir şey
yazılamıyor, imleçle yeri değiştirilemiyordu. Her metin editöründe
resim bir karakter gibi davranıyor; burada da öyle oldu.

Hiza için resme **ayrı nitelik verilmiyor**: resmi ortalamak, içinde
bulunduğu paragrafı ortalamak demek. İki ayrı hiza kaynağı olsaydı
hangisinin kazandığı belirsiz kalırdı.

### Boyut köşeden sürüklenerek

Resim seçilince sağ alt köşesinde bir tutamak beliriyor:

```
  +------------------+
  |                  |
  |      resim    %64|   <- suruklerken oran yazili
  |                  #   <- tutamak, YALNIZ secili resimde
  +------------------+
```

**Belgeye yalnız fare bırakılınca yazılıyor.** Her fare hareketinde
yazmak yüzlerce işlem demekti ve her biri geri alma geçmişine bir adım
eklerdi: tek bir boyutlandırmadan sonra `Ctrl+Z` yüz kere basılması
gerekirdi. Sürükleme sırasında gösterilen boyut bir önizleme.

**Genişlik yüzde, piksel değil.** Gövdenin genişliği ekrana göre
değişiyor; piksel saklansaydı dar bir ekranda resim kolonu taşar,
geniş ekranda minik kalırdı. Yükseklik hiç saklanmıyor — oranı tarayıcı
koruyor. Ölçünün paydası gövdenin genişliği: yüzde ona göre anlamlı.

**Önce dört basamaklı düğmeler vardı** (%25/%50/%75/%100, resmin
üstünde beliren bir kutudan). O da ekranda denenince kullanılamaz
bulundu: izin verilen dört boydan birini seçmek, boyutlandırmak değil.
Kutu tamamen kalktı — hizalama zaten araç çubuğunda, boyut da artık
tutamakta.

**Yapıştırılan `width` alınmıyor**, aralık içinde olsa bile: sayfadan
gelen `width="50"` 50 PİKSEL demek, bizim `data-width="50"` ise %50.
Karıştırılırsa yapıştırılan küçük bir ikon sayfanın yarısını kaplar.

Aralık dışındaki genişlik **kırpılmıyor, düşüyor**: aralığın dışında bir
değer gönderen istemci zaten bozuk, sayısını "düzeltmek" uydurma bir
boyut üretmek olurdu.

### Büyütmenin kendi düğmesi var

Resmin sağ üst köşesinde bir büyüteç duruyor; tıklanınca resim tam
ekran açılıyor. Esc, kapatma düğmesi ve zemine tıklamak kapatıyor.

**Resmin kendisine tıklamak büyütmüyor, seçiyor.** Seçim,
boyutlandırma tutamağının çıkması için gerekli. Tıklamak hem seçip hem
büyütseydi, boyut değiştirmek isteyen kullanıcı her seferinde tam
ekrana düşerdi.

Büyüteç fareyle üstüne gelince beliriyor, seçiliyken de duruyor: her
resmin köşesinde sürekli duran bir ikon okunan sayfayı arayüzle
doldururdu.

**Tam ekran katmanı gövdenin dışında çiziliyor** (React portal ile
`document.body`). İçeride kalsaydı editörün kendi yığılma bağlamına
girer ve sayfanın tamamını örtemezdi; dahası basılan tuşlar
ProseMirror'a ulaşır, Esc gövdeye yazılırdı.

### Eski kayıtlar taşınıyor

Blok sürümde saklanan resimler belgenin **doğrudan çocuğu**; yeni şema
onları kabul etmiyor ve editör sessizce atardı — kullanıcı resimlerinin
kaybolduğunu görürdü.

```
ESKI   doc > image
YENI   doc > paragraph > image
```

Okuma yolunda bir dönüşüm var: belgenin çocuğu olan her resim bir
paragrafa alınıyor, eski hizası da paragrafa taşınıyor. İlk oto-kayıtla
yeni biçim yazılıyor ve kayıt kendiliğinden düzeliyor. Göç mekanizması
yok (ADR-0010), bu yüzden dönüşüm okuma tarafında.

### Resmi kim görebilir

`GET /api/v1/files/:id` korunan uçlardan biri. Oturum yoksa 401;
dosya senin değilse 404 — 403 değil, çünkü 403 "var ama senin değil"
demek olurdu (ADR-0012). Adres tahmin edilse bile açılmıyor.

### Öksüz dosya kabul edildi

Dosya kaydı NOTA bağlı, gövdeye değil. Gövdede geçip geçmediğine
bakılmıyor: gövde kaydı resim yüklendikten saniyeler SONRA oluyor ve
"gövdede geçmiyorsa sil" demek, kullanıcı resmi yapıştırıp daha
kaydetmeden önce dosyayı silmek olurdu.

Bedeli: gövdeden silinen resmin dosyası diskte kalıyor. Tek
kullanıcılı bir defterde büyüme hızı düşük; temizlik ayrı bir iş
(ADR-0033 → Koda bırakılan).

## Kaynaklar

Notun tek bir `sourceUrl` alanı vardı ve künyede duruyordu. Gerçekte
bir not birden çok kaynaktan besleniyor: makale, onun atıf verdiği
ikinci makale, bir video.

```
sources: [ { id, url, label } ]
```

`label` boş olabilir; boşsa ekranda adresin kendisi yazılıyor. Adı
zorunlu kılmak her kaynak eklemeyi iki alanlık bir forma çevirirdi.

**Bölüm gövdenin ALTINDA**, künyede değil: künyenin sağı biçim
araçlarına ayrıldı ve üç dört kaynak orayı okunmaz yapardı. Altta
durması okuma sırasına da uyuyor — kaynakça makalenin sonunda olur.
Künyedeki "Kaynak:" satırı kalktı; iki ayrı yerde kaynak göstermek,
kullanıcının hangisine bakacağını bilememesi demekti.

**Eski kayıtlar kaybolmuyor.** Göç mekanizması yok, o yüzden okuma
yolu eski alanı listeye çeviriyor:

```
okuma     sources bos + sourceUrl dolu -> [{ id: "src-legacy", url }]
ilk yazma sources yaziliyor, sourceUrl ayni guncellemede SILINIYOR
```

Eski kaynağın kimliği **sabit** bir dize: rastgele üretilseydi her
okumada değişir ve kullanıcı o kaynağı silemezdi — silme isteği
gönderdiği kimlik artık var olmazdı.

## Yazı tipleri pakete taşındı

Gövde 17px/1.7 ile sıkışık duruyordu: okunacak bir sayfadan çok bir form
alanı gibi. 19px/1.8 oldu ve iki yazı tipi geldi:

```
Literata   okunan sey (not adi, govde, aciklama)
Inter      arayuz (agac, dugme, pencere)
```

İkisi de `@fontsource` paketlerinden, yani **npm'den**. Google'ın dağıtım
ağından çekmek, her not açılışında kullanıcının tarayıcısının Google'a
istek atması demekti; burası gizli bir defter. Kural değişmedi, dosyanın
nereden geldiği değişti.

08'de üçüncü bir aile eklendi: küçük başlıklar ve bant düğmeleri için
Manrope. Aynı yoldan, npm'den (08 → Üçüncü yazı tipi).

## Dosyalar

| Dosya | Ne |
|---|---|
`backend/.../domain/annotation.go` | Açıklama ve kutu kuralları, kesişme ve bölünme denetimi, uzlaştırma |
`backend/.../domain/document.go` | Beyaz listeye `annotation` işareti ve iki yazı tipi |
`backend/.../command/add_annotation_handler.go` | Açıklama açma |
`backend/.../command/add_turn_handler.go` | Kutu ekleme |
`backend/.../command/update_turn_handler.go` | Kutu güncelleme |
`backend/.../command/delete_turn_handler.go` | Kutu silme |
`backend/.../infrastructure/note_repository.go` | Gömülü dizi işlemleri, `$pull`, sınır denetimi |
`frontend/src/routes.jsx` | Üç yol |
`frontend/src/ui/BosEkran.jsx` | Geçersiz kimliğin ve seçimsizliğin ORTAK ekranı |
`frontend/src/notes/annotations.js` | Saf sorgular: kesişme, aralıklar, giden açıklamalar |
`frontend/src/notes/AnnotationBubble.jsx` | Seçim balonu |
`frontend/src/notes/aciklamaKatmani.js` | (i) ikonu ve ipliğin akışa yerleştirilmesi |
`frontend/src/notes/ThreadView.jsx` | İplik: başlık, kutular, kaldırma onayı |
`frontend/src/notes/TurnEditor.jsx` | Tek kutunun yazı yüzeyi |
`frontend/src/notes/BodyEditor.jsx` | İşarete tıklama, silme süzgeci, portal, resim yapıştırma |
`backend/.../domain/file.go` | Resim tipleri, imza okuma, adres biçimi |
`backend/.../domain/source.go` | Kaynak kuralları, eski alandan göç |
`backend/.../command/upload_image_handler.go` | Yükleme: tip, sınır, künye |
`backend/.../query/get_file_handler.go` | Okuma: önce künye (sahiplik), sonra baytlar |
`backend/.../command/source_handlers.go` | Kaynak ekle / kaldır |
`backend/.../infrastructure/file_store.go` | Disk: yol üretimi, geçici ada yazma |
`backend/.../infrastructure/file_repository.go` | Künye koleksiyonu |
`backend/pkg/httpserver/binary.go` | `ServeUpload` ve `ServeBlob` |
`frontend/src/notes/resimYukle.js` | Yükle, sonra düğümü koy |
`frontend/src/notes/SourcesSection.jsx` | Gövdenin altındaki kaynaklar bölümü |
`frontend/src/notes/ResimGorunumu.jsx` | Resmin çizimi, boyutlandırma tutamağı, büyüteç ve tam ekran |

## Testler

```
on yuz     340 test, 21 dosya
arka uc    butun paketler yesil; depo testleri GERCEK MongoDB'ye karsi
```

Her yeni koruma **bozularak** sınandı. Dördü ısırmadı ve dördü de gerçek
bir şey öğretti:

**1. Silme onayı hiç çalışmıyormuş.** `filterTransaction` `editorProps`
içine yazılmıştı; o bir *eklenti* alanı, `editorProps` alanı değil. Yani
fonksiyon hiç çağrılmıyordu. Eklentiye taşındı.

**2. Test yorum satırını kod sanıyormuş.** Sunucunun beyaz listesinden
`markAnnotation` satırı yorum yapılarak çıkarıldığında test yeşil kaldı:
`toContain` yorumun içindeki metni de görüyordu.

**3. Kesişme ölçümü gereksizmiş.** Kaldırıldığında hiçbir test kırmızıya
düşmedi — `nodesBetween` sıfır örtüşen düğümü zaten vermiyor. Kod
duruyor ama yorumu artık "bu hatayı önlüyor" demiyor.

**4. `setContent`'in onay işareti de kanıtlanamadı:** not değişince
editör sökülüyor, o yol hiç koşmuyor. Savunma olarak duruyor.

**5. Resim testi yanlış sebeple geçti ve gerçek bir hatayı kaçırdı.**
Dosya gönderme ucunun testi yeşildi ama tarayıcıda resimler kırık
geliyordu. Sebebi: handler dosyayı açıp `defer ile kapat` diyordu;
gövde ise handler DÖNDÜKTEN sonra yazılıyor, yani dosya daha
okunmadan kapanıyor ve istemciye boş yanıt gidiyordu.

Test bunu görmedi çünkü sahte dosya bellekte bir dizi okuyucusuydu ve
**kapandıktan sonra da okunabiliyordu**. `os.File` okunamıyor. Sahte
okuyucu kapandıktan sonra hata verecek hâle getirilince test kırmızıya
düştü ve hatayı gösterdi. Kapatmayı fasthttp zaten yapıyor: okuyucu
`io.Closer` ise bütün baytlar okunduktan sonra kapatıyor.

**6. Depo seviyesinde "olmayan kaynağı silmek" sınanmıyormuş.** O
kontrol bozulduğunda bambaşka bir test kırmızıya düştü — yani
koruma değil, yan etkisi yakalanıyordu. Kendi testi yazıldı.

**7. Yapıştırılan `width` testi ayırt edemiyormuş.** Test
`width="800"` kullanıyordu; 800 zaten aralığın dışında, yani kod
"önce `width` niteliğine bak" diye bozulduğunda bile değer düşüyor
ve test yeşil kalıyordu. Aralığın İÇİNDE bir değerle (`width="50"`)
sınanınca ısırdı.

**8. Tam ekran testi gerçeği taklit etmiyormuş.** Katmanı gövdenin
İÇİNE çizen bir kırık kod testi geçiyordu: test editörüne gerçek
sınıf adı (`prose-govde`) verilmemişti, yani kırık kod gövdeyi
bulamayıp yine belgenin köküne düşüyordu. Sınıf eklenince ısırdı.

## Bilinen sınırlar

**Koruma testleri `main.go`'yu sınamıyor** — 03'ten beri böyle.
`newTestApp` koruma tablosunu main.go'dan almıyor, yeniden kuruyor.
Deneyle doğrulandı: main.go'daki koruma satırına `/annotations` muafiyeti
eklendiğinde bütün koruma testleri yeşil kaldı. Uçlar bugün korunuyor;
risk, o satırın bir gün yanlış değiştirilmesi. Düzeltmesi korumayı ortak
bir fonksiyona çıkarmak.

**Üretimde derin adres çalışmayacak.** Arka uç şu an ön yüzü hiç
sunmuyor; `/n/<id>` yalnız Vite geliştirme sunucusunda çalışıyor. Go
tarafı `dist/`'i sunmaya başladığı gün index.html'e düşen bir karşılık
(SPA fallback) gerekiyor.

**ADR-0011 belge borcu.** ADR-0032 aralık tabanlı saklamayı düşürdü ama
ADR-0011'e haber vermedi; orada hâlâ `start, length` yazılı.

**Ağaçta alt dallar açık gelmiyor.** `TopicTree`'nin açık düğüm listesi
veri gelmeden kuruluyor, yani kökler hiç açılmıyor. 07'den önce de
vardı.
