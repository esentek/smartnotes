# ADR-0022 — API sözleşmesi ve sürümleme

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0008](0008-use-case-yerlesimi.md), [ADR-0014](0014-hata-yonetimi.md), [ADR-0025](0025-istemci-agaclari.md)

## Bağlam

İlk sürümün uç listesi `/api/...` altında, sürümsüz ve bazı uçları çok işli:

```
  PATCH /api/notes/:id    -> başlık, link, gövde, dizin, statü — beşi birden
```

[ADR-0008](0008-use-case-yerlesimi.md) handler'ları ince böldü. Uçların da buna
göre bölünmesi gerekiyor, aksi halde tek uç beş handler'a dallanır ve `Serve`
kalıbı bozulur.

Kullanıcı "mevcut arayüz aynı olsun" dedi ve bu **kullanıcının gördüğü ekran**
anlamında yorumlandı — ekranlar, düzen, akışlar değişmiyor; HTTP sözleşmesi
yeniden tasarlanıyor ve istemcinin çağrı noktaları güncelleniyor.

## Karar

**Taban yol: `/api/v1`.** Sürüm numarası yolda durur.

Sağlık uçları sözleşmenin parçası değildir ve bu taban yolun **dışındadır**:
`/health/live`, `/health/ready` ([ADR-0016](0016-yasam-dongusu.md)).

**Bir uç bir iş yapar.** Çok işli `PATCH` uçları yazılmaz:

ADR yazıldığında 29 uç öngörülmüştü. Bugün **60 uç** var: paylaşım yazılmadı,
dizin terimi `topic` oldu ([ADR-0031](0031-konu-basligi-terimi.md)) ve bölüm,
arama, resim, dil notu, hesap yönetimi sonradan eklendi.

```
  identity (10)
    POST   /api/v1/auth/register                     201 + çerez
    POST   /api/v1/auth/login                        200 + çerez
    POST   /api/v1/auth/refresh                      200 + çerez
    POST   /api/v1/auth/logout                       204 + çerez siler
    POST   /api/v1/auth/verification-codes           kod iste (ADR-0030)
    POST   /api/v1/auth/password-reset-codes         sıfırlama kodu iste
    POST   /api/v1/auth/password-reset               kodla şifre sıfırla
    POST   /api/v1/account/password                  şifre değiştir
    PATCH  /api/v1/account/display-name              görünen ad
    GET    /api/v1/me                                 kim olduğumu söyle

  topics (7)
    GET    /api/v1/topics                             ağacın tamamı
    POST   /api/v1/topics                             oluştur
    GET    /api/v1/topics/:id/subtree                 alt ağaç
    PATCH  /api/v1/topics/:id/name                    yeniden adlandır
    PATCH  /api/v1/topics/:id/parent                  taşı
    DELETE /api/v1/topics/:id                         sil (yalnız boşsa)
    GET    /api/v1/topics/:id/notes                   dizindeki notlar

  notes (12)
    POST   /api/v1/notes                              oluştur
    GET    /api/v1/notes/:id                          getir
    GET    /api/v1/notes/counts                       statüye göre sayım
    GET    /api/v1/notes/summary                      masa özeti
    GET    /api/v1/notes/search                       ara (ADR-0035)
    PATCH  /api/v1/notes/:id/title                    başlık
    PATCH  /api/v1/notes/:id/body                     gövde
    PATCH  /api/v1/notes/:id/status                   statü
    PATCH  /api/v1/notes/:id/topic                    taşı
    POST   /api/v1/notes/:id/sources                  kaynak ekle
    DELETE /api/v1/notes/:id/sources/:sourceId        kaynak çıkar
    DELETE /api/v1/notes/:id                          sil

  notun açıklamaları (9)
    POST   /api/v1/notes/:id/annotations
    POST   .../annotations/:annotationId/turns              halka ekle
    PATCH  .../annotations/:annotationId/turns/:turnId      halka değiştir
    DELETE .../annotations/:annotationId/turns/:turnId      halka sil
    PUT    .../annotations/:annotationId/form               dil notu
    PUT    .../annotations/:annotationId/turns/:turnId/layout
    PUT    .../annotations/:annotationId/part-order
    POST   .../annotations/:annotationId/tags              etiket tak
    DELETE .../annotations/:annotationId/tags/:tag         etiket kaldır

  bölümler ve bölüm açıklamaları (17)      ADR-0036
    GET    /api/v1/notes/:id/sections
    POST   /api/v1/notes/:id/sections
    GET    /api/v1/notes/:id/sections/:sectionId
    GET    /api/v1/notes/:id/sections/:sectionId/referrers
    PATCH  .../sections/:sectionId/title · body · order
    DELETE /api/v1/notes/:id/sections/:sectionId
    ... + notun açıklama uçlarının AYNISI, arada bir
        `sections/:sectionId` daha (9 uç)

  tags · files · statüler (5)
    GET    /api/v1/tags                               etiket rayı
    GET    /api/v1/tags/:tag                          etiket sonuçları
    POST   /api/v1/notes/:id/images                   resim yükle (ADR-0033)
    GET    /api/v1/files/:id                          resmi getir
    GET    /api/v1/reading-statuses                   dört statü
```

