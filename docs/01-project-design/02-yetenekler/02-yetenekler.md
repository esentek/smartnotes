# Yetenekler

Dokuz yetenek var: **yedi ürün yeteneği** ve **iki platform yeteneği**. Her
birinin `MUST` düzeyindeki tanımı `openspec/specs/<yetenek>/spec.md`
içindedir. Bu dosya yetenekleri sayar ve aralarındaki bağı gösterir —
senaryoları tekrarlamaz.

## Ürün yetenekleri

| Yetenek | Ne sağlar | Modül |
|---|---|---|
`user-auth` | Hesap, giriş, defterlerin yalıtımı | `identity` |
`topic-tree` | İç içe konu ağacı, dört statü, taşıma, dolu konu başlığı silme yasağı | `notes` |
`reading-notes` | Not: ad, kaynak linki, gövde, statü, taşıma, CRUD | `notes` |
`inline-annotations` | Seçime bağlı açıklama ipliği, renk, açılır görünüm | `notes` |
`skill-forms` | Etiketli skill çıktısını forma çevirme | `notes` |
`tag-index` | Açıklama etiketleri, alt ağaç taraması, sonuç sayfası | `notes` |
`note-sharing` | Not başına salt okunur paylaşım | `notes` |

## Platform yetenekleri

Bunlar kullanıcının gördüğü bir iş yapmıyor; uygulamanın ayakta durmasını
tanımlıyor. Ayrı sayılmalarının sebebi, bir ürün yeteneği gibi
değiştirilememeleri: biri bozulursa diğer yediden hiçbiri çalışmaz.

| Yetenek | Ne sağlar | Nerede |
|---|---|---|
`platform/service-lifecycle` | Açılış sırası, hazırlık sorgusu, sıralı kapanış | `cmd/server`, `pkg/httpserver` |
`platform/configuration` | Ayarların okunması, sırların ayrı tutulması, eksik ayarda açılmama | `pkg/config` |

İkisi de [01-foundation](../../../openspec/changes/archive/2026-12-07-01-foundation/proposal.md)
ile kuruldu.

## Bağımlılık yönü

```
                    user-auth
                        |
             her yetenek userId ile çalışır
                        |
                        v
                   topic-tree
                        |
              not bir konu başlığına bağlıdır
                        |
                        v
                   reading-notes
                     /      \
                    /        \
                   v          v
         inline-annotations   note-sharing
            /        \
           /          \
          v            v
    skill-forms     tag-index
```

Okunuşu:

- `user-auth` tabandır. Diğer altısı onsuz çalışmaz.
- `topic-tree` olmadan not eklenemez — not en az bir konu başlığına bağlıdır.
- `inline-annotations` nota bağlıdır; not silinirse açıklamaları da gider.
- `skill-forms` bir açıklama halkasının **içeriğini** biçimlendirir; açıklama
  olmadan tek başına anlamı yok.
- `tag-index` açıklamaların etiketlerini okur; konu ağacını da okur çünkü
  kapsamı alt ağaçla belirleniyor.
- `note-sharing` nota bağlıdır ama açıklamayı yalnızca **okutur**.

## Yeteneklerin kesiştiği yerler

Bu kesişmeler kod yazarken sorun çıkaran yerler; baştan yazılı olsun.

### Gövde düzenleme × açıklama konumu

Açıklama, gövdedeki bir **karakter aralığına** bağlıdır (başlangıç + uzunluk).
Gövde düzenlenince bu aralıklar kayar.

```
  ÖNCE:  "Aggregate bir tutarlılık sınırıdır"
                     start=10, length=11  -> "tutarlılık"

  Başa kelime eklendi:
  SONRA: "Bir Aggregate bir tutarlılık sınırıdır"
                         start=14 olmalı  -> kaydırma gerekir
```

Çözüm: gövde her değiştiğinde açıklama aralıkları yeniden hizalanır. Hizalanamayan
(metni tamamen silinmiş) açıklama için onay istenir.

Bu, `reading-notes` ile `inline-annotations` arasındaki en kırılgan bağ.

### Konu başlığı taşıma × etiket kapsamı

`tag-index` kapsamı "bu konu başlığı ve altındakiler" diye tanımlı. Bir konu başlığı başka bir
üst başlığa taşınırsa etiketlerin göründüğü kapsam da değişir — ayrı bir işlem
gerekmez, kapsam her sorguda yeniden hesaplanır.

### Paylaşım × statü

Bir notun **iki** statüsü olabilir: sahibinin statüsü ve alıcının statüsü. İkisi
birbirinden bağımsızdır. Sahibin notu Okunanlar'dayken alıcı kendi görünümünde
Okunacaklar seçebilir.

Bu yüzden statü, paylaşım kaydında da ayrıca saklanır.

### Paylaşım × salt okunurluk

Alıcı notu **değiştiremez** ve bu bir güvenlik sınırıdır — arayüzde düğmeyi
gizlemek yetmez, sunucu reddeder. Alıcının yapabildiği tek yazma işlemi kendi
statüsünü seçmektir.

## Kapsam dışı

Bilinçli olarak hiçbir yetenekte yok:

- Uygulama içinden dil modeli çağrısı
- Kullanıcının verdiği adrese istek atmak
- Video ya da resim dosyası yükleme
- Birlikte düzenleme, yorum, bildirim
- Halka açık paylaşım, keşif, arama motoru görünürlüğü
- Tekrar algoritması, sınav, puanlama
- Kullanıcının kendi skill şeması yazması (şemaları ürün tanımlar)
