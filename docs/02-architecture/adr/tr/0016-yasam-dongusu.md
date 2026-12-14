# ADR-0016 — Yaşam döngüsü: açılış, kapanış, sağlık

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0010](0010-veritabani.md), [ADR-0017](0017-yapilandirma.md), [ADR-0026](0026-manuel-dependency-injection.md)

## Bağlam

İlk sürümde yaşam döngüsü yoktu. `main.go` şöyle bitiyordu:

```go
log.Fatal(http.ListenAndServe(addr, api.New(svc)))
```

Üç eksik var. Birincisi: durdurma sinyali geldiğinde süreç anında ölüyor. Bir
kullanıcı "Kaydet"e bastıysa ve istek işlenirken süreç kapandıysa, kaydın olup
olmadığını bilemiyor.

İkincisi: index'ler hazır olmadan istek kabul ediliyor. `IF NOT EXISTS` şeması
`Open()` içinde koşuyordu ama başarısız olursa yine de HTTP başlıyordu.

Üçüncüsü: tek bir `/api/health` ucu var ve veritabanına bakmıyor. "Ayakta mı" ile
"istek alabilir mi" ayrımı yok.

## Karar

### Açılış sırası

ADR'nin öngördüğü sıra:

```
  1. yapılandırma oku          eksik zorunlu ayar varsa UYGULAMA AÇILMAZ
  2. log kur
  3. MongoDB'ye bağlan + ping
  4. EnsureIndexes()           başarısızsa UYGULAMA AÇILMAZ
  5. modülleri kur             identity, notes
  6. rotaları bağla
  7. HTTP sunucusunu başlat    istek almaya ANCAK burada başlar
```

Kodda **dördüncü ile beşinci adım yer değiştirdi** (`cmd/server/main.go`):

```
  1. Yapılandırma              eksik zorunlu ayar varsa UYGULAMA AÇILMAZ
  2. Log
  3. Veritabanı                bağlan + ping
  4. HTTP sunucusu             nesne kuruluyor, HENÜZ DİNLEMİYOR
  5. Koruma tablosu            oturum isteyen önekler (ADR-0013)
  6. Modüller                  identity, notes — rotalarını kendileri bağlıyor
  7. Index'ler                 EnsureIndexes; başarısızsa UYGULAMA AÇILMAZ
  7b. Bakım yolu               -rebuild-search verilmişse çalışıp ÇIKIYOR
  8. Dinlemeye başla           srv.Start — istek almaya ANCAK burada başlıyor
  9. Sinyal bekle / sıralı kapanış
```

Değişimin sebebi kodda yazılı: **hangi index'lerin kurulacağını modüller
söylüyor.** Her modül `Indexes` alanında kendi index kümesini veriyor,
`main.go` ikisini birleştirip tek seferde kuruyor. Index'ler önce kurulsaydı
`main.go` bütün index tanımlarını kendisi bilmek zorunda kalırdı — yani modül
sınırı delinirdi ([ADR-0004](0004-modul-siniri.md)).

ADR'nin asıl güvencesi bozulmadı: **index'ler kurulmadan hiçbir istek
alınmıyor.** 4. adımda yalnız sunucu nesnesi kuruluyor; dinleme 8. adımda
başlıyor ve 7. adım başarısız olursa oraya hiç gelinmiyor.

Koruma tablosunun 6. adımdan önce gelmesi de zorunlu: Fiber middleware'i kayıt
sırasına göre çalıştırıyor, tablo modülden sonra kurulsaydı rotaların
**arkasında** kalır ve hiçbir şeyi korumazdı. Bu, [ADR-0013](0013-kimlik-dogrulama-ve-oturum.md)
içindeki "önce kimlik doğrulama, sonra yetki" sırasının `main.go`'daki
karşılığı.

