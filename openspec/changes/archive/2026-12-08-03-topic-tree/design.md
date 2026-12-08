# Design

## Context

Gerekçe için `proposal.md` → Why. Gereksinimler için
`specs/topic-tree/spec.md`.

Bu change `notes` modülünü açıyor. Modül sınırı
[ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md) ile
kararlı: iki modül var, `identity` ve `notes`. Konu ağacı, not, açıklama,
etiket ve paylaşım aynı modülde yaşayacak — bu faz modülün yalnız konu başlığı
kısmını yazıyor.

Veri modeli
[ADR-0011](../../../docs/02-architecture/adr/tr/0011-dokuman-sinirlari.md) ile
kararlı:

```
topics
  { _id, userId, parentId, name, path: [ata1, ata2, ...] }
```

Taşınmaz kısıtlar:

- Transaction yok
  ([ADR-0010](../../../docs/02-architecture/adr/tr/0010-veritabani.md)). İki
  koleksiyona birlikte yazan bir işlem yarı yolda kalabilir.
- Hiçbir sorgu yalnız `_id` ile çalışmaz
  ([ADR-0012](../../../docs/02-architecture/adr/tr/0012-kayit-sahipligi.md)).
- `application/` mongo sürücüsünü ve Fiber'ı görmez
  ([ADR-0005](../../../docs/02-architecture/adr/tr/0005-katmanlar.md)).

## Goals / Non-Goals

**Goals:**

- Alt ağaç okuması tek sorgu olsun — derinlikten bağımsız
- Derinlik, döngü ve ad tekilliği kuralları **tek yerde** yaşasın; oluşturma ve
  taşıma aynı kontrolleri çağırsın
- Taşıma tek veritabanı komutu olsun
- `notes` modülünün sonraki fazlarda büyüyeceği yerleşim şimdi doğru kurulsun

**Non-Goals:**

- Sürükle-bırak ile taşıma. Taşıma menüden üst başlık seçerek yapılıyor
- Konu başlıklarının kullanıcı tarafından sıralanması. Sıra ada göre
- Çöp kutusu, geri alma, konu başlığı arama
- Notun kendisi — bu fazda `notes` koleksiyonu yalnız **silme kontrolü** için
  sorgulanıyor. Ekleme menüsünde "Not Ekle" seçeneği duruyor ama kapalı
  (karar 11)

## Decisions

### 1. `path` konu başlığının kendisini içermez

```
  Yazılım                 path: []
  Yazılım/Mimari          path: ["yazilim-id"]
  Yazılım/Mimari/DDD      path: ["yazilim-id", "mimari-id"]
```

ADR-0011'in yazdığı biçim bu. Sonucu: `path: "yazilim-id"` sorgusu Yazılım'ın
**altındakileri** döner, kendisini döndürmez.

Spec "sonuç seçilen konu başlığının kendisini de içerir" dediği için alt ağaç okuması
iki parçayı birleştiriyor: seçilen konu başlığı (kimlikle) + `path` içinde o kimliği
taşıyanlar. Tek sorguda:

```
  { userId, $or: [ { _id: id }, { path: id } ] }
```

**Neden `path`'e kendini de yazmıyoruz?** Yazsaydık sorgu tek koşula inerdi
(`path: id`). Bedeli: her kayıt kendi kimliğini iki yerde taşır ve taşıma
sırasında güncellenmesi gereken alan sayısı artar. ADR-0011 biçimini
değiştirmek için yeni bir ADR gerekir; kazanç `$or` koşulunu kaldırmak, bedeli
karar değişikliği — değmez.

### 2. Seviye `len(path) + 1`

Kök konu başlığının `path`'i boş, seviyesi 1. Bu yüzden:

| İşlem | Kontrol |
|---|---|
Oluşturma | `len(parent.path) + 2 <= 20` |
Taşıma | `len(newParent.path) + 2 + altAgacYuksekligi <= 20` |

`altAgacYuksekligi`, taşınan konu başlığının en derin torununun ona göre kaç kat
aşağıda olduğu. Alt ağaç zaten okunuyor (döngü kontrolü için), yükseklik aynı
sonuçtan hesaplanıyor — ek sorgu yok.

Bu aritmetik `domain/` içinde tek bir fonksiyonda duruyor. İki ayrı yerde
yazılsaydı biri düzeltilip diğeri atlanabilirdi.

