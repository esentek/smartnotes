# ADR-0011 — Doküman sınırları ve gömme kararı

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0009](0009-domain-modeli.md), [ADR-0010](0010-veritabani.md), [ADR-0012](0012-kayit-sahipligi.md)

## Bağlam

MongoDB'ye geçmek sürücü değiştirmek değil; veri modelini yeniden düşünmek.
İlişkisel modelde soru "hangi tablolar" iken doküman modelinde soru şu:

**Neyi neyin içine gömeceğiz?**

Bu karar DDD-lite bir projede bile kritiktir, çünkü bir doküman aynı zamanda bir
**tutarlılık sınırıdır**: tek dokümana yazmak atomiktir, iki dokümana birlikte
yazmak transaction gerektirir — ve bu projede transaction yok
([ADR-0010](0010-veritabani.md)).

İlk sürümün ilişkisel şeması:

```
  users ──< sessions
    |
    └──< headings ──(parent_id, kendine referans)
           |
           └──< notes ──< annotations ──< annotation_tags >── tags
                  |
                  └──< note_shares
```

## Karar

### Doküman şekilleri

Aşağıdaki şekiller **bugünkü kodun** hâli. ADR ilk yazıldığında beş doküman
öngörülmüştü; paylaşım yazılmadı, dizin terimi `topic` oldu ve dört doküman
sonradan geldi.

```
users
  { _id, email, displayName, passwordHash, createdAt }

sessions                                            yenileme jetonu (ADR-0029)
  { _id: <jeton özütü>, userId, familyId,
    usedAt, expiresAt, createdAt }

email_verifications                                 kod (ADR-0030)
  { _id, email, purpose, codeHash,
    attempts, expiresAt, createdAt }

topics
  { _id, userId, parentId, name,
    path: [ata1, ata2, ...] }          <-- materialized path

notes
  { _id, userId, topicId, title, status, updatedAt,
    sources: [ { id, url, label } ],                 <-- GÖMÜLÜ
    body: { type: "doc", content: [...] },           <-- zengin metin ağacı
    annotations: [                                   <-- GÖMÜLÜ
      { id, selectedText,
        tags: ["Aggregate", "CQRS"],                 <-- GÖMÜLÜ
        partOrder: [...],
        turns: [                                     <-- GÖMÜLÜ
          { id, seq, kind, payload, form }
        ]
      }
    ] }

sections                                            notun bölümleri (ADR-0036)
  { _id, userId, noteId, order, title,
    body: { type: "doc", content: [...] },
    annotations: [ ...notunkiyle aynı şekil... ] }

search                                              türetilmiş
  { _id, userId, kind, noteId, sectionId, text,
    noteTitle, sectionTitle, topicName }

files                                               üstveri; baytlar diskte
  { _id, userId, noteId, mime, size, createdAt }
```

**Üç tablo tamamen kayboluyor:** `annotations`, `annotation_tags`, `tags`.

### Açıklamanın gövdeye bağlanma biçimi değişti

ADR ilk yazıldığında açıklama gövdeye **sayısal aralıkla** bağlanıyordu:
`{ start, length }`. Zengin metne geçişte ([ADR-0032](0032-zengin-metin-govde.md))
bu kalktı. Bugün bağ **işaret** üzerinden:

```
  gövde:  ...<annotation id="a3">seçilen metin</annotation>...
  kayıt:  { id: "a3", selectedText: "seçilen metin", ... }
```

Açıklamanın kimliği gövde ağacındaki bir `annotation` işaretinin `id`
niteliğinde duruyor. Kazancı: gövde düzenlenince aralıkları yeniden
hesaplamaya gerek kalmıyor — editör işareti metinle birlikte taşıyor.
Hizalama kodu ([ADR-0009](0009-domain-modeli.md)) bu yüzden yazılmadı; yerine
`ValidateAnnotationMarks` geldi ve işaretin bölünüp bölünmediğini denetliyor.
İkisi ayrı düştüğünde **gövde kazanıyor**: gövdede işareti kalmamış bir
açıklama kaydı düşüyor.

`schemaId` alanı da yok: halkanın türü `kind` alanında, dil notunun yapısı ise
ayrı bir `form` nesnesinde duruyor ([ADR-0032](0032-zengin-metin-govde.md)).

