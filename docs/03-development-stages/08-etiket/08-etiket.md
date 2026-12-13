# 08 — Etiket

Change: `08-tag-index` · arşivlendi (2026-12-11).

Etiket, bir cümleye takılan addır. İşi dağınık notlardaki aynı konuyu
birleştirmek: `#aggregate` etiketine tıklayınca o adı taşıyan bütün
cümleler, hangi notta olurlarsa olsunlar, tek sayfada yan yana gelir.

## Ne bitti

```
etiketi acıklamaya takma, cikarma          BITTI
yalniz etiketli cumle (yazisiz aciklama)   BITTI
butun etiketler listesi + sayilar          BITTI
etiket sonucu sayfasi + kendi adresi       BITTI
yazarken var olanlari onerme               BITTI
not sayfasindaki etiket rayi               BITTI
```

Ekranda çalışan hâli:

```
cumleyi sec        -> balonda iki dugme: "Aciklama ekle" | "Etiket ekle"
"Etiket ekle"      -> kutu acilir, etiket alani HAZIR gelir
yaz, Ekle          -> cumlenin alti cizilir, yaninda # cikar
# ya da cizgi      -> kutu acilir, etiketler cumlenin hemen altinda
etikete tikla      -> tam ekran sonuc: o adi tasiyan butun cumleler
sag raydaki etiket -> ayni sonuc
```

## Etiketli cümle ayrı bir kayıt değil

Bu aşamanın tek yapısal kararı bu. Bir cümleye yalnız etiket takıldığında
**yeni bir tür kayıt doğmuyor**; doğan şey, yazısı olmayan bir açıklama.

```
aciklama = { id, selectedText, turns[], tags[] }

yazili aciklama     turns dolu
yalniz etiketli     turns BOS, tags dolu
ikisi birden        ikisi de dolu
```

Böyle olmasının sebebi şu: ayrı bir kayıt türü, gövdede ikinci bir işaret
sistemi demekti — ikinci bir işaret tipi, ikinci bir kesişme kuralı,
ikinci bir silme yolu. Oysa ikisi de aynı şeyi yapıyor: bir cümleye
bir şey bağlamak.

Pratik sonucu: kullanıcı yalnız etiketli bir cümleye sonradan yazı
eklediğinde **aynı kayıt** hem etiketi hem yazıyı taşıyor, ikinci bir
kayıt oluşmuyor.

Gövde–kayıt uzlaşması da değişmedi: kayıtlar gövdedeki işaretlere göre
eleniyor, içeriklerine göre değil. Yazısı olmayan bir açıklama bu yüzden
gövde kaydında düşmüyor.

## Etiketler evrensel

İlk tasarım, etiketleri konu başlığı alt ağacıyla sınırlıyordu: "Yazılım"
seçiliyken yalnız o dalın etiketleri görünecekti. Bu madde **düştü**.

Sebep kullanım tarafında: etiketin işi zaten uzaktaki iki cümleyi
birleştirmek. "Mimari" altındaki bir cümleyle "Veritabanı" altındaki bir
cümleyi aynı etiket bağlıyorsa, kapsamı dala sıkıştırmak tam da o bağı
kesiyordu.

Kodda da ucuzladı: kapsam sorgusu iki adımdı (önce alt ağaç kimlikleri,
sonra onlarla tarama); şimdi tek adım.

```
ONCE   alt agac kimliklerini bul -> o notlarda etiket ara
SIMDI  hesabin butun notlarinda etiket ara
```

## Büyük/küçük harf ayrım sayılıyor

`Aggregate` ile `aggregate` iki ayrı etiket. Bu bir eksiklik değil,
karar — ve bu aşamada ADR'ye çıkarıldı:
[ADR-0034](../../02-architecture/adr/tr/0034-turkce-metin-karsilastirma.md).