### 3. Taşıma: tek `updateMany`, aggregation pipeline ile

Taşınan konu başlığının yeni `path`'i basit: `newParent.path + [newParent._id]`.

Zor olan torunlar. "Mimari" Go'nun altına taşınınca:

```
  DDD:  ["yazilim-id", "mimari-id"]  ->  ["yazilim-id", "go-id", "mimari-id"]
         ^^^^^^^^^^^^^^^^^^^^^^^^^^      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
         mimari-id'ye kadarki kısım      yeni ön ek
         DEĞİŞİR                          + mimari-id'den sonrası AYNI KALIR
```

Yani her torunun `path`'inde taşınan konu başlığının kimliğine kadarki **ön ek**
değişiyor, sonrası aynı kalıyor. Kayıt başına farklı bir sonuç, ama kural tek.

Bunu MongoDB'nin aggregation pipeline'lı güncellemesi tek komutta yapıyor: her
kaydın kendi `path`'inden taşınan kimliğin konumu bulunuyor, o konumdan sonrası
kesilip yeni ön ekle birleştiriliyor.

**Alternatif: alt ağacı okuyup her kaydı ayrı güncellemek (`bulkWrite`).** Kodu
okunması çok daha kolay — döngü içinde dilim birleştirme, hepsi Go tarafında.
Elenme sebebi ADR-0011: "tek `updateMany`". Ayrıca pipeline sürümünde yeni
`path`'leri hesaplayan tek bir doğruluk kaynağı var; `bulkWrite` sürümünde aynı
hesap Go'da tekrar yazılır.

Bedeli kabul edildi: pipeline ifadesi tek bir dosyada, yorumlu ve testle
çevrili duruyor.

### 4. Döngü kontrolü `path` üzerinden

Bir konu başlığı kendi alt ağacına taşınamaz. Kontrol iki koşul:

```
  hedef == taşınan                        -> reddet
  hedef.path, taşınanın kimliğini taşıyor -> reddet (hedef bir torun)
```

İkinci koşul `path` sayesinde **tek alan okumasıyla** cevaplanıyor. `parentId`
ile yapılsaydı hedeften köke doğru zincir yürümek gerekirdi.

### 5. Ad tekilliği: collation'lı tekil index, `nameLower` alanı değil

Kural: aynı üst altında aynı ad, büyük-küçük harf ayrımı olmadan yasak.

Akla gelen ilk yol `nameLower` diye ikinci bir alan saklamak. **Elendi** ve
sebebi Türkçe:

```
  Go'nun strings.ToLower (Unicode varsayılanı):
    "MİMARİ"  ->  "mi̇mari̇"      <-- noktalı i korunuyor
    "Mimari"  ->  "mimari"
                  EŞLEŞMEZ
```

Türkçede `İ`→`i` ve `I`→`ı`; Unicode varsayılanı bunu bilmiyor. `nameLower`
yaklaşımı Türkçe adlarda sessizce yanlış sonuç verirdi — tam olarak
yakalanmasını istediğimiz çift kayıt oluşabilirdi.

Bunun yerine tekillik veritabanına bırakılıyor: `userId + parentId + name`
üzerinde tekil index, `locale: "tr"` ve `strength: 2` collation ile. Bu ayarda
MongoDB harf büyüklüğünü yok sayıyor ama şapkalı harfleri ayrı tutuyor —
`Mimari` ile `MİMARİ` aynı sayılıyor, `Mimari` ile `Mîmarî` ayrı. İstenen tam
olarak bu: büyük-küçük harf yazım tercihi, şapka ise farklı bir kelime.

Sonucu: çift kayıt denemesi veritabanı düzeyinde hata veriyor ve kod o hatayı
kullanıcıya dönen mesaja çeviriyor — iki istek arasında yarış durumu kalmıyor.

### 6. Index tablosu

| Index | Niçin |
|---|---|
`userId + parentId` | Bir konu başlığının doğrudan çocukları |
`userId + path` | Alt ağaç sorgusu |
`userId + parentId + name` (tekil, `tr` collation, strength 2) | Ad tekilliği |

Hepsi `userId` ile başlıyor (ADR-0012).

### 7. Uçlar: uç başına tek iş