### Not bir tutarlılık sınırıdır

Açıklama, halka ve etiket notun dokümanının içinde yaşar. Gerekçeler:

1. **Her zaman birlikte okunuyor.** Not açıldığında bütün açıklamaları
   görünüyor. Ayrı koleksiyonda olsa her not açılışında ikinci bir sorgu.
2. **Birlikte siliniyor.** Not silinince açıklamaları da gidiyor — tek
   `deleteOne` yeterli, transaction gerekmiyor.
3. **Birlikte değişiyor.** Gövde düzenlenince açıklama aralıkları kayıyor ve
   yeniden hizalanıyor ([ADR-0009](0009-domain-modeli.md)). Tek dokümanda tek
   güncelleme; yarı yolda kalma riski yok. Ayrı koleksiyonda olsa gövde yeni,
   açıklamalar eski kalabilirdi.
4. **Notun dışından erişilmiyor.** Bir açıklamayı notundan bağımsız okumanın
   anlamı yok; etiket sonuç sayfası bile not adını birlikte gösteriyor.

### Etiket koleksiyonu yok

Etiket adları açıklamanın içinde dizi olarak duruyor. Ayrı `tags` koleksiyonu ve
`annotation_tags` bağ tablosu yazılmıyor.

Gerekçe: spec "aynı yazımdaki etiket adı tek etiket sayılır" diyor. Yani etiket
bir **ad**, bir kayıt değil. Ayrı koleksiyon tutmak ikinci bir doğruluk kaynağı
yaratır ve senkronize kalması gerekir — ad iki yerde durur, biri değişirse
diğeri bozulur.

Etiket listesi türetilir:

ADR iki sorgu öngörmüştü: önce alt ağacın kimlikleri, sonra o notların
etiketleri. Kodda **tek sorgu** oldu ve kapsamı da değişti — etiket listesi
dizine göre değil, **hesabın tamamına** göre üretiliyor
(`tag_index.go`):

```
  notes.aggregate([
    { $match:   { userId } },                     <-- index'in ilk alanı
    { $unwind:  "$annotations" },
    { $unwind:  "$annotations.tags" },
    { $project: { _id: 0, tag: "$annotations.tags" } },

    { $unionWith: {                               <-- BÖLÜMLER DE TARANIYOR
        coll: "sections",
        pipeline: [ ...aynı dört adım... ] } },

    { $group: { _id: "$tag", count: { $sum: 1 } } },
    { $sort:  { count: -1, _id: 1 } }
  ])
```

Tek sorgu, sıfır döngü. İlk sürümdeki özyinelemeli Go döngüsünün yerine.

İki ekleme var. Birincisi `$unionWith`: bölüm açıklamalarına takılan etiketler
ayrı koleksiyonda ([ADR-0036](0036-not-bolumleri.md)) ve bu adım olmadan
kullanıcı etiketi takıp sayfada bulamazdı — hata da almazdı, sessiz kayıp.
Birleştirme **ad üzerinden** oluyor, çünkü bu ADR etiketi bir kayıt değil bir ad
sayıyor; iki koleksiyondan gelen aynı ad tek satır olup sayısı toplanıyor.

İkincisi `$sort`: sıra her çağrıda aynı olmak zorunda, yoksa ekrandaki etiket
rayı her çizimde karışırdı.

### Dizin ağacı: materialized path

Her dizin kendi ata zincirini dizi olarak taşıyor:

```
  Yazılım                 path: []
  Yazılım/Mimari          path: ["yazilim-id"]
  Yazılım/Mimari/DDD      path: ["yazilim-id", "mimari-id"]
```

Alt ağaç sorgusu: `headings.find({ userId, path: "yazilim-id" })`. Tek sorgu.

Dizin taşınınca o dizinin ve bütün alt ağacının `path` dizileri güncellenir —
tek `updateMany`. Taşıma seyrek bir işlem.

### Paylaşım ayrı koleksiyon

Paylaşım **gömülmez**, çünkü iki yönden okunuyor: sahibi "bu notu kimlerle
paylaştım" diye sorar (not üzerinden), alıcı "bana ne paylaşılmış" diye sorar
(kullanıcı üzerinden). İkinci sorgu notun içine gömülü bir alanla verimli
yapılamaz.

