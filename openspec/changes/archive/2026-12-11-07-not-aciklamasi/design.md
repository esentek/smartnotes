# Design

## Context

Motivasyon `proposal.md` → Why içinde. Bu belge grup grup büyüyor: bir
grubun kararları ancak o grubun tasarım konuşması yapıldıktan sonra
yazılıyor.

```
  karar 1-4    adres durumu (grup 1)    BITTI
  karar 5-12   aciklama ve etiket (grup 2 ve 3)
  karar 13+    gorsel ve video, skill formu    BEKLIYOR
```

Grup 1 yazılmadan önceki hâl:

```
routes.jsx    /login  /register  /  (Desk)  *  -> /
Desk.jsx      selTopic, secim {topicId,status,label}, noteId
              ucu de useState — adreste karsiligi yok
```

`react-router-dom` kurulu ve giriş/kayıt yollarında kullanılıyor; yeni
bağımlılık yok.

## Goals / Non-Goals

**Goals:**

- Yenileme, geri düğmesi ve adres paylaşma — üçü birden.
- Kaydın varlığını sızdırmamak (ADR-0012).

**Non-Goals:**

- Ağacın açık/kapalı düğümlerini adrese koymak. Silinen başlıkların
  kimlikleri birikir ve adres çöplüğe döner (03-topic-tree → karar 9).
- Rayların genişliğini ve katlanmışlığını adrese koymak. Onlar o
  tarayıcıya ait tercih, paylaşılacak bir şey değil.
- Arka uçta değişiklik.

## Decisions

### Karar 1 — Üç yol, iç içe değil yan yana

```
/                        bos ekran
/t/<baslikId>/<statu>    liste
/n/<notId>               not sayfasi
```

Not yolunun başlık ve statü taşımaması bilinçli: **bir notun kimliği tek
başına yeterli.** `/t/<b>/<s>/n/<id>` biçimi aynı notu iki farklı adresle
açılabilir yapardı (not taşındığında eski yol da çalışırdı) ve paylaşılan
adres notun o anki yerini de taşırdı.

Bedeli: nottan listeye dönerken hangi listeden gelindiği adreste yok.
Tarayıcının geçmişi bunu zaten biliyor — geri düğmesi doğru listeye
götürüyor.

**Statü adreste ADIYLA duruyor** (`to-read`, `read`, …), sayı ya da sıra
numarasıyla değil: dört ad sabit ve kullanıcı değiştiremiyor
(`topic-tree`), yani adres okunur kalıyor.

### Karar 2 — Adres TEK KAYNAK, durum ondan türüyor

```
reddedildi   adres ve useState birlikte tutulur, biri digerini
             guncellemeye calisir
             -> iki kaynak, biri eskidiginde hangisi dogru belirsiz

secildi      secim adresi degistirir; Desk durumu ADRESTEN okur
             -> tek kaynak
```

Çift yönlü eşitleme (adres değişince durumu, durum değişince adresi
güncelleme) döngüye ve yarış durumlarına açık. Tek yön daha az kod ve
daha az hata.

### Karar 3 — Geçersiz kimlik BOŞ EKRANA düşer, hataya değil

Adreste var olmayan ya da başka hesaba ait bir kimlik olabilir. Üç
davranış mümkündü:

```
a) "Not bulunamadi" ekrani      -> kaydin VAR OLMADIGINI soyluyor
b) "Yetkiniz yok" ekrani        -> kaydin VAR OLDUGUNU soyluyor
c) bos ekran                    SECILDI
```

(a) ile (b) arasındaki fark bir bilgi sızıntısı: saldırgan kimlik
deneyerek hangi kayıtların var olduğunu öğrenir. Arka uç zaten bu yüzden
sahiplik ihlaline 403 değil 404 dönüyor (ADR-0012); istemcinin de aynı
ayrımı yapmaması gerekiyor.

Boş ekran kullanıcıya da doğru geliyor: adres yanlışsa görecek bir şey
yok.

### Karar 4 — Ağaç ve sayılar adresten BAĞIMSIZ yükleniyor

