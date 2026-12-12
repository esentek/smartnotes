# Design

## Context

Gerekçe için `proposal.md` → Why. Karar için
[ADR-0036](../../../docs/02-architecture/adr/tr/0036-not-bolumleri.md).

Bu belge ADR-0036'nın "Koda bırakılan" listesindeki dört soruyu kapatıyor ve
spec'lerin yazılabilmesi için gereken teknik kararları veriyor.

Şekli belirleyen kısıtlar:

```
ADR-0010   transaction YOK.
ADR-0011   not = tutarlilik siniri; aciklama notun icine gomulu.
           16 MB dokuman siniri kabul edilmis.
ADR-0012   her sorgu userId ile; her index userId ile baslar.
ADR-0032   govde bicimli belge, sunucuda beyaz liste.
           Baglanti semasi yalniz http/https.
           Govde kendiliginden kaydediliyor (surekli yazma).
```

## Goals / Non-Goals

**Goals:**

- Bir sayfayı açmak, o sayfanın gövdesini okumak olsun — notun bütün
  bölümlerini değil.
- Bölüm gövdesi, not gövdesiyle **aynı** doğrulamadan geçsin; ikinci bir gövde
  yolu olmasın.
- Açıklamanın hangi gövdeye bağlı olduğu **yapıyla** çözülsün, yeni bir alanla
  değil.
- Göç olmasın: var olan notların gövdesi ve açıklamaları yerinde kalsın.

**Non-Goals:**

- Bölümün iç içe geçmesi (ADR-0036 madde 3 kapattı).
- Ara başlığın saklanması (ADR-0036 madde 4 kapattı: türetilir).
- Bölümün **kendisinin** etiketlenmesi, paylaşılması, kendi okuma statüsünü
  taşıması. Bölümün **açıklamasının** etiketlenmesi kapsamda — karar 11.
- Başka bir notun bölümüne referans — referans not içinde kalıyor.

## Decisions

### 1. Bölüm ayrı koleksiyonda saklanır, notun içine gömülmez

ADR-0011 açıklamayı dört ölçüte bakarak gömdü. Aynı dört ölçüt bölüm için **ters**
cevap veriyor:

```
                        aciklama   bolum
  Her zaman birlikte      EVET      HAYIR
  okunuyor mu?                      Bir sayfa okunurken DIGER
                                    sayfalarin govdesi gerekmiyor.
                                    Bolumun butun amaci bu zaten.

  Birlikte siliniyor mu?  EVET      EVET

  Birlikte degisiyor mu?  EVET      HAYIR
                                    2. bolumun govdesini yazmak
                                    3. bolume dokunmuyor.

  Disaridan erisiliyor    HAYIR     HAYIR
  mu?
```

İki ölçüt düşünce gömme gerekçesi kalmıyor. Gömseydik iki somut bedel vardı:

- **Okuma.** On bölümlü bir notta tek sayfayı çizmek için on gövdeyi birden
  okumak gerekirdi. ADR-0011'in hesabıyla bir gövde + açıklamaları ~400 KB; on
  bölüm ~4 MB. 16 MB sınırının kırkta birinden dörtte birine çıkıyor ve uzun bir
  kitap notu sınırı gerçekten zorlar.
- **Yazma.** Gövde kendiliğinden kaydediliyor. Her kayıtta çok megabaytlık bir
  dokümanın yeniden yazılması ya da dizi içinde konum belirtilmesi gerekirdi.

Şekil:

```
notes
  { _id, userId, topicId, title, sourceUrl, body, status,
    annotations: [ ... ] }              <-- DEGISMEDI

sections                                 <-- YENI KOLEKSIYON
  { _id, userId, noteId, order, title, body,
    annotations: [ ... ] }

index: { userId: 1, noteId: 1, order: 1 }
```

**Elenen: karma model.** Bölümün adını ve sırasını notun içine gömmek (ray tek
okumada çizilsin diye), gövdesini ayrı koleksiyonda tutmak. Elendi çünkü ad iki
yerde dururdu; ADR-0011 tam bu kalıbı etiket için reddetti: *"ikinci bir doğruluk
kaynağı yaratır ve senkronize kalması gerekir."*

### 2. Açıklama, gövdesinin bulunduğu dokümanın içinde yaşar

Bölümün açıklamaları **bölümün** dokümanına gömülü, notunkiler notun dokümanında.
Aynı şekil, iki ev.

