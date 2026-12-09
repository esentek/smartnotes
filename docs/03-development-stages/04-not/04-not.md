# 04 — Not

- **Change:** `04-reading-notes`
- **Tarih:** 2026-12-08
- **Spec:** `openspec/specs/reading-notes/spec.md` — 15 gereksinim, 46 senaryo

## Ne istendi

Konu ağacı bitmişti ama ağaçta hiçbir şey asılı değildi: kullanıcı başlık
açabiliyor, taşıyabiliyor, siliyordu — not ekleyemiyordu. "Not Ekle" menüde
duruyor ve seçilince "henüz hazır değil" diyordu.

Bu aşama o kapıyı açtı. Notun kendisi geldi: ad, kaynak linki, gövde, okuma
statüsü, taşıma ve yaşam döngüsü.

## Notun hayatı

```
  Baslik / Not ekle  ->  Not Ekle penceresi
                           ad + kaynak linki + konu basligi
                                    |
                                    v
                         not acilir: Okunacaklar, govde BOS
                                    |
                                    v
                    not sayfasi: makale yapistirilir
                                    |
                    +---------------+---------------+
                    v               v               v
              statu degisir     tasinir           silinir
              (dort sabit)    (statu AYNI)    (onay istenir)
```

## Beş karar

**1. Not ayrı koleksiyon, başlığın içine gömülü değil.** Gömülseydi: yüz
notluk bir başlık gövdeleriyle birlikte Mongo'nun 16 MB belge sınırına
dayanırdı, ağaç her çizildiğinde bütün gövdeler ağdan gelirdi ve nota tek
başına erişmek — paylaşım fazının isteyeceği şey — belgeyi taramak olurdu.

**2. Sayı hesaplanıyor, saklanmıyor.** Ağaçtaki her statü satırı yanında not
sayısı gösteriyor. Sayaç başlık belgesinde tutulsaydı her ekleme, silme,
taşıma ve statü değişikliğinde güncellenmesi gerekirdi; sayaç gerçekten
kayarsa kullanıcı yanlış sayı görür ve düzeltecek yol olmazdı.

Sayılar **tek aggregation** ile geliyor: `userId` ile süzülüyor,
`topicId + status` ile gruplanıyor. Başlık başına sorgu yapılsaydı yirmi
başlıklı bir ağaçta seksen sorgu olurdu.

**3. Sıra `updatedAt` ile, okuma onu tazelemiyor.** Liste "en son dokunulan
üstte". Okuma da sırayı oynatsaydı kullanıcı baktığı notu bir daha
bulamazdı. Index'in son alanı azalan (`updatedAt: -1`), böylece sıralama
bellekte değil index'ten geliyor.

**4. Kaynak linki beyaz listeyle sınırlı.** Yalnız `http://` ve `https://`.
Sebep somut: başka şema taşıyan bir adres not sayfasında tıklanabilir
bağlantı olarak çizilirse, o nota bakan kişinin tarayıcısında kod
çalışabilir. Paylaşım yeteneği geldiğinde bu **başkasının** tarayıcısı
demek.

Kontrol `net/url` ile değil dizge üzerinden: `modules/` ağacında `net/url`
ve `net/http` yasak ve bu yasak testle zorlanıyor (ADR-0020).

**5. Ad tekilliği YOK.** Konu başlığında aynı üst altında aynı ad yasaktı;
notta serbest. Başlık bir gezinme aracı, not bir içerik — iki ayrı makalenin
adı aynı olabilir ve kullanıcıyı ad uydurmaya zorlamak işine engel olur.

## Ne yapıldı

### Domain (`modules/notes/internal/domain/note.go`)

`ValidateTitle` (200 karakter), `ValidateBody` (100.000 karakter),
`ValidateSourceURL` (şema beyaz listesi), `ValidateStatus`.

Sayım karakter üzerinden, bayt üzerinden değil: Türkçe harfler UTF-8'de iki
bayt tutuyor ve bayt sayımı sınırı Türkçe metinler için sessizce yarıya
indirirdi.

Ad kırpılıyor, **gövde kırpılmıyor**: adın başındaki boşluk kazadır,
gövdedeki girinti metnin parçası olabilir.

### Application

Altı command (`create`, `rename`, `updateBody`, `setStatus`, `move`,
`delete`), üç query (`list`, `get`, `count`). Port'un dokuz metodunun dokuzu
da kullanıcı kimliği alıyor (ADR-0012).

Not açma ve taşıma **iki depo** alıyor: notu yazmak için not deposu, hedef
başlığın varlığını ve sahipliğini doğrulamak için başlık deposu.

### Infrastructure

`notes` koleksiyonu ve iki index:

| Index | Ne için |
|---|---|
`user_topic_status_updated` | Liste süzgeci + sıralama (son alan azalan) |
`user_topic` | Başlık silme koşulu: "altında not var mı" |

`updatedAt` yalnız içerik değişince tazeleniyor; okuma yolu ona hiç
dokunmuyor.

### Uçlar