Ağaç, statü listesi ve not sayıları açılışta zaten çekiliyor ve adrese
bağlı değil. Adres yalnız **hangisinin seçili olduğunu** söylüyor.

Yani `/n/<notId>` ile doğrudan girildiğinde ağaç yine çiziliyor, ama
hangi başlığın seçili görüneceği notun kendisinden okunuyor — not
yüklendikten sonra `topicId` biliniyor.

Bu bir yarış değil: not gelene kadar ağaçta seçim yok, geldiğinde
beliriyor.

## Risks / Trade-offs

**Not taşındığında eski adres yine çalışıyor** → İstenen bu: kimlik
değişmiyor, yalnız yeri değişiyor. Paylaşılan adres bozulmuyor.

**Geri düğmesi liste ile not arasında çok adım biriktirebilir** → Aynı
listede on nota bakan kullanıcı on adım geri basmak zorunda kalır.
Alternatif (listeden nota geçerken geçmişi değiştirmek) ileri düğmesini
bozuyor. Şimdilik normal davranış bırakılıyor; rahatsız ederse ayrıca
bakılır.

**`Desk` içinde durum okuma dağılabilir** → Üç yolu tek yerde çözen bir
okuma noktası olacak; `Desk`'in geri kalanı bugünkü gibi değerlerle
çalışmaya devam edecek.

---

# Grup 2 ve 3 — açıklama ve etiket

## Context

Bu grupların çoğu KARARLAŞMIŞ hâlde geliyor; aşağıdaki kararlar
belgelerin bıraktığı boşlukları dolduruyor.

Belgelerde yazılı ve burada tartışılmayanlar:

```
  secim tiklaninca iplik SECIMIN HEMEN ALTINDA, paragraf
  akisinin icinde acilir; tekrar tiklaninca kapanir, isaret kalir
  kutu yok, cerceve yok, ikon yok        01-kullanici-akislari -> 5

  iplik = halkalar; yeni halka ALTA eklenir; her halka tek tek
  degistirilip silinebilir, biri silinince digerleri kalir

  halka icinde paragraf, kalin yazi, liste, link olabilir
  video LINK olarak gomulur, dosya yuklenmez

  ust uste binen iki secim KABUL EDILMEZ

  etiket NOTA degil SECIME takilir, birden fazla olabilir

  saklama: aciklama + halka + etiket notun KAYDININ ICINDE
  ayri koleksiyon yok, JOIN yok              ADR-0011

  aralik tabanli saklama ve Realign DUSTU
  isaretler metne yapisik yasiyor            ADR-0032
```

## Decisions

### Karar 5 — İşaret alt çizgi ve (i) ikonu, zemin DEĞİL

Belgeler "seçim renklenir" diyor. Ama 06'da **vurgu** geldi: on renkli
bir zemin paleti. İkisi de zemin boyarsa kullanıcı ayırt edemiyor.

```
  "Aggregate bir tutarlilik siniridir ve tek transaction'da yazilir"
   +-------+                            +---------------+(i)
   VURGU                                ACIKLAMA
   sari zemin                           camgobegi alt cizgi + (i)
   tiklaninca hicbir sey olmaz          tiklaninca iplik acilir
```

Reddedilenler:

- **Açıklamaya bir renk ayırmak** ve onu vurgu paletinden çıkarmak.
  Palet dokuza inerdi ve kullanıcı o rengi neden seçemediğini
  anlamazdı.
- **Zemin + imleç değişimi.** Fark ancak imleci üstüne götürünce
  görülürdü; dokunmatik ekranda hiç görülmezdi.

Alt çizgi vurguyla **üst üste gelebiliyor**: sarı zeminli bir cümlenin
altı da çizili olabilir, ikisi birbirini gizlemiyor.

**(i) ikonu işaretin SONUNDA duruyor** ve durumu renkle söylüyor:

```
  DOLU   iplik kapali    "burada okunmamis bir sey var"
  BOS    iplik acik
```