Bunun sonucu önemli: *"açıklama hangi gövdeye bağlı"* sorusu bir **alanla** değil
**yapıyla** cevaplanıyor. `bodyId` gibi bir alan eklenmiyor; açıklama zaten
sahibi olan dokümanın içinde duruyor. ADR-0011'in dört ölçütü bölümün
açıklamaları için de aynen evet veriyor.

**Elenen: açıklamalara `sectionId` alanı eklemek ve hepsini notta tutmak.** Bölüm
gövdesi notta olmadığı hâlde açıklaması notta olurdu — gövde ile açıklaması ayrı
dokümanlara düşerdi ve ADR-0011'in "birlikte değişiyor" gerekçesi kırılırdı.

### 3. Silme sırası: önce not, sonra bölümleri

Transaction yok, yani "notu sil" iki koleksiyona dokunuyor ve yarıda kalabilir.
ADR-0011 paylaşım için **önce paylaşımlar, sonra not** dedi. Bölüm için sıra
**tersine** çevriliyor:

```
  ONCE BOLUMLER, SONRA NOT  (reddedildi)
    Bolumler silindi, not silme basarisiz
    -> kullanici notu aciyor, BOLUMLERI YOK.
       Gorunur veri kaybi.

  ONCE NOT, SONRA BOLUMLER  (secildi)
    Not silindi, bolum silme basarisiz
    -> olu notun bolumleri yetim kaliyor.
       Kimse olu bir notun bolumlerini sormuyor;
       yalniz yer kapliyor. Gorunur sonucu yok.
```

Paylaşımda sıra tersiydi çünkü yetim paylaşım **görünür** kalıyordu (alıcı
"bana paylaşılanlar" diye sorduğunda çıkıyordu). Bölüm yalnız `noteId` ile
sorulduğu için yetim bölüm görünmez. Ölçüt aynı — görünür olan ne — cevabı farklı.

### 4. Bölüm listesi gövdesiz okunur

Sol ray ve "Bölümler" kutusu yalnız ad ve sıra istiyor. Liste sorgusu gövdeyi ve
açıklamaları **getirmez**:

```
  sections.find(
    { userId, noteId },
    { projection: { title: 1, order: 1 } }
  ).sort({ order: 1 })
```

Index `{ userId, noteId, order }` hem filtreyi hem sıralamayı karşılıyor.

Bölüm sayfası açılırken ayrı bir sorgu gövdeyi getiriyor. Yani bir sayfa iki
sorgu: biri liste (ray için), biri o sayfanın gövdesi.

### 5. Referans yeni bir işaret tipidir, bağlantı değil

ADR-0032 bağlantı şemasını `http`/`https` ile sınırlıyor, yani iç referans var
olan `link` işaretiyle taşınamaz. Yeni bir işaret ekleniyor:

```
  { "type": "sectionRef", "attrs": { "sectionId": "<24 hane>" } }
```

**Neden işaret (mark), düğüm (node) değil:** referans var olan metni sarıyor —
"bir önceki bölümde" yazısı metnin kendisi. Bağlantı ve açıklama işareti de aynı
şekilde çalışıyor. Düğüm olsaydı metne gömülemez, ayrı bir blok olurdu.

**Neden `link` işaretini yeniden kullanmıyoruz:** uygulama içi bir adresi
(`/notes/.../sections/...`) kullanıcının gövdesine yazmak, rota biçimini **veri
biçiminin parçası** yapar. Rota değişirse saklanmış notlar bozulur. `sectionId`
rota değişiminden etkilenmiyor.

**Sunucu hedefin varlığını doğrulamaz.** Yalnız biçimi doğrular: `sectionId` 24
haneli olmalı. Varlığını doğrulamak her gövde yazmasında ikinci bir koleksiyona
sorgu demekti ve gövde kendiliğinden kaydediliyor.

**Kırık referans çizimde düşer.** Hedef bölüm silinmişse ya da başka bir nota
aitse, metin düz metin olarak çizilir — bağlantı olmaz, hata da olmaz. Bu
ADR-0032'nin *"tanınmayan düğüm atılır, hata döndürülmez"* davranışıyla aynı
yönde: kullanıcının yazdığı kaybolmuyor, yalnız tıklanabilirliği gidiyor.

Referans seçicisi **yalnız o notun bölümlerini** listeler.

### 6. Dolu bölüm silinebilir; onay ne gideceğini sayar

