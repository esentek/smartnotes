# Yetenekler

On dört yetenek var: **on iki ürün yeteneği** ve **iki platform yeteneği**.
On ikisinin `MUST` düzeyindeki tanımı `openspec/specs/<yetenek>/spec.md`
içindedir; `note-sharing` sürüm 1'in dışında bırakıldı, spec'i yok.

Bu dosya yetenekleri sayar ve aralarındaki bağı gösterir — senaryoları tekrarlamaz.

## Ürün yetenekleri

| Yetenek | Ne sağlar | Modül | Durum |
|---|---|---|---|
`user-auth` | Hesap, giriş, defterlerin yalıtımı | `identity` | çalışıyor |
`topic-tree` | İç içe konu ağacı, dört statü, taşıma, dolu konu başlığı silme yasağı | `notes` | çalışıyor |
`reading-notes` | Not: ad, kaynak linki, gövde, statü, taşıma, CRUD | `notes` | çalışıyor |
`note-sections` | Notun ayrı sayfaları: bölüm kaydı, sıra, kendi gövdesi ve açıklamaları | `notes` | çalışıyor |
`section-navigation` | Sayfalar arası gezinme: bölüm kutusu, ağaçtaki sayfa satırları, gövdeden türeyen ara başlık | `notes` | çalışıyor |
`section-references` | Gövdedeki seçili metinden başka bir bölüme bağ | `notes` | çalışıyor |
`inline-annotations` | Seçime bağlı açıklama ipliği, renk, açılır görünüm | `notes` | çalışıyor |
`tag-index` | Açıklama etiketleri, defter çapında tarama, sonuç sayfası | `notes` | çalışıyor |
`note-search` | Başlık, gövde ve açıklama kapsamlarında arama, Türkçe metin dizini | `notes` | çalışıyor |
`skill-forms` | Yapıştırılan skill çıktısını dil notuna çevirme | `notes` | çalışıyor |
`account-management` | Hesap sayfası: kullanıcı bilgileri, defter özeti, şifre değiştirme | `identity` + `notes` | çalışıyor |
`note-sharing` | Not başına salt okunur paylaşım | `notes` | **sürüm 1 dışı** |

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
  user-auth                            taban: her yetenek userId ile calisir
     |
     v
  topic-tree                           not bir konu basligina baglidir
     |
     v
  reading-notes                        notun kendisi birinci sayfadir
     |
     +--> note-sections                sonraki sayfalar
     |       |
     |       +--> section-navigation    sayfalar arasinda gezinme
     |       +--> section-references    sayfadan sayfaya bag
     |
     +--> inline-annotations           bir sayfanin govdesine bagli
     |       |
     |       +--> tag-index             etiket, kapsami defterin tamami
     |       +--> skill-forms           aciklamanin icerigini bicimlendirir
     |
     +--> note-search                  not ve bolum govdelerini okur
     |
     +--> note-sharing                 notu salt okunur gosterir
```

Okunuşu:

- `user-auth` tabandır. Diğer onu onsuz çalışmaz.
- `topic-tree` olmadan not eklenemez — not en az bir konu başlığına bağlıdır.
- `note-sections` nota bağlıdır: bölüm notun bir sonraki sayfasıdır, notun
  kendisi birinci sayfadır (ADR-0036). Not silinirse bölümleri de gider.
- `section-navigation` ve `section-references` bölüm olmadan tek başına
  anlamsızdır: biri sayfalar arasında gezinmeyi, öbürü bir sayfadan öbürüne
  bağ vermeyi sağlar.
- `inline-annotations` bir **sayfaya** bağlıdır — o sayfa notun kendisi ya da
  bir bölümü olabilir; sayfa silinirse açıklamaları da gider.
- `skill-forms` bir açıklama halkasının **içeriğini** biçimlendirir; açıklama
  olmadan tek başına anlamı yok.
- `tag-index` yalnız açıklamaların etiketlerini okur. Konu ağacını OKUMAZ:
  kapsamı defterin tamamıdır. Eşleşme hangi sayfada bulunduğunu yazar.
- `note-search` notun ve bölümlerin düz metnini okur; her sayfa kendi sonuç
  satırını üretir.
- `note-sharing` nota bağlıdır ama açıklamayı yalnızca **okutur**.

## Yeteneklerin kesiştiği yerler

Bu kesişmeler kod yazarken sorun çıkaran yerler; baştan yazılı olsun.

### Gövde düzenleme × açıklama konumu

**Bu kesişme ADR-0032 ile ortadan kalktı.**

Önceki plan şuydu: açıklama gövdedeki bir **karakter aralığına** bağlanır
(başlangıç + uzunluk), gövde düzenlenince aralıklar kayar ve her
değişiklikte yeniden hizalanır. Hizalanamayan açıklama için onay istenir.

```
  ESKI PLAN
  ONCE:  "Aggregate bir tutarlilik siniridir"
                     start=10, length=11  -> "tutarlilik"
  Basa kelime eklendi:
  SONRA: "Bir Aggregate bir tutarlilik siniridir"
                         start=14 olmali  -> kaydirma gerekiyordu