Belgenin PARÇASI DEĞİL — bir dekorasyon olarak çiziliyor, yani
kaydedilen metne girmiyor ve kopyalanan metinde çıkmıyor.

Bu, belgedeki "seçim RENKLENİR" ifadesinin ve aynı belgedeki *"kutu
yok, çerçeve yok, ikon yok"* kuralının yerini alıyor.

NE DEĞİŞTİ: işaretin biçimi (noktalı çizgi değil düz çizgi, kırmızı
değil camgöbeği) ve işaretin sonuna bir ikon eklenmesi. İkon
ekranda denendikten sonra geldi: alt çizgi tek başına "burada bir şey
var" diyor ama ne olduğunu söylemiyor, dahası alt çizgi birçok
metinde zaten vurgu demek.

NE DEĞİŞMEDİ: zemin kullanılmaması, tıklanabilirlik, işaretin metne
yapışık yaşaması (ADR-0032), kutu ve çerçeve yasağı.
### Karar 6 — Açıklama, seçince çıkan balondan ekleniyor

06'da link için bir balon yazıldı: metni seçince seçimin yanında
çıkıyor. Açıklama düğmesi oraya giriyor.

```
  "Aggregate bir tutarlilik siniridir"
   +-------+
        |
        v
  +----------------------------+
  | [Aciklama ekle]  [Link]    |
  +----------------------------+
```

Reddedilenler:

- **Araç çubuğuna yirminci düğme.** Çubuk künyenin sağında ve zaten
  kalabalık; imleç seçimden çubuğa gidip geliyor.
- **İkisi birden.** Aynı işin iki yeri olurdu; biri değişince öteki
  sessizce geride kalırdı.

### Karar 7 — Üst üste binen seçimde düğme PASİF olur

Kural belgede var, mekanizma yoktu. Seçim var olan bir açıklamayla
kesişiyorsa balondaki düğme grileşir ve altında sebebi yazar.

Reddedilenler:

- **Kesişen kısmı düşürüp kalanına takmak.** İşaretlenen metin
  seçtiğinden farklı çıkardı — "ben şu cümleyi seçmiştim" şaşkınlığı.
- **Var olanı açmayı teklif etmek.** Kullanıcının istediği o
  olmayabilir ve bir ret, bir teklife dönüşürdü.

Pasif düğme kuralı olduğu gibi uyguluyor: sürpriz yok, kullanıcı
seçimi kısaltıp tekrar deniyor.

### Karar 8 — Açıklamalı metin silinmeden ÖNCE sorulur

Belgelerin bu faza bıraktığı tek kırılgan nokta. İşaret metinle birlikte
gidince üç halkalık emek hiçbir metne bağlı olmayan bir kayıt olarak
kalıyor.

```
  ONCE:  "Aggregate bir tutarlilik siniridir"
          +-------+  <-- aciklamali, 3 halka

  Kullanici o cumleyi siler
                 |
                 v
  +--------------------------------+
  | Bu secimin 3 halkalik          |
  | aciklamasi var. Silinecek.     |
  |        [Vazgec]  [Sil]         |
  +--------------------------------+
```

Reddedilenler:

- **Açıklama da sessizce silinsin.** En az kod, ama kullanıcı bir
  cümleyi baştan yazarken altındaki emeği kaybettiğini fark etmiyor.
- **Notun altında "bağı kopmuş" bölümü.** İplik kaybolmazdı ama ayrı
  bir bölüm, yeniden bağlama akışı ve o bölümün kendi boş hâli
  gerekiyordu — açıklama henüz hiç çalışmazken.

**Yakalama tek yerde.** ProseMirror'da her değişiklik bir transaction;
Backspace, Delete, kes, üstüne yazma, bir paragrafı birden silme, hepsi
aynı kapıdan geçiyor. Tek bir `filterTransaction` hepsini yakalıyor —
silme yollarını tek tek kovalamak gerekmiyor.

İki incelik:

- **Kısmi silme uyarı çıkarmıyor.** İşaretli metnin bir kısmı
  silindiğinde işaret küçülüyor ve açıklama yaşıyor. Uyarı yalnız
  işaretli **son karakter** gideceği zaman çıkıyor.
