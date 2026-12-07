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

```
  notes
    POST   /api/v1/notes                    oluştur
    GET    /api/v1/notes/:id                getir
    PATCH  /api/v1/notes/:id                içerik (ad, link, gövde)
    PUT    /api/v1/notes/:id/heading        taşı
    PUT    /api/v1/notes/:id/status         statü değiştir
    DELETE /api/v1/notes/:id                sil

  headings
    POST   /api/v1/headings                 oluştur
    PATCH  /api/v1/headings/:id             yeniden adlandır
    PUT    /api/v1/headings/:id/parent      taşı
    DELETE /api/v1/headings/:id             sil
    GET    /api/v1/tree                     ağacın tamamı

  annotations
    GET    /api/v1/notes/:id/annotations            listele
    POST   /api/v1/notes/:id/annotations            ekle
    DELETE /api/v1/annotations/:id                  sil
    POST   /api/v1/annotations/:id/turns            halka ekle
    PUT    /api/v1/annotations/:id/turns/:turnId    halkayı değiştir
    DELETE /api/v1/annotations/:id/turns/:turnId    halkayı sil
    POST   /api/v1/annotations/:id/tags             etiket tak
    DELETE /api/v1/annotations/:id/tags/:name       etiket kaldır

  tags
    GET    /api/v1/headings/:id/tags                dizin kapsamındaki etiketler
    GET    /api/v1/headings/:id/tags/:name/results  etiket sonuçları

  shares
    POST   /api/v1/notes/:id/shares         paylaş
    GET    /api/v1/notes/:id/shares         paylaşımları listele
    PUT    /api/v1/shares/:id/status        alıcının kendi statüsü
    DELETE /api/v1/shares/:id               paylaşımı kes

  identity
    POST   /api/v1/auth/register
    POST   /api/v1/auth/login
    POST   /api/v1/auth/logout
    GET    /api/v1/me
```

**Kaldırılan uçlar:**

| Uç | Niçin |
|---|---|
`POST /api/notes/fetch-title` | Dışa ağ çağrısı yasağı ([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)) |
`GET /api/statuses` | Hiçbir istemci çağırmıyor; dört sabit değeri ağdan sormanın anlamı yok |

**Yöntem seçimi ölçütü:**

```
  POST    yeni kayıt oluşturur
  PATCH   kaydın bir kısmını değiştirir (gönderilmeyen alan dokunulmaz)
  PUT     tek bir alanı ya da ilişkiyi belirli bir değere ayarlar
  DELETE  siler
  GET     okur, hiçbir şey değiştirmez
```

**Başarı kodları:** `POST` → `201`, `DELETE` → `204`, diğerleri → `200`.
`Serve`'e parametre olarak geçer ([ADR-0007](0007-inbound-port-ve-serve.md)).

**Hata gövdesi her uçta aynıdır** ([ADR-0014](0014-hata-yonetimi.md)):

```json
{ "code": "note.not_found", "message": "Not bulunamadı" }
```

**Alan adları `camelCase`** ve İngilizce: `headingId`, `sourceUrl`,
`recipientStatus`. İlk sürüm Go struct adlarını olduğu gibi (`PascalCase`)
döndürüyordu; istemci `n.ID`, `n.Title` okuyordu. Düzeltiliyor — JSON
sözleşmesi Go'nun alan adlarına bağlı olmamalı.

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

- Uç sayısı artıyor (25'ten 29'a).
- İstemcinin `api.js` dosyası ve çağrı noktaları yeniden yazılıyor.
- `PUT /notes/:id/status` gibi uçlar REST saflığı açısından tartışmalı;
  okunabilirlik tercih edildi.

**Koda bırakılan**

- `openapi.yaml` yazılıp yazılmayacağı. Kaynak olmayacak ama üretilmiş bir
  belge olarak değerli olabilir; ilk iş ucuyla birlikte kararlaşacak.