```
POST   /api/v1/notes                 201
GET    /api/v1/notes/counts          200   <- /notes/:id'den ONCE kayitli
GET    /api/v1/notes/:id             200
PATCH  /api/v1/notes/:id/title       200
PATCH  /api/v1/notes/:id/body        200
PATCH  /api/v1/notes/:id/status      200
PATCH  /api/v1/notes/:id/topic       200
DELETE /api/v1/notes/:id             204
GET    /api/v1/topics/:id/notes      200   ?status=...
```

Rota sırası önemli: `/notes/counts` daha sonra kaydedilseydi "counts" bir
not kimliği sanılır ve sayı ucu hiç çalışmazdı. Bunun ayrı bir testi var.

Ad, gövde, statü ve başlık **ayrı uçlar**. Tek bir `PATCH /notes/:id` dördünü
de yapabilirdi ama handler her istekte hangi alanın geldiğine bakıp karar
verirdi ve dört ayrı kural kümesi tek yere girerdi (ADR-0022).

### İstemci (`src/notes/`)

| Dosya | İçinde |
|---|---|
`counts.js` | Sayı listesini "başlık + statü → sayı" haritasına çeviren saf fonksiyon |
`AddNoteDialog.jsx` | Ad, kaynak linki, başlık; gövde SORMUYOR |
`NoteList.jsx` | Orta kolonda liste |
`NotePage.jsx` | Not sayfası + yeniden adlandır / taşı / sil pencereleri |
`limits.js` | Gövde sayacının üst sınırı |

Ağaçtaki statü satırları artık sayı gösteriyor ve tıklanabilir; "Boş" yazısı
kalktı.

## Desk.jsx'ten ne silindi

`Desk.jsx` 822 satırdan 300 satıra indi. Silinenler ilk sürümden kalmıştı ve
hepsi **var olmayan uçları çağırıyordu**:

| Silinen | Hangi faza ait |
|---|---|
Eski `NotePage` | bu faz yeniden yazdı |
`AnnotatedBody`, `Thread`, `TurnView`, `AddExplain` | `inline-annotations` |
`TagColumn`, `TagPage` | `tag-index` |
"Bana paylaşılanlar" bölümü | `note-sharing` |

Hepsi git geçmişinde duruyor. O fazlar geldiğinde sıfırdan yazılacak —
düzeltmek, çağırdıkları uçların hiçbiri olmadığı için düzeltmek değil
yeniden yazmak olurdu zaten.

Sağdaki etiket sütunu kalktığı için üst çubuktaki "Etiket" düğmesi ve mobil
etiket çekmecesi de gitti.

## Bir güvenlik kuralı kendi yorumumu yakaladı

`NotePage.jsx`'e gövdenin düz metin olduğunu anlatan bir yorum yazdım ve
içinde yasaklı API'nin adı geçiyordu. İstemci güvenlik taraması kaynak
ağacında o adı arıyor ve **yorumu da yakaladı**.

Kuralı gevşetmedim: yorumu, yasaklı adı hiç yazmayacak biçimde yeniden
yazdım. Tarama kaba olmaya devam ediyor ve kaba olması iyi — bu dosyada
gerçekten o API kullanılsaydı aynı şekilde yakalardı.

## Testler

| Yer | Sayı |
|---|---|
`domain` (not) | 20 |
`application/command` (not) | 17 |
`application/query` (not) | 14 |
`api` (not uçları) | 8 |
`infrastructure` (gerçek Mongo) | 11 |
İstemci | 198 (175 → 198) |

Üç test özellikle bir tuzağı bekliyor:

- **`TestCountsRouteIsNotSwallowedByTheIDRoute`** — rota sırası bozulursa
  sayı ucu 404 döner ve ağaçtaki bütün sayılar sıfırlanır.
- **`TestMoveKeepsStatusInTheDatabase`** — depo metodu yalnız `topicId`'ye
  dokunuyor; `status` da güncellenseydi bu test kırılır.
- **`TestReadingDoesNotTouchUpdatedAt`** — okuma sırayı bozsaydı kullanıcı
  baktığı notu bir daha bulamazdı.

## Devralınan borç kapandı

Eski spec'te yazılı olup 03'e sığmayan bir garanti vardı: *"bir konu
başlığının altında aynı anda alt başlık ve not bulunabilir."* Not olmadığı
için o faza yazılamamıştı. Bu fazın spec'inde gereksinim olarak duruyor ve
iki senaryoyla sınanıyor.

Ayrıca **dolu başlık silme kuralı ilk kez gerçek veriyle çalıştı.** Kural
03'te yazılmış ve testlenmişti ama hep `0` dönen boş bir koleksiyona
bakıyordu; artık gerçek not kaydıyla sınanıyor.

## Sırada ne var

`inline-annotations`: gövdedeki bir seçime bağlanan açıklama ipliği. Akışın
kalbi orası ve tasarımı `docs/01-project-design/01-kullanici-akislari`
bölüm 5'te yazılı.

O faz için `referans/eski-backend/` altında hazır malzeme duruyor: `Realign`
(gövde düzenlenince açıklama aralıklarının kaydırılması, zor kısmı
çözülmüş), skill formu ayrıştırıcısı ve spec senaryolarının adını taşıyan
21 test. Bu klasör sürüm kontrolünde değil.
