# ADR-0024 — Kod ve belge dili

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0014](0014-hata-yonetimi.md), [ADR-0018](0018-log.md), [ADR-0019](0019-test-stratejisi.md), [ADR-0023](0023-dosya-basligi-kurali.md)

## Bağlam

Geliştirici Türkçe düşünüyor ve Türkçe anlatım istiyor. Kod ise İngilizce
ekosistemde yaşıyor: kütüphane adları, standart kütüphane, hata mesajları, arama
sonuçları.

Karışık kullanım en kötü sonucu veriyor. İlk sürümde tam bu yaşandı:

```go
const StatusOkunacak ReadingStatus = "okunacaklar"
//    ^^^^^^^^^^^^^^ Türkçe sabit adı     ^^^^^^^^^^^^ Türkçe veri değeri
```

Tip adı İngilizce (`ReadingStatus`), sabit adı Türkçe (`StatusOkunacak`),
saklanan değer Türkçe (`"okunacaklar"`). Üç dil kararı tek satırda ve hiçbiri
yazılı bir kurala dayanmıyor.

Daha ciddi bir sorun: Türkçede **üç ayrı şeye "başlık" deniyor** — ağaçtaki
düğüm, notun adı, web sayfasının `<title>` etiketi. Bu karışıklık doğrudan bir
hataya yol açtı: "sayfa başlığını al" maddesi spec'e girdi, kimse hangi
başlıktan bahsedildiğini sormadı ve gereksiz bir dışa ağ çağrısı yazıldı
([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)).

## Karar

| Ne | Dil |
|---|---|
Paket, tip, fonksiyon, değişken adları | **İngilizce** |
Koleksiyon ve alan adları (veritabanı) | **İngilizce** |
JSON alan adları | **İngilizce**, `camelCase` |
Saklanan enum değerleri | **İngilizce**, kısa çizgili (`to-read`) |
Hata `Code` alanı | **İngilizce** (`note.not_found`) |
Test fonksiyon adları | **İngilizce** |
Kod içindeki yorum satırları | **Türkçe** |
`ROL` / `KALIP` başlıkları | **Türkçe** (değerleri İngilizce) |
Hata `Message` alanı | **Türkçe** |
Test hata mesajları ve `t.Run` etiketleri | **Türkçe** |
Log mesajları | **Türkçe** (alan adları İngilizce) |
ADR ve `docs/` belgeleri | **Türkçe** |
Commit mesajları | **Türkçe** |

**Ölçüt tek cümlede:** makinenin okuduğu şey İngilizce, insanın okuduğu şey
Türkçe.

`Code` makine okur, `Message` insan okur — bu yüzden ikisi ayrı
([ADR-0014](0014-hata-yonetimi.md)). Log alan adı makine okur (filtreleme), log
mesajı insan okur.

**Test adı da bir fonksiyon adıdır**, dolayısıyla İngilizcedir:

```go
  YANLIŞ:  func TestDoluBaslikSilinmez(t *testing.T)
  DOĞRU:   func TestTopicWithNoteIsNotDeleted(t *testing.T)
```

(ADR ilk yazıldığında örnek `TestNonEmptyHeadingCannotBeDeleted` idi;
`Heading` → `Topic` değişimi için bkz. [ADR-0031](0031-konu-basligi-terimi.md).
Kodda bugün bu kuralı karşılayan üç test var: `TestEmptyTopicIsDeleted`,
`TestTopicWithChildIsNotDeleted`, `TestTopicWithNoteIsNotDeleted`.)

Üç sebep. Birincisi tutarlılık: `TestKayitSurumIcerir` Go derleyicisi için `New`
ya da `Serve` ile aynı şeydir — dışa açık bir fonksiyon. Yukarıdaki tablo
"fonksiyon adları İngilizce" diyor; test adlarını istisna yapmak tabloyu kendi
içinde çelişkili bırakır.

İkincisi okunabilirlik. Türkçe karakter kodda yasak (aşağıda), dolayısıyla Türkçe
test adları sesli harfleri düşmüş hâlde yazılıyor ve ne doğru Türkçe ne İngilizce
oluyor:

```
  TestYalnizBosluktanOlusanZorunluAyarEksiktir
  TestPanikleyenHandler500DonerVeSurecAyaktaKalir
```

Üçüncüsü araç çıktısı: `go test -run` deseni, test çıktısı ve yığın izleri bu
adları İngilizce paket ve fonksiyon adlarının yanında gösteriyor.

**Testin ne doğruladığı Türkçe yorumda durur.** Ad ne yapıldığını söylüyor,
yorum niçin önemli olduğunu:

```go
// Dolu bir dizini silmek yüzlerce notu götürebilir; zincirleme silme yok.
// topic-tree spec'i → "Dolu konu başlığı silinmez".
func TestTopicWithNoteIsNotDeleted(t *testing.T) {
```

Test hata mesajları Türkçe kalır (`t.Errorf("durum = %d, beklenen 200", ...)`):
testi koşturan kişinin okuduğu metin bu. `t.Run` etiketleri de Türkçe
kalabiliyor, çünkü onlar dizge, tanımlayıcı değil.

**Spec senaryosu ile test arasındaki eşleşme korunur**
([ADR-0019](0019-test-stratejisi.md)) — ama eşleşme adın birebir çevirisiyle
değil, yorumdaki spec atfıyla kurulur. Bu daha dayanıklı: spec metni değişince
fonksiyon adını değiştirmek gerekmiyor.

**Türkçe karakter kodda kullanılmaz.** Derleyici kabul eder ama araç zinciri,
terminal ve dosya adları bazı ortamlarda bozuyor. Yorum satırlarında, hata
mesajlarında ve `t.Run` etiketlerinde Türkçe karakter serbest.

