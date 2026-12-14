# Kullanıcı akışları

Kullanıcının adım adım ne yaptığı. Her akışın `MUST` düzeyindeki tanımı
`openspec/specs/` altındaki ilgili spec dosyasındadır; burada akışın şekli
yaşar.

## Ana akış

```mermaid
flowchart TD
    A[Giriş] --> B[Defter açılır]
    B --> C{Konu başlığı var mı?}
    C -- yok --> D[Konu Başlığı Ekle]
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
    L --> M[Konu başlığından etiketleri topla]
```

## 1. Hesap

```
  Kayit:  e-posta  ->  posta kutusuna KOD gelir  ->  kod + isim + sifre
          ->  hesap acilir ve giris yapilmis olur

  Giris:  e-posta + sifre  ->  defter acilir

  Cikis:  sunucudaki oturum kaydi silinir  ->  defter kapanir
```

Adres kayıt sırasında **doğrulanır**: kod posta kutusuna gidiyor ve kullanıcı onu
geri yazıyor. Doğrulanmamış adresle hesap açılmıyor — şifre sıfırlamanın tek
dayanağı o adres
([ADR-0030](../../02-architecture/adr/tr/0030-acik-kayit-ve-eposta-dogrulama.md)).

Jeton tarayıcının **okuyamadığı** bir çerezte durur (`HttpOnly`) ve
`localStorage`'a hiç girmez; süresi dolunca sessizce yenilenir, kullanıcı bunu
görmez ([ADR-0029](../../02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)).

Girişsiz hiçbir defter verisi görünmez — not, konu başlığı, etiket, hiçbiri.

### Şifremi unuttum

```
  e-posta  ->  posta kutusuna KOD gelir  ->  kod + yeni sifre
           ->  BUTUN oturumlar kapanir  ->  yeni sifreyle giris
```

Adresin kayıtlı olup olmadığı **söylenmez**: iki durumda da aynı yanıt dönüyor.
Söylenseydi bu ekran bir adres listesi doğrulama aracına dönerdi.

Bütün oturumların kapanması bilinçli: bu akışın sebeplerinden biri "şifrem
çalındı" ve hırsızın oturumu açık kalırsa sıfırlamanın bir anlamı olmazdı.
Yeni oturum da **açılmaz** — kod posta kutusundan geldi, posta kutusu başka bir
cihazda olabilir.

### Hesap sayfası

Ayarlar menüsünden açılır; kendi adresi vardır.

```
  Kullanici bilgileri        Defter ozeti
  -------------------        ------------
  ad                         not sayisi
  e-posta (degistirilemez)   konu basligi sayisi
  sifre degistirme           aciklama sayisi
                             etiket sayisi
```

E-posta adresi **değiştirilemez**: adres hesabın kimliği, doğrulama ve şifre
sıfırlama onun üzerinden yürüyor.

Şifre değiştirme **mevcut şifreyi sorar** — oturum açık olması yetmez; açık
bırakılmış bir bilgisayarın başına geçen biri hesabı ele geçirebilirdi.
Değişince **diğer** cihazların oturumu kapanır, işlemi yapan tarayıcı açık
kalır.

Özetteki sayılar defterin **tamamını** kapsar, ekranda açık olan konu
başlığıyla sınırlı değildir.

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

`Konu başlığı / Not ekle` menüsünden **Konu Başlığı Ekle** seçilir. İki şey sorulur:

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

Konu başlığı seçilmeden kayıt kabul edilmez. Hiç konu başlığı yoksa kullanıcı `Konu Başlığı Ekle`'ye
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
    ├── halka 2   kendi yazdığı ikinci açıklama
    ├── halka 3   YouTube linki -> oynatıcı
    └── dil notu  yapıştırılan skill çıktısı (bölüm 6)
```

Yeni içerik varsayılan olarak **alta** eklenir. Herhangi bir halka tek tek
değiştirilebilir ya da silinebilir; biri silinince diğerleri yerinde kalır.

Halkalar iplik kutusunda tek liste hâlinde durmaz; kutu üç **parçaya** ayrılır ve
dil notu kendi parçasında yaşar (bölüm 6).

Bir halka şunları barındırabilir: birden fazla paragraf, kalın yazı, liste, link,
YouTube/Vimeo linki. Video **link olarak** gömülür; dosya yüklenmez. Oynatıcıyı
kullanıcının tarayıcısı çizer, sunucu videoyla ilgilenmez.

## 6. Dil notu

Uygulama dil modeli çağırmaz. Kullanıcı promptu kopyalar, kendi aracında
çalıştırır, dönen cevabı yapıştırır.

Dil notu bir **açıklamanın içinde** yaşar; cümleye bağlı olmayan dil notu yoktur.
O yüzden giriş seçim balonunda değil, açık ipliğin üst bandındadır.

```
  1. Cumleyi sec -> "Aciklama ekle" -> iplik acilir
            |
            v
  2. Ipligin ust bandi: [Etiket ekle] [Dil notu ekle] [Kaldir] [X]
            |
            v
  3. UYARI: bu notu doldurmak icin once yapay zeka sohbet aracina
     verilecek bir prompt hazirlamak gerekiyor
            |
            v
  4. KUTU
       Tur:    ( ) cumle    ( ) kelime / deyim
       Metin:  secilen metin hazir gelir
       Sorum:  kullanicinin kendi sorusu
       uretilen prompt (salt okunur)          [ Kopyala ]
       ------------------------------------------------
       "Dil modelinin verdigi cevabi asagiya yapistirin"
       yapistirma kutusu                        [ Ekle ]
            |
            v
  5. Kullanici promptu kendi aracina verir, JSON cevabi alir
            |
            v
  6. Cevabi ayni kutuya yapistirir -> iplikte DIL NOTU cizilir
            |
            v
  7. Anlamadigi yer kaldiysa: ayni kutudan takip promptu, yeni soru,
     buyumus JSON, TAZELEME
