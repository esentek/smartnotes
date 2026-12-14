# ADR-0036 — Not bölümleri ve sayfalar

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-12
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi + dil / terim
- **İlgili:** [ADR-0011](0011-dokuman-sinirlari.md), [ADR-0012](0012-kayit-sahipligi.md), [ADR-0024](0024-kod-ve-belge-dili.md), [ADR-0031](0031-konu-basligi-terimi.md), [ADR-0032](0032-zengin-metin-govde.md)

## Bağlam

Notun tek bir gövdesi vardı. Uzun bir makalenin okuma notuna dönüştüğünde o
gövde sonsuza uzuyor ve kullanıcının tek seçeneği aşağı kaydırmak oluyor.

Geliştiricinin itirazı şuydu: bu bir web uygulaması değil, Word dosyası.
Tarayıcıda çalışan bir defterin sayfaları olur; bir makalenin bölümleri ayrı
sayfalarda okunur.

İki yol vardı:

```
A  TURETILEN BOLUM
   Not tek govde kalir. Govdedeki `heading` dugumleri
   bolum sayilir. Bolum listesi govdeden okunur.
   Hicbir sey ayrica saklanmaz.

   Sonuc: tek, uzun, kaydirilan sayfa.

B  KAYITLI BOLUM
   Bolumun kendi kaydi, kendi sirasi, kendi govdesi var.
   Her bolum bir SAYFA.

   Sonuc: sayfalar arasinda gezinilen bir defter.
```

A ucuzdu ve hiçbir spec'e dokunmuyordu. Reddedildi: ürün hedefi "tarayıcıda
okunan defter", A ise "aşağı kaydırılan belge" üretiyor. Ucuz olması yanlış
ürünü doğru yapmıyor.

Dört kısıt seçeneği daraltıyordu:

```
ADR-0011   not = tutarlilik siniri. Aciklama, halka ve etiket
           notun icinde gomulu yasiyor.

ADR-0032   govde bicimli bir belge ve sunucuda beyaz listesi var.
           Yeni bir govde turu icat edilemez.

goc        mekanizmasi YOK. Var olan notlarin govdesi
           tasinamaz.

sozluk     ayirici kural: "baslik" konu agacina aittir,
           "ad" nota aittir. "ust baslik" ve "alt baslik"
           ikisi de konu agacinin terimi.
```

## Karar

**1 — Bölüm kendi kaydıdır, türetilmez.** Her bölümün kimliği, sırası, adı ve
gövdesi vardır. Bir bölüm bir **sayfadır**; bölüme tıklamak sayfa değiştirir.

**2 — Notun kendisi birinci sayfadır.** Notun gövdesi kalkmıyor. Birinci
sayfanın adı notun adıdır, gövdesi notun bugünkü gövdesidir. Bölümler ikinci
sayfadan başlar.

```
Deneme 1 (not)
 |
 +-- SAYFA 1   adi "Deneme 1", govdesi notun govdesi
 |     |-- ara baslik
 |     |-- ara baslik
 |
 +-- SAYFA 2   bolum "Aggregate", kendi govdesi
 |     |-- ara baslik
 |
 +-- SAYFA 3   bolum "Kaynaklar", kendi govdesi
```

**3 — Bölümler düzdür, iç içe geçmez.** Bölüm içinde bölüm yok. Derinlik sayfa
içinde ara başlıkla sağlanır. Gerekçe: bir bölüm sayfa demekse, "sayfa içindeki
sayfa" diye bir şey yok.

