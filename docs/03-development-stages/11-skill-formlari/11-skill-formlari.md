# 11 — Dil notu

Change: `11-skill-formlari`. Yeni ADR yazılmadı; gerekçesi aşağıda.

Yabancı dilde okurken anlamadığın bir cümleyi kendi yapay zeka sohbet aracında
çözümletip sonucu defterin içine almak. Uygulama hiçbir dil modeline
bağlanmıyor ([ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)):
promptu uygulama hazırlıyor, kullanıcı kendi aracında çalıştırıyor, dönen cevabı
yapıştırıyor.

## Ne bitti

```
iki sema: cumle ve kelime / deyim             BITTI
prompt uretimi (sablonlar kodda)              BITTI
uyari adimi: prompt neden gerekiyor           BITTI
promptu kopyalama, sonraki adimin yazili olmasi BITTI
yapistirma alani (iplikte, dil notu parcasinda) BITTI
"cevabim hazir" ile prompt uretmeden yapistirma BITTI
JSON ayristirma (kod blogu + ciplak JSON)     BITTI
etiketli metin ikinci kademe                  BITTI
taninmayan metnin reddedilmesi                BITTI
bir aciklamada TEK dil notu, tazeleme         BITTI
kullanicinin serbest halkasinin korunmasi     BITTI
soru-cevap kuyrugu (soru da saklaniyor)       BITTI
kayit gruplama (baslik acma, kayit tasima)    BITTI
dil notuna ad verme                           BITTI
bas kutularinin sirasi                        BITTI
iplik uc parcaya ayrildi, acilip kapaniyor    BITTI
parca sirasi degistirilebiliyor               BITTI
dil notunun silinmesi + onay                  BITTI
dil notunun metni aramaya giriyor             BITTI
skills/ klasoru kaldirildi                    BITTI
```

Ekranda çalışan hâli:

```
cumleyi sec -> "Aciklama ekle" -> iplik acilir
iplik ust bandi -> [Etiket ekle] [Dil notu ekle] [Kaldir] [X]
"Dil notu ekle" -> UYARI: uc adim anlatiliyor
                   [Promptu hazirla] [Cevabim hazir] [Vazgec]
"Promptu hazirla" -> sema sec, metin + soru yaz
                     uretilen prompt (salt okunur)
                     [PROMPTU KOPYALA]  + sonraki adim yazili
kendi aracina ver, cevabi al
iplikte DIL NOTU parcasi acik gelir -> yapistir -> [Ekle]
form cizilir: her alan kendi kutusunda, "Ingilizce:" ara basligiyla
"Duzeni degistir" -> ad, kutu sirasi, kayit gruplari
"Sil" -> ne gidecegini sayan onay
```

## Tasarım: kutuda ne var, ne yok

Akışın uygulamanın **dışında** bir adımı var ve tasarımın yarısı bunun etrafında
döndü. İki yanlış denendi, ikisi de tarayıcıda görülünce düştü.

**Birinci yanlış: prompt ile yapıştırmayı aynı kutuya koymak.** Gerekçe "döngü
tek yerde kapansın" idi. Yanlış çıktı: promptu alıp uygulamadan çıkıyorsun, cevap
dakikalar — bazen günler — sonra geliyor. İki alan hiçbir zaman birlikte
kullanılmıyordu. Dahası kutu ne iş yaptığını söyleyemiyordu; içinde hem "kopyala"
hem "yapıştır" olunca hangisinin sırası olduğu okunmuyordu.

Şimdi her kutunun **tek işi** var: prompt kutusunda bir düğme (kopyala), dil notu
parçasında bir alan (yapıştır). Prompt kutusu kapanınca yapıştırma alanı açık
geliyor, yani sıradaki adım kendiliğinden gözün önünde.