```

Gövde artık biçimli bir belge ve editörün (TipTap/ProseMirror) **işaret**
sistemi var. İşaretler metne **yapışık** yaşıyor: başa kelime eklendiğinde
işaret metinle birlikte kendiliğinden kayıyor.

```
  SIMDI
  aciklama = metne yapisik bir isaret
  govde duzenlenince isaret KENDILIGINDEN kayiyor
  -> yeniden hizalama kodu YOK
```

İki şey bundan düştü: aralık tabanlı saklama ve `Realign`. Eski arka uçtan
taşınacaklar listesinde duran `Realign` artık taşınmayacak.

Geriye kalan tek kırılgan nokta: **metni tamamen silinen açıklama.**
İşaret metinle birlikte gittiğinde açıklamanın bağı kopuyor; o hâlde ne
yapılacağı `inline-annotations` fazında karara bağlanacak.

### Konu başlığı taşıma × etiket kapsamı

**Bu kesişme 08'de ortadan kalktı.**

Önceki plan şuydu: `tag-index` kapsamı "bu konu başlığı ve altındakiler".
Bir konu başlığı taşınınca etiketlerin göründüğü kapsam da değişecekti.

Kapsam artık defterin tamamı. Etiketin işi uzaktaki iki cümleyi
birleştirmek; kapsamı bir dala sıkıştırmak tam o bağı kesiyordu. Konu
başlığı taşımak etiketlere hiç dokunmuyor, iki yetenek birbirini
görmüyor.

### Bölüm × arama ve etiket

Bölüm ayrı bir kayıt olunca "notun gövdesi" kavramı **"sayfanın gövdesi"**
oluyor; bu üç yeri birden etkiliyor:

- **Arama.** Her sayfa kendi sonuç satırını üretiyor. Aynı söz notta ve bir
  bölümünde geçiyorsa **iki** sonuç dönüyor, ve sonuç satırı hangi sayfada
  bulunduğunu yazmak zorunda. Satırın kimliği bölümü taşımazsa not satırıyla
  bölüm satırı birbirini eziyor.
- **Etiket.** Etiket dizini iki koleksiyonu birlikte taramak zorunda; etiket
  rayı notun bütün sayfalarının etiketlerini bir arada gösteriyor.
- **Silme sırası.** İşlem (transaction) yok (ADR-0010). Not önce, bölümler
  sonra siliniyor: sahipsiz kalan bölüm görünmez, ama bölümsüz kalan not
  kullanıcıya boş bir sayfa gösterirdi.

### Paylaşım × her şey — yazılmadı

Aşağıdakiler `note-sharing` yazıldığında çözülmesi gereken kesişmeler. Burada
duruyorlar çünkü **tasarımın parçası**; yapılmamış olan spec ve kod.

- **Statü.** Bir notun iki statüsü olur: sahibinki ve alıcınınki. İkisi
  bağımsız; sahibin notu Okunanlar'dayken alıcı Okunacaklar seçebilmeli. Yani
  statü notun üstünde değil, paylaşım kaydının üstünde durmak zorunda.
- **Salt okunurluk.** Alıcı notu değiştirememeli ve bu bir **güvenlik
  sınırı**: arayüzde düğmeyi gizlemek yetmez, sunucunun reddetmesi gerekir.
  ADR-0012'nin "her sorgu kullanıcı kimliğiyle" kuralı, "her sorgu kullanıcı
  kimliği VE erişim seviyesiyle" hâline gelir.
- **Yer.** Konu ağacı sahibin ağacı; paylaşılan not oraya girmez.

## Kapsam dışı

Bilinçli olarak hiçbir yetenekte yok:

- Uygulama içinden dil modeli çağrısı
- Kullanıcının verdiği adrese istek atmak
- Video ya da resim dosyası yükleme
- Birlikte düzenleme, yorum, bildirim
- Halka açık paylaşım, keşif, arama motoru görünürlüğü
- Tekrar algoritması, sınav, puanlama
- Kullanıcının kendi skill şeması yazması (şemaları ürün tanımlar)