```
  GET     /api/v1/topics                ağacın tamamı
  POST    /api/v1/topics                oluştur
  GET     /api/v1/topics/:id/subtree    alt ağaç
  PATCH   /api/v1/topics/:id/name       yeniden adlandır
  PATCH   /api/v1/topics/:id/parent     taşı
  DELETE  /api/v1/topics/:id            sil
  GET     /api/v1/reading-statuses        dört statü
```

Yeniden adlandırma ve taşıma **ayrı uçlar**. Tek `PATCH /topics/:id` ikisini
de yapabilirdi, ama o zaman handler gelen alanlara bakıp hangi işi yapacağına
karar ederdi — iki farklı kural kümesi (ad tekilliği · döngü + derinlik) tek
handler'a girerdi. ADR-0022 "uç başına tek iş" diyor
([ADR-0022](../../../docs/02-architecture/adr/tr/0022-api-sozlesmesi.md)).

`/api/v1/reading-statuses` ayrı bir uç çünkü dört ad hem sunucuda hem istemcide
yazılırsa iki doğruluk kaynağı olur. Bir istek, açılışta bir kez.

Yeni önek `/api/v1/topics` korunan uçlar listesine giriyor —
`cmd/server/main.go` içindeki koruma tablosu `/api/v1/auth` dışındaki her şeyi
oturum istiyor, dolayısıyla ek satır gerekmiyor. Bu doğrulanacak, varsayılmayacak.

### 8. Silme kontrolü iki koleksiyona bakıyor

Konu başlığı silinebilmesi için altında ne alt başlık ne not olmalı:

```
  topics.countDocuments({ userId, parentId: id })  ->  0 olmalı
  notes.countDocuments({ userId, topicId: id })    ->  0 olmalı
```

`notes` koleksiyonu bu fazda **yok**. MongoDB şemasız olduğu için olmayan
koleksiyona sorgu hata vermiyor, `0` dönüyor. Yani kural bugün çalışıyor ve not
fazı geldiğinde silme handler'ına dönmek gerekmiyor.

Testi de yazılabiliyor: test `notes` koleksiyonuna elle bir doküman yazıp
silmenin reddedildiğini doğruluyor.

**Neden zincirleme silme yok:** bir konu başlığını silmek altındaki yüzlerce notu
götürebilir ve geri alma yok. Kullanıcı akışları bunu açıkça yasaklıyor.

### 9. İstemcide ağaç: düz liste gelir, ağaç istemcide kurulur

Sunucu bütün konu başlıklarını tek yanıtta düz liste olarak döner, her kayıt
`parentId` taşır. İstemci bunu ağaca çevirir.

**Alternatif: sunucunun iç içe JSON döndürmesi.** Elenme sebebi: aynı veri iki
biçimde (düz + iç içe) dolaşır ve iç içe biçim yalnız istemciye hizmet eder —
sunucu tarafında hiçbir yerde kullanılmıyor. Ağaç kurma istemcide on satır.

Taşıma menüden yapılıyor: "Taşı" → üst başlık seçme penceresi. Sürükle-bırak
non-goal; ağaç bileşeninde sürükleme hem erişilebilirlik hem dokunmatik
tarafında ayrı iş.

**Açık/kapalı durumu sayfa yenilenince KAYBOLUR ve bu bilinçli.** Durum
bileşenin belleğinde; `localStorage`'a yazılmıyor. Yenilemeden sonra kök
konu başlıkları açık, alt dallar kapalı geliyor.

Saklamanın bedeli şu: kayıt kullanıcı başına değil tarayıcı başına olurdu
(aynı hesap başka bilgisayarda farklı görünürdü), silinen konu başlıklarının
kimlikleri listede birikirdi ve temizlenmesi gerekirdi. Kazancı ise bir
tıklama. Kökler açık geldiği için kullanıcı defterini boş görmüyor;
aradığı dalı bir tıklamayla açıyor.

Ağaç derinleşip bu rahatsız edici hâle gelirse ayrı bir karar olarak
eklenir.

### 10. Modül yerleşimi

```
modules/notes/
  module.go
  internal/api/server.go
  internal/application/
    topic_repository.go          outbound port
    note_counter.go               outbound port — silme kontrolü için
    response.go
    errors.go
    command/create_topic_handler.go
    command/rename_topic_handler.go
    command/move_topic_handler.go
    command/delete_topic_handler.go
    query/list_topics_handler.go
    query/get_subtree_handler.go
    query/list_reading_statuses_handler.go
  internal/domain/
    topic.go                    ad doğrulama, seviye hesabı, döngü kontrolü
    reading_status.go             dört sabit
  internal/infrastructure/
    topic_repository.go
    note_counter.go
```