**İkinci yanlış: "takip sorusu" kutucuğu.** İkinci ve sonraki sorular için kısa
bir hatırlatıcı prompt üretiyordu. Kullanıcı kutucuğu görüp "bu ne" diye sordu ve
soru haklıydı: problemi birinci prompt zaten çözüyor ("Bu sohbetteki BÜTÜN
cevaplarında bu biçimi kullan"), üstelik ikinci soruyu sormak için uygulamaya
dönülmüyor — sohbet penceresinde yazılıyor. Çözülmüş bir probleme ikinci çözüm
eklemişiz ve onu ekrana düğme olarak çıkarmışız. Kaldırıldı.

## Kümülatif JSON: neden böyle

Dil modelinin cevabı **birikerek** büyüyor: her turda bütün kayıt listesini
yeniden üretiyor. Kullanıcı tatmin olduğunda **bir kez** yapıştırıyor.

```
  soru 1 -> cevap + JSON{ kayit 1 }
  soru 2 -> cevap + JSON{ kayit 1, kayit 2 }
  soru 3 -> cevap + JSON{ kayit 1, kayit 2, kayit 3 }   -> YAPISTIR
```

Değerlendirilen iki alternatif:

- **Her cevabı ayrı yapıştırmak.** Bozulma riski sıfır ama kullanıcı beğenmediği
  cevapları da yapıştırmak ya da sonradan üç ayrı bloğu tek tek kopyalamak
  zorunda kalıyor.
- **Sonda "hepsini topla" promptu.** Reddedildi: o tek an bir **özetleme** işi ve
  bozulma tam orada oluyor. Kümülatif kopyalama mekanik bir iş; üstelik hatası
  her turda gözle görülüyor.

Bunun bedeli şu: yapıştırma **eklemiyor, baştan yazıyor**. Kullanıcı "ikinci
cevabı yapıştırınca birincisi gider mi" diye sordu — haklı soru. Cevap JSON'un
kümülatif olmasında, ve bunu artık ekran da söylüyor.

## Kayıtlar türe ayrılmıyor

Kayıt `{soru, cevap, başlık}` taşıyor. `gramer`, `çeviri`, `anlam` diye ayrı
alanlar **yok**.

Sebebi kullanıcının kendi gözlemi: gramer dışında da soruluyor — "bu nasıl
çevrilmiş", "burada ne demek istiyor", "şu kalıp niye böyle". Özellikle paragraf
uzunluğunda bir cümlede baştan, ortadan ve sondan ayrı ayrı soru çıkıyor. Alan
adı `gramer` olsaydı soruların çoğu yanlış kutuya düşerdi.

**Soru da saklanıyor.** Cevap tek başına saklansaydı kullanıcı üç ay sonra ipliği
okuduğunda cevabın neye cevap olduğunu bilemezdi.

## Gruplama soru metnine bağlı, sıra numarasına değil

Liste karışınca kullanıcı başlık açıp kayıtları toplayabiliyor. Gruplar
sıralanıyor; grup **içindeki** kayıtlar kronolojik kalıyor — anlama sırayla
biriktiği için.

Grup, kayıtların **soru metinlerini** tutuyor. Sıra numarasına bağlamak da
mümkündü ve kuyruk ekleme-sadece olduğu için indeksler kural gereği kaymıyor.
Ama dil modeli bu kuralı çiğneyip bir kaydı atladığında indeksler sessizce kayar
ve kayıtlar **yanlış grupta** görünürdü. Metne bağlı olunca aynı durumda gruptan
düşüyorlar; yanlış göstermektense göstermemek doğru.

## Ayrıştırma sunucuda

İstemci yapıştırılan **ham metni** gönderiyor; JSON'u ve etiketleri sunucu
ayrıştırıyor. Tanıma kuralları tek yerde yaşıyor ve Go testleriyle sınanıyor.
İstemci ayrıştırsaydı iki kademeli düşüş, etiket eşlemesi ve ret mesajı
JavaScript'te dururdu; sunucu ham metni hiç görmediği için "bu gerçekten o şema
mı" sorusunun tek cevabı istemcinin sözü olurdu.

Üç kademe:

```
  1. JSON blogu bul ve ayristir   -> dil notu
  2. yoksa etiketli metin ara     -> dil notu
  3. o da yoksa                   -> REDDET, sebebini soyle
```

Üçüncü kademe serbest halkaya **düşmüyor**. Kutu yalnız dil notu için: oraya
tanınmayan bir metin gelirse kullanıcı yanlış kutuya yapıştırmıştır ve sessizce
serbest halka yapmak, istemediği yere kayıt açmak olurdu.

## Dil notu düz metin taşıyor

Alanlar biçimli belge değil, düz metin. Satır sonları korunuyor; kalın yazı,
liste ve link yok.

İçerik kullanıcının dil modelinden, yani uygulamanın hiç görmediği bir kaynaktan
geliyor. Düz metin olduğunda beyaz liste ve temizleme yükü hiç doğmuyor ve
[ADR-0021](../../02-architecture/adr/tr/0021-istemci-guvenligi.md)'in yüzeyi
küçülüyor. `src/security.test.jsx` artık çizimi de sınıyor: işaretleme görünümlü
içerik düz yazı olarak kalıyor.

## Neden yeni ADR yazılmadı

İki ADR okundu, ikisiyle de çatışma yok:

- [ADR-0011](../../02-architecture/adr/tr/0011-dokuman-sinirlari.md)'in doküman
  şekli zaten `turns: [{ id, seq, kind, schemaId, payload }]` yazıyor — şema
  taşıyan halka baştan öngörülmüş. Dil notunun karakter sınırını 30.000'e
  çıkarmak da bu ADR'nin bir maddesini düşürmüyor; o ADR 16 MB doküman sınırını
  konuşuyor.
- [ADR-0032](../../02-architecture/adr/tr/0032-zengin-metin-govde.md) gövdeyi
  düzenliyor. Dil notunun düz metin olması o kararı gevşetmiyor, **sıkılaştırıyor**.

## Terim: parça, bölüm değil

İpliğin üç kısmına önce "bölüm" denmişti. Bu projede **bölüm = `Section` = notun
ayrı bir sayfası** ([ADR-0036](../../02-architecture/adr/tr/0036-not-bolumleri.md)).
Aynı kelimeyi ikinci bir şey için kullanmak, "başlık" kelimesinde yaşanan
karışıklığın ikincisini üretirdi
([ADR-0024](../../02-architecture/adr/tr/0024-kod-ve-belge-dili.md)).

Kullanıcının kendi kelimesine geçildi: **parça** (`ThreadPart`). Aynı sebeple
kelime şemasındaki "sözcük parçaları" da **sözcükler** (`Words`) oldu.

## Testin yakaladığı hata

Yapıştırma alanı prompt kutusundan ipliğe taşınırken bir test kırmızıya düştü:
sunucu yapıştırmayı reddettiğinde alan kapanıyordu.

Sebep `ThreadView`'deki ortak çağrı fonksiyonuydu — hatayı **kendisi yutuyor**,
çağırana başarılı dönüyordu. Yapıştırma alanı da "başardım" sanıp kendini
kapatıyor, kullanıcının yapıştırdığı metin o anda kayboluyordu. Hata mesajı
görünüyordu ama metin gitmişti.

Hatayı yutmayan ikinci bir çağrı yolu eklendi (`cagirVeAt`). Onu kullanan iki
yer var ve ikisinin de ortak özelliği şu: **içinde kullanıcının yazdığı bir şey
olan kutular** — yapıştırma alanı ve düzen düzenleyicisi.

## Tarayıcıdan gelen düzeltmeler

Kullanıcı tarayıcıda denedi; sekiz düzeltme oradan çıktı:

```
1  konteyner eski binary'yi kosuyordu -> her yapistirma 404
2  kopyalama dugmesi kucuk ve gec beliriyordu -> en alta, tek birincil dugme
3  yapistirma prompt kutusundan iplige tasindi
4  "takip sorusu" kutucugu kaldirildi
5  "Dil notu (1)" anlamsizdi -> "cumle · 3 soru" / verilen ad
6  uc parcanin zemini ayni gridir -> her parcaya kendi tonu
7  alan adlari kucuk etiketti -> alti cizili ara baslik, iki nokta
8  parca adi ile verilen ad hizasizdi -> taban hizasi + ortak alt cizgi
```

Birincisi koddaki bir hata değildi ama buraya yazılıyor: istemci vite üzerinden
**kaynaktan** servis ediliyor, sunucu ise konteynerde derlenmiş hâliyle duruyor.
Arayüz yeni, sunucu eski olabiliyor ve belirtisi "not found" oluyor. Arka uç
değiştikten sonra `docker compose up -d --build api` gerekiyor.

## Bilinen sınırlar

- **Bir açıklamada en fazla bir dil notu.** Yeniden yapıştırma onu tazeliyor.
  Tek bir kaydı silmek mümkün değil; kullanıcı yapıştırmadan önce JSON'u kendisi
  gözden geçiriyor.
- **Grup içinde kayıt sıralanamıyor.** Gruplar sıralanıyor, grup içi kronolojik
  kalıyor.
- **Cümleye bağlı olmayan dil notu yok.** Dil notu bir açıklamanın içinde yaşıyor.
- **Dil notu 30.000 karakter.** Kabaca yirmi kayıt. Aşılırsa yapıştırma
  reddediliyor ve sebebi söyleniyor.
- **Şemayı kullanıcı yazamıyor.** İki şema var ve ürün tanımlıyor.

## Tarayıcıda yapılan kontroller

Kullanıcı 2026-12-13'te kendi denedi ve geçtiğini bildirdi: uyarı adımı, cümle ve
kelime promptu üretme, gerçek bir dil modeli çıktısını yapıştırma, tazeleme,
bozuk JSON'un reddedilmesi, parçaların kapalı gelmesi ve açılıp kapanması, iki
seviyede sıralama, gruplama, silme onayı.

Uçtan uca sürücü ayrıca koştu: **38 kontrol, 0 kalan**. Tarayıcı yerine gerçek
HTTP API'yi sürüyor — hesap açmadan not silmeye kadar bütün zincir.