Konu ağacı *"yalnızca içi boşken silinir"* diyor. Bu kural bölüme **taşınmıyor**.

Ayrım şu: konu başlığının altında **başka kayıtlar** var (notlar, alt başlıklar);
silinirse onlar yetim kalır. Bölümün altında başka kayıt yok — yalnız kendi
metni. Bu, notun durumuyla birebir aynı ve not içi doluyken silinebiliyor.

Bölüm silme onayı, `reading-notes`'taki *"Not silme onayı notun içindekilerini
sayar"* kuralının aynısını uygular: kaç karakter gövde, kaç açıklama gidiyor.

### 7. Sınırlar

```
  Bolum sayisi / not        100
  Bolum adi                 not adiyla ayni bicim kurali
  Bolum govdesi             MAX_BODY (100.000 karakter), not
                            govdesiyle ayni
  Bolumun aciklama sayisi   MaxAnnotationsPerNote (500), ayni
  Ara baslik sayisi         SINIR YOK — turetiliyor, saklanmiyor
```

100 sayısı, var olan sınırların mantığıyla seçildi: `MaxAnnotationsPerNote = 500`
gibi, gerçekçi kullanımın bir basamak üstünde. Uzun bir kitabın bölüm sayısı ~50;
100 kimseyi engellemiyor ama sol rayın çizilemez hâle gelmesini ve liste
sorgusunun sayfalanma ihtiyacı doğurmasını önlüyor.

### 8. Arama satırı sayfa başına bir tane

`SearchKindBody` not başına bir satırdı. Artık her gövdenin bir satırı var:

```
  { userId, kind: "body", noteId, sectionId, text }
                                  ^^^^^^^^^
                                  bos ise notun kendi govdesi
                                  (birinci sayfa)
```

`sectionId`'nin boş olması "birinci sayfa" demek — ADR-0036 madde 2 notu birinci
sayfa saydığı için bu ayrı bir tip gerektirmiyor. Arama sonucu satırı hangi
sayfada bulunduğunu bu alandan yazıyor.

Bileşik metin dizini `{ userId, kind, text }` ile başlıyor ve **değişmiyor**:
`sectionId` dizine girmiyor, yalnız sonuçta taşınıyor. ADR-0035 dizinin ön
eşitliklerini zorunlu kılıyor; yeni bir alan eklemek o sözleşmeyi bozardı.

### 9. Adresler

Sunucu, `notes/:id/sources` ve `notes/:id/annotations` kalıbını izliyor:

```
  POST    /api/v1/notes/:id/sections
  PATCH   /api/v1/notes/:id/sections/:sectionId/title
  PATCH   /api/v1/notes/:id/sections/:sectionId/body
  PATCH   /api/v1/notes/:id/sections/:sectionId/order
  DELETE  /api/v1/notes/:id/sections/:sectionId
  GET     /api/v1/notes/:id/sections            <- govdesiz liste
  GET     /api/v1/notes/:id/sections/:sectionId <- govdeli tek sayfa
```

Her uç `userId` ile çalışıyor ve `noteId` sahipliği ayrıca doğrulanıyor: bölüm
kimliği doğru olsa bile başka hesabın notuna ait bir bölüme erişilemiyor.

İstemcide sayfanın adresi `reading-notes`'un *"Not yüzeyinin durumu adreste
yaşar"* kuralını sürdürüyor; bölüm sayfasının kendi adresi var ve geri düğmesi
sayfalar arasında çalışıyor.

### 10. Sıra: tam sayı, yeniden numaralandırmalı

`order` tam sayı. Sıra değiştirildiğinde etkilenen aralıktaki bölümlerin
`order` değerleri tek `bulkWrite` ile yeniden yazılıyor.

**Elenen: kesirli sıra** (iki komşunun ortası). Yazmayı tek kayda indirirdi ama
tekrarlanan taşımalarda sayı hassasiyeti tükeniyor ve arada bir yine toplu
yeniden numaralandırma gerekiyor — yani iki yol birden yazılacaktı. Bölüm sayısı
100 ile sınırlı olduğu için toplu yazma zaten ucuz.

Görünen numara (`1. · 2. · 2.1`) saklanmıyor, sıradan hesaplanıyor (ADR-0036
madde 6).

### 11. Etiket sorgusu bölümleri de tarar