```

**Cevap kümülatiftir.** Dil modeli her turda bütün kayıt listesini yeniden
üretir; kullanıcı tatmin olduğunda **bir kez** yapıştırır. Yeniden yapıştırma var
olan dil notunu tazeler, yenisini eklemez — ve kullanıcının kendi yazdığı serbest
halkalara dokunmaz.

**Tanınmayan yapıştırma reddedilir.** Bu kutu yalnız dil notu içindir; serbest
yazının kendi yolu "Açıklama ekle"dir.

İki şema var ve ürün tanımlar: **cümle** ve **kelime / deyim**. Alanları
[sözlükte](../03-sozluk/03-sozluk.md) yazılı. Dil notu zorunlu değildir;
kullanıcı istemezse hiç kullanmaz.

### İplik üç parçadan oluşur

```
  +-------------------------------------------------+
  |  ETIKETLER      #aggregate                      |
  |  -------------------------------------------    |
  |  > ACIKLAMALAR (2)                   kapali     |
  |  -------------------------------------------    |
  |  v DIL NOTU - cumle                  acik       |
  |      [ INGILIZCE ]  [ TURKCE ]  [ ACIKLAMA ]    |
  |      GRAMER                                     |
  |        "of" edati neden geliyor                 |
  |      CEVIRI                                     |
  |        "cluster" neden kume diye cevrilmis      |
  +-------------------------------------------------+
```

- Açıklamalar ve Dil notu açılıp kapanır ve **kapalı gelir**: kullanıcı dil notunu
  okurken açıklamaları görmek zorunda kalmaz. Boş parça hiç çizilmez; niyetle
  açılan parça açık doğar.
- Üç parçanın **sırası değiştirilebilir**.
- Dil notunun baş alanları **ayrı kutularda** çizilir ve onların da sırası
  değiştirilebilir.
- Kullanıcı kayıtları **başlık açıp gruplayabilir**. Gruplar sıralanır; grup
  içindeki kayıtlar kronolojik kalır — anlama sırayla biriktiği için grup içinde
  sıra bozulmaz.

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
"Spor" konu başlığına taşınırsa Spor / Okunacaklar'da durur.

## 9. Bölümler — uzun notu sayfalara ayırma

Uzun bir metin tek gövdeye sığmıyor: kullanıcı aşağı kaydırmaktan yoruluyor ve
aradığı yeri bulamıyor. Bölüm, notu **sayfalara** ayırıyor.

```
  Deneme 1  (not)
   |
   +-- SAYFA 1   notun KENDISI — adi notun adi, govdesi notun govdesi
   |     |-- ara baslik
   |     |-- ara baslik
   |
   +-- SAYFA 2   bolum "Aggregate" — kendi govdesi
   |
   +-- SAYFA 3   bolum "Kaynaklar" — kendi govdesi
```

**Notun kendisi birinci sayfadır.** Bölüm eklemek notun gövdesini bir yere
taşımıyor; ikinci sayfadan itibaren yeni sayfalar açılıyor.

```
  Bolum Ekle  ->  ad yazilir  ->  not listesinin altina yeni sayfa duser
  Sayfaya tiklanir  ->  o sayfanin govdesi acilir