Birleştirmek için adı küçük harfe indirmek gerekiyor ve Go'nun
`strings.ToLower` fonksiyonu Türkçe'de yanlış sonuç veriyor: `I` harfini
`i` yapıyor, oysa Türkçe'de `ı` olmalı. Doğrusu için elle bir harf
eşlemesi yazmak gerekirdi — ve o eşleme her Türkçe metinde sessiz hata
riski demek.

Hata doğduğu yerde engelleniyor: etiket kutusuna `agg` yazınca var olan
`aggregate` öneri listesinde çıkıyor ve tıklanıyor. İkinci bir yazım
açmak için kullanıcının bilerek öyle yazması gerekiyor.

## Saklama

Etiket açıklamanın içinde yaşıyor, ayrı bir koleksiyonda değil
(ADR-0011: doküman sınırları).

```
not
  annotations: [ { id, selectedText, turns: [...], tags: ["ddd"] } ]
```

Tek dizin yetiyor:

```
{ userId: 1, annotations.tags: 1 }      user_annotation_tags
```

Sıra önemli: `userId` önce, çünkü her sorgu onunla başlıyor ve tek
başına da kullanılabiliyor.

İki toplama sorgusu var ve ikisi de bu dizinden besleniyor:

```
butun etiketler   $match userId -> $unwind annotations -> $unwind tags
                  -> $group -> $sort {sayi azalan, ad artan}

bir etiket        $match {userId, annotations.tags} -> $project $filter
                  -> $sort updatedAt azalan -> her aciklama ayri eslesme
```

`$project` içindeki süzgeç şart: `$match` notu buluyor ama notun
**bütün** açıklamalarını getiriyor. Süzgeç olmadan o etiketi taşımayan
açıklamalar da sonuç sayfasına düşerdi.

## Uçlar

```
POST   /api/v1/notes/:id/annotations/:aid/tags          201
DELETE /api/v1/notes/:id/annotations/:aid/tags/:tag     200
GET    /api/v1/tags                                     200
GET    /api/v1/tags/:tag                                200
```

İlk ikisi notun **tamamını** döndürüyor. Yalnız etiketi döndürmek daha
küçük bir cevap olurdu ama istemcinin elindeki notu tazelemesi için
ikinci bir istek gerekirdi.

Son ikisi hesabın tamamını tarıyor; ikisi de yalnız isteği yapan hesabın
notlarına bakıyor.

Sınırlar: bir açıklamada **20** etiket, bir etiket adı **50** karakter.
Sayı sınırı depoda kontrol ediliyor, çünkü dizinin o anki uzunluğunu
bilmek gerekiyor ve handler onu bilmiyor.

## Etiket silmek başka notlara dokunmuyor

Silme sorgusu tek bir notun kimliğiyle çalışıyor; yapısı gereği başka
nota uzanamıyor.

```
filtre:  { _id, userId, annotations.id }
islem:   $pull annotations.$[a].tags
```

Bu, etiketin bütün anlamını taşıyan kural: etiket bir kayıt değil, bir
ad. "Bir nottan `#ddd` etiketini çıkardım, diğer notlardan da gitti"
olsaydı özellik kendini yok ederdi.

`userId` süzgeci burada **tek savunma**: ekleme yolunda açıklama önce
okunuyor ve sahiplik orada kontrol ediliyor, silme yolunda öyle bir okuma
yok. Bu yüzden ayrı bir testi var ve test, sorgu "kullanıcının bütün
notlarından sil" hâline getirilerek doğrulandı.

## Ekranda

**Balonda iki düğme.** Kullanıcı bazen cümle hakkında yazacak bir şey
bulamıyor, yalnız "bu da şuraya ait" demek istiyor. O anda bir yazı
kutusu açmak, yazacak bir şey yokken yazmaya zorlamak olurdu.

**İşaret ne taşıdığını söylüyor:** yazısı olan açıklamanın yanında `(i)`,
yalnız etiketli cümlenin yanında `#`. İkisi birden varsa `(i)` kazanıyor
— etiket zaten kutunun içinde görünüyor, yazı ancak açılınca.

**Etiketler işaretli cümlenin hemen altında**, açıklamaların üstünde:

