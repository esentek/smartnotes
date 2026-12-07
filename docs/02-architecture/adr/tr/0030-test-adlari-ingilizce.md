# ADR-0030 — Test adları İngilizce

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0024](0024-kod-ve-belge-dili.md), [ADR-0019](0019-test-stratejisi.md)

## Neyi değiştiriyor, neyi değiştirmiyor

**DEĞİŞEN —** [ADR-0024](0024-kod-ve-belge-dili.md)'ün dil tablosundaki tek
satır: *"Test adları — Türkçe"*. Artık **İngilizce**.

**DEĞİŞMEYEN —** ADR-0024'ün geri kalanı aynen yürürlükte:

- Paket, tip, fonksiyon, değişken, koleksiyon ve alan adları: İngilizce.
- Kod içindeki yorum satırları, `ROL` / `KALIP` başlıkları: Türkçe.
- Hata `Message` alanı, log mesajları: Türkçe.
- Hata `Code` alanı, JSON alan adları, saklanan enum değerleri: İngilizce.
- ADR ve `docs/` belgeleri: Türkçe.
- Türkçe karakter kodda kullanılmaz.
- İş terimi sözlüğe yazılmadan koda girmez.

[ADR-0019](0019-test-stratejisi.md)'un "spec senaryosu = test adı" kuralı da
**yürürlükte**: eşleşme korunuyor, yalnız adın dili değişiyor.

## Bağlam

ADR-0024 test adlarını Türkçe bıraktı. Gerekçesi şuydu: "test adı bir
anlatımdır, kod tanımı değil."

Bu gerekçe pratikte tutmadı. Üç sebep:

**Birincisi, test adı bir fonksiyon adıdır.** `TestKayitSurumIcerir` Go
derleyicisi için `New` ya da `Serve` ile aynı şey: dışa açık bir fonksiyon.
ADR-0024'ün kendi tablosu "fonksiyon adları İngilizce" diyor; test adlarını
istisna yapmak tabloyu kendi içinde çelişkili bırakıyor.

**İkincisi, Türkçe karakter yasağı adları okunmaz hâle getiriyor.** ADR-0024
kodda Türkçe karakter kullanılmasını yasaklıyor, dolayısıyla Türkçe test adları
sesli harfleri düşmüş hâlde yazılıyor:

```
  TestYalnizBosluktanOlusanZorunluAyarEksiktir
  TestBeklenmeyenHata500DonerVeIcAyrintiSizdirmaz
  TestPanikleyenHandler500DonerVeSurecAyaktaKalir
```

Bunlar ne doğru Türkçe ne İngilizce. "Anlatım" gerekçesi tam olarak burada
çöküyor: anlatım olması beklenen ad, okunması en zor parça hâline geliyor.

**Üçüncüsü, araç çıktısı karışıyor.** `go test -run` deseni, test çıktısı ve
yığın izleri bu adları İngilizce paket ve fonksiyon adlarının yanında
gösteriyor.

Anlatım ihtiyacı ortadan kalkmıyor — yeri değişiyor: testin ne doğruladığı
**Türkçe yorum satırında** ve hata mesajında yazıyor, ki ikisi de zaten Türkçe.

## Karar

**Test fonksiyon adları İngilizce yazılır.**

```go
  ESKİ:  func TestDoluBaslikSilinmez(t *testing.T)
  YENİ:  func TestNonEmptyHeadingCannotBeDeleted(t *testing.T)
```

**Testin ne doğruladığı Türkçe yorumda durur.** Ad ne yapıldığını söylüyor,
yorum niçin önemli olduğunu:

```go
// Dolu bir dizini silmek yüzlerce notu götürebilir; zincirleme silme yok.
// heading-tree spec'i → "Dolu başlık silinmez".
func TestNonEmptyHeadingCannotBeDeleted(t *testing.T) {
```

**Hata mesajları Türkçe kalır** (`t.Errorf("durum = %d, beklenen 200", ...)`).
Testi koşturan kişinin okuduğu metin bu.

**Spec senaryosu ile eşleşme korunur** ([ADR-0019](0019-test-stratejisi.md)).
Eşleşme artık adın birebir çevirisiyle değil, yorumdaki spec atfıyla kurulur —
daha dayanıklı, çünkü spec metni değişince ad değiştirmek gerekmiyor.

**Test yardımcılarının adları da İngilizce** (`buildTree`, `captureStderr`,
`setRequiredEnv`). Bunlar zaten ADR-0024 kapsamındaydı.

## Neden diğerleri değil

### Türkçe test adlarında kalmak

ADR-0024'ün kararı; FullEntegre de böyle yapıyor (`TestKatmanKurallari`).

Elenme sebebi yukarıdaki üç madde, özellikle ikincisi: Türkçe karakter yasağı
altında Türkçe ad yazmak sesli harf düşürmek demek ve sonuç okunmuyor.

### Türkçe ad + Türkçe karakter izni

`TestDoluBaşlıkSilinmez`. Okunabilirlik sorununu çözer.

Elenme sebebi: ADR-0024'ün Türkçe karakter yasağı gerekçeli — araç zinciri,
terminal ve dosya adları bazı ortamlarda bozuyor. O yasağı kaldırmak daha büyük
bir karar ve kazancı yalnız test adları.

### İngilizce ad + açıklama etiketi (`t.Run("dolu dizin silinmez", ...)`)

Alt test adı olarak Türkçe anlatım kullanmak. Gerçekten işe yarıyor ve
tablo bazlı testlerde zaten böyle yapılıyor.

Elenmedi; bu karar onu yasaklamıyor. Yalnız **fonksiyon adı** İngilizce olmak
zorunda; `t.Run` etiketleri Türkçe kalabiliyor çünkü onlar dizge, tanımlayıcı
değil.

## Sonuçlar

**İyi yönü**

- Dil tablosu kendi içinde tutarlı: her fonksiyon adı İngilizce.
- Adlar okunabilir; sesli harf düşmüş melez kelimeler kalkıyor.
- `go test -run` desenleri İngilizce yazılıyor.
- Testin niçin var olduğu yorumda, yani daha uzun ve açık anlatılabiliyor.

**Bedeli**

- Altmış beş test adı yeniden yazıldı.
- Spec senaryosu ile test arasındaki bağ artık addan okunmuyor; yorumdaki spec
  atfından okunuyor. Atıf yazılmazsa bağ kaybolur — bu yüzden
  [ADR-0019](0019-test-stratejisi.md)'un "spec senaryosu = test" kuralı yorum
  atfıyla sürdürülüyor.
- FullEntegre ile bu noktada ayrışıyor: o proje Türkçe test adları kullanıyor.
  İki projenin ayrı kararlar vermesi sorun değil; ikisi bağımsız.

**Koda bırakılan**

- Yok.
