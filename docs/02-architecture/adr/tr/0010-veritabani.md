# ADR-0010 — Veritabanı: MongoDB

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0011](0011-dokuman-sinirlari.md), [ADR-0012](0012-kayit-sahipligi.md), [ADR-0016](0016-yasam-dongusu.md)

## Bağlam

İlk sürüm PostgreSQL kullandı: yedi tablo, biri kendine referans veren
(`headings.parent_id`), biri çoka-çok bağ tablosu (`annotation_tags`).

İki sorun vardı. Birincisi şema yönetimi: tablolar `postgres.Open()`
fonksiyonunun içindeki tek bir `CREATE TABLE IF NOT EXISTS` bloğuna gömülüydü.
Bir kolon eklemek gerektiğinde mevcut veritabanında hiçbir şey olmuyordu —
`IF NOT EXISTS` tabloyu zaten var sayıyor. Migration aracı yoktu.

İkincisi iç içe ağaç sorguları: bir dizinin alt ağacındaki bütün etiketleri
toplamak için Go tarafında özyinelemeli döngü yazılmıştı
(`headingSubtreeIDs`).

Kullanıcı bu sürümde farklı bir veritabanı türü denemek istedi.

## Karar

**MongoDB**, resmi Go sürücüsüyle (`go.mongodb.org/mongo-driver`).

**Sekiz koleksiyon.** ADR beş tane öngörmüştü; paylaşım yazılmadı (sürüm 1'de
yok), dizin terimi `topic` oldu ([ADR-0031](0031-konu-basligi-terimi.md)) ve
dört koleksiyon sonradan eklendi:

```
  users                hesap
  sessions             yenileme jetonu ailesi — TTL ile söner (ADR-0029)
  email_verifications  e-posta doğrulama ve şifre sıfırlama kodu (ADR-0030)
  topics               dizin ağacı — materialized path
  notes                not + GÖMÜLÜ açıklama, halka, etiket
  sections             notun bölümleri + GÖMÜLÜ açıklamaları (ADR-0036)
  search               arama satırları — not ve bölüm gövdelerinden türetilmiş
  files                resim üstverisi; baytlar diskte (ADR-0033)
```

Doküman sınırları ve neyin neyin içine gömüldüğü
[ADR-0011](0011-dokuman-sinirlari.md) içinde.

`search` ve `files` birer **türetilmiş** koleksiyon: kaynağı başka bir
koleksiyonda duran veriyi sorgulanabilir biçimde tutuyorlar. `search` açılışta
baştan üretilebiliyor (`main.go` içindeki yeniden üretme adımı); `files` ise
diskteki baytların defteridir.

**ODM (object-document mapper) kullanılmaz.** Sürücü doğrudan kullanılır.
Dönüştürme `infrastructure/` içinde elle yazılır: domain tipi ↔ BSON dokümanı.

**Şema yoktur, index vardır.** PostgreSQL'deki migration'ın karşılığı index
kurulumudur. Açılışta `EnsureIndexes()` çalışır ve başarısız olursa uygulama
açılmaz ([ADR-0016](0016-yasam-dongusu.md)).

**Çoklu doküman transaction'ı kullanılmaz.** MongoDB'de bu özellik replica set
gerektiriyor; tek konteyner kurulumda çalışmıyor. Doküman sınırları buna gerek
kalmayacak şekilde seçildi ([ADR-0011](0011-dokuman-sinirlari.md)).

**Kimlik kodda üretilir.** `_id` alanı MongoDB'nin `ObjectID`'si değil, kodun
ürettiği rastgele onaltılık dizgedir. Sebep: domain tipi veritabanı tipine
bağlanmasın ([ADR-0005](0005-katmanlar.md)) ve kayıt veritabanına yazılmadan
önce kimliği olsun.

> **Kod bu maddeyi kısmen izledi.** `_id` gerçekte MongoDB'nin `ObjectID`'si
> (`bson.ObjectID`) ve üst düzey kayıtlarda onu **Mongo üretiyor**: depo
> ekledikten sonra `res.InsertedID.(bson.ObjectID)` ile geri okuyor. Gömülü
> kayıtlarda (açıklama, halka, resim) kimliği kod üretiyor ama yine
> `bson.NewObjectID().Hex()` ile.
>
> Maddenin **amacı** yine de tutuldu: `domain/` hiçbir yerde `bson.ObjectID`
> görmüyor, yalnız onaltılık `string` görüyor; dönüştürme `infrastructure/`
> içinde kalıyor. Tutulmayan kısım "kayıt yazılmadan önce kimliği olsun" —
> üst düzey kayıtların kimliği `Create` dönene kadar yok.
>
> Değişimin bedeli şurada görünüyor: kimlik biçimi artık 24 karakter onaltılık
> olmak **zorunda** ve bu kural domain'e sızdı — `ValidAnnotationID` ve
> `file.go` içindeki ad kontrolü onu adıyla doğruluyor.

## Neden diğerleri değil

### PostgreSQL'de kalmak

İlk sürümün kullandığı, projeye uyuyor, ilişkisel model veriye oturuyor.

Elenme sebebi büyük ölçüde öğrenme tercihi: kullanıcı bu projede farklı bir
veritabanı türü denemek istedi ve bu gerekçe yeterli — proje bir ürün olduğu
kadar bir alıştırma.

Teknik olarak da iki kazanç var. Birincisi: `annotations`, `annotation_tags` ve
`tags` tabloları gömme sayesinde tamamen kayboluyor
([ADR-0011](0011-dokuman-sinirlari.md)). İkincisi: alt ağaç sorgusu `path` dizisi
ve tek `aggregate` boru hattıyla çözülüyor, Go tarafındaki özyinelemeli döngü
kalkıyor.