```
+--------------------------------------------+
|  ISARETLI CUMLE        Etiket ekle  Kaldir |
|  "Aggregate bir sinirdir"                  |
+--------------------------------------------+
|  ETIKETLER   #aggregate x   #ddd x         |
+--------------------------------------------+
|  > ACIKLAMA 1  — ...                       |
|  + Aciklama ekle                           |
+--------------------------------------------+
```

Etiket cümleye ait, tek tek yazılara değil; yeri de bunu söylüyor. Önce
en altta duruyordu ve son açıklamanın eki gibi okunuyordu.

**Kutu yapılacak işe hazır açılıyor.** Balonda "Açıklama ekle"ye basınca
yazı alanı, "Etiket ekle"ye basınca etiket alanı açık geliyor. Kullanıcı
niyetini düğmeyle zaten söylemişken kutunun kapalı açılması, aynı kararı
ikinci kere sordurmak demekti. İşarete tıklayarak açıldığında hiçbiri
açılmıyor — orada niyet belli değil, okumaya da gelinmiş olabilir.

**Etiket rayı** not sayfasının sağında, iki görünümlü: "Bu notun
etiketleri" ve "Tüm etiketler". Sayılar her iki görünümde de **defterin
tamamından** geliyor; ray hangi etiketlerin bu notta olduğunu söylüyor,
kaç kere kullanıldığını değil.

**Sonuç sayfasının kendi adresi var:**

```
/e/<etiket>              sonuc dogrudan aciliyor
/n/<not>/e/<etiket>      not acikken sonuc ustune biniyor
```

Yenilenince aynı yerde kalıyor, paylaşılabiliyor, geri düğmesi
çalışıyor.

## Silme onayları ne gideceğini sayıyor

Çöp kutusu yok (ADR-0010): silinen geri gelmiyor. Bu yüzden iki onay da
sayıyor.

**Açıklama kutusunu kaldırma:**

```
yalniz yazi      "Bu kutuda 2 aciklama var."
yalniz etiket    "Bu kutuda 2 etiket var. Kaldirirsan etiketler de gidecek."
ikisi birden     "Bu kutuda 1 aciklama ve 1 etiket var."
```

Etiket varsa ayrıca şu satır çıkıyor: aynı adlar başka notlardaki
cümlelerde duruyorsa orada kalıyor. "Etiketler gidecek" cümlesi tek
başına "o etiket defterden siliniyor" gibi okunuyordu.

**Notu silme** onayı notun dökümünü çıkarıyor: kaç açıklama, kaç yazı,
kaç resim, kaç kaynak — ve etiketler sayıyla değil **adlarıyla**. "2
etiket" bir şey anlatmıyor; `#aggregate` görünce kullanıcı o notun
defterdeki yerini hatırlıyor.

Döküm yalnız dolu notta çıkıyor. Boş bir notu silmekte kaybedilen bir
şey yok ve her silmede aynı kutuyu gören kullanıcı okumayı bırakır.

Sayım, kullanıcının o an **ekranda gördüğü** gövdeyi sayıyor: az önce
yapıştırılmış ve oto-kayıt henüz göndermemiş bir resim de dökümde
görünüyor.

## Spec bir yerde kodla çelişiyordu

07'nin spec'i şunu diyordu: *"Bu kullanıcının kendi isteği olduğu için
onay MUST istenmez."* Oysa kodda kırmızı bir onay şeridi vardı — bu
aşamada kullanıcı denemesinden sonra eklenmişti.

Spec yerinde düzeltilmiyor. Eski gereksinim `REMOVED` edildi, yerine
"Açıklama kaldırılmadan önce ne gideceği sorulur" geldi. Metnin yerinde
kalması ve komşu açıklamaların etkilenmemesi DEĞİŞMEDİ; o senaryolar
yeni gereksinimde aynen duruyor.

## Üçüncü yazı tipi

Küçük başlıklar (`İŞARETLİ CÜMLE`, `ETİKETLER`) 10 piksellik Inter'di ve
okunmuyordu — bakılıp geçiliyordu.

