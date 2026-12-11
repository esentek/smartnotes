# Kullanıcı akışları

Kullanıcının adım adım ne yaptığı. Her akışın `MUST` düzeyindeki tanımı
`openspec/specs/` altındaki ilgili spec dosyasındadır; burada akışın şekli
yaşar.

## Ana akış

```mermaid
flowchart TD
    A[Giriş] --> B[Defter açılır]
    B --> C{Konu başlığı var mı?}
    C -- yok --> D[Konu başlığı Ekle]
    C -- var --> E[Not Ekle]
    D --> E
    E --> F[Not açılır - gövde boş]
    F --> G[Gövdeye metin yapıştır]
    G --> H[Cümle seç]
    H --> I[Açıklama ekle]
    I --> J[Etiket tak]
    J --> K{Devam?}
    K -- başka cümle --> H
    K -- bitti --> L[Statüyü Okunanlar yap]
    L --> M[Konu başlığıden etiketleri topla]
```

## 1. Hesap

```
  Kayıt:  e-posta + şifre  ->  hesap açılır  ->  giriş yapılır
  Giriş:  e-posta + şifre  ->  jeton alınır  ->  defter açılır
  Çıkış:  jeton silinir     ->  defter kapanır
```

Jeton tarayıcıda saklanır ve her istekte gönderilir. Jetonun ömrü sınırlıdır;
süre dolunca yeniden giriş istenir
([ADR-0013](../../02-architecture/adr/tr/0013-kimlik-dogrulama-ve-oturum.md)).

Girişsiz hiçbir defter verisi görünmez — not, konu başlığı, etiket, hiçbiri.

## 2. Konu başlığı kurma

Konu başlığı, konuların iç içe ağacıdır.

```
  Yazılım
  ├── Mimari
  │   ├── Domain Driven Design
  │   └── Clean Architecture
  └── Go
  Spor
```

`Konu başlığı / Not ekle` menüsünden **Konu başlığı Ekle** seçilir. İki şey sorulur:

```
  Ad:         "Clean Architecture"
  Üst başlık:  kök  |  mevcut bir konu başlığı
```

Bu pencerede not oluşturulmaz. İki işin tek pencerede karışması ilk sürümde
soruna yol açtı ve ayrıldı.

**Konu başlığı silme:** yalnızca içi boşken. Altında not ya da alt başlık varsa silme
reddedilir ve kullanıcıya önce içini boşaltması gerektiği söylenir. Zincirleme
silme yoktur — bir konu başlığını silmek yüzlerce notu götürebilir.

## 3. Not ekleme

```
  Konu başlığı:      zorunlu, mevcut bir konu başlığı seçilir
  Not adı:    kullanıcı yazar
  Kaynak:     isteğe bağlı link — yalnızca künye
  Gövde:      boş başlar
```

Yeni not **Okunacaklar** statüsüne düşer.

Konu başlığı seçilmeden kayıt kabul edilmez. Hiç konu başlığı yoksa kullanıcı `Konu başlığı Ekle`'ye
yönlendirilir.

**Kaynak linki hakkında:** sunucu bu adrese istek atmaz. Not sayfasında
tıklanabilir biçimde görünür, o kadar. Not adını ve gövdeyi kullanıcı girer
([ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)).

## 4. Gövdeyi doldurma

Kullanıcı makaleyi kaynağından kopyalar, not gövdesine yapıştırır. Gövde her an
düzenlenebilir: paragraf eklenir, silinir, değiştirilir.

**Boyalı metni silerken onay:** gövdeden açıklaması olan bir parça silinirse
sistem onay ister. Onaylanırsa parça ve bağlı açıklama ipliğinin tamamı gider.
Vazgeçilirse ikisi de kalır.

Açıklaması olmayan metni silmek onay istemez.

## 5. Açıklama ekleme

Akışın kalbi burası.

```
  Gövde:   "Aggregate bir tutarlılık sınırıdır ve tek transaction'da yazılır"
                      └──── seçim ────┘
                              |
                              v
           seçim RENKLENİR (kutu yok, çerçeve yok, ikon yok)
                              |
                       tıklanınca
                              v
           açıklama, seçimin HEMEN ALTINDA,
           paragraf akışının içinde açılır
                              |
                     tekrar tıklanınca
                              v
                          kapanır, renk kalır
```

**Üst üste binen iki seçim kabul edilmez.** İki seçim aynı kelimeyi paylaşırsa o
kelimeye tıklandığında hangi açıklamanın açılacağı belirsiz kalır ve renklendirme
iç içe girer. Bu kural yalnızca `inline-annotations` yeteneğine aittir.

### Açıklama bir ipliktir

Tek kutu değil, büyüyen bir zincir:

```
  seçim: "Aggregate"
    ├── halka 1   kendi yazdığı açıklama
    ├── halka 2   skill formu (çeviri + anlatım + kelimeler)
    └── halka 3   YouTube linki -> oynatıcı
```