Tablo `/api/v1/auth` önekini serbest bırakıyor ve geri kalan her şeyi
`identityModule.RequireSession`'a sokuyor. `auth` önekinin serbest olması
zorunlu: giriş yapmak için giriş yapmış olmak gerekmiyor, `refresh` ve `logout`
da erişim jetonunun süresi dolmuşken çalışmak zorunda
([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).

Yeni bir korunan uç öneki eklenirse bu tabloya bakılmasına gerek yok — tablo
"`auth` dışındaki her şey korunur" diyor, yani varsayılan **kapalı**. Uç eklemek
onu kazara açmıyor.

**Index kurulumu, PostgreSQL'deki migration'ın karşılığıdır.** MongoDB'de şema
yok ama index var ve onlar olmadan `unique` kısıtı yok, TTL çalışmıyor, sorgular
tarama yapıyor ([ADR-0012](0012-kayit-sahipligi.md)). Hazır olmadan istek
kabul edilmez.

Herhangi bir adım başarısız olursa süreç sıfırdan farklı bir çıkış koduyla
sonlanır ve hangi adımda başarısız olduğu log'a yazılır. **Açılmayan bir
uygulama, yanlış cevap veren bir uygulamadan iyidir.**

### İki sağlık ucu

| Uç | Ne sorar | Veritabanına bakar | Kimlik ister |
|---|---|---|---|
`GET /health/live` | Süreç ayakta mı | **Hayır** | Hayır |
`GET /health/ready` | İstek alabilir mi | Evet — ping + index'ler kurulu | Hayır |

İkisi ayrı olmak zorunda, çünkü **"ayakta ama hazır değil" gerçek bir
durumdur**: açılışta index'ler kurulurken süreç ayaktadır ama istek kabul
etmemelidir. Tek uç bu iki durumu ayırt edemez.

`/health/ready` hazır değilse `503` döner ve `/health/live` aynı anda `200`
döndürmeye devam eder.

Bu uçlar istemci sözleşmesinin sürümlenen parçası değildir; `/api/v1` altında
durmazlar ([ADR-0022](0022-api-sozlesmesi.md)).

### Kapanış: graceful shutdown

```
   SIGTERM / SIGINT
          |
          v
   1. YENİ İSTEK ALMAYI KES
      Fiber dinlemeyi bırakır
          |
          v
   2. ÇALIŞAN İSTEKLERİ BEKLE
      app.ShutdownWithTimeout(10s)
          |
          v
   3. MONGO BAĞLANTISINI KAPAT
      client.Disconnect(ctx)
          |
          v
   4. ÇIKIŞ KODU
      temiz -> 0   |   süre doldu -> 1 (log'a yazılır)
```

**Sıra değiştirilemez: önce HTTP, sonra MongoDB.** Tersi olursa çalışan bir
istek veritabanı altından çekilmiş hâlde patlar.

**Süre sınırı zorunludur.** Sınır olmazsa sonsuza kadar bekleyen bir istek
süreci hiç kapatmaz; Docker zaten bir süre sonra `SIGKILL` gönderir ve sert
öldürür — o zaman graceful olmanın anlamı kalmaz. Süre dolarsa kesilir ama
**log'a yazılır**.

### Panik koruması

Fiber'ın `recover` middleware'i kurulur. Bir handler panikleyince süreç ölmez;
o istek `500` alır, panik yolu ve yığın izi log'a yazılır.

## Neden diğerleri değil

### Sinyal yakalamamak (ilk sürümün hâli)

`ListenAndServe` ve bitti. En az kod.

Elenme sebebi: her yeniden başlatmada yarım iş riski. Geliştirmede `Ctrl+C` ile
de yaşanıyor.

### Tek sağlık ucu

`GET /health` ve içinde veritabanı kontrolü.

Elenme sebebi: açılış sırasında veritabanı hazır değilken bu uç `503` döner ve
dışarıdan bakan biri "süreç ölmüş" sanır. Canlılık ve hazırlık ayrı sorular.

### Sağlık ucunun kimlik istemesi

İzleme aracının kimlik taşıması gerekir; ayrıca kimlik altyapısı bozulduğunda
sağlık ucu da cevap vermez hâle gelir.

### Index'leri elle kurmak (açılışta değil)

Kurulum betiğiyle bir kez kurmak. Üretimde yaygın yaklaşım.

Elenme sebebi: adımın atlanabilmesi. Açılışta koşarsa atlanamaz ve `EnsureIndexes`
fikri gereği yinelenebilir (idempotent) — var olanı yeniden kurmaz.

### Dış araçla graceful shutdown (Docker `stop_grace_period`)

Docker'ın bekleme süresi yalnızca `SIGKILL`'i geciktirir; uygulamanın çalışan
isteği bitirmesini sağlamaz. İkisi birlikte gerekir.

## Sonuçlar

**İyi yönü**

- Yarım iş bırakma riski kalkıyor.
- Index'ler hazır olmadan istek gelmiyor; anlaşılmaz veritabanı hatası yerine
  açılmayan uygulama.
- İzleme "ayakta ama hazır değil" durumunu görebiliyor.
- Bir handler panikleyince uygulama ayakta kalıyor.

**Bedeli**

- `main.go` uzuyor: sinyal dinleme, sıralı kapanış, çıkış kodu.
- Kapanış süresi bir ayar daha.
- `EnsureIndexes` her açılışta koşuyor; index sayısı artarsa açılış biraz uzar.

**Koda bırakılan**

- Kapanış süresinin yapılandırmadan mı okunacağı yoksa sabit mi olacağı.

  **Kod şöyle bağladı — yapılandırmadan.** `server.shutdown_timeout`,
  varsayılan `10s`. `docker-compose.yml` içindeki `stop_grace_period` bundan
  **büyük** olmak zorunda; küçük olsaydı Docker uygulamayı kapanışını
  bitirmeden öldürürdü ve graceful olmanın anlamı kalmazdı.

- `/health/ready` içindeki index kontrolünün gerçekten index listesini mi
  sorgulayacağı, yoksa açılışta kurulduğunu bir bayrakta mı tutacağı. İkincisi
  ucuz, birincisi dürüst. Kod yazılırken karara bağlanacak.

  **Kod dürüst olanı seçti — her istekte gerçek kontrol.** `/health/ready`
  her çağrıda veritabanına `Ping` atıyor:

  ```go
  Ready: func(c fiber.Ctx) error {
      return store.Ping(c.Context())
  },
  ```

  Bayrak tutulsaydı yalnız açılışı yansıtırdı; oysa sorulan soru "şu an istek
  alabilir miyim". Bağlantı sonradan koparsa bayrak yalan söylerdi.

  Kontrolün kapsamı ADR'nin yazdığından **dar**: index listesi sorgulanmıyor,
  yalnız bağlantı kontrol ediliyor. Index'ler açılışta kurulmadan sunucu zaten
  dinlemeye başlamadığı için ayrıca sorgulamanın bir şey eklemediği
  değerlendirildi.

  Hata hâlinde yanıt `503` ve gövdesi `{"status":"hazir-degil","reason":"veritabani"}` —
  hatanın metni **girmiyor**, çünkü bağlantı dizgesi ya da sunucu adı sızabilirdi.
