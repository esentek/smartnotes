# Design

## Context

Konu ağacı ve kimlik bitti. Bu fazın dayandığı üç şey hazır:

- **`note_counter` port'u** (03-topic-tree, karar 8). Dolu başlık silme kuralı
  bugün `notes` koleksiyonunu sorguluyor ve olmayan koleksiyon `0` dönüyor.
  Koleksiyon gerçek olunca kural kendiliğinden işlemeye başlıyor.
- **Sanal Notlar düğümü** (karar 17). Dört statü orada duruyor; bu fazda
  sayı gösterecek ve tıklanabilir olacak.
- **Kapalı `AddNoteDialog`** (karar 11). Menüdeki yeri hazır, içi boş.

Sözlük notun alanlarını zaten adlandırmış: `Note.Title`, `Note.SourceURL`,
`Note.Body`, `ReadingStatus`. Bu adlar bu fazda kullanılıyor, yeniden
seçilmiyor.

## Goals / Non-Goals

**Goals:**

- Not, konu ağacının bozulmadığı bir biçimde ağaca bağlansın: başlık silme
  kuralı gerçek veriyle çalışsın
- Statü sayıları ağacı yavaşlatmasın — başlık başına istek olmasın
- Not sayfası sonraki fazların (açıklama, etiket, paylaşım) üzerine
  oturabileceği bir iskelet olsun, ama onların kodunu taşımasın
- Kaynak linki hiçbir yolda sunucuyu dışarı çıkarmasın (ADR-0020)

**Non-Goals:**

- Açıklama, skill formu, etiket, paylaşım. Dördü ayrı yetenek
- Zengin metin gövdesi. Gövde düz metin (sözlük)
- Sayfalama ve arama. Liste uzarsa ayrı karar
- Notun sürüm geçmişi, çöp kutusu, geri alma

## Decisions

### 1. Not ayrı koleksiyon, konu başlığının içinde gömülü değil

`notes` ayrı bir koleksiyon; not kayıtları `topics` belgelerinin içine
gömülmüyor.

**Alternatif: notu başlık belgesinin içine gömmek.** Elenme sebebi üç tane:
bir başlıktaki not sayısı sınırsız ve Mongo belge sınırı 16 MB — yüz notluk
bir başlık gövdeleriyle birlikte sınıra dayanır; ağaç her çizildiğinde bütün
gövdeler ağla gelir; nota tek başına erişmek (paylaşım fazı bunu isteyecek)
belgeyi tarar.

Not kaydı `userId` ve `topicId` taşıyor. `topicId` **tek bir başlığa**
işaret ediyor; not ağaçta bir yerde duruyor, birden çok yerde değil.

### 2. Sayılar tek aggregation, başlık başına istek değil

Ağaçtaki her statü satırı sayı gösteriyor. Yirmi başlıklı bir ağaçta bu
seksen satır demek.

Karar: tek uç, `userId` ile filtreleyip `topicId + status` ile gruplayan bir
aggregation. Yanıt düz bir liste; istemci onu ağaca dağıtıyor.

**Alternatif: her statü satırı kendi sayısını istesin.** Elenme sebebi: seksen
istek ve ağaç her açılıp kapandığında yenilenmesi.

**Alternatif: sayıyı başlık belgesinde tutmak.** Elenme sebebi: her not
ekleme, silme, taşıma ve statü değişikliğinde sayacı güncellemek gerekir;
sayaç ile gerçek birbirinden kayarsa kullanıcı yanlış sayı görür ve bunu
düzeltecek bir yol yoktur. Sayı hesaplanan bir şey, saklanan bir şey değil.

### 3. Sıra `updatedAt` ile, index onun üzerinde

Liste "en son dokunulan üstte". Bu `updatedAt` alanı ve `userId + topicId +
status + updatedAt` index'i demek. Index son alanı azalan tutuyor ki sıralama
belleğe alınmadan gelsin.

`updatedAt` **içerik değiştiğinde** güncelleniyor: ad, gövde, statü, başlık.
Notu yalnız okumak sırayı bozmuyor — okuma listeyi karıştırsaydı kullanıcı
baktığı notu bir daha bulamazdı.

### 4. Kaynak linki: şema beyaz listesi, sunucuda

Yalnız `http` ve `https` kabul ediliyor ve kontrol **sunucuda**. İstemcide de
yapılabilirdi ama istemci kontrolü bir güvenlik sınırı değil (ADR-0027
kural 21).

İstemci bağlantıyı `rel="noopener noreferrer"` ile ve yeni sekmede açıyor:
`noopener` olmadan açılan sayfa `window.opener` üzerinden kaynak sayfayı
başka bir adrese yönlendirebilir.