Yeni içerik varsayılan olarak **alta** eklenir. Herhangi bir halka tek tek
değiştirilebilir ya da silinebilir; biri silinince diğerleri yerinde kalır.

Bir halka şunları barındırabilir: birden fazla paragraf, kalın yazı, liste, link,
YouTube/Vimeo linki. Video **link olarak** gömülür; dosya yüklenmez. Oynatıcıyı
kullanıcının tarayıcısı çizer, sunucu videoyla ilgilenmez.

## 6. Skill formu

Uygulama dil modeli çağırmaz. Akış şöyle:

```
  1. Kullanıcı skills/ altındaki şablonu alır
            |
            v
  2. Kendi aracına (ChatGPT, Claude, ne kullanıyorsa) yapıştırır
            |
            v
  3. Çıktı etiketli gelir:
            [ceviri]  ...
            [anlatim] ...
            [kelimeler] ...
            |
            v
  4. Çıktıyı açıklamaya yapıştırır
            |
            v
  5. Uygulama etiketleri TANIR ve formu çizer
     çeviri / anlatım / kelimeler ayrı bölümler halinde
```

Etiket tanınmazsa metin düz **serbest halka** olarak eklenir — hata verilmez.

İki form şeması var ve ürün tanımlar: **serbest açıklama** ve **dil anlatımı**.
Dil anlatımı zorunlu değildir; kullanıcı istemezse hiç kullanmaz.

## 7. Etiketleme ve toplama

Etiket **nota değil, seçime** takılır. Bir açıklamaya birden fazla etiket
takılabilir.

Etiket **evrensel**: kapsamı defterin tamamıdır, bir konu başlığının alt
ağacı değil. Etiketin işi zaten uzaktaki iki cümleyi birleştirmek;
kapsamı bir dala sıkıştırmak tam o bağı keserdi.

```
  Kullanıcı bir cümleye "Aggregate" etiketini takar
            |
            v
  SAĞ RAY (not sayfasında, iki görünüm):
             "Bu notun etiketleri"  -- bu notta geçenler
             "Tüm etiketler"        -- defterdeki hepsi
             sayılar her iki görünümde de DEFTERİN TAMAMINDAN
            |
            v
  Kullanıcı "Aggregate" etiketine tıklar
            |
            v
  SONUÇ SAYFASI: defterdeki her eşleşme
    ┌──────────────────────────────────────────┐
    │ işaretli cümle                           │
    │ açıklama ipliğinin TAMAMI                │
    │ kaynak notun adı  <-- tıklanınca o nota  │
    └──────────────────────────────────────────┘
```

Sonuç sayfasının kendi adresi var: `/e/<etiket>`. Yenilenince aynı yerde
kalır.

Aynı yazımdaki etiket adı tek etiket sayılır. İki ayrı notta "Aggregate"
yazılmışsa listede bir kez görünür, sonuç sayfası iki cümleyi birlikte
listeler.

**Büyük/küçük harf ayrımdır:** "Aggregate" ile "aggregate" iki ayrı
etikettir. Birleştirmek Türkçe'de elle harf eşlemesi gerektiriyor ve o
eşleme her metinde sessiz hata riski demek. Hata doğduğu yerde
engelleniyor: etiket yazarken var olanlar öneriliyor.

Bir cümleye **yalnız etiket** de takılabilir — yazacak bir şey yokken
yazmaya zorlamamak için. Böyle bir cümle gövdede işaretli görünür ve
yanında `#` çıkar; yazısı olan açıklamanın yanındaki işaret `(i)`'dir.

## 8. Statü yönetimi

```
  Tekrar Okunacaklar  <--+
  Okunacaklar            |  not sayfasından değiştirilir
  Okunanlar              |
  Okunmayacaklar      <--+
```

Dört ad sabittir, kullanıcı silip değiştiremez. Her konu başlığı altında dördü hazır
görünür.

**Notu başka konu başlığına taşımak statüyü değiştirmez.** Okunacaklar'daki bir not
"Spor" konu başlığınıne taşınırsa Spor / Okunacaklar'da durur.

## 9. Paylaşım

```
  A, bir notu B'nin e-postasıyla paylaşır
            |
            v
  B'nin sol menüsünde "Bana paylaşılanlar" bölümünde görünür
  B'nin kendi konu ağacına KARIŞMAZ
            |
            v
  B okur: gövde, link, açıklamalar, etiketler
  B değiştiremez: düzenleme, açıklama ekleme, başkasına paylaşma — hiçbiri
            |
            v
  B o not için KENDİ statüsünü seçebilir
  A'nın statüsü değişmez
            |
            v
  A paylaşımı keserse not B'nin listesinden kalkar
  A'nın notu A'da durur
```

Defterin tamamı paylaşılmaz; paylaşım not başınadır. B, A'nın diğer notlarını ve
konu ağacını görmez.
