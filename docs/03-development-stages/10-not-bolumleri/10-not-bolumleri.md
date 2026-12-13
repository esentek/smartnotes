# 10 — Notun bölümleri

Change: `10-note-sections`. Karar: [ADR-0036](../../02-architecture/adr/tr/0036-not-bolumleri.md).

Bir not artık tek bir gövde değil, **sayfalardan** oluşuyor. Notun kendisi
birinci sayfa; eklediğin her bölüm bir sonraki sayfa. Her sayfanın kendi
gövdesi, kendi açıklamaları, kendi etiketleri var. Bir sayfanın gövdesinden
aynı notun başka bir sayfasına bağ verilebiliyor.

## Ne bitti

```
bolum kaydi: ad, sira, kendi govdesi          BITTI
not listesinde "bolum ekle / bolumler" kutusu BITTI
bolumlerin notun karti altinda listelenmesi   BITTI
bolum sayfasi + kendi adresi                  BITTI
sayfa numarasi (not 1, bolumler 2..n)         BITTI
bolum sayfasinin islemler menusu              BITTI
sirayi degistirme                             BITTI
ara baslik: govdeden turetilen H1-H3          BITTI
ara basliga tiklayinca kaydirma               BITTI
konu agacinda acik notun sayfalari            BITTI
bolum referansi (sectionRef isareti)          BITTI
referans secici, tiklayinca gitme             BITTI
silmeden once referans verenleri gosterme     BITTI
silince referanslarin sokulmesi               BITTI
bolum govdesine aciklama ve etiket            BITTI
aramada her sayfanin kendi satiri             BITTI
not silinince bolumlerin de silinmesi         BITTI
```

Ekranda çalışan hâli:

```
not satirinin solunda kutu  -> "+ bolum ekle" | "bolumler"
bolum ekle                  -> ad + sira sorulur, araya da eklenebilir
bolumler                    -> notun kartinin altinda girintili gri liste
bolum adina tikla           -> /n/<not>/b/<bolum> sayfasi acilir
kunye                       -> "2. sayfa / 3"
sol ray                     -> acik notun sayfalari statusunun altinda
govdede metin sec           -> "Bolume bagla" -> secici -> bag kuruldu
baga tikla                  -> o bolumun sayfasina gider
bolumu sil                  -> once "su sayfalardan bag verilmis" listesi
```

## Tasarım: türetilen başlık değil, ayrı kayıt

İlk öneri gövdedeki `H1`-`H3` başlıklarından bölüm **türetmekti**: yeni veri
yok, kaydedilecek bir şey yok. Bu öneri reddedildi, sebebi ürün sebebi:
sayfa upuzun oluyor, not bir Word dosyasına dönüyor.

Kalan tasarım ikiye bölündü — ve ayrım tam olarak şu:

```
ANA BASLIK  -> ayri kayit, ayri sayfa     (bolum)
ARA BASLIK  -> govdeden turetiliyor       (kaydedilmiyor)
```

Yani iki mekanizma birlikte yaşıyor: bölüm bir kayıt olduğu için kimliği var
ve referans ona bağlanabiliyor; ara başlık türetildiği için hiçbir şey
saklamıyor ve sayfa içi gezinmeyi bedavaya veriyor.

## Bölüm nerede duruyor

Ayrı koleksiyonda (`sections`), notun içine gömülü değil. Ölçüt
[ADR-0011](../../02-architecture/adr/tr/0011-dokuman-sinirlari.md)'den geldi ve
tersten uygulandı: gömmenin şartı "birlikte okunuyor ve birlikte değişiyor"
olmak. Bölüm ikisini de karşılamıyor —

```
not listesi acilirken   bolumlerin GOVDESI okunmuyor (liste govdesiz)
bir bolum yazilirken    notun kendisi degismiyor
```

Gömülü olsa her bölüm yazımı notun tamamını yeniden yazdırırdı.

## Silme sırası: not önce, bölümler sonra

İşlem (transaction) yok ([ADR-0010](../../02-architecture/adr/tr/0010-veritabani.md)).
İki silme arasında kod çökerse yarı hâl kalıyor; soru hangi yarı hâlin daha az
zarar verdiği:

```
not once silinirse     -> sahipsiz bolum kalir, KULLANICI GORMEZ
bolumler once silinirse -> not kalir, kullanici BOS SAYFA gorur
```

Bu, ADR-0011'in paylaşım için yazdığı sıranın **tersi**; orada sahipsiz kalan
kayıt görünüyordu, burada görünmüyor. Ölçüt sıra değil, "yarı hâlde kullanıcı
ne görüyor" sorusu.

## Referans neden yeni bir işaret tipi

Gövdede bağlantı işareti zaten vardı, ama
[ADR-0032](../../02-architecture/adr/tr/0032-zengin-metin-govde.md) onu `http`
ve `https` ile sınırlıyor. İç referansı mevcut bağlantıyla taşımak, uygulamanın
**yolunu** (`/n/<not>/b/<bolum>`) kullanıcının verisinin içine koymak demekti:
yol bir gün değişirse eski notların içindeki bağlar bozulurdu.