- **Çok açıklamalı bölgede tek pencere.** Üç açıklama kapsayan bir
  seçim silinirken "3 açıklama silinecek" diyen bir pencere çıkıyor, üç
  tane değil.

### Karar 9 — Kopyalanınca işaret DÜŞER, metin gelir

Belgelerde yoktu ve mutlaka olacak:

```
  NOT A                                NOT B
  "Aggregate bir tutarlilik..."
   .........  <-- aciklamali           yapistirilir
   3 halka    iplik A'nin kaydinda          |
                                             v
                                   isaret belgenin icinde GELIR
                                   iplik A'da KALIR
                                   -> alt cizgi ve (i) var, tiklaninca
                                      hicbir sey acilmiyor
```

Aynı notun içinde iki kere yapıştırmak daha kötüsü: iki işaret aynı
kimliği taşıyor ve ikisine de tıklayınca aynı iplik açılıyor.

Karar: yapıştırılan metin açıklamasız geliyor. Word'de yorumlu bir
cümleyi kopyalayınca yorumun gelmemesi gibi.

Reddedilenler:

- **İpliği de kopyalamak** (yeni kimlikle). Panoda ipliği taşımak
  gerekiyor ve aynı metnin iki ayrı açıklaması kullanıcı için belirsiz.
- **Aynı notta kopyala, dışına çıkarken düşür.** İki farklı davranış;
  kullanıcı hangisinin olacağını kestiremiyor.

Bu karar aynı kimliğin iki yerde bulunmasını **imkânsız** kılıyor —
karar 7'nin (üst üste binme yok) kopyalama tarafındaki karşılığı.

### Karar 10 — Çakışmada GÖVDE kazanır

Açıklama iki yerde yaşıyor ve bu kaçınılmaz:

```
  govde      {"type":"text","text":"Aggregate",
              "marks":[{"type":"annotation","attrs":{"id":"a1"}}]}

  kayit      annotations: [ {id:"a1", selectedText, tags, turns} ]
```

İkisi ayrı düşerse hangisi doğru sayılacak? Kayıt sırasında sunucu
gövdeyi doğru sayıyor:

```
  govdede isareti OLMAYAN iplik      -> atilir
  ipligi OLMAYAN isaret              -> govdeden silinir
```

Tek kural, kendi kendini onarıyor, yetim kayıt imkânsız. Karar 8 bunu
güvenli yapıyor: hiçbir iplik kullanıcının onayı olmadan yok olmuyor,
çünkü işaretin gitmesi zaten onay istiyor.

Reddedilen: **açıklama dizisinin kazanması.** O, "bağı kopmuş açıklama"
yolunun kendisi ve karar 8'de elendi.

### Karar 11 — Halka gövdenin ARAÇ ÇUBUĞUNU kullanır, kendi çubuğunu değil

Halka içinde paragraf, kalın yazı, liste, link olabiliyor (belge). Gövde
için 19 araçlı bir çubuk zaten var.

Karar: aynı çubuk. Tek editör kurulumu, tek beyaz liste, öğrenilecek
ikinci bir şey yok.

Bedeli ve çözümü: çubuk 19 kontrollü yatay bir şerit, halka ise bir
cümlenin altında gövdeden dar bir alanda duruyor. Çubuk halkanın içine
konursa halkadan uzun oluyor. Bu yüzden çubuk **halkanın içinde değil,
odaklanınca üstünde yüzen** bir şerit olarak çıkıyor — link balonu zaten
böyle çalışıyor ve o mekanizma hazır.

Reddedilenler:

- **Hafif çubuk** (kalın, italik, liste, link). Dar alana uyardı ama
  ikinci bir araç takımı, ikinci bir beyaz liste ve "niye burada renk
  yok" sorusu gelirdi.
- **Düz yazı, biçim yok.** En az kod, ama belgedeki *"halka kalın yazı,
  liste, link barındırabilir"* maddesi düşerdi.

