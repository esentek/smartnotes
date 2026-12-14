# ADR-0012 — Kayıt sahipliği ve index kuralı

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi
- **İlgili:** [ADR-0011](0011-dokuman-sinirlari.md), [ADR-0027](0027-guvenlik-tabani.md)

## Bağlam

`user-auth` yeteneğinin spec'i şunu `MUST` olarak söylüyor:

> Kullanıcı A, kullanıcı B'nin not kimliğini tahmin ederek açmaya çalışırsa
> sistem notu göstermez.

Bu, yetkilendirmenin en sık ihlal edilen biçimidir ve adı var: **IDOR**
(insecure direct object reference — güvensiz doğrudan nesne referansı). Kod
`notes.findOne({_id: id})` yazar, kimliği URL'den alır ve kimin istediğini
sormaz. Kimlik tahmin edilebilirse ya da bir yerden sızarsa başkasının kaydı
okunur.

İlk sürümde kontroller vardı ama **uygulama katmanında**, elle: her servis
metodu kaydı okuyup `n.UserID != userID` karşılaştırması yapıyordu. Yani
koruma, her metodun o satırı yazmayı unutmamasına bağlıydı.

## Karar

**Hiçbir sorgu yalnız `_id` ile çalışmaz.** Her sorgu kullanıcı kimliğiyle
birlikte çalışır.

```
  YASAK:  notes.findOne({ _id: noteID })
  DOĞRU:  notes.findOne({ _id: noteID, userId: userID })
```

Fark önemli: ikinci biçimde başkasının kaydı **bulunamaz**, dolayısıyla
karşılaştırma yapmak gerekmez. Unutulacak bir satır yok — filtre sorgunun
kendisinde.

Yanıt da aynı olur: başkasının kaydı için `404 Bulunamadı` döner, `403
Yasak` değil. Sebep: `403` kaydın var olduğunu söyler ve bu bile bir bilgi
sızıntısıdır.

**Bu kural silme ve güncellemede de geçerlidir:**

```
  YASAK:  notes.deleteOne({ _id: noteID })
  DOĞRU:  notes.deleteOne({ _id: noteID, userId: userID })
```

**Her index `userId` ile başlar.**

Bugün kurulu olan on beş index. On ikisinin `SetName` ile verilmiş bir adı var
(sağ sütun); adsız index'in hangi sorgu için olduğu bir süre sonra anlaşılmıyor.
Ad taşımayan üçü `sessions` ve `email_verifications` üzerindeki basit
index'ler — orada zaten tek alan var.

```
  users                { email: 1 }                            unique
  sessions             { expiresAt: 1 }                        TTL
  sessions             { userId: 1 }
  email_verifications  { expiresAt: 1 }                        TTL

  topics               { userId: 1, parentId: 1 }              user_parent
  topics               { userId: 1, path: 1 }                  user_path
  topics               { userId: 1, parentId: 1, name: 1 }     unique
  notes                { userId: 1, topicId: 1 }               user_topic
  notes                { userId: 1, topicId: 1,
                         status: 1, updatedAt: -1 }            user_topic_status_updated
  notes                { userId: 1, "annotations.tags": 1 }    user_annotation_tags
  sections             { userId: 1, noteId: 1, order: 1 }      user_note_order
  sections             { userId: 1, "annotations.tags": 1 }    user_section_annotation_tags
  search               { userId: 1, kind: 1, text: "text" }    user_kind_text
  search               { userId: 1, noteId: 1, kind: 1 }       user_note_kind
  files                { userId: 1, noteId: 1 }                user_note
```

Defter koleksiyonlarının **hepsi** `userId` ile başlıyor; `search`'ün metin
index'i dahil. Bu sonuncusu ayrıca bir yaptırım: kimliği taşımayan bir arama
sorgusu o index'i kullanamadığı için veritabanı onu reddediyor
([ADR-0035](0035-arama-karsilastirmasi.md)).