`note_counter.go` ayrı bir port çünkü silme kontrolü `notes` koleksiyonunu
okuyor ve o koleksiyon bu fazda yok. Ayrı port olması, not fazı geldiğinde
gerçek depo yazılırken konu başlığı tarafının değişmemesini sağlıyor.

### 11. Ekleme bağlamdan başlar; üst başlık sorusu bağlam varken ölür

Ekleme iki yerden başlıyor ve ikisi arasındaki tek fark **bağlam**:

```
EN UST DUGME (baglam YOK)          SATIR (baglam VAR: o konu başlığı)

[ Konu başlığı / Not ekle ]               [ > Yazilim ]  [+]  [..]
        |                                          |     |
        +-- Konu başlığı Ekle                             |     +-- Yeniden adlandir
        |     -> ad                                |         Tasi
        |     -> AGAC secici                       |         Sil
        |                                          |
        +-- Not Ekle                               +-- Konu başlığı Ekle --> yalniz ad
              (bu fazda kapali)                    +-- Not Ekle   --> kapali

                                        ust konu başlığı = Yazilim, sorulmaz, yazilir
```

İlk sürümde satırdaki `+` üst başlığı önceden doldurup yine de seçici
gösteriyordu. Kullanıcı o seçiciyi okumak, doğru satırın seçili olduğunu
doğrulamak ve kapatmak zorunda kalıyordu — zaten bildiği bir şeyi onaylamak
için. Bağlam cevabı verdiğinde soru sorulmuyor, cevap **yazılı olarak**
gösteriliyor ("Yazılım / Mimari altına eklenecek").

**Alternatif: her iki yolda da seçici göstermek.** Elenme sebebi: tek bir
pencere kodu daha az iş, ama satırdan ekleyen kullanıcı her seferinde
gereksiz bir adım ödüyor. Pencere iki durumu ayırt ediyor; fark tek bir
koşul.

Not seçeneği her iki menüde de **duruyor ama kapalı**: seçilince notun
sonraki fazda geldiği yazılıyor, istek gönderilmiyor. Kapıyı şimdi açmanın
sebebi, not fazının yalnız odayı doldurması; menü yerleşimi o fazda yeniden
tartışılmayacak.

### 12. Üst başlık seçici ağaç; yol satırda ayraçla yazılmıyor

```
ONCE                               SONRA
+-----------------------------+    +-----------------------------+
| ( ) En ust (kok konu başlığı)      |    | ( ) En ust (kok konu başlığı)      |
| ( ) Yazilim                 |    | (o) Yazilim                 |
| ( ) Yazilim / Mimari        |    | ( )   Mimari                |
| ( ) Yazilim / Mimari / DDD  |    | ( )     DDD                 |
| ( ) Yazilim / Go            |    | ( )   Go                    |
| ( ) Spor                    |    | ( ) Spor                    |
+-----------------------------+    +-----------------------------+
```

Yol ayraçla yazıldığında her satır atalarını tekrar ediyor: "Yazılım" üç
satırda görünüyor, satırlar uzadıkça kesiliyor ve göz doğru satırı aramak
için aynı adı birden çok yerde okuyor. Girinti aynı bilgiyi tekrarsız
veriyor — ağacın kendisiyle aynı dili konuşuyor.

Seçici **açılıp kapanmıyor**: hepsi açık geliyor. Sebep, seçicinin kendi
açık/kapalı durumunu tutması demek ikinci bir ağaç durumu demek; pencere
kısa ömürlü ve zaten kaydırılabilir. Ağaç büyüdüğünde ayrı bir karar olarak
eklenir.

Taşıma seçicisinde taşınan konu başlığı ve torunları listede yok. Ağaç biçiminde bu
doğal görünüyor: **dal bütün olarak** düşüyor. Düz listede aynı şey ortadan
kaybolmuş satırlar gibi görünüyordu.

### 13. Satır düğmeleri yer tutmuyor: sağ kenarda üstte duruyorlar

Kenar çubuğu 240px, iç boşlukla ada kalan ~216px. Satırda dört şey var:

