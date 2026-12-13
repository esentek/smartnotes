# Design

## Context

Açıklama bitti (07): gövdede bir cümle işaretleniyor, altına istenildiği
kadar yazı yazılıyor. Etiketin kuralları da 07'de yazıldı ve yerinde
duruyor:

```
Annotation.Tags []string        etiket ACIKLAMAYA takili, nota degil
MaxTagRunes = 50                ad uzunlugu
MaxTagsPerAnnotation = 20       bir aciklamada kac etiket
NormalizeTag()                  bosluklari sadelestiriyor,
                                buyuk/kucuk harfi KORUYOR
```

Ekranda duran tek şey `TagRail.jsx`: 06'da çizilmiş boş bir kabuk.

Niçin yapıldığı `proposal.md` → Why.

## Goals / Non-Goals

**Goals:**

- Etiket takmanın ve kaldırmanın yolu
- Bir etiketin defterdeki BÜTÜN eşleşmelerini bir arada görmek
- Not sayfasının rayını doldurmak

**Non-Goals:**

- Etiket yeniden adlandırma, birleştirme, silme (etiket ayrı bir kayıt
  değil; adı geçtiği yerlerde yaşıyor)
- Etiket rengi, ikonu, açıklaması
- Otomatik etiket önerisi, dil modeliyle etiketleme
- Etiketle arama kutusu (ray ve modal yetiyor)

## Decisions

### Karar 1 — Etiketli cümle AYRI bir kayıt değil

Kullanıcı bir cümleye yalnız etiket takabiliyor, hiç yazı yazmadan.
Böyle bir cümle, **açıklaması olmayan bir açıklama**:

```
Annotation { tags: ["aggregate"], turns: [] }
```

Ayrı bir `Tagging` kaydı AÇILMIYOR.

Reddedilen yol — iki ayrı kayıt ve iki ayrı işaret — şunların hepsinin
ikinci bir kopyasını gerektirirdi:

```
govdede ikinci isaret turu
ikinci uzlastirma (govde kazanir)
ikinci silme onayi
"ayni cumlede ikisi birden" durumu  -> hangi ikon? hangi kutu?
```

Tek kayıtta 07'de yazılan her şey olduğu gibi çalışıyor: işaret, iplik
kutusu, uzlaştırma, silme onayı, `$pull`.

Bir şey daha kazanılıyor: kullanıcı önce etiket takıp sonra fikir
yazmak isterse hiçbir şey taşınmıyor, aynı kayda yazıyor.

### Karar 2 — İkon ne taşıdığına bakıyor

```
turns VAR            (i)    okunacak bir sey var
turns YOK, tags VAR   #     yalnizca baglanti noktasi
ikisi de VAR         (i)    okunacak sey oncelikli
```

İkisi birden olduğunda iki ikon çizmek, bir cümlenin sonunu iki küçük
işaretle doldurmak olurdu. `(i)` seçiliyor çünkü haber verdiği şey daha
değerli: etiket zaten kutunun içinde görünüyor, yazı ise ancak
açılınca.

### Karar 3 — Etiket EVRENSEL, kapsam yok

Bir etiketin bütün eşleşmeleri, defterin neresinde olursa olsun, bir
arada geliyor. Konu başlığı ağacının bununla ilgisi yok.

```
Yazilim/Mimari/DDD      notunda bir cumle   #aggregate
Veritabani/Mongo        notunda bir cumle   #aggregate
Kitaplar/Evans          notunda bir cumle   #aggregate
      |
      v
  #aggregate -> UCU BIRDEN
```

Etiketin işi zaten bu: dağınık yerlerdeki ilgili cümleleri birleştirmek.
Kapsam konsaydı, etiketin var olma sebebi kısıtlanmış olurdu —
kullanıcı aynı konuyu iki ayrı dalda işlediyse onları bir arada
göremezdi.

**Bu, ilk yazılan spec'teki "alt ağaç etiket toplama" maddesini
DÜŞÜRÜYOR** (`proposal.md` → Değişen karar).

Teknik olarak da basitleşiyor:

```
ONCEKI   headings.find ile alt agac kimlikleri
         sonra notes.aggregate ile etiketler        -> iki sorgu
SIMDI    notes.aggregate, yalniz userId suzgeciyle  -> tek sorgu
```

### Karar 4 — Etiket iki yerden takılıyor, ikisi de aynı kaydı açıyor

```
SECIM BALONU                    IPLIK KUTUSU
[Aciklama ekle] [Etiket ekle]   ust bantta: [Etiket ekle]  [X]
       |              |
       +------+-------+
              v
   ikisi de ayni kaydi aciyor,
   ikisi de cumlenin altini ciziyor
```

Balondaki ikinci düğme şunun için: kullanıcı bazen cümle hakkında
yazacak bir şey bulamıyor, yalnız "bu da şuraya ait" demek istiyor. O
anda bir yazı kutusu açmak, yazacak bir şey yokken yazmaya zorlamak
olurdu.

### Karar 5 — Kullanıcı yalnız ADI yazıyor, `#` ekranda

