# ADR-0024 — Kod ve belge dili

> **Bir maddesi [ADR-0030](0030-test-adlari-ingilizce.md)'a taşındı:** test
> adları artık **İngilizce**. Testin ne doğruladığı Türkçe yorum satırında
> duruyor. Bu ADR'nin geri kalanı yürürlükte; gövdesine dokunulmadı — aşağıdaki
> "Test adı Türkçedir" bölümü tarihsel kayıt olarak kalıyor.

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0014](0014-hata-yonetimi.md), [ADR-0018](0018-log.md), [ADR-0023](0023-dosya-basligi-kurali.md)

## Bağlam

Geliştirici Türkçe düşünüyor ve Türkçe anlatım istiyor. Kod ise İngilizce
ekosistemde yaşıyor: kütüphane adları, standart kütüphane, hata mesajları,
arama sonuçları.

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
Kod içindeki yorum satırları | **Türkçe** |
`ROL` / `KALIP` başlıkları | **Türkçe** (değerleri İngilizce) |
Test adları | **Türkçe** |
Hata `Message` alanı | **Türkçe** |
Log mesajları | **Türkçe** (alan adları İngilizce) |
ADR ve `docs/` belgeleri | **Türkçe** |
Commit mesajları | **Türkçe** |

**Ölçüt tek cümlede:** makinenin okuduğu şey İngilizce, insanın okuduğu şey
Türkçe.

`Code` makine okur, `Message` insan okur — bu yüzden ikisi ayrı
([ADR-0014](0014-hata-yonetimi.md)). Log alan adı makine okur (filtreleme),
log mesajı insan okur.

**Test adı Türkçedir** çünkü bir anlatımdır, kod tanımı değil. Bir spec
senaryosunun karşılığı olan test o senaryonun adını taşır
([ADR-0019](0019-test-stratejisi.md)):

```go
func TestDoluBaslikSilinmez(t *testing.T)
func TestCakisenSecimReddedilir(t *testing.T)
```

**Türkçe karakter kodda kullanılmaz.** Test adı `TestDoluBaslikSilinmez`,
`TestDoluBaşlıkSilinmez` değil. Derleyici kabul eder ama araç zinciri,
terminal ve dosya adları bazı ortamlarda bozuyor. Yorum satırlarında Türkçe
karakter serbest.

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

## Neden diğerleri değil

### Her şey İngilizce

Tutarlı, ekosistemle uyumlu, uluslararası katkıya açık.

Elenme sebebi: geliştirici Türkçe düşünüyor ve belgeleri Türkçe okuyor.
İngilizce ADR yazmak anlatımı zayıflatıyor — bu belgeler öğrenmek için yazılıyor.

### Her şey Türkçe

İlk sürümün kısmen yaptığı. Elenme sebebi: kütüphane API'leri İngilizce,
dolayısıyla kod zaten karışık oluyor. Ayrıca `StatusOkunacak` gibi adlar hem
Türkçe hem İngilizce olmayan bir melez.

### Kullanıcıya dönen mesajları da İngilizce yapmak

Uygulamanın dili Türkçe; kullanıcıya İngilizce hata göstermek anlamsız.

### Çeviri katmanı (i18n) kurmak

Mesajları anahtarla yönetip dile göre seçmek. Elenme sebebi: tek dil var.
İkinci dil gerekirse ayrı bir karar olur; `Code` alanı o geçişi zaten mümkün
kılıyor çünkü istemci `Code`'a göre kendi metnini seçebilir.

## Sonuçlar

**İyi yönü**

- Bir ad görüldüğünde hangi dilde olacağı tartışılmıyor; ölçüt tek cümle.
- Sözlük zorunlu olduğu için "başlık" türü karışıklıklar erken yakalanıyor.
- Test adları spec senaryolarıyla eşleşiyor ve okunabiliyor.
- `Code` / `Message` ayrımı ileride çok dilli desteğe kapı bırakıyor.

**Bedeli**

- İki dil arasında geçiş yapmak bilişsel yük: aynı dosyada İngilizce ad, Türkçe
  yorum.
- Türkçe karakter yasağı test adlarını biraz garip gösteriyor
  (`TestDoluBaslikSilinmez`).
- Sözlük bakımı gerekiyor; yeni terim eklenince oraya da yazılmalı.

**Koda bırakılan**

- Yok.