```
|<----------------- 216 px ------------------>|
+----+------------------------------+----+----+
| >  |  Yazilim                     | +  | .. |
+----+------------------------------+----+----+
  16            ~160                 24   24

5. seviyede girinti 60px -> ada ~100px kalir
```

Yazıları büyütmek tek başına işe yaramıyor: ad daha çabuk kesiliyor. İki
düğme sürekli 48px yiyor.

Karar: düğmeler **akıştan çıkıyor**, satırın sağ kenarına üstte
yerleşiyorlar. Ad satırın tamamını kullanıyor. Düğmeler şu üç durumda
görünüyor: imleç satırın üzerinde, satır içinde klavye odağı var, satır
seçili. İmleci olmayan cihazda (`@media (hover: none)`) her satırda görünüyor
— dokunmatikte "üzerine gelme" yok.

Düğmeler **her zaman DOM'da**, yalnız görünürlükleri değişiyor. Koşullu
çizilseydi klavyeyle gezen kullanıcı onlara hiç ulaşamazdı.

**Alternatif: kenar çubuğunu 280px'e genişletmek.** Elenme sebebi: 40px
ortadaki not kolonundan gidiyor ve kazanç sabit — girinti derinleştikçe
sorun geri geliyor. Düğmeleri akıştan çıkarmak her seviyede kazandırıyor.

Girinti de 12px'ten 10px'e iniyor: derin ağaçta kazanç birikiyor, sığ ağaçta
fark gözle görülmüyor.

**Bedeli: imleçle görünme birim testiyle doğrulanamıyor.** Görünürlük CSS
ile (`group-hover`, `focus-within`, medya sorgusu) yapılıyor; jsdom Tailwind
sınıflarını hesaplamıyor. Birim testi düğmelerin DOM'da ve erişilebilir
olduğunu doğruluyor, görünme davranışı tarayıcıda doğrulanıyor. CSS yerine
React durumuyla yapılsaydı test edilebilirdi ama her satıra `onMouseEnter`
eklemek ve ağacı imleç hareketiyle yeniden çizmek gerekirdi.

### 14. Silme uygulama içi pencerede; red aynı pencerede kalıyor

İlk sürüm `window.confirm` kullanıyordu ve sunucunun reddini ağacın altına
çıplak kırmızı yazı olarak basıyordu. Dört ayrı sorun vardı:

```
[ Sil ] -> tarayicinin gri kutusu (uygulamaya benzemiyor)
              |
              v
   agacin EN ALTINDA ciplak kirmizi yazi:
   "konu başlığı bos degil; silmek icin once icindeki not ve alt başlıklarını tasiyin"
    ^                ^                        ^
    kucuk harfle     hangi konu başlığı oldugu       kapatilamiyor, sonraki
    baslayan log     yazmiyor                 silmeye kadar duruyor
```

Karar: onay da red de **tek bir uygulama içi pencerede**. Bu, Konu başlığı Ekle ve
Taşı pencerelerinin zaten izlediği kalıp — "pencere kapanmaz, cevap içeride
görünür". Silme bundan ayrı davranmak için bir sebep yoktu.

Reddin ardından **silme düğmesi kalkıyor**. Durmasının anlamı olmazdı: aynı
konu başlığı hâlâ dolu, aynı istek aynı reddi alır. Kullanıcıya çalışmayacak bir
düğme bırakmak, ona yanlış bir şey yaptığını düşündürür.

**Sunucu mesajı yine sunucudan geliyor, istemci onu yeniden yazmıyor.**
İstemcinin eklediği tek şey çerçeve: başlık ("Bu konu başlığı silinemez") ve
konu başlığının adı. Metin istemcide yazılsaydı aynı cümle iki yerde dururdu ve
biri değişince diğeri sessizce eskirdi.

Mesajın kendisi sunucuda düzeltildi — önce **neden**, sonra **ne yapılacağı**,
düzgün cümlelerle. Eski biçim noktalı virgülle bağlanmış bir log satırıydı:

```
ONCE:  konu başlığı bos degil; silmek icin once icindeki not ve alt başlıklarını
       tasiyin ya da silin

SONRA: Icinde not ya da alt başlık var. Silmek icin once onlari baska bir
       konu başlığına tasi ya da sil.
```

### 15. Terim: konu başlığı / `Topic`

Kullanıcı ağacı kullanırken "dizin" kelimesine takıldı: işletim sistemi
çağrışımı yapıyor, oysa yapılan iş bir dosya sistemi değil.