İki adres kalıbı dikkat çekiyor ve ikisinin de sebebi
[ADR-0012](0012-kayit-sahipligi.md):

**Açıklama uçları notun altında**, kendi kökünde değil
(`/notes/:id/annotations/...`, `/annotations/:id` değil). Açıklama notun
kaydının içinde yaşıyor ([ADR-0011](0011-dokuman-sinirlari.md)); kendi köküne
konsaydı sahiplik her sorguda önce notu aramayı gerektirirdi.

**Bölüm açıklamaları bir kat daha derinde** (`/notes/:id/sections/:sectionId/annotations/...`).
Aynı sebep, bir seviye aşağısı.

**Açıklama silme ucu YOK** — ne notta ne bölümde. İstemci gövdeden işareti
kaldırıyor, gövde yazma yolu da karşılığı kalmamış açıklamayı kendisi
düşürüyor. Ayrı bir silme ucu olsaydı işaret ile kayıt iki ayrı istekle
silinirdi ve arada biri başarısız olunca ikisi ayrı düşerdi.

**Kaldırılan uçlar:**

| Uç | Niçin |
|---|---|
`POST /api/notes/fetch-title` | Dışa ağ çağrısı yasağı ([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)) |
`GET /api/statuses` | Hiçbir istemci çağırmıyor; dört sabit değeri ağdan sormanın anlamı yok |

> **İkinci satır geri geldi.** Bugün `GET /api/v1/reading-statuses` var ve dört
> statüyü dönüyor. Geri gelme sebebi ADR'nin gerekçesini çürütüyor: istemci
> değerleri sabit olarak yazdığında, sunucudaki dört değerle istemcideki dört
> değerin **aynı kalması** kimsenin denetlemediği bir anlaşmaya kalıyordu. Uç
> bir doğruluk kaynağı: statü eklendiği gün istemci onu kendiliğinden görüyor.
> Maliyeti açılışta tek bir istek.

**Yöntem seçimi ölçütü:**

```
  POST    yeni kayıt oluşturur
  PATCH   kaydın bir kısmını değiştirir (gönderilmeyen alan dokunulmaz)
  PUT     tek bir alanı ya da ilişkiyi belirli bir değere ayarlar
  DELETE  siler
  GET     okur, hiçbir şey değiştirmez
```

> **Kodda `PATCH` ile `PUT` arasındaki sınır kaydı.** ADR "tek bir alanı
> ayarlamak" için `PUT` diyordu; kodda tek alan yazan uçların hepsi `PATCH`
> oldu (`/title`, `/body`, `/status`, `/topic`, `/name`, `/parent`, `/order`,
> `/display-name`). `PUT` yalnız **bir nesnenin tamamını** değiştiren üç uçta
> kaldı: `/form`, `/turns/:turnId/layout`, `/part-order`.
>
> Yeni ölçüt daha tutarlı: gönderilen şey bir **alan** ise `PATCH`, bir
> **nesnenin tamamı** ise `PUT`. `PUT`'un HTTP'deki anlamı da bu — gönderilen
> gövde kaynağın yeni hâlinin tamamıdır.

**Başarı kodları:** `POST` → `201`, `DELETE` → `204`, diğerleri → `200`.
`Serve`'e parametre olarak geçer ([ADR-0007](0007-inbound-port-ve-serve.md)).

> **`DELETE` ikiye ayrıldı.** Kural şu oldu:
>
> ```
>   DELETE üst düzey bir KAYDI siliyorsa          -> 204, gövde yok
>     /topics/:id · /notes/:id · /sections/:sectionId
>
>   DELETE bir kaydın PARÇASINI siliyorsa         -> 200, kaydın yeni hâli
>     halka · etiket · kaynak
> ```
>
> Sebep istemci tarafında: bir halka silindiğinde ekranda ipliğin kalan hâli
> yeniden çiziliyor, bir etiket silindiğinde hem iplik hem etiket rayı. `204`
> dönseydi istemci silmenin hemen ardından bir `GET` daha atmak zorunda
> kalırdı — iki istek, arada bir an için eski ekran.

**Hata gövdesi her uçta aynıdır** ([ADR-0014](0014-hata-yonetimi.md)):

```json
{ "code": "note.not_found", "message": "Not bulunamadı" }
```

**Alan adları `camelCase`** ve İngilizce: `topicId`, `parentId`, `sectionId`,
`annotationId`, `selectedText`, `displayName`. İlk sürüm Go struct adlarını
olduğu gibi (`PascalCase`) döndürüyordu; istemci `n.ID`, `n.Title` okuyordu.
Düzeltildi — JSON sözleşmesi Go'nun alan adlarına bağlı değil.

