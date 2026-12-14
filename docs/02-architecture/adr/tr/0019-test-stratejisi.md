# ADR-0019 — Test stratejisi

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

Kodda **beşinci bir seviye** oluştu: ADR'nin saymadığı **uç testi**. Fiber
uygulaması bellekte kuruluyor ve gerçek HTTP isteği `app.Test(...)` ile
gönderiliyor:

```
  5. UÇ TESTİ              api/ katmanı — rota, bind, durum kodu
     kurulum: bellekteki Fiber uygulaması + sahte handler ya da sahte depo
     hız: milisaniye
     neyi kanıtlar: adres doğru handler'a gidiyor mu, istek doğru bağlanıyor mu,
                    hangi durum kodu dönüyor
```

Dokuz dosyada var: `modules/*/internal/api/*_test.go`, `pkg/httpserver/*_test.go`
ve `cmd/server/*_test.go`. Gerekmesinin sebebi `Serve`'ün kendisi: rota
tablosunda yanlış tip parametresi ya da yanlış durum kodu yazmak derleme
hatası vermiyor, yalnız yanlış çalışıyor
([ADR-0007](0007-inbound-port-ve-serve.md)). `cmd/server/notes_guard_test.go`
ayrıca koruma tablosunu denetliyor: korunması gereken bir uç önekinin kazara
açık kalmadığını kanıtlıyor.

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

**Her spec senaryosunun bir testi vardır.** İlk sürümün iyi yapılmış tarafı
korunur: bir spec senaryosu karşılıksız kalmaz. Eşleşme test **adından** değil,
testin üstündeki Türkçe yorumdaki spec atfından okunur; ad İngilizcedir
([ADR-0024](0024-kod-ve-belge-dili.md)). Böylece spec metni değişince fonksiyon
adını değiştirmek gerekmiyor.

**Mimari testi kendi testine sahiptir.** `pkg/archcheck` kuralı uyguluyor; o
paketin de testleri var ve bilerek bozulmuş örneklerde ihlali yakaladığını
kanıtlıyor. Hiç ihlal yakalamayan bir denetleyici, olmayandan kötüdür
([ADR-0005](0005-katmanlar.md)).

**İstemci tarafı:** metin ayrıştırma ve biçimlendirme mantığı
([ADR-0021](0021-istemci-guvenligi.md)) saf fonksiyon olarak yazılır ve test
edilir. Bileşen testi şimdilik yazılmaz.

> **Bileşen testi yazıldı.** Bugün istemci tarafında 33 test dosyası ve 667
> test var; `vitest` artı `@testing-library/react` ile koşuyorlar. Saf
> fonksiyon testleri (`.test.js`) ile bileşen testleri (`.test.jsx`) ayrı
> uzantıda duruyor — 9'u saf fonksiyon (`.test.js`), 24'ü bileşen
> (`.test.jsx`).
>
> Kararın değişme sebebi pratikti: hesap sayfası, giriş formu ve konu ağacı
> gibi parçaların davranışı saf fonksiyona ayrılamıyordu. `src/security.test.jsx`
> ayrıca bir nöbetçi: kaynak ağacında `dangerouslySetInnerHTML` ya da
> `innerHTML` geçmediğini kanıtlıyor ([ADR-0021](0021-istemci-guvenligi.md)).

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

  **Kod şöyle bağladı — ayrılmadı.** Ağaçta hiç `//go:build` etiketi yok;
  `go test ./...` her şeyi koşuyor. Ayrılmamasının sebebi ADR'nin kendi
  yazdığı risk: etiketli test CI'da unutulabilir ve unutulduğunda hiç kimse
  farketmez.

  Bedeli ölçüldü ve gerçek: `modules/notes/internal/infrastructure` paketi tek
  başına Go'nun varsayılan 10 dakikalık test süresini aşıyor. Bu yüzden
  `.github/workflows/ci.yml` testi `go test ./... -timeout 40m` ile koşuyor;
  varsayılan süreyle koşsaydı hat her seferinde zaman aşımına düşerdi.
  Derleme hattının kendisi [ADR-0038](0038-guvenlik-basliklari-ve-tarama.md)
  ile geldi.

  Gerçek MongoDB konteyneri dört pakette kuruluyor: iki modülün
  `infrastructure`'ı, `pkg/mongodb` ve `pkg/archcheck`.
