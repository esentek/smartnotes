# ADR-0019 — Test stratejisi

> **Bir maddesi [ADR-0030](0030-test-adlari-ingilizce.md)'a taşındı:** test
> adları artık **İngilizce**; spec senaryosuyla eşleşme adın kendisinden değil,
> testin üstündeki Türkçe yorumdaki spec atfından okunuyor. Bu ADR'nin geri
> kalanı yürürlükte; gövdesine dokunulmadı.

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0009](0009-domain-modeli.md)

## Bağlam

İlk sürümün test durumu ikili: iyi tarafı, yirmi dokuz test var ve spec
senaryolarının adını taşıyorlar (`TestDoluBaslikSilinmez`, `TestCakisenSecim`,
`TestTasiStatuKorunur`). Spec ile test birebir eşleşiyor ve bu gerçek bir değer.

Kötü tarafı: testlerin **tamamı bellek deposuyla** koşuyor.
`internal/infra/postgres/store.go` 494 satır ve sıfır testi var — yani üretimde
çalışan kod hiç test edilmemiş. Bellek deposu geçiyor diye PostgreSQL'in de
geçtiği bilinmiyor.

İstemci tarafında hiç test yok.

## Karar

**Araç: standart kütüphane `testing`.** Assertion kütüphanesi kullanılmaz;
`if got != want { t.Errorf(...) }` yeterli.

**Dört seviye:**

```
  1. DOMAIN TESTİ          domain/ içindeki kurallar
     kurulum: yok           hız: milisaniye
     neyi kanıtlar: iş kuralı doğru mu

  2. HANDLER TESTİ         application/ içindeki use case'ler
     kurulum: sahte depo    hız: milisaniye
     neyi kanıtlar: use case akışı ve sahiplik kontrolü doğru mu

  3. DEPO TESTİ            infrastructure/ içindeki MongoDB adapter'ı
     kurulum: testcontainers ile gerçek MongoDB
     hız: saniye
     neyi kanıtlar: sorgu, index, gömülü dizi güncellemesi gerçekten çalışıyor mu

  4. MİMARİ TESTİ          katman kuralı
     kurulum: yok
     neyi kanıtlar: import yönü bozulmamış mı
```

**Depo testi zorunludur.** İlk sürümün en büyük test boşluğu buydu. MongoDB
adapter'ı `testcontainers-go` ile gerçek bir MongoDB konteynerine karşı test
edilir. Özellikle şunlar bellek deposuyla kanıtlanamaz:

```
  gömülü dizi içinde tek halka güncellemesi
  alt ağaç sorgusu (path dizisi)
  etiket toplama boru hattı ($unwind + $group)
  unique index çakışması
  TTL index'in gerçekten silmesi
```

**Sahiplik testi her kaynak için yazılır.** İki kullanıcı kurulur, birinin
kimliğiyle diğerinin kaydı istenir, `404` beklenir
([ADR-0012](0012-kayit-sahipligi.md)). Bu test atlanırsa IDOR açığı sessizce
girer.

**Spec senaryosu = test adı.** İlk sürümün iyi yapılmış tarafı korunur: bir spec
senaryosunun karşılığı olan test, o senaryonun adını taşır. Türkçe test adı
kullanılır — test adı bir anlatımdır, kod tanımı değil
([ADR-0024](0024-kod-ve-belge-dili.md)).

**Mimari testi kendi testine sahiptir.** `pkg/archcheck` kuralı uyguluyor; o
paketin de testleri var ve bilerek bozulmuş örneklerde ihlali yakaladığını
kanıtlıyor. Hiç ihlal yakalamayan bir denetleyici, olmayandan kötüdür
([ADR-0005](0005-katmanlar.md)).

**İstemci tarafı:** metin ayrıştırma ve biçimlendirme mantığı
([ADR-0021](0021-istemci-guvenligi.md)) saf fonksiyon olarak yazılır ve test
edilir. Bileşen testi şimdilik yazılmaz.

**Sahte (mock) kütüphanesi kullanılmaz.** Sahte depo, arayüzü elle karşılayan
küçük bir struct'tır. Go'da örtük arayüz uyumu bunu kolaylaştırıyor
([ADR-0006](0006-outbound-port-yerlesimi.md)).

## Neden diğerleri değil

### Yalnız bellek deposuyla test etmek (ilk sürümün hâli)

Hızlı, Docker gerektirmiyor, CI'da sorunsuz.

Elenme sebebi doğrudan: üretimde çalışan kod test edilmemiş kalıyor. Bellek
deposu Go dilimleriyle çalışıyor; MongoDB boru hattı bambaşka bir şey. Birinin
geçmesi diğeri hakkında hiçbir şey söylemiyor.

### Yalnız uçtan uca test (HTTP üzerinden)

Gerçek sunucu, gerçek veritabanı, gerçek istek. En gerçekçi.

Elenme sebebi: hata yerini göstermiyor. Bir test kırıldığında sorunun domain
kuralında mı, handler'da mı, sorguda mı olduğu anlaşılmıyor. Ayrıca yavaş.

Bir uçtan uca duman testi (giriş → dizin → not → açıklama) yine de değerli ve
yazılacak; tek test stratejisi olmayacak.

### Assertion kütüphanesi (`testify`)

`assert.Equal(t, want, got)`. Daha kısa, hata mesajı daha iyi.

Elenme sebebi: bağımlılık ve Go topluluğunun eğilimi. Standart kütüphane
yeterli; hata mesajı elle yazılıyor ve genelde daha açıklayıcı oluyor.

### Mock üretici (`mockgen`)

Arayüzlerden otomatik sahte üretmek. Elenme sebebi: üretilmiş kod bakımı ve
`go:generate` adımı. Elle yazılan sahte depo on satır ve okunabilir.

### Kapsam (coverage) hedefi koymak

"%80 kapsam zorunlu". Elenme sebebi: sayı hedefi anlamsız testler yazdırıyor.
Ölçüt şu: her spec senaryosunun bir testi var mı.

## Sonuçlar

**İyi yönü**

- Üretim kodu (MongoDB adapter'ı) gerçekten test ediliyor.
- Domain ve handler testleri hızlı; geliştirme döngüsü kısa.
- Katman ihlali testle yakalanıyor.
- Spec ile test eşleşmesi korunuyor; bir senaryonun test edilip edilmediği
  görülebiliyor.

**Bedeli**

- Depo testleri Docker gerektiriyor ve saniyeler sürüyor. `go test ./...` artık
  anında bitmiyor.
- Her kaynak için sahiplik testi yazmak tekrar gibi görünüyor; yine de yazılıyor.
- Dört seviye, dört farklı kurulum biçimi.

**Koda bırakılan**

- Depo testlerinin derleme etiketiyle (`//go:build integration`) ayrılıp
  ayrılmayacağı. Ayrılırsa hızlı döngü korunur ama CI'da unutulabilir.
