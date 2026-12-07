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

**Beş koleksiyon:**

```
  users          hesap
  sessions       oturum jetonu (TTL ile söner)
  headings       dizin ağacı
  notes          not + GÖMÜLÜ açıklama, halka, etiket
  note_shares    paylaşım
```

Doküman sınırları ve neyin neyin içine gömüldüğü
[ADR-0011](0011-dokuman-sinirlari.md) içinde.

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
- **Çoklu doküman transaction'ı yok.** Tek yerde eksikliği duyuluyor: "notu sil
  + paylaşımlarını sil" iki koleksiyona dokunuyor
  ([ADR-0011](0011-dokuman-sinirlari.md) bunu nasıl çözdüğünü yazıyor).
- **16 MB doküman sınırı.** Not gövdesi + bütün açıklamaları tek dokümanda.
  Kabul edilmiş sınır; gerekçe [ADR-0011](0011-dokuman-sinirlari.md).
- Elle dönüştürme kodu: her depo metodunda domain ↔ BSON çevirisi.
- İlişkisel bütünlük yok: `notes.headingId` var olmayan bir dizini gösterebilir.
  Kontrol uygulamanın işi.

**Koda bırakılan**

- Dönüştürmenin nerede duracağı: her depo metodunun içinde mi, yoksa
  `infrastructure/` içinde ayrı bir `document.go` dosyasında mı. İkincisi tekrarı
  azaltıyor; kod yazılırken karara bağlanacak.