Sunucu bu adrese **hiç gitmiyor** (ADR-0020). `modules/` ağacında `net/http`
ve `net/url` yasağı testle zorlanıyor; şema kontrolü bu yüzden dizge
üzerinden yapılıyor, `url.Parse` ile değil.

### 5. Gövde sınırı karakterle, bayt değil

100.000 karakter. Sayım `utf8.RuneCountInString` ile; bayt sayılsaydı Türkçe
bir metin sınıra yarı yolda çarpardı — konu başlığı adında da aynı karar
verildi (03-topic-tree, karar 5'in gerekçesiyle aynı aile).

### 6. Modül yerleşimi

```
modules/notes/
  internal/domain/
    note.go                       ad, gövde, kaynak linki doğrulama
  internal/application/
    note_repository.go            outbound port
    command/create_note_handler.go
    command/rename_note_handler.go
    command/update_body_handler.go
    command/set_status_handler.go
    command/move_note_handler.go
    command/delete_note_handler.go
    query/list_notes_handler.go
    query/get_note_handler.go
    query/count_notes_handler.go
  internal/infrastructure/
    note_repository.go
```

Not, konu başlığıyla **aynı modülde**: ikisi aynı bounded context'in parçası
(ADR-0004) ve silme kuralı ikisini birden görmek zorunda.

Ad ve gövde ayrı command: ikisi farklı sıklıkta ve farklı yerden
değişiyor — ad listeden, gövde not sayfasından. Tek bir "güncelle" ucu her
istekte hangi alanın değiştiğini çözmek zorunda kalırdı.

### 7. İstemci yerleşimi: `src/notes/`

Konu ağacı `src/topics/` altında; not `src/notes/` altına geliyor. Aynı
klasöre konsaydı dosya adları (`AddNoteDialog`, `AddTopicDialog`) karışırdı ve
sonraki fazlar (açıklama, etiket) aynı klasöre yığılırdı.

`src/api/notes.js` içindeki ilk sürümden kalma uç tanımları gerçek uçlara göre
yeniden yazılıyor. O dosya bugün var olmayan uçları tarif ediyor ve bu fazdan
sonra yanlış olurdu.

### 8. `NotePage` yeniden yazılıyor, parça parça taşınmıyor

`Desk.jsx` içindeki mevcut `NotePage` ilk sürümden kalma: açıklama, etiket,
paylaşım kodunu taşıyor ve olmayan uçları çağırıyor.

Karar: bu fazın ihtiyacı kadarını **sıfırdan** yazmak — ad, kaynak linki,
gövde, statü, taşı, sil. Eski kodu düzeltmek, çağırdığı uçların hiçbiri
olmadığı için düzeltmek değil yeniden yazmak olurdu zaten.

Sonraki fazlar bu iskelete kendi bölümlerini ekliyor.

## Risks / Trade-offs

**Gövde sınırı kullanıcıyı yarı yolda bırakabilir** → Sınıra çarpınca mesaj
kaç karakter olduğunu ve sınırın ne olduğunu söylüyor. İstemci de alanın
altında sayaç gösteriyor, kullanıcı kaydetmeden önce görüyor.

**Sayı aggregation'ı ağaç her çizildiğinde koşuyor** → Tek sorgu ve `userId`
index'i üzerinden. Not sayısı bir kullanıcıda binlerle ölçülür, aggregation
bu boyutta ucuz. Sorun olursa önbellek ayrı bir karar.

**`updatedAt` ile sıralama liste sırasını oynatıyor** → Kullanıcı bir notu
düzenleyip listeye dönünce not başa gelmiş oluyor. Bu bilinçli: okuma akışında
üzerinde çalışılan not elin altında olmalı. Rahatsız ederse sıralama seçeneği
ayrı bir karar olarak eklenir.

**Not silme geri alınamaz** → Onay isteniyor. Çöp kutusu bu fazın dışında;
eklenirse notun yanında açıklamaların da (Faz 05) geri gelmesi gerekir ve bu
ayrı bir tasarım.

**Dolu başlık silme kuralı ilk kez gerçek veriyle çalışacak** → Kural bugün
yazılı ve testli ama hep `0` dönen bir koleksiyona bakıyordu. Bu fazda gerçek
notla sınanması görev listesinde ayrı bir madde.

## Open Questions

Yok. Ad uzunluğu (200), gövde sınırı (100.000), liste sırası, not adı
tekilliğinin olmaması ve notların nerede listeleneceği bu change açılmadan
önce karara bağlandı.