> **Bu madde tutuldu, ama yukarıdaki "adlar İngilizce" maddesi uzun süre
> tutulmadı.** İkisi birlikte kötü bir sonuç veriyordu: Türkçe karakter yasak
> olduğu için Türkçe adlar sesli harfleri düşmüş hâlde yazılmıştı
> (`enBuyuk`, `beklenen`, `filtre`, `ihlaller`). Ne Türkçe ne İngilizce olan bu
> adlar hem üretim hem test kodunda yüzlerce yerde vardı ve sonradan
> temizlendi. Temizlik Go tarafında `gopls rename` ile yapıldı — metin
> değiştirmeyle değil, çünkü aynı adın farklı kapsamlardaki iki ayrı
> bağlaması metin olarak ayırt edilemiyor ve gölgeleme sessiz hatalar
> üretiyor.

**İş terimi tek başına seçilmez.** Önce
[docs/01-project-design/03-sozluk/](../../../01-project-design/03-sozluk/03-sozluk.md)
dosyasına yazılır, sonra kodda kullanılır. Sözlükte olmayan bir terim koda
girmez.

Bu kural bu projede özellikle sıkı uygulanır, çünkü "başlık" karışıklığı
yaşandı. Sözlük o üç anlamı ayırıyor ve hangisinin kodda hangi adla durduğunu
söylüyor.

**Arayüzde `Heading` için "dizin" kelimesi kullanılır**, "başlık" değil.
"Başlık" yalnızca notun adı için kullanılır. Bu bir kullanıcı arayüzü kararı ama
kaynağı dil karışıklığı.

> **Bu madde [ADR-0031](0031-konu-basligi-terimi.md)'e taşındı.** Seçilen
> kelime "dizin" değil **"konu başlığı"** oldu ve kodda tip adı `Heading`
> değil `Topic`. Gerekçe ADR-0031 içinde.
>
> Kodda bugün `Heading` geçen tek yer **zengin metnin başlık seviyesi**:
> `MaxHeadingLevel` ve belge ağacındaki `"heading"` düğüm türü
> ([ADR-0032](0032-zengin-metin-govde.md)). O bir h1–h6 başlığı, ağaçtaki bir
> düğüm değil — yani bu ADR'nin şikâyet ettiği üç anlamdan **üçüncüsü** kodda
> kendi adıyla yaşıyor ve diğer ikisiyle karışmıyor.

## Neden diğerleri değil

### Her şey İngilizce

Tutarlı, ekosistemle uyumlu, uluslararası katkıya açık.

Elenme sebebi: geliştirici Türkçe düşünüyor ve belgeleri Türkçe okuyor.
İngilizce ADR yazmak anlatımı zayıflatıyor — bu belgeler öğrenmek için yazılıyor.

### Her şey Türkçe

İlk sürümün kısmen yaptığı. Elenme sebebi: kütüphane API'leri İngilizce,
dolayısıyla kod zaten karışık oluyor. Ayrıca `StatusOkunacak` gibi adlar hem
Türkçe hem İngilizce olmayan bir melez.

### Türkçe test adları

"Test adı bir anlatımdır, kod tanımı değil" gerekçesiyle savunulabilir ve
FullEntegre böyle yapıyor (`TestKatmanKurallari`).

Elenme sebebi yukarıdaki üç madde, özellikle ikincisi: Türkçe karakter yasağı
altında Türkçe ad yazmak sesli harf düşürmek demek ve sonuç okunmuyor. Anlatım
olması beklenen ad, okunması en zor parça hâline geliyor. Anlatım ihtiyacı
ortadan kalkmıyor, yeri değişiyor — yorum satırına.

### Türkçe ad + Türkçe karakter izni

`TestDoluBaşlıkSilinmez`. Okunabilirlik sorununu çözer.

Elenme sebebi: Türkçe karakter yasağı gerekçeli (araç zinciri, terminal, dosya
adları). O yasağı kaldırmak daha büyük bir karar ve kazancı yalnız test adları.

### Kullanıcıya dönen mesajları da İngilizce yapmak

Uygulamanın dili Türkçe; kullanıcıya İngilizce hata göstermek anlamsız.

### Çeviri katmanı (i18n) kurmak

Mesajları anahtarla yönetip dile göre seçmek. Elenme sebebi: tek dil var. İkinci
dil gerekirse ayrı bir karar olur; `Code` alanı o geçişi zaten mümkün kılıyor
çünkü istemci `Code`'a göre kendi metnini seçebilir.

## Sonuçlar

**İyi yönü**

- Bir ad görüldüğünde hangi dilde olacağı tartışılmıyor; ölçüt tek cümle.
- Dil tablosu kendi içinde tutarlı: her fonksiyon adı İngilizce, test dahil.
- Sözlük zorunlu olduğu için "başlık" türü karışıklıklar erken yakalanıyor.
- Testin niçin var olduğu yorumda, yani adın taşıyabileceğinden daha uzun ve açık
  anlatılabiliyor.
- `Code` / `Message` ayrımı ileride çok dilli desteğe kapı bırakıyor.

**Bedeli**

- İki dil arasında geçiş yapmak bilişsel yük: aynı dosyada İngilizce ad, Türkçe
  yorum.
- Spec senaryosu ile test arasındaki bağ addan okunmuyor; yorumdaki spec
  atfından okunuyor. Atıf yazılmazsa bağ kaybolur.
- Sözlük bakımı gerekiyor; yeni terim eklenince oraya da yazılmalı.
- FullEntegre ile test adlarında ayrışıyor; o proje Türkçe kullanıyor. İki
  projenin ayrı kararlar vermesi sorun değil, ikisi bağımsız.

**Koda bırakılan**

- Yok.
