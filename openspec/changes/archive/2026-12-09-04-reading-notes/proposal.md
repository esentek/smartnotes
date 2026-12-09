# Proposal

## Why

Konu ağacı bitti ama ağaçta hiçbir şey asılı değil: kullanıcı başlık açabiliyor,
taşıyabiliyor, silebiliyor — fakat not ekleyemiyor. Ürünün yaptığı asıl iş
okuma notu tutmak; ağaç o notların yaşadığı yer, kendisi amaç değil.

"Not Ekle" menüde duruyor ve seçilince "henüz hazır değil" diyor
(03-topic-tree, karar 11). Bu faz o kapıyı açıyor.

## What Changes

- **Not kaydı:** bir konu başlığının altında yaşayan kayıt — ad, kaynak linki,
  gövde, okuma statüsü.
- **Yedi uç:** not oluşturma, okuma, ad/gövde/statü güncelleme, başka başlığa
  taşıma, silme, bir başlık + statü altındaki notların listesi.
- **Sayı ucu:** kullanıcının bütün notlarının `başlık + statü` kırılımındaki
  sayısı, tek istekte. Ağaçtaki statü satırları bu sayıyı gösterecek.
- **İstemci:** orta kolonda not listesi ve not sayfası. `Desk.jsx` içindeki ilk
  sürümden kalma `NotePage` yeniden yazılıyor.
- **Not Ekle penceresi açılıyor:** kapalı durum yerine gerçek form.
- **Kaynak linki şema kısıtı:** yalnız `http` ve `https`. `javascript:` ile
  başlayan bir adres not sayfasında tıklanabilir bağlantı olarak çizilseydi, o
  nota bakan herkesin tarayıcısında kod çalışırdı.
- Ağaçtaki statü satırları **tıklanabilir** oluyor ve yanlarında **sayı**
  gösteriyor; bugünkü "Boş" yazısı kalkıyor.

## Capabilities

### New Capabilities

- `reading-notes`: Notun kendisi — bir konu başlığı altında yaşayan kayıt;
  ad, kaynak linki, gövde, okuma statüsü, taşıma ve yaşam döngüsü. Notun
  içeriğine bağlanan açıklamalar bu yeteneğe DEĞİL, `inline-annotations`'a ait.

### Modified Capabilities

- `topic-tree`: Yeni gereksinim ekleniyor — Notlar düğümünün altındaki statü
  satırları not sayısını gösterecek ve tıklanınca o statünün not listesini
  açacak. Bugünkü "Boş" yazısı kalkıyor. Düğümün kendi tanımı değişmiyor.

## Impact

**Arka uç** — `modules/notes`: yeni `domain/note.go`, dört command, üç query,
`application/note_repository.go` port'u ve Mongo karşılığı, `notes`
koleksiyonu ve index'leri.

`application/note_counter.go` port'u **zaten var** ve bugün olmayan koleksiyonu
sorguluyor (03-topic-tree, karar 8). Koleksiyon gerçek olunca dolu başlık
silme kuralı kendiliğinden işlemeye başlıyor — bu fazda o kurala
dokunulmuyor, yalnız gerçek veriyle çalıştığı doğrulanıyor.

**İstemci** — `src/notes/` ağacı: liste, not sayfası, ekleme penceresi.
`src/api/notes.js` içindeki ilk sürümden kalma uç tanımları gerçek uçlara göre
yeniden yazılıyor. `src/topics/TopicTree.jsx` statü satırlarını tıklanabilir
hâle getiriyor ve sayı gösteriyor.

**Dışarıda kalan** — açıklama (`inline-annotations`), skill formu
(`skill-forms`), etiket (`tag-index`), paylaşım (`note-sharing`). Dördü de ayrı
yetenek ve ayrı faz. `NotePage` yeniden yazılırken bu bölümler çizilmiyor.

**Sayfalama yok.** Bir statüde çok sayıda not birikirse liste uzar. Konu
başlıklarında da aynı karar verilmişti; sorun olursa ayrı bir karar olarak
eklenir.