Etiket listesi bugün tek bir `notes.aggregate` ile notun gömülü
açıklamalarından türetiliyor (ADR-0011). Bölümün açıklamaları ayrı
koleksiyonda olduğu için bu sorgu onları **atlardı**: kullanıcı bölüm
gövdesindeki bir açıklamaya etiket takar, etiket sayfasında bulamaz, hata da
almazdı. Sessiz kayıp.

Karar: etiket listesi ve etiket sonuç sayfası **iki koleksiyonu birden** tarar.

```
  notes.aggregate    [ $match userId (+ topic alt agaci),
                       $unwind annotations, $unwind tags,
                       $group tags ]

  sections.aggregate [ ayni boru hatti, ama once notId
                       kumesine gore suzuluyor ]

  -> iki sonuc kumesi ad uzerinden birlestiriliyor
```

Birleştirme **ad** üzerinden yapılıyor, kimlik üzerinden değil: ADR-0011
etiketi bir kayıt değil bir **ad** sayıyor ve aynı yazımdaki etiket tek
etiket. İki koleksiyondan gelen aynı ad tek satır olarak çıkıyor.

Bölümün `topicId` alanı yok — notun `topicId`'sini devralıyor. Alt ağaca göre
süzülen etiket sorgusu bu yüzden önce ilgili notların kimliklerini buluyor,
sonra `sections` tarafını o kimliklere göre süzüyor.

**Elenen: bölüme `topicId` kopyalamak.** Etiket sorgusunu tek adıma indirirdi.
ADR-0011 tam bu kalıbı nota `headingPath` yazmak için reddetti: konu başlığı
taşınınca ikinci bir `updateMany` gerekiyor ve okumada bir sorgu kazanmak için
yazmada risk alınmıyor.

**Elenen: boşluğu kural olarak yazmak** ("etiket listesi bölüm açıklamalarını
kapsamaz"). İş çıkarmazdı ama kullanıcı etiketlediği şeyi bulamazdı.

## Risks / Trade-offs

- **Yetim bölüm kaydı mümkün** (karar 3) → Görünür sonucu yok; ölü notun
  bölümleri sorulmuyor. ADR-0011 yetim paylaşım için aynı kararı verdi ve
  temizliği "şimdilik yapılmaması yeterli" diye bıraktı. Aynısı geçerli.
- **Açıklama kodu iki yerde** → Açıklama hem notun hem bölümün dokümanında
  yaşıyor; ekleme/silme/etiketleme yolları iki repository'de tekrarlanıyor.
  Bedeli kabul edildi: alternatifi (karar 2'de elenen) gövde ile açıklamasını
  ayrı dokümanlara düşürüyordu.
- **Bir sayfa iki sorgu** (liste + gövde) → Gömülü modelde tek sorgu olurdu ama
  o sorgu bütün gövdeleri getirirdi. İki küçük sorgu, bir büyük sorgudan ucuz.
- **Etiket sorgusu iki koleksiyon tarıyor** (karar 11) → Tek `aggregate` iki
  `aggregate` oldu ve sonuçlar ad üzerinden birleştiriliyor. Alternatifi
  (bölüme `topicId` kopyalamak) ADR-0011'in reddettiği kalıp. Bedeli okumada
  bir sorgu; kazancı, etiketlenen şeyin sessizce kaybolmaması.
- **Kullanıcı bir notu çok parçaya bölebilir** → Ürün riski. 100 sınırı dışında
  kılavuz yok.

## Migration Plan

Göç **yok**. Var olan notlar bölümsüz notlardır; `sections` koleksiyonu boş
başlar ve bölümsüz bir not tek sayfalı bir nottur. Var olan gövdeler ve
açıklamalar yerinde kalıyor, dönüştürülmüyor.

Geri alma: `sections` koleksiyonu düşürülür ve bölüm uçları kaldırılır. Notların
kendi verisi hiç değişmediği için geri alma veri kaybı doğurmuyor — yalnız
eklenmiş bölümler gider.

Yeni işaret tipi (`sectionRef`) için ADR-0032'nin kuralı geçerli: istemci ve
sunucu beyaz listesi **aynı anda** değişmek zorunda ve bir test ikisini
karşılaştırıyor.

## Open Questions

- Yetim bölüm kayıtlarının temizliği: hiç yapılmayacak mı, yoksa ileride bir
  temizlik adımı mı. Spec'leri, yaklaşımı ve görev listesini değiştirmiyor;
  ADR-0011 yetim paylaşım için aynı soruyu aynı şekilde ertelemiş durumda.