**4 — Ara başlık türetilir, saklanmaz.** Sayfanın gövdesindeki `heading`
düğümleri (seviye 1–3, ADR-0032'de zaten beyaz listede) ara başlıktır. Listesi
her çizimde gövdeden okunur. Ara başlığa tıklamak sayfa değiştirmez, sayfayı
kaydırır.

**5 — Gövde tek tiptir.** Bölümün gövdesi notun gövdesiyle aynı belge tipidir ve
aynı sunucu beyaz listesinden geçer. ADR-0032'nin kuralları bölüm gövdesi için
de aynen geçerli. İkinci bir gövde türü yazılmaz.

**6 — Sıra saklanır, numara türetilir.** Kullanıcı numara yazmaz. Saklanan şey
bölümün sırasıdır; görünen `1. · 2. · 3.` o sıradan hesaplanır. Sıra
değiştirilebilir; numaralar kendiliğinden kayar.

**7 — Terim.** Türkçe **bölüm**, İngilizce **`Section`**. Kullanıcının yazdığı
ad **bölüm adı** / `Section.Title` — "not adı" ile aynı kalıp. Sayfanın
gövdesindeki başlık **ara başlıktır**.

| Yer | Türkçe | İngilizce |
|---|---|---|
| Notun ayrı sayfası | bölüm | `Section` |
| Bölümün kullanıcı tarafından yazılan adı | bölüm adı | `Section.Title` |
| Bölümün gövdesindeki başlık | ara başlık | gövdedeki `heading` düğümü |
| Konu ağacındaki düğüm (değişmedi) | konu başlığı | `Topic` |

Arayüzde düğme metni "Bölüm ekle" olur. "Bölüm başlığı" bileşik hâli kodda ve
belgede kullanılmaz: "başlık" kelimesi konu ağacına ayrılmış durumda.

## ADR-0031 ve sözlükten ne düşüyor, ne duruyor

**ADR-0031'in hiçbir maddesi düşmüyor.** Konu başlığı / `Topic`, üst başlık,
alt başlık, konu ağacı — hepsi aynen yürürlükte ve hepsi yalnız konu ağacını
anlatıyor. Bu ADR konu ağacına dokunmuyor; notun **içini** bölüyor.

**Sözlüğün ayırıcı kuralı daralıyor.** Eski hâli "başlık konu ağacına aittir"
diyordu. Yeni hâli:

```
ESKI   "baslik" konu agacina aittir, "ad" nota aittir.

YENI   "ust baslik" ve "alt baslik" konu agacina aittir.
       "ara baslik" bir bolumun govdesindeki basliktir.
       "ad" nota ve bolume aittir (not adi, bolum adi).
```

Daralmanın sebebi: tek başına "başlık" kelimesini konu ağacına kapatmak, notun
içindeki başlığa hiç ad bırakmıyordu. Ayrım bileşik hâlde yaşıyor, kökte değil.

**ADR-0032'nin hiçbir maddesi düşmüyor.** Beyaz liste, renk ve boyut sınırları,
bağlantı şemasının `http`/`https` ile sınırlı olması, tanınmayan düğümün
atılması — hepsi bölüm gövdesi için de geçerli. Bu ADR gövdenin **kaç tane**
olduğunu değiştiriyor, gövdenin **ne olduğunu** değiştirmiyor.

## Neden diğerleri değil

### Bölümü gövdedeki başlıktan türetmek

İlk önerilen yol buydu ve bedeli sıfırdı: başlık düğümleri zaten var, liste
gövdeden okunurdu, hiçbir spec'e dokunulmazdı. Sıralama da bedavaya gelirdi —
başlığı taşımak altındaki metni de taşır.

Elenme sebebi tek ve yeterli: **ürünü yanlış şeye çevirmesi.** Not tek gövde
kalırsa okuma deneyimi sonsuz kaydırmadır. Bölümlere ayırmanın amacı listelemek
değil, **okumayı parçalara bölmek**. Türetilen bölüm bunu vermiyor.

Not: türetme fikri tamamen ölmedi — madde 4'te ara başlık olarak yaşıyor. Sayfa
içinde doğru araç o.

### Notun gövdesini kaldırıp her şeyi bölüme taşımak

Daha temiz bir model: not sadece bölümlerin kabı olur, bütün metin bölümlerde
durur. Tek bir "gövde sahibi" tipi olurdu.

Elendi, çünkü var olan notların gövdesini ve ona bağlı açıklamaları bölümlere
taşımak gerekir ve **göç mekanizması yok** (ADR-0032 aynı sebeple açılışta
dönüşüm yapmıyor). Ayrıca kullanıcı bir notu bölüme ayırmak zorunda kalırdı;
kısa bir not tek sayfa kalabilmeli.

### Bölümleri iç içe yapmak

Konuşmada önce iç içelik istendi, sonra geliştirici kendi gerekçesiyle geri
aldı: bir ana başlığın sayfa, başka bir ana başlığın sayfa içi olması tutarsız.
Bölüm = sayfa denince iç içelik anlamını yitiriyor.

İç içelik gerekirse iki yolu açık: ara başlık seviyeleri (1–3) sayfa içinde
derinlik veriyor, konu ağacı da notlar arasında. Üçüncü bir ağaç mekanizmasına
gerek yok.

### Numarayı saklamak ya da kullanıcıya yazdırmak

Saklanırsa her ekleme ve taşımada bütün numaraların yeniden yazılması gerekir;
bir yazma yarıda kalırsa numaralar sırayla uyuşmaz hâle gelir. Kullanıcıya
yazdırmak ise aynı numarayı iki bölüme verme ihtimalini açar. Sıra tek kaynak,
numara onun görüntüsü.

### Bölümü ayrı bir koleksiyon yerine notun içine gömmek

ADR-0011 açıklama, halka ve etiketi notun içine gömüyor; aynı şey bölüm için de
düşünülebilirdi. Bu ADR gömme/ayırma kararını **vermiyor** — bölümün gövdesi
tam boy bir belge olduğu için gömülü hâlde not belgesini büyütüyor, ayrı
koleksiyonda ise not = tutarlılık sınırı kuralıyla konuşmak gerekiyor. Karar
change'in `design.md`'sine bırakıldı; ADR-0011 orada okunacak.

## Sonuçlar

**İyi yönü**

- Okuma parçalara bölünüyor: uzun bir makale notu sayfa sayfa okunuyor.
- Notun bugünkü gövdesi ve ona bağlı açıklamalar hiç bozulmuyor; göç yok.
- Bölümün kimliği doğuştan var, yani "bir önceki bölüme bak" tarzı bir
  referansın bağlanacağı sabit bir hedef var.
- Gövde tek tip kaldığı için ADR-0032'nin beyaz listesi tek yerde duruyor.
- Ara başlık türetildiği için sayfa içi gezinme hiçbir şey saklamıyor.

**Bedeli**

- "Notun gövdesi" kavramı **"sayfanın gövdesi"** oluyor. Buna bağlı üç yer
  değişmek zorunda:
  - `inline-annotations` — açıklama bir gövde aralığına bağlı; hangi gövde
    olduğu bilgisi eklenecek.
  - `note-search` — `SearchKindBody` not başına bir satırdı, sayfa başına bir
    satır olacak; arama sonucu hangi bölüm olduğunu söylemek zorunda.
  - `reading-notes` — notun tek gövdesi varsayımı taşıyan gereksinimler.
- Bu bir change değil, birkaç change.
- Kullanıcının bir notu kaç sayfaya böleceğine dair hiçbir kılavuz yok; çok
  parçalı bir not okunmaz hâle gelebilir. Bu bir ürün riski, kod riski değil.

**Koda bırakılan**

- **Bölümün nerede saklanacağı**: notun içine gömülü mü, ayrı koleksiyonda mı.
  ADR-0011 ile birlikte change'in `design.md`'sinde karara bağlanacak.

  **Kod şöyle bağladı — ayrı koleksiyon (`sections`).** Gerekçe
  [ADR-0011](0011-dokuman-sinirlari.md) içinde yazılı: bölüm **tek başına
  açılıyor**, yani nota gömülseydi tek bir bölümü okumak notun bütün
  bölümlerini okumak demek olurdu. Buna karşılık bölümün **kendi
  açıklamaları** bölümün kaydının içinde gömülü — açıklama, gövdesinin
  bulunduğu kaydın içinde durur.

- **Bölümler arası referansın mekanizması.** Hedef sabit (bölümün kimliği), ama
  bağlantının gövdede nasıl duracağı açık: ADR-0032 bağlantı şemasını `http` ve
  `https` ile sınırlıyor, yani iç referans var olan bağlantı işaretiyle
  taşınamaz. Yeni bir işaret tipi gerekiyorsa beyaz liste değişir — o gün ayrı
  karar yazılır.

  **Kod şöyle bağladı — yeni bir işaret tipi.** `domain/document.go` içinde
  `markSectionRef = "sectionRef"` ve beyaz listeye eklendi. `link`
  kullanılmamasının sebebi kodda yazılı: `link` yalnız `http`/`https` kabul
  ediyor ve uygulama içi bir adresi (`/notes/.../sections/...`) kullanıcının
  gövdesine yazmak, **rota biçimini veri biçiminin parçası** yapardı — rota
  değişince saklanmış notlar bozulurdu. `sectionRef` yalnız bölümün kimliğini
  taşıyor; adresi istemci kuruyor.

  Referansın sökülmesi için ayrıca `domain/section_refs.go` var: bir bölüm
  silinince ona işaret eden gövdelerdeki işaretler kaldırılıyor
  (`StripRefs`), ve hangi bölümlerin ona işaret ettiği
  `GET /notes/:id/sections/:sectionId/referrers` ile okunabiliyor.

- **Dolu bölümün silinmesi.** Konu ağacında dolu dizin silinemiyor; aynı kuralın
  bölüme uygulanıp uygulanmayacağı spec'e bırakıldı.

  **Kod şöyle bağladı — dolu bölüm SİLİNEBİLİYOR.** Konu ağacının tersi
  (`TestDeleteWorksWhenSectionIsNotEmpty`). Ayrım savunulabilir: dolu bir konu
  başlığını silmek **yüzlerce notu** götürebilir, dolu bir bölümü silmek ise
  yalnız o sayfayı götürür ve kullanıcı neyi sildiğini ekranda görüyor.

- **Bölüm sayısı sınırı.**

  **Kod şöyle bağladı — not başına 100 bölüm** (`MaxSectionsPerNote`).
  Gerekçe kodda yazılı: uzun bir kitabın bölüm sayısı ~50, yani 100 kimseyi
  engellemiyor; sınırsız bırakılamaz çünkü bölümün kendi gövdesi var, yani
  sınırsız bölüm sınırsız gövde demek. Sınır aşılınca `ErrTooManySections`
  dönüyor.

- **Bölümün etiketlenip etiketlenmeyeceği.** Şu an etiket nota bağlı.

  **Kod şöyle bağladı — bölümün KENDİSİ etiketlenmiyor, bölümün
  AÇIKLAMASI etiketleniyor.** Etiket açıklamaya takılı kalmaya devam ediyor
  (not tarafıyla aynı kural); bölümün açıklamalarına da takılabiliyor:

  ```
  POST   /notes/:id/sections/:sectionId/annotations/:annotationId/tags
  DELETE /notes/:id/sections/:sectionId/annotations/:annotationId/tags/:tag
  ```

  Bunun bir sonucu etiket listesine yansıdı: `tag_index.go` artık `notes`
  koleksiyonundan sonra `$unionWith` ile `sections`'ı da tarıyor
  ([ADR-0011](0011-dokuman-sinirlari.md)). Bu adım olmasaydı kullanıcı bir
  bölüm açıklamasına etiket takar, etiket sayfasında bulamaz ve **hata da
  almazdı**.
- Her sorgu kullanıcı kimliğiyle çalışır ve her index `userId` ile başlar
  (ADR-0012); bölüm sorguları için de ayrıca söylenmesine gerek yok, kural
  zaten bağlayıcı.
