# Proposal

## Why

Notun tek bir gövdesi var. Uzun bir makalenin okuma notuna dönüştüğünde o gövde
sonsuza uzuyor ve kullanıcının tek seçeneği aşağı kaydırmak oluyor — yani
tarayıcıda çalışan bir defter değil, Word dosyası.

Bir makale bölümlerden oluşur ve bölümleri ayrı sayfalarda okunur. Not da öyle
okunabilmeli.

Karar [ADR-0036](../../../docs/02-architecture/adr/tr/0036-not-bolumleri.md)
içinde. Bu change onu koda çeviriyor.

## What Changes

**Bölüm kendi kaydı oluyor ve bir sayfaya denk geliyor.**

- Nota bölüm eklenir; bölümün adı kullanıcıdan, sırası sistemden gelir.
- Notun kendisi **birinci sayfadır**: adı notun adı, gövdesi notun bugünkü
  gövdesi. Var olan notlar bozulmuyor, taşınmıyor.
- Bölümler **düzdür**, iç içe geçmez. Sayfa içindeki derinlik **ara başlıkla**
  sağlanır: ara başlık gövdedeki `heading` düğümüdür, türetilir, ayrıca
  saklanmaz.
- Bölümün gövdesi notun gövdesiyle **aynı belge tipidir** ve aynı sunucu beyaz
  listesinden geçer ([ADR-0032](../../../docs/02-architecture/adr/tr/0032-zengin-metin-govde.md)).
- Bölüm yeniden adlandırılır, sırası değiştirilir, silinir.
- Not listesi ekranında, not kartının yanında ayrı bir kutu: **Bölüm ekle** ve
  **Bölümler**. "Bölümler" aynı ekranda aşağı doğru açılır; bir bölüme tıklamak
  o sayfaya gider.
- Sol rayda, açık olan notun adı konu başlığının altında görünür; altında
  bölümleri, bölümlerin altında ara başlıkları listelenir. Bölüme tıklamak
  **sayfa değiştirir**, ara başlığa tıklamak **sayfayı kaydırır**.
- Gövdenin içinden aynı notun başka bir bölümüne **referans** verilebilir.
- Numara saklanmaz. Görünen `1. · 2. · 3.` sıradan hesaplanır; sıra değişince
  numaralar kendiliğinden kayar.

**Türetilmiş kurallar** (mevcut kararların zorunlu sonucu, ayrıca onaylanması
gerekenler):

- Bölüm sorguları da kullanıcı kimliğiyle çalışır; bölüm yalnız sahibine açıktır
  ([ADR-0012](../../../docs/02-architecture/adr/tr/0012-kayit-sahipligi.md)).
- Not silinince bölümleri de silinir — bölüm notun dışında yaşayamaz.
- Bölümün gövdesine de açıklama bağlanabilir; açıklama bugün yalnız notun
  gövdesine bağlanıyor ve bölümün gövdesi aynı tip.

Kırıcı değişiklik yok: dışa açık istemci yok, var olan notların gövdesi yerinde
kalıyor, göç gerekmiyor.

## Capabilities

### New Capabilities

- `note-sections`: Bölümün kendisi — oluşturma, adlandırma, sıralama, silme,
  gövdesi, kayıt sahipliği, notun birinci sayfa olması. Bölümün **ne olduğu**
  burada yaşıyor.
- `section-navigation`: Sayfalar arası gezinme yüzeyi — not listesindeki bölüm
  kutusu, sol raydaki listelenme, ara başlık listesinin gövdeden türetilmesi,
  bölüm sayfasının adresi. Bölüme **nasıl gidildiği** burada yaşıyor.
- `section-references`: Bir gövdenin içinden aynı notun başka bir bölümüne
  bağlantı verilmesi. Ayrı tutuluyor çünkü hedefi sabit olsa da taşıyıcısı
  belirsiz: ADR-0032 bağlantı şemasını `http`/`https` ile sınırlıyor, yani iç
  referans var olan bağlantı işaretiyle taşınamaz. `design.md` burada bir karara
  varmadan bu capability'nin spec'i yazılmaz.

### Modified Capabilities

- `reading-notes`: "Not silme onayı notun içindekilerini sayar" — onay bugün
  açıklama, yazı, resim ve kaynak sayıyor; artık bölümleri ve bölümlerin
  içindekilerini de sayıyor. Diğer gereksinimleri değişmiyor: notun gövdesinin
  kuralları aynı kalıyor, bölüm gövdesinin kuralları `note-sections` içinde
  yazılı.
- `note-search`: "Gövde araması makalenin metnini bulur" — gövde arama satırı
  not başına birdi, **sayfa başına bir** oluyor. "Sonuç satırı bulunan yeri
  gösterir" hangi bölüm olduğunu söylemek zorunda. "Arama gövdenin son hâlini
  görür" bölüm gövdeleri için de geçerli.
- `inline-annotations`: "Açıklama notla birlikte yaşar ve ölür" ve "Çakışmada
  gövde doğru sayılır" — açıklamanın bağlı olduğu gövdenin **hangi gövde**
  olduğu bilgisi giriyor.
- `tag-index`: Etiket listesi ve etiket sonuç sayfası bölümlerin
  açıklamalarını da kapsıyor. Bugün yalnız notun kendi açıklamalarından
  türetiliyor; bölümün gövdesine de açıklama bağlanabildiği için kapsamadığı
  takdirde kullanıcı etiketlediği şeyi bulamıyor ve hata da almıyor.

## Impact

**Arka uç** — `notes` modülü:

- Yeni domain tipi `Section`, yeni command ve query handler'ları, yeni uçlar.
- Gövde doğrulaması (`domain/document.go`) değişmiyor; aynı doğrulama bölüm
  gövdesi için de çağrılıyor.
- Arama satırı üretimi (`domain/search.go`) sayfa başına satır üretecek şekilde
  değişiyor; `SearchKindBody` satırının hangi sayfaya ait olduğu bilgisi
  giriyor.
- Açıklama kaydına bağlı olduğu gövdenin kimliği giriyor.
- Her yeni index `userId` ile başlıyor.

**İstemci**:

- Not listesi ekranına bölüm kutusu, sol ray ağacına bölüm ve ara başlık
  satırları, bölüm sayfası için yeni bir adres.
- Ara başlık listesi gövde belgesinden türetiliyor — yeni bir saklama yok.
- Gövde editörü (TipTap) olduğu gibi bölüm gövdesinde de kullanılıyor.

**Belgeler**: ADR-0036 yazıldı; sözlüğe `bölüm`, `bölüm adı`, `bölüm gövdesi`,
`sayfa`, `ara başlık` girdi; ADR indeksi güncellendi.

**Açık kalan, `design.md`'ye bırakılan** (ADR-0036 "Koda bırakılan"):

1. Bölüm notun içine gömülü mü saklanacak, ayrı koleksiyonda mı
   ([ADR-0011](../../../docs/02-architecture/adr/tr/0011-dokuman-sinirlari.md)
   orada okunacak).
2. Bölümler arası referansın gövdede nasıl duracağı.
3. Dolu bölüm silinebilir mi — konu ağacında dolu başlık silinemiyor.
4. Bölüm sayısı sınırı.