PostgreSQL'de bunların karşılığı vardı (`jsonb`, `WITH RECURSIVE`) ama ikisi de
bu veriye MongoDB'nin doğal yolu kadar oturmuyor.

### SQLite

Tek dosya, sunucu yok, yedekleme kopyalamak kadar kolay. Tek kullanıcılı bir
uygulama için çok uygun.

Elenme sebebi: hesap sistemi var ve birden fazla hesap destekleniyor. Ayrıca
Docker ile çalışan bir arka uçta tek dosyalı veritabanı kalıcı birim (volume)
yönetimini zorlaştırıyor. Yine de en güçlü alternatif buydu.

### Gömülü anahtar-değer deposu (BoltDB, Badger)

Süreç içinde çalışır, bağımlılık yok.

Elenme sebebi: sorgu yok. "Bu dizinin alt ağacındaki etiketleri topla" için
bütün kayıtları okuyup Go'da filtrelemek gerekiyor. İlk sürümün bellek
deposunun yaptığı buydu ve ölçeklenmiyor.

### İki veritabanı (yazma PostgreSQL, okuma MongoDB)

Tam CQRS'in veri tarafı.

Elenme sebebi: [ADR-0002](0002-mimari-yaklasim.md) tam CQRS'i eledi. İki
veritabanı, senkronizasyon ve iki kurulum demek; bu ölçekte karşılığı yok.

### ODM kullanmak (`mgm` gibi)

Dönüştürme kodunu azaltıyor, etiketlerle eşleme yapıyor.

Elenme sebebi: domain tipinin BSON etiketleri taşıması gerekiyor, yani veritabanı
kaygısı `domain/`'e giriyor ve [ADR-0005](0005-katmanlar.md) kırılıyor. Elle
dönüştürme fazladan kod ama sınırı koruyor.

## Sonuçlar

**İyi yönü**

- Üç tablo (`annotations`, `annotation_tags`, `tags`) ve aralarındaki `JOIN`'ler
  kayboluyor.
- Alt ağaç sorgusu tek boru hattı; Go'daki özyinelemeli döngü kalkıyor.
- Oturum sönmesi TTL index ile veritabanının işi oluyor; temizlik işi yazmak
  gerekmiyor ([ADR-0013](0013-kimlik-dogrulama-ve-oturum.md)).
- Açıklama ve halka yapısı iç içe; ilişkisel modelde üç tabloya bölünen şey tek
  dokümanda duruyor.

**Bedeli**

- **Şema garantisi yok.** Yanlış alan adı veritabanı tarafından reddedilmiyor.
  Doğrulama tamamen `domain/`'in sorumluluğu
  ([ADR-0009](0009-domain-modeli.md)) ve testlerin kapsaması gerekiyor.
- **Çoklu doküman transaction'ı yok.** ADR bunu paylaşım için öngörmüştü;
  paylaşım yazılmadığı için eksiklik başka yerde çıktı. Notu silmek bugün
  **üç** koleksiyona dokunuyor ve sırası şu:

  ```
  delete_note_handler.go
    notes.Delete(...)            -> notes koleksiyonundan kayıt
                                 -> search.DeleteByNote: notun BÜTÜN arama
                                    satırları (bölümlerinkiler dahil, çünkü
                                    filtre yalnız userId + noteId)
    sections.DeleteByNote(...)   -> sections koleksiyonundaki bölümler
  ```

  Araya hata girerse not gitmiş, bölümleri kalmış olabiliyor. Bölümler
  kendi başına erişilemediği için (her uç not kimliğinden geçiyor) bu
  kullanıcıya görünmüyor; yalnız yer tutuyor.

  **`files` bu listede yok ve olması gerekirdi:** notun resimleri
  silinmiyor — ne `files` koleksiyonundaki satır ne de diskteki bayt.
  `FileRepository` arayüzünde hiç silme metodu yok. Bilinen açık bir
  eksiklik.
- **16 MB doküman sınırı.** Not gövdesi + bütün açıklamaları tek dokümanda.
  Kabul edilmiş sınır; gerekçe [ADR-0011](0011-dokuman-sinirlari.md).
- Elle dönüştürme kodu: her depo metodunda domain ↔ BSON çevirisi.
- İlişkisel bütünlük yok: `notes.topicId` var olmayan bir dizini gösterebilir.
  Kontrol uygulamanın işi — `move_note_handler.go` hedef dizini yazmadan önce
  `topics.FindByID` ile okuyor.

**Koda bırakılan**

- Dönüştürmenin nerede duracağı: her depo metodunun içinde mi, yoksa
  `infrastructure/` içinde ayrı bir `document.go` dosyasında mı. İkincisi tekrarı
  azaltıyor; kod yazılırken karara bağlanacak.

  **Kod şöyle bağladı — ayrı dosya değil, depo dosyasının başı.** Her depo
  kendi BSON tipini kendi dosyasının üstünde tanımlıyor: `note_repository.go`
  içinde `noteDocument`, `user_repository.go` içinde `userDocument`, aynı
  şekilde `topicDocument`, `sectionDocument`, `sessionDocument`,
  `verificationDocument`, `searchDocument`, `fileDocument`. Yazma yolunda
  kısmi güncelleme için ayrıca `noteWrite` ve `sectionWrite` var. Ortak bir
  `document.go` açılmadı çünkü iki depo aynı dokümanı paylaşmıyor — paylaşsaydı
  o dosya gerekirdi.