```

Dört işlem var: **ekle**, **adını değiştir**, **sırasını değiştir**, **sil**.

**Numarayı kullanıcı yazmaz.** Saklanan şey sıradır; ekranda görünen
`1. · 2. · 3.` o sıradan hesaplanıyor. Sıra değişince numaralar kendiliğinden
kayıyor.

**Bölüm içinde bölüm yok.** Bir bölüm bir sayfaysa "sayfa içindeki sayfa" diye
bir şey yok. Derinlik sayfanın içinde **ara başlıkla** sağlanıyor: gövdedeki
başlık düğümleri her çizimde okunup yan listeye çıkıyor, ayrıca saklanmıyor.
Ara başlığa tıklamak sayfa değiştirmiyor, sayfayı kaydırıyor.

**Bölümden bölüme referans.** Kullanıcı bir sayfanın gövdesinden başka bir
sayfaya bağ kurabiliyor. Bu bağ normal bir link değil: adres değil **bölümün
kimliği** saklanıyor, böylece rota biçimi değişse de saklanmış notlar
bozulmuyor. Bir bölüm silindiğinde ona işaret eden bağlar gövdelerden
sökülüyor; "bana kimler bağ vermiş" sorusu da sorulabiliyor.

**Dolu bölüm silinebiliyor** — konu ağacının tersi. Dolu bir konu başlığını
silmek yüzlerce notu götürebilir; dolu bir bölümü silmek yalnız o sayfayı
götürür ve kullanıcı neyi sildiğini ekranda görür.

Bölümün gövdesi notun gövdesiyle **aynı** belge tipi: aynı araç çubuğu, aynı
sunucu beyaz listesi, aynı açıklama ve etiket düzeni
([ADR-0036](../../02-architecture/adr/tr/0036-not-bolumleri.md)).

## 10. Arama

```
  Ust bantta arama kutusu  ->  kapsam secilir  ->  yazilir
            |
            +--> ACILIR LISTE   ilk sekiz sonuc, aninda
            |
            +--> TUM SONUCLAR   tam sayfa
```

Dört kapsam var ve kullanıcı hangisinde aradığını görüyor:

| Arayüzde | Nerede arıyor |
|---|---|
Not adı | notların ve bölümlerin adlarında |
Not | gövde metninde |
Açıklama | kullanıcının kendi açıklama metinlerinde |
Etiket | etiket adlarında |

**Kapsam adresin parçası.** Tam sonuç sayfasının adresi hem kapsamı hem
sorguyu taşıyor, yani sonuç sayfası paylaşılabilir ve geri tuşu çalışıyor.

**Türkçe harfler doğru eşleşiyor.** "cocuk" yazan "Çocuk"u buluyor, "ISIK"
yazan "ışık"ı buluyor. Bu Go tarafında bir küçültmeyle değil, veritabanının
Türkçe metin diliyle yapılıyor — `strings.ToLower` Türkçeyi bilmiyor ve `I`
harfini `i` yapıyor
([ADR-0034](../../02-architecture/adr/tr/0034-turkce-metin-karsilastirma.md),
[ADR-0035](../../02-architecture/adr/tr/0035-arama-karsilastirmasi.md)).

**Arama kelime birimiyle çalışıyor.** "aggr" yazmak "aggregate"i bulmuyor;
"aggregate" yazmak buluyor. Etiket kutusundaki öneri listesi ise kelime
ortasından da süzüyor — orada kullanıcı var olan bir adı arıyor, metin değil.

**Eşleşen söz sonuçta vurgulu görünüyor.** Hangi notun eşleştiğine veritabanı
karar veriyor; istemci yalnız hangi harflerin boyanacağını hesaplıyor.

## 11. Resim

```
  Kullanici resme sag tiklar  ->  Kopyala  ->  govdeye YAPISTIRIR
            |
            v
  resim once SUNUCUYA yuklenir, sonra govdeye konur
```

**Tek yol yapıştırmadır.** Araç çubuğunda resim düğmesi yok; sürükle-bırak da
yok. Panoda dosya varsa o yol koşuyor.

**Sıra önemli: önce yükle, sonra gövdeye koy.** Tersi daha hızlı görünürdü
(önce yer tutucu, sonra yükleme) ama yükleme başarısız olduğunda gövdede kırık
bir resim kalırdı — ve o gövde otomatik kayıtla sunucuya giderdi.

**Gövde resmin kendisini taşımıyor, adresini taşıyor.** Dosya diskte duruyor,
gövdede yalnız `/api/v1/files/<kimlik>` yazıyor. Resim gövdeye gömülseydi her
otomatik kayıtta bütün resimler yeniden yukarı giderdi ve belge boyut sınırına
çarpardı.

**Sınır:** tek dosya en fazla 10 MB; yalnız PNG, JPEG, GIF ve WebP. Tür
dosyanın **içeriğinden** okunuyor, uzantısından ya da tarayıcının söylediğinden
değil.

**Resim gizli kalıyor.** Adres tahmin edilse bile oturumsuz açılmıyor ve
başkasının resmi için `404` dönüyor
([ADR-0033](../../02-architecture/adr/tr/0033-resim-deposu.md)).

**Video yüklenmez.** Açıklamaya YouTube ya da Vimeo bağlantısı yazılabiliyor;
videoyu oynatan taraf kullanıcının tarayıcısı, sunucu o siteye hiç gitmiyor.

## 12. Paylaşım — sürüm 1'in dışında

Bu akış **yazılmadı**. Tarif burada duruyor çünkü ürünün parçası; yapılmamış
olan spec ve koddur. Gerekçe ve neyin baştan düşünülmesi gerektiği
[docs/03-development-stages/README.md](../../03-development-stages/README.md)
içinde.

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