Belgeler bunu zaten biliyormuş. Sözlükteki tanım şuydu: "dizin | `Heading` |
**konu ağacındaki düğüm**". Kodun yorumlarında da "kullanıcı kendi
**konularını** görüyor" yazıyordu. Üç ad, tek şey.

Tek ad seçildi: **konu başlığı** / **`Topic`**. Bileşik hâllerde kısa biçim —
cümlede "konu" zaten geçtiği için ikinci kez söylenmiyor: **üst başlık**,
**alt başlık**, **konu ağacı**.

Ayırıcı kural sözlüğe yazıldı: **"başlık" konu ağacına aittir, "ad" nota
aittir.** Notun görünen adına hiçbir zaman "başlık" denmiyor. Bu kural
olmasaydı "alt başlık" ile "not başlığı" karışırdı — sözlük bu karışıklığın
ilk sürümde gerçek bir hataya yol açtığını yazıyor.

`Heading` neden kalmadı: `Heading` = başlık, "konu" kısmını taşımıyor ve
anlatılan asıl şey konu. Bin küsur geçişlik yeniden adlandırma ama mekanik;
uçları kullanan dış istemci yok, spec henüz ana spec'lere geçmedi, veritabanında
tek test hesabı var. Not fazından sonra iki kat büyük olurdu.

Ayrıntı ve eski adların eşlemesi: ADR-0031.

### 16. Ada tıklamak hem seçiyor hem açıyor

Önce yalnız ok açıyordu, ada tıklamak sadece seçiyordu. Kullanıcı ada
tıklayıp hiçbir şey olmayınca takıldı.

Karar: **ada tıklamak ikisini birden yapar** — seçer ve açar/kapatır. Ok
yalnız açıp kapatır, seçimi değiştirmez.

**Alternatif: ada tıklamak yalnız açsın, seçmesin.** Elenme sebebi: seçim
sağdaki etiket sütununu besliyor ve not ekranı seçili başlıktan geliyor;
kullanıcı iki ayrı yere tıklamak zorunda kalırdı.

Okun ayrı durmasının sebebi şu: kullanıcı bazen seçimi değiştirmeden bir dalı
kapatmak ister. Ok o işi yapıyor.

### 17. Notlar düğümü: sanal, en üstte, konu başlığı değil

Statüler başlığın doğrudan altında duruyordu ve alt başlıklarla aynı
seviyedeydi:

```
ONCE                              SONRA
Yazilim                           Yazilim
  TEKRAR OKUNACAKLAR  Bos           > Notlar (i)
  OKUNACAKLAR         Bos                Tekrar Okunacaklar   Bos
  OKUNANLAR           Bos                Okunacaklar          Bos
  OKUNMAYACAKLAR      Bos                Okunanlar            Bos
  Bilgisayar Organizasyonu               Okunmayacaklar       Bos
  Yazilim Muhendisligi              > Bilgisayar Organizasyonu
                                    > Yazilim Muhendisligi
  ^ statuler ve alt basliklar
    ayni seviyede                   ^ baslığın KENDI icerigi bir dalda,
                                      alt konular ayri dalda
```

Üç sonucu var:

**1. Statüler artık seçime bağlı değil.** Sıradan bir dal oldular; görünürlük
açık/kapalı durumundan geliyor. "Yalnız seçili başlığın altında göster" özel
durumu kalktı — bir kural eksildi.

**2. Notlar düğümü SANAL.** Veritabanında karşılığı yok, kimliği yok. Bu yüzden
yeniden adlandırılamaz, taşınamaz, silinemez; `⋯` ve `+` düğmeleri onda
çizilmiyor ve üst başlık seçicilerinde görünmüyor. Konu başlıklarından ayırt
edilmesi şart — yoksa kullanıcı onu başlık sanıp üzerinde işlem arar. Ayırt
etme: soluk renk, ayrı ikon ve yanında bir **(i)** ipucu.

**3. Sıra sabit: Notlar önce, alt başlıklar sonra.** Önce başlığın kendi
içeriği, sonra alt konular. Alfabetik sıraya karışmıyor çünkü sanal.

**Alternatif: adı "Yazılım Notları" olsun.** Elenme sebebi: girinti kimin notu
olduğunu zaten söylüyor, her satırda üst başlığın adını tekrar etmek üst
başlık seçicisinde düzelttiğimiz hatanın aynısı. Kenar çubuğu da dar.

