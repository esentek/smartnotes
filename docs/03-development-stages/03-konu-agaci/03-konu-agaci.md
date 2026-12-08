# 03 — Konu ağacı

- **Change:** `03-topic-tree`
- **Tarih:** 2026-12-08
- **Spec:** `openspec/specs/topic-tree/spec.md` — 23 gereksinim, 60 senaryo

## Ne istendi

Kullanıcı okuma notlarını konulara göre düzenliyor. Konular iç içe: "Yazılım"
altında "Mimari", onun altında "DDD". Bu aşamada ağacın kendisi yazıldı —
notun kendisi sonraki fazda.

Beş iş:

1. Konu başlığı açma, yeniden adlandırma, taşıma, silme
2. Bir başlık seçilince alt ağacının birlikte okunması
3. Dört sabit okuma statüsü
4. Dolu bir başlığın silinememesi
5. Bunların hepsinin tarayıcıda çalışması

## Ağaç veritabanında nasıl duruyor

Her kayıt **ata zincirini** taşıyor; kendi kimliğini taşımıyor.

```
Yazilim          _id: A   parentId: ""    path: []
  Mimari         _id: B   parentId: A     path: [A]
    DDD          _id: C   parentId: B     path: [A, B]
```

Bunun iki sonucu var:

**Alt ağaç tek sorgu.** "Yazılım'ın altındaki her şey" = `path` içinde A
geçen kayıtlar. Derinlik kaç olursa olsun tek gidiş.

**Seviye hesapsız.** `len(path) + 1`. Kök 1. seviye, sınır 20.

**Taşıma tek komut.** Taşınan başlığın `parentId` ve `path` alanı, torunların
`path` alanı — hepsi tek bir `updateMany` içinde, aggregation pipeline ile.
Torunun yeni zinciri şöyle kuruluyor: `[yeni üstün zinciri] + [taşınan] +
[taşınandan sonraki eski kuyruk]`.

Taşımanın derinlik kontrolü **taşınan başlığa değil en derin torununa**
bakıyor: `len(yeniÜst.path) + 2 + altAğaçYüksekliği <= 20`. Yoksa yirmi
seviyelik bir dal, on dokuzuncu seviyenin altına taşınabilirdi.

## Ad tekilliği neden veritabanında

Aynı ad farklı üstler altında serbest, aynı üst altında değil. İki tuzak var:

**Oku-sonra-yaz çalışmaz.** İki eşzamanlı istek kontrolü ikisi de geçer ve
ikisi de yazar. Bu yüzden tekillik **unique index** ile zorlanıyor, kodla
değil.

**Go Türkçe bilmiyor.** `strings.ToLower("MİMARİ")` → `mi̇mari̇`; bu hiçbir
zaman `mimari` ile eşleşmez. Büyük-küçük harf eşlemesi veritabanına
bırakıldı: index `locale: "tr"`, `strength: 2`. Strength 2 büyük-küçük harfe
duyarsız ama **aksana duyarlı**: `Mimari` ≡ `MİMARİ`, `Mimari` ≠ `Mîmarî`.

## Ne yapıldı

### Domain (`modules/notes/internal/domain/`)

| Dosya | İçinde |
|---|---|
`topic.go` | Ad doğrulama (karakter sayımı, 100 sınırı), seviye, döngü kontrolü, alt ağaç yüksekliği |
`reading_status.go` | Dört sabit statü; liste her çağrıda kopya dönüyor |

Döngü kontrolü ata zinciri üzerinden: üst bağlarını adım adım yürümek yerine
tek alan okunuyor.

### Application (`modules/notes/internal/application/`)

Dört command (`create`, `rename`, `move`, `delete`), üç query (`list`,
`subtree`, `reading-statuses`). Port'ların **sekiz metodunun sekizi de**
kullanıcı kimliği alıyor (ADR-0012).

`note_counter.go` ayrı bir port: silme kuralı `notes` koleksiyonunu okuyor ve
o koleksiyon bu fazda yok. Olmayan koleksiyon `0` dönüyor, hata vermiyor.

### Infrastructure

Mongo deposu ve üç index: `user_parent`, `user_path`,
`user_parent_name_unique` (tr collation, strength 2).

### API (`modules/notes/internal/api/server.go`)

```
GET    /api/v1/topics                200
POST   /api/v1/topics                201
GET    /api/v1/topics/:id/subtree    200
PATCH  /api/v1/topics/:id/name       200
PATCH  /api/v1/topics/:id/parent     200
DELETE /api/v1/topics/:id            204
GET    /api/v1/reading-statuses      200
```

Yeniden adlandırma ve taşıma **ayrı uçlar**: tek bir PATCH iki farklı kuralı
(ad tekilliği / derinlik ve döngü) aynı yere yığardı.

### İstemci (`smartnots/frontend/src/topics/`)

Sunucu **düz liste** gönderiyor, ağacı istemci kuruyor (`tree.js`). İç içe
JSON gönderilseydi aynı veri iki biçimde dolaşırdı.

| Dosya | İçinde |
|---|---|
`tree.js` | Ağaç kurma, görünür satırlar, seçici satırları, yol, torun kimlikleri |
`TopicTree.jsx` | Ağaç görünümü, satır menüleri |
`TopicsPanel.jsx` | Pencere yönetimi |
`AddTopicDialog` · `RenameTopicDialog` · `MoveTopicDialog` · `DeleteTopicDialog` | Dört işlem |
`AddNoteDialog.jsx` | Not fazı gelene kadar kapalı durum |
`ParentPicker.jsx` | Üst başlık seçici (ağaç biçiminde) |