```
Literata   okunan sey: not adi, govde, aciklama
Inter      arayuz: agac, dugme, pencere
Manrope    kucuk basliklar ve bant dugmeleri
```

Manrope de diğer ikisi gibi `@fontsource` paketinden, yani npm'den:
dosyalar kendi sunucumuzdan iniyor, Google'a istek gitmiyor. Türkçe
harfler `latin-ext` alt kümesinde geliyor.

## Dosyalar

| Dosya | Ne |
|---|---|
`backend/.../application/tag_index.go` | **yeni** — okuma portu: etiket listesi ve eşleşme |
`backend/.../application/command/tag_handlers.go` | **yeni** — takma, çıkarma |
`backend/.../application/query/tag_queries.go` | **yeni** — liste, tek etiket |
`backend/.../infrastructure/tag_index.go` | **yeni** — iki toplama sorgusu, dizin |
`backend/.../infrastructure/note_repository.go` | `AddTag`, `RemoveTag` |
`backend/.../api/server.go` | dört uç |
`frontend/src/api/tags.js` | **yeni** — liste, tek etiket |
`frontend/src/notes/TagBox.jsx` | **yeni** — ad girme, öneri |
`frontend/src/notes/TagResult.jsx` | **yeni** — tam ekran sonuç |
`frontend/src/notes/TagRail.jsx` | iki görünüm, sayılar |
`frontend/src/notes/ThreadView.jsx` | etiket bloğu, açılış kipi, onay metni |
`frontend/src/notes/AnnotationBubble.jsx` | ikinci düğme |
`frontend/src/notes/aciklamaKatmani.js` | `(i)` / `#` ayrımı |
`frontend/src/notes/noteContents.js` | **yeni** — silme dökümünün sayımı |
`frontend/src/notes/NotePage.jsx` | silme onayının dökümü |
`frontend/src/routes.jsx` | `/e/:tag`, `/n/:noteId/e/:tag` |
`frontend/tailwind.config.js`, `src/main.jsx` | üçüncü yazı tipi |

## Testler

```
arka uc    12  handler     takma, cikarma, dogrulama, sahiplik
            9  dizin       iki toplama sorgusu, siralama, yalitim
            8  depo        sinir, tekrar, sahiplik, notlar arasi yalitim
on yuz     26  etiket      balon, kutu, oneri, sonuc, ikon, acilis, onay
            6  dokum       sayim, tekillestirme, bos not
```

Her yeni koruma **bozularak** sınandı. İki tanesi bu sayede düzeldi:

- `AddTag`'in `userId` süzgeci kaldırıldığında hiçbir test kırmızıya
  düşmedi — çünkü istek daha oraya varmadan, açıklama okunurken
  reddediliyordu. Gerçek savunması olan `RemoveTag` için ayrı test
  yazıldı.
- İkon kuralının ilk testi kuralı testin içinde yeniden yazıyordu. Öyle
  bir test kodu değil kendini sınar ve kod bozulduğunda yeşil kalır.
  Kural `isaretTuru()` fonksiyonuna çıkarıldı, test onu çağırıyor.

## Bilinen sınırlar

**Etiket yeniden adlandırılamıyor.** Yazım hatasını düzeltmenin tek yolu
etiketi kaldırıp yenisini takmak; birkaç cümlede takılıysa tek tek.
İhtiyaç belirirse ayrı bir change.

**Üç tarayıcı kontrolü yapılmadan arşivlendi:** iki ayrı notta aynı
etiketle sonuç sayfası, yalnız etiketli cümlenin işareti, "Tüm etiketler"
görünümünün yenilenmesi. Üçünün de otomatik testi var; eksik olan insan
gözü.

**Öneri listesi yazım hatasını azaltıyor, bitirmiyor.** Kullanıcı
bilerek `Aggregate` yazarsa `aggregate`'in yanında ikinci bir etiket
doğuyor ve ikisini birleştirmenin yolu yok (yukarıda: etiket yeniden
adlandırılamıyor).