### 18. Kenar çubuğu genişliği: sürüklenebilir ve hatırlanıyor

Sabit 240px dar kalıyor: girinti her seviyede yer yiyor ve uzun konu adları
kesiliyor.

Kenarda sürüklenecek bir tutamak var; genişlik alt ve üst sınır arasında
kalıyor, çünkü sınırsız bırakılsa kullanıcı kenar çubuğunu sıfıra indirip
ağacı kaybedebilir ya da ekranın tamamını kaplatabilir.

**Genişlik `localStorage`'a yazılıyor.** Ağacın açık/kapalı durumu için bunu
bilerek YAPMAMIŞTIK (karar 9) — ikisi arasındaki fark şu: açık/kapalı durumu
kullanıcının verisiyle ilgili (silinen başlıkların kimlikleri birikir, aynı
hesap başka bilgisayarda farklı görünür), genişlik ise gerçekten o
tarayıcıya ait bir tercih. Tek bir sayı; eskiyen bir kimlik tutmuyor.

### 19. Renk: turkuaz vurgu

`accent` puslu maviden turkuaza dönüyor. Değişen yalnız vurgu rengi: düğmeler,
seçili satır, bağlantılar. Kâğıt zemini duruyor — zemin de değişseydi okuma
ekranı renkli bir yüzeye dönerdi ve bu uygulamanın işi uzun metin okutmak.

Kontrast korunuyor: vurgu üstündeki beyaz yazının okunabilir kalması için
turkuazın koyu tonu seçiliyor, açık tonu değil.

## Risks / Trade-offs

**Aggregation pipeline'lı güncelleme okunması zor** → Tek dosyada, adım adım
yorumlu. Üç testle çevrili: tek seviye taşıma, çok seviyeli alt ağaç taşıma,
köke taşıma. Biri bozulursa test kırmızıya düşer.

**Collation'lı index yanlış kurulursa tekillik sessizce büyük-küçük harf
duyarlı olur** → Test Türkçe çiftlerle koşuyor: `Mimari` / `MİMARİ`,
`Islak` / `ISLAK`. Index'in collation'ı yanlışsa bu testler geçmez.

**Taşıma çok büyük bir alt ağaçta yavaş olabilir** → Derinlik 20 ile sınırlı ve
taşıma seyrek bir işlem. Konu başlığı sayısı not sayısından çok küçük.
`userId + path` index'i güncellenecek kayıtları tek seferde buluyor.

**`notes` koleksiyonuna henüz var olmayan bir alan (`topicId`) ile sorgu
atılıyor** → Olmayan koleksiyon `0` dönüyor, hata vermiyor. Not fazında alan
adının `topicId` olarak gelmesi sözlükle garanti: `not | Note | Bir konu başlığı
altında duran kayıt`.

**Derinlik sınırına ulaşan kullanıcı ne yapacağını bilemez** → Hata mesajı
sınırı ve ne yapması gerektiğini söylüyor (konu başlığını daha üst bir seviyeye taşı).

**Yarı yolda kalan taşıma** → Taşıma iki yazma: taşınan konu başlığının kendi `path`'i
ve alt ağacın `path`'leri. İkisi tek `updateMany` içinde olduğu için bölünmüyor;
taşınan konu başlığının `parentId` değişikliği de aynı komutta. Transaction gerekmiyor.

**"Not Ekle" çalışmayan bir düğme** → Seçilince hata değil açıklama çıkıyor:
notun sonraki fazda geldiği yazılı. Kullanıcı 404 görmüyor. Yine de bedeli
var: menüde bugün hiçbir şey yapmayan bir satır duruyor. Alternatifi
seçeneği hiç göstermemekti; o zaman not fazı menü yerleşimini yeniden
tartışmak zorunda kalırdı.

**İmleçle görünen düğmeler keşfedilemeyebilir** → Seçili satırın düğmeleri
imleç olmadan da görünüyor, yani kullanıcı bir konu başlığına tıkladığı anda
düğmeleri görüyor. Dokunmatikte hepsi her satırda görünüyor.

## Open Questions

Yok. Derinlik sınırı (20), ad tekilliği davranışı ve kapsamın istemciyi içermesi
bu change açılmadan önce karara bağlandı.