Ayrıca alıcının kendi statüsü paylaşım kaydında durur; notun sahibinin statüsünü
etkilemez.

> **Yazılmadı.** Paylaşım sürüm 1'in dışında kaldı; `note_shares` koleksiyonu
> hiç açılmadı. Bu bölümdeki gerekçe, paylaşım yazıldığı gün başlangıç noktası
> olarak duruyor.

### Bölüm ayrı koleksiyon

Bölüm, ADR yazıldıktan sonra geldi ([ADR-0036](0036-not-bolumleri.md)) ve
paylaşımın tersine bir karar aldı: **gömülmedi**.

Sebep notunkiyle aynı mantığın ters yönü. Açıklama notun içinde, çünkü not
açıldığında hepsi birlikte okunuyor. Bölüm ise **tek başına açılıyor** —
kullanıcı bölüm listesinden birine tıklayıp yalnız onu okuyor. Bölümler nota
gömülseydi tek bir bölümü okumak notun bütün bölümlerini okumak demek olurdu ve
16 MB sınırı gerçek bir risk hâline gelirdi.

Buna karşılık bölümün **kendi** açıklamaları bölümün içinde gömülü: açıklama,
gövdesinin bulunduğu kaydın içinde durur. Bu yüzden açıklama kaydında "hangi
gövdeye bağlıyım" diye bir alan yok — soru yapıyla cevaplanıyor.

### Tek transaction ihtiyacı ve çözümü

ADR bu ihtiyacı paylaşım için öngörmüştü; paylaşım yazılmadı ve ihtiyaç başka
yerde çıktı. "Notu sil" bugün üç koleksiyona dokunuyor:

```
  notes.Delete        -> notes kaydı
                      -> search satırları (notunkiler + bölümlerinkiler)
  sections.DeleteByNote -> sections kayıtları
```

Transaction olmadığı için araya hata girerse **yetim bölüm** kaydı kalır.
Kullanıcıya görünmüyor, çünkü her bölüm ucu not kimliğinden geçiyor ve notu
olmayan bölüme adres yok; yalnız yer kaplıyor.

Silme sırası ADR'nin dediğinin tersi oldu: önce not, sonra bölümler. Sebep,
notun silinmesinin **kullanıcıya verilen cevap** olması — not gitmişse işlem
başarılı sayılıyor, artık temizliği arkada kalıyor.

`files` bu listede yok: notun resimleri silinmiyor. Bilinen eksiklik
([ADR-0033](0033-resim-deposu.md)).

### 16 MB sınırı kabul edilmiştir

MongoDB'de bir doküman 16 MB'ı aşamaz. Notun gövdesi + bütün açıklamaları bu
sınırın içinde.

Gerçekçi hesap: yapıştırılan bir makale 50-100 KB; yüz açıklama ve her birinde
üç halka, her halka 1 KB ⇒ 300 KB. Toplam 400 KB civarı, sınırın kırkta biri.

Sınır aşılırsa yazma hata döner ve kullanıcı bunu görür. Sessiz veri kaybı yok.

## Neden diğerleri değil

### Açıklamaları ayrı koleksiyonda tutmak

İlişkisel modelin birebir çevirisi. `NoteRepository` küçük kalır,
`AnnotationRepository` ayrı yazılır ve arayüz ayrımı ilkesi daha iyi korunur
([ADR-0006](0006-outbound-port-yerlesimi.md)).

Elenme sebebi tutarlılık. Üç işlem transaction isterdi:

```
  not sil        -> notu sil + açıklamalarını sil
  gövde düzenle  -> gövdeyi yaz + hizalanmış aralıkları yaz
  halka ekle     -> (tek koleksiyon, sorun yok)
```

İlk ikisi yarı yolda kalırsa veri bozulur: açıklamalar yetim kalır, ya da
aralıklar gövdeyle uyumsuz olur ve yanlış kelime renklenir. Transaction yok
([ADR-0010](0010-veritabani.md)).

Arayüz zarafeti ile veri tutarlılığı çatıştı; tutarlılık seçildi.

