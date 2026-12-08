# Proposal

## Why

Not en az bir konu başlığına bağlıdır, dolayısıyla konu ağacı olmadan not eklenemez.
Kimlik tamamlandığına göre
([02-identity](../archive/2026-12-08-02-identity/proposal.md)) sıradaki taban
yetenek bu
([02-yetenekler](../../../docs/01-project-design/02-yetenekler/02-yetenekler.md)).

Konu ağacının ilk sürümdeki kusuru performans değil **tasarım**: ağaç yalnız
`parentId` ile tutuluyordu, alt ağaç sorgusu için bütün konu başlıkları okunup Go
tarafında özyinelemeli gezilerek ağaç kuruluyordu. Oysa ürünün ana özelliği —
bir üst başlık seçince altındaki bütün notların etiketlerini toplamak — tam
olarak alt ağaç sorgusuna dayanıyor.
[ADR-0011](../../../docs/02-architecture/adr/tr/0011-dokuman-sinirlari.md) bunu
materialized path ile çözdü; bu change o kararı koda çeviriyor.

## What Changes

**Konu ağacı**

- Konu başlığı oluşturma: ad ve üst başlık alınır. Üst başlık boşsa kayıt köktür.
- Yeniden adlandırma ve taşıma ayrı işlemler olur.
- Silme **yalnızca içi boşken** kabul edilir. Altında alt başlık ya da not varsa
  reddedilir. Zincirleme silme yoktur.
- Her konu başlığı kendi **ata zincirini** dizi olarak taşır (`Path`). Alt ağaç tek
  sorguyla okunur.
- Konu başlığı taşınınca o konu başlığının ve bütün alt ağacının ata zinciri güncellenir.
- Derinlik en fazla **20 seviye**. 21. seviyeyi açma ya da oraya taşıma
  reddedilir.
- Bir konu başlığı kendisinin ya da kendi alt ağacının altına taşınamaz.
- Aynı üst başlık altında aynı ad ikinci kez verilemez. Farklı üstler altında
  aynı ad serbesttir.
- Konu ağacı tek sorguyla, kullanıcının tamamı olarak okunur.

**Okuma statüleri**

- Dört statü sabiti tanımlanır ve dışa açılır: `to-reread`, `to-read`, `read`,
  `wont-read`. Kullanıcı bu listeyi değiştiremez.
- Statüler bu fazda **tanımlanır, kullanılmaz**: statü notun alanıdır ve not
  sonraki fazda geliyor. Konu başlığı altında dört statünün hazır görünmesi bu fazda
  dört boş liste demektir.

**İstemci**

- Sol tarafta konu ağacı görünümü olur: iç içe, açılıp kapanabilir.
- `Konu başlığı Ekle` penceresi olur ve iki şey sorar: ad, üst başlık. Bu pencerede not
  oluşturulmaz — iki işin tek pencerede karışması ilk sürümde soruna yol açtı.
- Yeniden adlandırma, taşıma ve silme arayüzden yapılır.
- Dolu konu başlığı silinmek istendiğinde kullanıcı önce içini boşaltması gerektiğini
  görür.
- Hiç konu başlığı yoksa boş durum gösterilir ve kullanıcı `Konu başlığı Ekle`'ye
  yönlendirilir.

**Terimler**

Arayüzde ve kodda tek karşılık kullanılır: kodda `Topic`, arayüzde **konu başlığı**.
"Başlık" kelimesi yalnız notun adı için ayrılmıştır
([03-sozluk](../../../docs/01-project-design/03-sozluk/03-sozluk.md)).
`Folder` ve `Category` kodda geçmez.

**BREAKING yok** — konu başlığı uçları sıfırdan `/api/v1/topics` altında doğuyor.
Kaldırılan bir uç yok: ilk sürümün ağacı artık projede durmuyor.

## Capabilities

### New Capabilities

- `topic-tree`: Konuların iç içe konu ağacı — oluşturma, yeniden adlandırma,
  taşıma, silme koşulu, alt ağaç okuma ve dört sabit okuma statüsü.

Bu yetenek adı daha önce vardı ve spec'i `openspec/specs/topic-tree/spec.md`
içinde hâlâ duruyor. O spec ilk sürümün davranışını anlatıyor ve üç yerde
kullanılamaz durumda:

| Sorun | Ayrıntı |
|---|---|
Terimler yasak | Baştan sona "başlık" diyor; sözlük bu kelimeyi `Topic` için açıkça yasaklıyor |
Gereksinim test edilemez | "Derinlik sınırı ürünü kilitleyecek kadar dar olmamalı" — bundan senaryo yazılamaz |
Üç davranış eksik | Alt ağaç sorgusu, taşımanın statüyü değiştirmemesi, ata zinciri alanı |

Bu yüzden sıfırdan yazılıyor ve yeni yetenek olarak ele alınıyor. Eski dosya bu
change'in uygulanması sırasında silinir — şu an duruyor, çünkü yenisi yazılana
kadar bağlam kaybolmasın.

### Modified Capabilities

Yok. Diğer yeteneklerin spec'leri bu change'de değişmiyor.

## Impact

**Yeni kod**

```
  modules/notes/                             modülün doğduğu yer
    module.go
    internal/api/server.go · internal/application/{command,query}
    internal/domain · internal/infrastructure
```

Modül adı `notes` çünkü
[ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md) iki modül
tanımlıyor: `identity` ve `notes`. Konu ağacı, not, açıklama, etiket ve
paylaşım aynı modülde yaşayacak.

**Değişen kod**

- `cmd/server/main.go` — modülün bağlanması ve index'lerinin verilmesi
- `smartnots/frontend/src/` — konu ağacı görünümü ve Konu başlığı Ekle penceresi

**Veritabanı**

- `topics` koleksiyonu
- index: `userId` + `parentId` (kardeş listesi), `userId` + `path` (alt ağaç),
  `userId` + `parentId` + `name` **tekil** (aynı üst altında aynı ad yasağı)

Her index `userId` ile başlıyor
([ADR-0012](../../../docs/02-architecture/adr/tr/0012-kayit-sahipligi.md)).

**Bağımlılık**

Yeni üçüncü parti kütüphane yok.

**Dışarıda kalan**

- Not, açıklama, etiket, paylaşım — hepsi sonraki fazlarda
- **Notun ara konu başlıklarıe bağlanabilmesi** — eski spec'te bir gereksinimdi
  ("Bir başlığın altında aynı anda alt başlık ve not bulunabilir; notlar
  yalnızca en uç başlıkta durmak zorunda değildir") ve bu change'in spec'inde
  karşılığı YOK, çünkü not bu fazda yazılmıyor ve senaryosu doğrulanamaz.

  Garanti kaybolmasın diye buraya yazıldı: `reading-notes` fazı notun hangi
  konu başlıklarıe bağlanabileceğini tanımlarken bu kısıtsızlığı koruyacak. Konu başlığı
  ağacı tarafında yapılacak bir şey yok — ağaç notun nereye bağlanacağını
  zaten kısıtlamıyor.
- Konu başlığı ikonu, renk, sıralama tercihi
- Birden fazla konu başlığını birlikte taşıma
- Çöp kutusu ve geri alma
- Konu başlığı arama
