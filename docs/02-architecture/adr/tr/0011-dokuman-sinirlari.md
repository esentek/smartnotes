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

```
users
  { _id, email, passwordHash }

sessions
  { _id: <jeton>, userId, expiresAt }

headings
  { _id, userId, parentId, name,
    path: [ata1, ata2, ...] }          <-- materialized path

notes
  { _id, userId, headingId, title, sourceUrl, body, status,
    annotations: [                                     <-- GÖMÜLÜ
      { id, start, length, selectedText,
        tags: ["Aggregate", "CQRS"],                   <-- GÖMÜLÜ
        turns: [                                       <-- GÖMÜLÜ
          { id, seq, kind, schemaId, payload }
        ]
      }
    ] }

note_shares
  { _id, noteId, ownerId, recipientId, recipientEmail, recipientStatus }
```

**Üç tablo tamamen kayboluyor:** `annotations`, `annotation_tags`, `tags`.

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

```
  headings.find({ userId, path: <dizinId> })      -> alt ağacın kimlikleri
  notes.aggregate([
    { $match:  { userId, headingId: { $in: kimlikler } } },
    { $unwind: "$annotations" },
    { $unwind: "$annotations.tags" },
    { $group:  { _id: "$annotations.tags" } }
  ])
```

İki sorgu, sıfır döngü. İlk sürümdeki özyinelemeli Go döngüsünün yerine.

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

### Tek transaction ihtiyacı ve çözümü

"Notu sil" işlemi iki koleksiyona dokunuyor: `notes` ve `note_shares`.
Transaction olmadığı için ikinci silme başarısız olursa **yetim paylaşım** kaydı
kalır.

Çözüm: paylaşım okunurken notun var olduğu doğrulanır. Yetim kayıt sonucu
etkilemez, yalnızca yer kaplar. Silme sırası da önemli: önce paylaşımlar, sonra
not — tersi olursa not silinmiş ama paylaşım görünür kalır.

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
  aynı arayüzde, yaklaşık on iki metot
  ([ADR-0006](0006-outbound-port-yerlesimi.md)).
- Tek bir halkayı güncellemek için dizi içinde konum belirtmek gerekiyor
  (`arrayFilters` ya da konumsal işleç). İlişkisel modelde tek satır
  `UPDATE`'iydi.
- Yetim paylaşım kaydı mümkün; okurken filtrelenmesi gerekiyor.
- 16 MB sınırı teorik olarak var.

**Koda bırakılan**

- Halka güncellemesinin `arrayFilters` ile mi yoksa bütün `annotations` dizisini
  yeniden yazarak mı yapılacağı. İkincisi basit ama eşzamanlı iki düzenlemede
  birini kaybeder. Bu projede eşzamanlı düzenleme senaryosu yok (tek kullanıcı
  kendi notunu düzenliyor); yine de kod yazılırken karara bağlanacak.
- Yetim paylaşım kayıtlarının temizliği: hiç yapılmayacak mı, yoksa açılışta bir
  temizlik adımı mı. Şimdilik yapılmaması yeterli.