Veritabanında `#` SAKLANMIYOR. Saklansaydı aynı etiket `#ddd` ve `ddd`
diye iki kere doğabilirdi; `#`'i çizim anında eklemek o ihtimali
tamamen kapatıyor.

### Karar 6 — Etiketler kutunun ALTINDA, "Açıklama ekle"nin üstünde

```
+--------------------------------------------+
|  ISARETLI CUMLE               [Etiket ekle]|
|  "Aggregate bir tutarlilik siniridir"  [X] |
|--------------------------------------------|
|  ACIKLAMA 1 ...                            |
|  ACIKLAMA 2 ...                            |
|--------------------------------------------|
|  ETIKETLER                                 |
|  ------------------------------------------|
|  #aggregate  #ddd  #tutarlilik             |
|                                            |
|  [+ Aciklama ekle]                         |
+--------------------------------------------+
```

Etiket CÜMLEYE ait, tek tek açıklamalara değil — o yüzden açıklamaların
arasına girmiyor, hepsinin altında tek blok olarak duruyor.

"Etiket ekle" ÜST BANTTA, "Kaldır"ın yanında: ikisi de bütün açıklamayı
ilgilendiren işler, tek tek açıklamaları değil.

### Karar 7 — Ray iki görünümlü

```
+---------------------+
| Bu notun etiketleri |
| Tum etiketler       |
|---------------------|
| #aggregate     (3)  |
| #ddd           (1)  |
+---------------------+
```

```
Bu notun etiketleri   acik olan nottaki aciklamalarin etiketleri
Tum etiketler         hesaptaki butun etiketler
```

Sayı, o etiketin kaç eşleşmesi olduğu. "Bu notun etiketleri"nde de
TOPLAM sayı yazıyor, nottaki sayı değil: kullanıcının merak ettiği şey
"bu etikete tıklarsam kaç şey göreceğim".

Konu başlığına bağlı üçüncü bir görünüm YOK — karar 3.

### Karar 8 — Sonuç bir MODAL, ama ADRESİ var

Etikete tıklayınca ekranın ortasında bir katman açılıyor:

```
+------------------------------------------------+
|  #aggregate                              [X]   |
|------------------------------------------------|
|  "Aggregate bir tutarlilik siniridir..."        |
|  Aciklama 1: ...                               |
|  Aciklama 2: ...                               |
|  -> DDD nedir   (nota git)                     |
|------------------------------------------------|
|  "Bir aggregate tek transaction'da..."         |
|  Aciklama 1: ...                               |
|  -> Mongo ve tutarlilik  (nota git)            |
+------------------------------------------------+
```

**Adresi OLMAK ZORUNDA.** 07'nin ilk grubu tam da bunu öğretti: adreste
olmayan durum sayfa yenilenince kayboluyor, geri düğmesi uygulamadan
çıkarıyor ve paylaşılamıyor. Modal da bir durum.

```
/e/<etiketAdi>        etiket sonucu
```

Kök bir yol, notun altında değil: etiket evrensel, yani hangi nottan
açıldığının sonucu değiştiren bir etkisi yok. Geri düğmesi kullanıcıyı
geldiği yere döndürüyor.

### Karar 9 — Büyük/küçük harf AYRIM SAYILIYOR, ama ekranda uyarılıyor

`NormalizeTag` bugün harfi koruyor ve korumaya devam ediyor: `Aggregate`
ile `aggregate` AYRI etiket.

Reddedilen yol — harfi yok sayıp birleştirmek — Türkçe'de elle yazılmış
bir eşleme gerektiriyor: Go'nun `strings.ToLower` fonksiyonu `I` harfini
`i` yapıyor, Türkçe'de `ı` olması gerekirken. "TANIM" → "tanim" oluyor,
"tanım" değil. Bu eşlemeyi elle yazmak, her Türkçe metinde sessizce
yanlış davranma riski demek.

Hatanın doğduğu yerde engellemek daha ucuz: **etiket kutusu yazarken var
olan etiketleri öneriyor.** Kullanıcı `agg` yazınca `#aggregate`
görünüyor ve tıklıyor. İkinci bir `#Aggregate` açmak için bilerek öyle
yazması gerekiyor.

Öneri listesi `Tum etiketler` görünümünün beslendiği aynı uçtan geliyor,
ayrı bir uç değil.

## Risks / Trade-offs

**Yazım hatası sessizce ikinci bir etiket açıyor** → Öneri listesi
hatayı doğduğu anda engelliyor ama zorlamıyor; kullanıcı yine de yeni
bir ad yazabilir. Etiket yeniden adlandırma Non-Goal olduğu için
düzeltmenin yolu etiketi kaldırıp yenisini takmak.

**Çok etiket birikince "Tüm etiketler" listesi uzuyor** → Sayıya göre
sıralı geliyor; en çok kullanılan üstte. Arama kutusu bu fazda yok.

**Modal büyük bir ipliği gösterirken uzayabiliyor** → Kendi içinde
kayıyor, sayfa kaymıyor.

**Etiket sayısı her ray çiziminde hesaplanıyor** → Tek bir aggregate
sorgusu ve `userId` index'i var; tek kullanıcılı bir defterde sayı
küçük.