### Karar 12 — Saklama şekli: ADR-0011'in gömme kararı, aralıklar olmadan

ADR-0011 açıklamayı, halkayı ve etiketi notun kaydına gömüyor ve bu
yürürlükte. Ama oradaki şekil `start` ve `length` taşıyor; ADR-0032 onu
öldürdü. Yürürlükteki şekil:

```
  notes
    { _id, userId, headingId, title, sourceUrl, body, status,
      annotations: [
        { id, selectedText,
          tags: ["Aggregate", "CQRS"],
          turns: [ { id, seq, kind, schemaId, payload } ] } ] }
```

NE DÜŞTÜ: `start`, `length` ve onlara dayanan yeniden hizalama.
NE KALDI: gömme kararının tamamı — ayrı koleksiyon yok, etiket
koleksiyonu yok, 16 MB sınırı kabul, paylaşımın ayrı koleksiyonda
durması.

`selectedText` KALIYOR ve işi değişti: artık konum bulmaya değil,
**gösterime** yarıyor. Etiket sonuç sayfası "işaretli cümle"yi
gösteriyor ve onu gövdeyi ayrıştırmadan buradan okuyor. Silme onayında
kullanıcıya hangi açıklamanın gittiğini söylemek de buradan.

### Karar 13 — Açıklama silmenin UCU YOK

Uygularken ortaya çıktı: kullanıcının bir açıklamayı, cümleyi silmeden
kaldırması gerekiyor. Yoksa altı çizili kalmasın diye cümleyi silip
baştan yazmak zorunda kalır.

İlk akla gelen "açıklamayı sil" ucu İKİ YERE dokunuyor: gövdeden işaret,
kayıttan iplik. Bu projede transaction yok (ADR-0010), yani araya bir
hata girerse biri gider biri kalır.

Karar 10 bunu zaten çözmüş durumda:

```
  istemci  isareti editorde kaldirir
                    |
                    v
  oto-kayit govdeyi yazar
                    |
                    v
  sunucu   govdede isareti olmayan ipligi atar
```

Yani kaldırma, **var olan gövde kaydının içinden** oluyor. Ayrı uç yok,
ayrı tutarlılık derdi yok. Karar 10 bir temizlik kuralı olarak yazılmıştı;
aslında silmenin mekanizmasının kendisi.

Onay İSTENMİYOR: karar 8'in onayı kazara silmeye karşı. Kullanıcı
"açıklamayı kaldır" dediğinde niyeti belli.

Bedeli: kaldırma oto-kaydı bekliyor, yani bir saniyelik gecikmeyle
kalıcı oluyor. Kullanıcı o arada sekmeyi kapatırsa işaret de geri
geliyor — ikisi birlikte kaybolduğu için tutarsız bir ara hâl yok.

## Risks / Trade-offs

**Noktalı çizgi fark edilmeyebilir** → Vurgudan daha sessiz bir işaret.
Kullanıcı çalışan sayfada görüp karar verecek; renk ya da kalınlık
ayarlanabilir, mekanizma değişmiyor.

**Yüzen çubuk halkanın içeriğini kapatabilir** → Link balonu aynı
sorunu yaşıyor ve seçimin üstünde/altında yer bulan bir yerleşimi var;
aynı mantık kullanılacak.

**Gömülü dizide tek halkayı güncellemek** → `arrayFilters` ya da bütün
diziyi yeniden yazmak. İkincisi basit ama eşzamanlı iki düzenlemede
birini kaybediyor. Bu projede eşzamanlı düzenleme yok (tek kullanıcı
kendi notu); ADR-0011 bu seçimi koda bırakmış.

**16 MB** → ADR-0011 hesabı yapmış: yüz açıklama × üç halka ≈ 300 KB,
gövdeyle birlikte 400 KB. Sınırın kırkta biri.

## Open Questions