> ADR bu üç örneği vermişti: `headingId`, `sourceUrl`, `recipientStatus`.
> Üçü de bugün yok. `headingId` → `topicId` oldu
> ([ADR-0031](0031-konu-basligi-terimi.md)); tek alanlı `sourceUrl` yerini
> `sources` listesine bıraktı (bir notun birden çok kaynağı olabiliyor; eski
> alan okuma yolunda hâlâ tanınıyor ve ilk yazmada listeye çevriliyor);
> `recipientStatus` paylaşımla birlikte hiç yazılmadı.
>
> Kural korundu: bugün de hiçbir JSON alanı Go alan adıyla aynı değil, her
> biri `json:` etiketiyle açıkça veriliyor.

**Sürüm kırılırsa `/api/v2` açılır**, `/api/v1` yerinde düzeltilmez. Şimdilik
tek sürüm var ve tek istemci ona konuşuyor.

## Neden diğerleri değil

### Sürümsüz `/api` (ilk sürümün hâli)

Tek istemci varken sürüm fazla görünüyor.

Elenme sebebi: üç istemci hedefleniyor ([ADR-0025](0025-istemci-agaclari.md)) ve
masaüstü istemci kullanıcının makinesinde eski sürümde kalabiliyor. Sürümü
sonradan eklemek bütün yolları değiştirmek demek; baştan koymak bedava.

### Mevcut 27 ucu korumak

İstemci hiç değişmez.

Elenme sebebi: `PATCH /notes/:id`'nin beş işi yapmaya devam etmesi gerekirdi ve
[ADR-0008](0008-use-case-yerlesimi.md)'in ince handler kararı anlamsız kalırdı.
Tek uç beş handler'a dallanırsa `Serve` kalıbı kullanılamaz.

İstemci tarafındaki bedel küçük: `web/src/api.js` 56 satır ve `App.jsx`'te
yaklaşık yirmi çağrı noktası var. Ekranlar değişmiyor.

### Her şeyi `POST` ile yapmak (RPC tarzı)

`POST /api/v1/notes.changeStatus`. Yöntem seçimi tartışması bitiyor.

Elenme sebebi: önbellekleme, yeniden denenebilirlik ve okunabilirlik kaybı.
`GET` olan bir ucun hiçbir şey değiştirmediği HTTP'nin verdiği bir garanti.

### GraphQL

Elenme sebebi [ADR-0003](0003-go-ve-fiber.md) içinde: istemci tek ve sorguları
sabit.

### OpenAPI şemasını kaynak almak (şemadan kod üretmek)

Sözleşmeyi `openapi.yaml` içinde tutup sunucu ve istemci kodunu üretmek.

Elenme sebebi: üretilmiş kod ile `Serve[I,O]` kalıbı çakışıyor; üretici kendi
controller'larını yazmak istiyor. Sözleşme kodda (rota tablosu + istek/yanıt
tipleri) yaşıyor.

## Sonuçlar

**İyi yönü**

- Bir ucun ne yaptığı adresinden okunuyor: `PUT /notes/:id/status`.
- Her uç tek handler'a bağlı; `Serve` kalıbı bozulmuyor.
- Sürüm yolda; ikinci bir istemci geldiğinde kırılma yönetilebiliyor.
- JSON alan adları Go'dan bağımsız.

**Bedeli**

- Uç sayısı artıyor. ADR 25'ten 29'a çıkacağını yazmıştı; **60 oldu.** Artışın
  tamamı yeni yetenekten: bölüm 17, hesap yönetimi 3, arama 1, resim 2, dil
  notu 6. "Bir uç bir iş yapar" kuralının doğrudan sonucu ve kabul edilen
  bedeli.
- İstemcinin API dosyası ve çağrı noktaları yeniden yazılıyor. Bugünkü
  karşılığı `frontend/src/api/client.js`.
- `PATCH /notes/:id/status` gibi uçlar REST saflığı açısından tartışmalı;
  okunabilirlik tercih edildi.

**Koda bırakılan**

- `openapi.yaml` yazılıp yazılmayacağı. Kaynak olmayacak ama üretilmiş bir
  belge olarak değerli olabilir; ilk iş ucuyla birlikte kararlaşacak.

  **Kod şöyle bağladı — yazılmadı.** Depoda hiç OpenAPI dosyası yok.
  Sözleşmenin yaşadığı yer iki dosya: rota tabloları
  (`modules/*/internal/api/server.go`) ve istek/yanıt tipleri
  (`application/response.go` ile `<UseCase>Request` tipleri).

  **Bu madde hâlâ açık ve 60 uçta ağırlığı arttı.** Uç listesini okumak için
  iki Go dosyası taramak gerekiyor; bu ADR'nin kendisi de o yüzden eskimişti.
  Elle yazılacak bir OpenAPI dosyası ikinci bir doğruluk kaynağı olurdu —
  doğru çözüm rota tablosundan üretmek, ama o bir change konusu.