`sessions { userId: 1 }` sahiplik için değil: şifre değişince ya da çıkış
yapılınca o kullanıcının **bütün** oturumlarını silmek için
([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).

Bu tesadüf değil: sorgunun ilk filtresi `userId` olduğu için index'in ilk alanı
da `userId` olmalı. Bileşik index yalnızca baştan itibaren kullanılabilir
(**prefix** kuralı); `{ topicId: 1, userId: 1 }` yazılsa `userId` ile
başlayan sorgu o index'i kullanamazdı.

Yani güvenlik kuralı ve performans kuralı aynı yere çıkıyor.

**Üç koleksiyon istisnadır** ve üçünün de sebebi aynı yere çıkıyor: bu
sorgular çalıştığında henüz bir kullanıcı kimliği **yok**.

| Koleksiyon | Neyle sorgulanıyor | Niçin istisna |
|---|---|---|
`users` | `email` ya da `_id` | kullanıcının kendisi; giriş e-postayla yapılıyor |
`sessions` | `_id` (jeton özütü) | jetondan kullanıcıya gidiliyor, tersi değil |
`email_verifications` | `_id` = e-posta + amaç | kod istendiğinde kullanıcı henüz giriş yapmamış (ADR-0030) |

**Paylaşılan not ikinci yoldur ve ayrıca yazılır.** Alıcı, sahibi olmadığı bir
notu okuyabiliyor. Bu tek istisna ve şöyle işliyor:

```
  1. note_shares.findOne({ noteId, recipientId: userID })
     paylaşım yoksa -> 404
  2. notes.findOne({ _id: noteId })
     paylaşım var olduğu için sahipsiz okuma MEŞRU
  3. yanıt SALT OKUNUR işaretlenir
```

Yani sahipsiz okuma yalnızca paylaşım kaydı doğrulandıktan sonra yapılır ve
sonuç her zaman salt okunur döner. Alıcının yapabildiği tek yazma işlemi
`note_shares` kaydındaki kendi statüsünü değiştirmektir.

> **Yazılmadı, ve bu iyi haber.** Paylaşım sürüm 1'e girmedi
> ([ADR-0011](0011-dokuman-sinirlari.md)). Sonucu: bu ADR'nin kuralının
> **hiç istisnası yok** — defter koleksiyonlarındaki her sorgu, istisnasız,
> `userId` ile birlikte çalışıyor. Paylaşım yazıldığı gün bu bölüm yeniden
> okunacak.

**Sahiplik kontrolü `application/` katmanındadır**, `domain/`'de değil: depoya
sormak gerekiyor, saf hesap değil ([ADR-0009](0009-domain-modeli.md)).

**Dizin sahipliği de kontrol edilir.** Not oluştururken ya da taşırken hedef
dizinin aynı kullanıcıya ait olduğu doğrulanır — yoksa kullanıcı kendi notunu
başkasının dizinine bağlayabilir.

## Neden diğerleri değil

### Kaydı oku, sonra sahibini karşılaştır

İlk sürümün yaptığı: `n, _ := repo.ByID(id); if n.UserID != userID { ... }`.

İki sorunu var. Birincisi unutulabilir ve unutulduğunda hiçbir şey hata vermez —
kod çalışır, yalnızca yanlış kişiye veri döner. İkincisi kayıt bir an için
okunmuş olur; log'a ya da hata mesajına sızabilir.

### Middleware'de genel yetki kontrolü

Jetonu doğrulayıp "bu kullanıcı giriş yapmış" demek. İlk sürümde bu var.

Yetersiz, çünkü soru "giriş yapmış mı" değil, "bu **kaydın** sahibi mi".
Middleware kaydı bilmiyor.

### MongoDB görünümü (view) ya da kullanıcı başına veritabanı

Her hesaba ayrı veritabanı açmak. Yalıtım en güçlü hâliyle.

Elenme sebebi: hesap sayısı kadar veritabanı, index ve bağlantı yönetimi.
Paylaşım özelliği de iki veritabanı arasında sorgu gerektirir ve MongoDB bunu
tek sorguda yapamaz.

### Satır düzeyi güvenlik (row-level security)

PostgreSQL'de bu var ve kuralı veritabanına taşıyabilirdi. MongoDB'de karşılığı
yok.

## Sonuçlar

**İyi yönü**

- Koruma sorgunun kendisinde; unutulacak bir `if` satırı yok.
- Başkasının kaydı **bulunamıyor**, dolayısıyla varlığı bile sızmıyor.
- Index tasarımı güvenlik kuralını takip ediyor; iki kural çatışmıyor.
- Yetkisiz okuma testi yazmak kolay: iki kullanıcı kur, birinin kimliğiyle
  diğerinin kaydını iste, `404` bekle.

**Bedeli**

- Her depo metodu `userID` parametresi taşıyor; imzalar uzuyor.
- Paylaşılan notun okuma yolu ayrı yazılacak ve o yol bu kuralın istisnası
  olacak — istisnanın doğru yazıldığının testle kanıtlanması gerekecek.
  (Paylaşım yazılmadığı için bu bedel henüz ödenmedi.)
- `404` dönmek hata ayıklamayı zorlaştırabiliyor: gerçekten yok mu, yoksa
  başkasının mı? Log'da ayrım yapılır, istemciye yapılmaz.

**Koda bırakılan**

- Sahiplik filtresinin her handler'da elle mi yazılacağı, yoksa depo arayüzünün
  her metodunun `userID` almasıyla mı zorlanacağı. İkincisi tercih ediliyor:
  parametre zorunlu olursa unutulamaz. Kod yazılırken kesinleşecek
  ([ADR-0008](0008-use-case-yerlesimi.md)).

  **Kod şöyle bağladı — parametre zorunlu.** `NoteRepository`'nin on dokuz
  metodundan on sekizi imzasında `userID` taşıyor:

  ```go
  FindByID(ctx context.Context, userID, id string) (domain.Note, error)
  Delete(ctx context.Context, userID, id string) error
  AddTag(ctx context.Context, userID, noteID, annotationID, tag string) error
  ```

  Tek istisna `Create(ctx, n domain.Note)`: kimlik ayrı parametre değil, yazılan
  değerin `UserID` alanının içinde. Orada da unutulamıyor, çünkü alan
  doldurulmazsa kayıt boş kimlikle yazılır ve hiçbir okuma sorgusu onu
  bulamaz.

  Kimliğin context'ten okunması ise ortak yardımcıya çıktı
  (`application.UserIDFrom`) — ayrıntısı [ADR-0008](0008-use-case-yerlesimi.md)
  içinde.