## Arayüz kullanılırken değişen beş şey

Kod yazıldıktan sonra tarayıcıda denendi ve beş şey değişti. Hepsi önce
spec'e yazıldı, sonra kodlandı.

**1. Satır düğmeleri yer yiyordu.** Kenar çubuğu 240px, girinti her seviyede
birikiyor, `+` ve `⋯` her satırda 48px alıyordu. Düğmeler akıştan çıkarıldı:
sağ kenarda, adın üstünde duruyorlar; imleç satıra gelince, klavye odağı
girince, satır seçiliyken ve dokunmatik cihazda görünüyorlar.

**2. Ekleme bağlamsızdı.** Satırdaki `+` üst başlığı önceden doldurup yine de
seçici gösteriyordu — kullanıcı zaten bildiği şeyi onaylıyordu. Artık
satırdan gelen ekleme üst başlığı **sormuyor**, yazıyor.

**3. Seçicide yol ayraçla yazılıydı.** "Yazılım / Mimari / DDD" biçimi her
satırda ataları tekrar ediyordu. Girintili ağaca çevrildi.

**4. Silme tarayıcının gri kutusunu kullanıyordu** ve red ağacın altında
çıplak kırmızı yazı olarak beliriyordu. Artık onay da red de aynı uygulama içi
pencerede; reddin ardından silme düğmesi kalkıyor.

**5. Statüler alt başlıklarla aynı seviyedeydi.** Her başlığın altına sanal
bir **Notlar** düğümü eklendi; dört statü onun altında. Başlığın kendi
içeriği bir dalda, alt konular ayrı dalda.

## Terim değişti: dizin → konu başlığı

Kullanıcı "dizin" kelimesine takıldı — işletim sistemi çağrışımı yapıyor,
oysa yapılan iş dosya sistemi değil.

Belgeler bunu zaten biliyormuş: sözlükteki tanım "dizin | `Heading` | **konu
ağacındaki düğüm**" diyordu, kod yorumları "kullanıcı kendi **konularını**
görüyor" diyordu. Üç ad, tek şey.

Tek ada indirildi: **konu başlığı** / **`Topic`**. Bileşik hâllerde kısa
biçim: üst başlık, alt başlık, konu ağacı. Gerekçe ve eski adların eşlemesi
[ADR-0031](../../02-architecture/adr/tr/0031-konu-basligi-terimi.md)'de.

Kapsam: 31 Go dosyası, 16 istemci dosyası, uçlar, hata kodları, Mongo
koleksiyonu, spec yeteneği ve change adı. Eski ADR'lere dokunulmadı.

## Testlerin gerçekten koruduğu kanıtlandı

Yedi yerde kod bilerek bozuldu ve doğru testin kırmızıya düştüğü görüldü:

| Bozulan | Düşen test |
|---|---|
Karakter sayımı → bayt sayımı | Türkçe ad sınırı |
Ata zinciri taraması kaldırıldı | Döngü (çocuk + torun) |
Collation `strength: 2` → `3` | `MİMARİ` / `ISLAK` çiftleri |
Taşıma zincirinden taşınanın kimliği çıkarıldı | Taşıma + alt ağaç |
İstemcideki `exclude` kümesi | İki taşıma hedefi testi |
Koruma rotalardan sonraya alındı | `auth.session_expired` ayrımı |
Reddin ardından silme düğmesi bırakıldı | "Sil düğmesi kalkar" |

Son satır önemli: koruma sırası testi 02-identity'de gerçek bir hatayı
yakalamıştı; aynı tuzağa düşülmediği burada da doğrulandı.

## Testler

| Yer | Sayı |
|---|---|
`domain` | 26 |
`application` | 12 |
`application/command` | 40 |
`application/query` | 15 |
`api` | 13 |
`infrastructure` (gerçek Mongo) | 42 |
İstemci | 170 |

## Bir güvenlik kuralı daraltıldı

Kenar çubuğu genişliğini saklamak, istemci güvenlik taramasındaki
`localStorage` yasağını kırdı. ADR-0027 kural 30 şunu diyor: "**Jeton**
`localStorage`'a yazılmaz." Yani kural jetonu yasaklıyor, deponun kendisini
değil; test ADR'den katıydı.

Kural ADR'nin söylediği yere çekildi ve daraltılarak yapıldı: izinli dosya
tek tek yazılıyor (dizin ya da desenle değil) ve ikinci bir test o dosyanın
ne sakladığını sınırlıyor — jeton, oturum, şifre, e-posta kelimeleri geçemez,
tek anahtar kullanabilir. ADR değişmedi; test ADR'ye uyduruldu.

## Sırada ne var

Not: `notes` koleksiyonu, not oluşturma, okuma statüsünün nota bağlanması.
Bu fazda hazırlanan iki şey onu bekliyor: `note_counter` port'u ve kapalı
duran `AddNoteDialog`.

Eski spec'te karşılığı yazılmamış bir garanti vardı — "bir başlığın altında
aynı anda alt başlık ve not bulunabilir". Not bu fazda olmadığı için spec'e
yazılamadı; `reading-notes` fazının onu kapsaması gerekiyor.