Çözüm: `sectionRef` adında yeni bir işaret, tek niteliği `sectionId`. Sunucu
niteliğin **biçimini** doğruluyor (24 haneli onaltılık), **varlığını**
doğrulamıyor — varlık kontrolü her gövde yazımında bir sorgu daha demekti ve
hedefi silinen referans zaten sökülüyor.

## Uçtan uca kontrolde çıkan iki hata

Bütün testler yeşilken gerçek API'ye karşı sürülen akış iki hata buldu:

**1. Not silinince bölümler kalıyordu.** `DeleteByNote` depoda yazılmıştı ama
`DeleteNoteHandler`'a hiç bağlanmamıştı. Testim bunu kaçırdı, çünkü test notu
**elle** silip sonra yetim bölüm iddia ediyordu — üretim yolundan hiç
geçmiyordu. Yanıltıcı test yeniden adlandırıldı
(`TestOrphanSectionsAreInvisibleWhenCleanupFails`) ve ne test ETMEDİĞİ
başına yazıldı.

**2. Bölüm hataları 500 olarak sızıyordu.** `FromSectionDomainError`, not
hatası eşleyicisinin kopyasıydı ve kopyada iplik/etiket dalları eksikti; boş
bir iplik 400 yerine 500 dönüyordu. Çözüm: paylaşılan dalları
`FromNoteDomainError`'a devretmek. Beş bozuk istek gönderen bir test eklendi
(kırarak sınandı: üç vaka 500'e düştü, sonra geri alındı).

Ders: "bütün testler yeşil" bir şey kanıtlamıyor; testin **üretim yolundan**
geçtiği ayrıca kanıtlanıyor.

## Tarayıcıdan gelen düzeltmeler

Ekran görüntüleriyle gelen on düzeltme. İkisi gerçek hata, kalanı yerleşim:

```
kutunun yeri, rengi, yuksekligi, + ikonu    -> yerlesim
liste notun kartinin altinda, girintili     -> yerlesim
sol rayda bolumler HIC gorunmuyordu         -> HATA (prop zinciri)
iki ayri sayfa numarasi semasi              -> HATA (tek yerde toplandi)
sil penceresi kapanmiyor, sayfa donuyor     -> HATA
bag kaldirmak TAM secim gerektiriyordu      -> HATA (extendMarkRange)
secici yeni secimde acik kaliyordu          -> HATA
hedefi silinen referans alti cizili kaliyor -> HATA (referanslar sokuluyor)
not eklerken statu menusu yoktu             -> EKSIK
ayni menu AGACTAN acilanda da yoktu         -> EKSIK (ayni hata, ikinci yer)
```

İkisi aynı kökten çıktı ve bu aşamanın en pahalı dersi:

> **React'te eksik prop sessizce düşüyor.** Ara bileşen sabit bir prop listesi
> yazıyorsa, ona verilmeyen prop hiçbir uyarı üretmeden yok oluyor. Sol raydaki
> bölümler ve statü seçicisi tam bu yüzden görünmedi; ikisi de üç ayrı yerde
> çizilen bir bileşenin yalnız bir kopyasına verilmişti.

## Bilinen sınırlar

- **Bölüm iç içe geçmiyor.** Bölümün bölümü yok; derinlik gövdedeki ara
  başlıkla sağlanıyor.
- **Bölüm sayısı 100 ile sınırlı** (`MaxSectionsPerNote`). Sınıra ulaşınca
  istek reddediliyor ve sebebi yazılıyor.
- **Bölüm adı tekil değil.** Aynı notun iki bölümü aynı adı taşıyabiliyor;
  bölüm sırayla anılıyor, adıyla adreslenmiyor.
- **Hedefi bulunamayan referans** düz metin olarak çiziliyor. Bu artık beklenen
  hâl değil, son savunma hattı: silme zaten referansları söküyor.
- **Statü notu açarken seçiliyor.** Bu change'in dışında, change kapandıktan
  sonra istenip eklendi; `reading-notes` ana spec'i buna göre düzeltildi.

## Tarayıcıda yapılan kontroller

```
gercek API'ye karsi 59 kontrol             GECTI (0 kalan)
560 istemci testi (bilesenlere tiklayan)   GECTI
butun Go testleri                          GECTI
tarayicida uctan uca akis                  GECTI (kullanici, 2026-12-12)
```

Sunucu tarafında akışın tamamı API'ye karşı koşuldu: üç bölüm ekleme, sıra
değiştirme, açıklama, etiket, etiket sayfası, iki sayfada arama, geçerli ve
bozuk referans, dolu bölüm silme, not silme şelalesi.

Tarayıcıdaki kontrolü kullanıcı kendi yaptı: üç bölüm eklemek, sırasını
değiştirmek, bir bölümde açıklama yapıp etiketlemek, etiket sayfasında o
eşleşmeyi bulmak, gövdeden ikinci bölüme referans verip referansa tıklayarak
gitmek. Yerleşimle ilgili düzeltmelerin tamamı bu turlardan geldi — yukarıdaki
"Tarayıcıdan gelen düzeltmeler" listesi onların kaydı.