### Her şeyi kullanıcı dokümanına gömmek

Tek doküman: kullanıcı + bütün dizinler + bütün notlar. En güçlü tutarlılık.

Elenme sebebi 16 MB sınırı. Yüz notlu bir defter sınırı aşar. Ayrıca tek not
okumak için bütün defteri okumak gerekir.

### Dizin ağacı için `parentId` referansı (path olmadan)

İlk sürümün yaptığı. Yazması basit, taşıma tek alan güncellemesi.

Elenme sebebi alt ağaç sorgusu: her seviye için bir sorgu, ya da bütün dizinleri
okuyup Go'da ağaç kurmak. İlk sürüm ikincisini yapıyordu. `path` dizisi bu işi
tek sorguya indiriyor; bedeli taşımada bir `updateMany`.

### Dizin ağacı için iç içe doküman

Dizinleri gerçekten iç içe saklamak: `{ name, children: [...] }`.

Elenme sebebi: tek bir dizini güncellemek için ağacın tamamını okuyup yazmak
gerekiyor, ve derin bir dizine erişmek için dinamik alan yolu kurmak gerekiyor.
Ayrıca notların hangi dizine bağlı olduğunu ifade etmek zorlaşıyor.

### Notun dokümanına `headingPath` de yazmak

Etiket sorgusunu tek adıma indirirdi: `notes.find({ userId, headingPath: rootId })`.

Elenme sebebi yazma maliyeti: dizin taşınınca hem dizinlerin `path`'i hem o alt
ağaçtaki **bütün notların** `headingPath`'i güncellenmeli. İki `updateMany` ve
not sayısı dizin sayısından çok daha fazla. Okumada bir sorgu kazanmak için
yazmada risk almaya değmez.

## Sonuçlar

**İyi yönü**

- Üç koleksiyon ve iki `JOIN` yok.
- "Not sil" tek `deleteOne`; açıklama temizliği kendiliğinden.
- Gövde + hizalanmış aralıklar tek güncellemede; tutarsız ara durum imkânsız.
- Etiket adı tek yerde; senkronizasyon problemi yok.
- Alt ağaç sorgusu tek `find`.

**Bedeli**

- `NoteRepository` büyük: not alanları + açıklama + halka + etiket işlemleri
  aynı arayüzde. ADR on iki metot öngörmüştü; **on dokuz oldu**
  ([ADR-0006](0006-outbound-port-yerlesimi.md)).
- Tek bir halkayı güncellemek için dizi içinde konum belirtmek gerekiyor
  (`arrayFilters` ya da konumsal işleç). İlişkisel modelde tek satır
  `UPDATE`'iydi.
- Yetim kayıt mümkün. ADR bunu paylaşım için yazmıştı; paylaşım olmadığı için
  bugünkü karşılığı yetim bölüm kaydı ve yetim resim dosyası.
- 16 MB sınırı teorik olarak var.

**Koda bırakılan**

- Halka güncellemesinin `arrayFilters` ile mi yoksa bütün `annotations` dizisini
  yeniden yazarak mı yapılacağı. İkincisi basit ama eşzamanlı iki düzenlemede
  birini kaybeder. Bu projede eşzamanlı düzenleme senaryosu yok (tek kullanıcı
  kendi notunu düzenliyor); yine de kod yazılırken karara bağlanacak.

  **Kod şöyle bağladı — `arrayFilters`.** `note_repository.go` halka ekleme,
  değiştirme, silme, etiket ve düzen yazma yollarının hepsinde
  `SetArrayFilters([]any{bson.M{"a.id": annotationID}})` kullanıyor. Dizinin
  tamamı hiçbir yolda yeniden yazılmıyor. Eşzamanlı düzenleme senaryosu
  olmamasına rağmen bu seçildi, çünkü bedeli yoktu: `arrayFilters` zaten tek
  `updateOne`.

- Yetim paylaşım kayıtlarının temizliği: hiç yapılmayacak mı, yoksa açılışta bir
  temizlik adımı mı. Şimdilik yapılmaması yeterli.

  **Paylaşım yazılmadığı için madde düştü.** Bugünkü karşılığı yetim bölüm ve
  yetim resim; ikisi için de temizlik adımı yazılmadı.