**ADR-0011'de bir belge borcu var ve bu change onu kapatmıyor.**
ADR-0032 aralık tabanlı saklamayı düşürdü ama ADR-0011'e haber vermedi:
iki ADR birbirine hiç referans vermiyor ve ADR-0011 hâlâ
`start, length` gösteriyor. Proje kuralı bunu yasaklıyor — bir ADR'nin
bir maddesi düşerse eski ADR'nin başına hangi maddenin hangi ADR'ye
taşındığı yazılır.

Karar 12 yürürlükteki şekli burada yazıyor, yani kod yazarken yanlış
kaynak okunmuyor. Ama ADR tarafı düzeltilmedi; nasıl düzeltileceği
(yeni ADR mi, ADR-0011'in başına not mu) ayrı bir karar ve kullanıcıyla
konuşulacak.

---

# Grup 6 ve 7 — resim ve kaynaklar

## Context

İki iş kaldı ve ikisi de not sayfasının **gövde dışındaki** kısmına
dokunuyor.

**Resim.** Gövde 06'dan beri biçimli bir belge ama resim taşıyamıyor.
Makale yapıştıran kullanıcının şemaları ve ekran görüntüleri gelmiyor.

**Kaynaklar.** Notun bir tane `sourceUrl` alanı var ve künyede
duruyor. Gerçekte bir not birden çok kaynaktan besleniyor: makale, onun
atıf verdiği ikinci makale, bir video, bir kitap bölümü.

Mimari karar ADR-0033'te. Buradakiler onun altındaki ekran ve veri
kararları.

## Decisions

### Karar 14 — Resim YAPIŞTIRILARAK giriyor, düğmeyle değil

Akış tarayıcının kendi sağ tık menüsünü kullanıyor:

```
kaynak sayfada   resme sag tik -> Kopyala
not sayfasinda   sag tik -> Yapistir
```

Özel bir sağ tık menüsü yazılmıyor. Tarayıcının menüsü zaten orada ve
kullanıcı onu biliyor; kendi menümüz hem öğrenilecek ikinci bir şey hem
de klavyeyle yapıştırmayı (`Ctrl+V`) bozmamak için yine aynı yolu
çağırmak zorunda.

**Sayfanın tamamını kopyalayıp yapıştırınca resim GELMİYOR.** Panodaki
HTML resimleri `<img src="https://...">` olarak taşıyor, yani kaynak
siteye bağlı adresler. Onları indirmek ADR-0020'nin yasakladığı dışa
istek; adres olarak bırakmak hotlink. Üçüncü yol yok, o yüzden
düşüyorlar. Word de aynısını yapıyor.

Kullanıcıya bunun söylenmesi gerekiyor, yoksa "resimlerim kayboldu"
diye okunuyor: yapıştırma şeridi "Resimler gelmedi — resme sağ tıklayıp
ayrıca yapıştır" diyor.

### Karar 15 — Yükleme BAŞARISIZSA gövdeye hiçbir şey konmuyor

Sıra şöyle:

```
1  panodaki dosya okunur
2  YUKLENIR          <- burada basarisiz olabilir
3  govdeye dugum konur
```

Yükleme başarısızsa adım 3 hiç olmuyor ve kullanıcıya şerit üzerinden
sebep yazılıyor. Tersi sıra — önce yer tutucu koyup sonra yüklemek —
daha "hızlı" görünürdü ama başarısızlıkta gövdede kırık bir resim
bırakırdı ve o gövde oto-kayıtla sunucuya giderdi.

### Karar 16 — Resim SATIR İÇİ bir düğüm, blok değil

Resim bir KARAKTER gibi davranıyor: paragrafın içinde yaşıyor.

```
once [resim] sonra        <- ayni paragrafta, metinle yan yana
```

Bunun doğrudan sonuçları:

```
yanina bosluk konabiliyor      -> imlecle saga sola itiliyor
onundeki harf silinebiliyor    -> geri tusu resmi geri cekiyor
hizasi PARAGRAFIN hizasi       -> arac cubugu zaten hizaliyor
```

**Hiza için resme ayrı nitelik VERİLMİYOR.** Resmi ortalamak, içinde
bulunduğu paragrafı ortalamak demek. İki ayrı hiza kaynağı olsaydı
hangisinin kazandığı belirsiz kalırdı.

Nitelikleri:

```
src    /api/v1/files/<dosyaId>   BICIMI DOGRULANIYOR
alt    kullanicinin yazdigi metin (bos olabilir)
width  10-100                    YUZDE, piksel degil
```

`height`, `style`, piksel genişliği ve `textAlign` YOK.

**`src` serbest adres KABUL ETMİYOR:** yalnız kendi dosya ucumuzun
biçimi geçiyor. Serbest bırakılsaydı beyaz liste hotlink'e açılırdı.

**Genişlik YÜZDE, piksel değil.** Gövdenin genişliği ekrana göre
değişiyor; piksel saklansaydı dar bir ekranda resim kolonu taşardı.
Yükseklik hiç saklanmıyor — oranı tarayıcı koruyor.

**Yapıştırılan `width` alınmıyor**, aralık içinde olsa bile: sayfadan
gelen `width="50"` 50 PİKSEL demek, bizim `data-width="50"` ise %50.

NE DEĞİŞTİ: resim blok düğümken satır içi oldu; kendi `textAlign`
niteliği kalktı. İlk hâli blok bir düğümdü ve ekranda denenince
kullanılamaz bulundu — resim kendi satırını kaplıyor, yanına hiçbir
şey yazılamıyor, imleçle yeri değiştirilemiyordu. Her metin
editöründe resim bir karakter gibi davranıyor; burada da öyle oldu.

NE DEĞİŞMEDİ: `src`'nin serbest adres kabul etmemesi, genişliğin
yüzde olması, `height`/`style`'ın yokluğu, yapıştırılan sayfanın
resimlerinin düşmesi.

**ESKİ KAYITLAR TAŞINIYOR.** Blok sürümde saklanan resimler belgenin
doğrudan çocuğu; yeni şema onları kabul etmiyor ve editör sessizce
atardı — kullanıcı resimlerinin kaybolduğunu görürdü. Okuma yolunda
bir dönüşüm var: belgenin çocuğu olan her resim bir paragrafa
alınıyor, eski hizası da paragrafa taşınıyor. İlk oto-kayıtla yeni
biçim yazılıyor. Göç mekanizması yok (ADR-0010), bu yüzden dönüşüm
okuma tarafında.

### Karar 20 — Boyut KÖŞESİNDEN SÜRÜKLENEREK veriliyor

Resim seçilince sağ alt köşesinde bir tutamak beliriyor; sürüklenince
genişlik değişiyor ve o anki oran resmin üstünde yazıyor.

```
  +------------------+
  |                  |
  |      resim    %64|
  |                  #   <- tutamak, YALNIZ secili resimde
  +------------------+
```

**Belgeye YALNIZ fare bırakılınca yazılıyor.** Her fare hareketinde
yazmak yüzlerce işlem demekti ve her biri geri alma geçmişine bir adım
eklerdi: tek bir boyutlandırmadan sonra `Ctrl+Z` yüz kere basılması
gerekirdi. Sürükleme sırasında gösterilen boyut bir ÖNİZLEME.

**Tutamak yalnız seçiliyken görünüyor:** her resmin köşesinde sürekli
duran bir kare, okunan sayfayı arayüzle doldururdu.

NE DEĞİŞTİ: boyut önce dört basamaklı düğmelerle veriliyordu
(%25/%50/%75/%100, resmin üstünde beliren bir kutudan). Ekranda
denenince kullanılamaz bulundu: izin verilen dört boydan birini
seçmek, boyutlandırmak değil. Kutu tamamen kalktı — hizalama zaten
araç çubuğunda, boyut da artık tutamakta.

NE DEĞİŞMEDİ: genişliğin yüzde olarak saklanması ve aralığı (10-100).
### Karar 21 — Büyütmenin kendi düğmesi var

Resmin sağ üst köşesinde bir büyüteç duruyor; tıklanınca resim tam
ekran açılıyor. Esc, kapatma düğmesi ve zemine tıklamak kapatıyor.

**Resmin KENDİSİNE tıklamak büyütmüyor, SEÇİYOR.** Seçim boyutlandırma
tutamağının çıkması için gerekli (karar 20). Tıklamak hem seçip hem
büyütseydi, boyut değiştirmek isteyen kullanıcı her seferinde tam
ekrana düşerdi.

**Büyüteç fareyle üstüne gelince beliriyor**, seçiliyken de duruyor:
her resmin köşesinde sürekli duran bir ikon okunan sayfayı arayüzle
doldururdu.

**Tam ekran katmanı gövdenin DIŞINDA çiziliyor** (React portal ile
`document.body`). İçeride kalsaydı editörün kendi yığılma bağlamına
girer ve sayfanın tamamını örtemezdi; dahası basılan tuşlar
ProseMirror'a ulaşır, Esc gövdeye yazılırdı.

### Karar 17 — Dosya kaydı NOTA bağlı, gövdeye değil

`files` kaydı hangi nota ait olduğunu biliyor:

```
files
  _id, userId, noteId, mime, size, createdAt
```

Gövdede geçip geçmediğine BAKILMIYOR. Gövde kazanır kuralı açıklamada
işe yarıyordu çünkü açıklama kaydı gövdeyle aynı anda yazılıyor; dosya
öyle değil — yükleme ayrı bir istekle, gövde kaydından ÖNCE oluyor.
Gövde kaydına bakıp "geçmiyorsa sil" demek, kullanıcı resmi yapıştırıp
daha kaydetmeden önce dosyayı silmek olurdu.

Bedeli: gövdeden silinen resmin dosyası diskte kalıyor (öksüz dosya).
ADR-0033 bunu bilerek kabul ediyor; temizlik ayrı bir iş.

### Karar 18 — Kaynak TEK DEĞİL LİSTE

`sourceUrl` tek bir adres tutuyordu. Yerine liste geliyor:

```
sources: [ { id, url, label } ]
```

`label` boş olabilir; boşsa ekranda adresin kendisi yazılıyor. Sunucu
adresin ŞEMASINI doğruluyor (`http`, `https`) — bugünkü `sourceUrl`
kuralının aynısı.

**Eski veri taşınıyor:** `sourceUrl` dolu olan notlarda o adres listenin
ilk öğesi oluyor. Alan kalkıyor; iki yerde aynı bilgiyi tutmak, ikisinin
zamanla ayrı düşmesi demek.

### Karar 19 — Kaynaklar bölümü gövdenin ALTINDA

Künyede değil, sayfanın en altında:

```
+--------------------------------------------------+
|  kunye: ad, menu, bicim araclari                 |
|--------------------------------------------------|
|                                                  |
|  govde                                           |
|                                                  |
|--------------------------------------------------|
|  Kaynaklar                                       |
|    - https://... (makale adi)          [Sil]     |
|    - https://...                       [Sil]     |
|  [+ Kaynak ekle]                                 |
+--------------------------------------------------+
```

Künyede duramıyor: künyenin sağı biçim araçlarına ayrıldı ve üç dört
kaynak orayı okunmaz yapardı. Altta durması okuma sırasına da uyuyor —
kaynakça makalenin sonunda olur.

**Tek kaynaklı notta da aynı yerde duruyor.** Bugünkü künyedeki "Kaynak:"
satırı kalkıyor; iki ayrı yerde kaynak göstermek, kullanıcının hangisine
bakacağını bilememesi demek.

## Risks / Trade-offs

**Öksüz dosya birikir.** Kabul edildi (ADR-0033). Tek kullanıcılı bir
defterde büyüme hızı düşük.

**Depo ayarlanmadan resim yüklenemez.** Kurulum bir adım uzuyor.
Yapılandırma eksikse uygulama AÇILIYOR ama yükleme ucu açık bir hata
dönüyor — açılmamak, resim kullanmayan birinin uygulamasını da
kapatırdı.

**`sourceUrl` kalkıyor.** İstemcide ve testlerde geçtiği her yer
değişiyor. Taşıma tek seferlik ve geri alınamıyor.
