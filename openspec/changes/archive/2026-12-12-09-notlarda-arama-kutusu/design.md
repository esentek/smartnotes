# Design

## Context

Gerekçe: `proposal.md` → Why.

Tasarımı belirleyen üç olgu, ikisi ölçülerek bulundu:

**1. Gövde düz metin değil.** Belge olarak saklanıyor (ADR-0011); biçim
değişen her yerde cümle ayrı düğümlere bölünüyor. Veritabanı bu ağacın
içinde bir söz dizisi arayamaz.

**2. MongoDB'nin metin dizini Türkçe'yi doğru katlıyor.** Boş bir deneme
veritabanında ölçüldü (MongoDB 8, `default_language: "turkish"`):

```
"IŞIK" / "ışık" / "Işık"  ->  "Işık" geçen notu buluyor
"ISIK"                    ->  buluyor ( I -> ı, Turkce kurali )
"isik"                    ->  BULMUYOR ( Turkce'de baska kelime )
"cocuk"                   ->  "Çocuk" buluyor ( sapka/nokta onemsiz )
"sehir"                   ->  "şehir" buluyor
"mim"                     ->  "mimari" BULMUYOR ( dizin kelime tutuyor )
"okuma"                   ->  "okudum" BULMUYOR ( kok bulma zayif )
```

**3. `$text` tek bir alana sınırlanamıyor ve bir koleksiyonda tek metin
dizini olabiliyor.** İkisi de ölçüldü:

```
{ baslik: { $text: ... } }      ->  "unknown operator: $text"
ikinci bir metin dizini kurmak  ->  "An equivalent index already exists"
```

Bu üçüncü olgu veri modelini belirledi: dört modun ayrılması gerekiyorsa
aranan metinler ayrı ALANLARDA değil ayrı SATIRLARDA durmak zorunda.

## Goals / Non-Goals

**Goals**

- Dört kapsamın birbirine karışmaması — "yalnız gövdelerde ara" demek
  mümkün olmalı.
- Harf katlamasının tek bir yerde, veritabanında olması (ADR-0034'ün
  kuralı).
- Hesap sınırının sorgu yazarken unutulamaması.
- Aramanın bütün notları okumadan, dizinden çalışması.

**Non-Goals**

- Kelime ortası arama. Dizin kelime tutuyor; parça arama ikinci bir
  mekanizma demek.
- Çekim eklerinin birleşmesi ("okuma" → "okudum"). Ölçüldü, MongoDB'nin
  Türkçe kök bulması bunu yapmıyor; kendi kök bulma kodumuzu yazmak bu
  aşamanın işi değil.
- Alaka sırası (relevance). Sonuçlar ilerleyen tarihte sıralanabilir;
  bu aşamada sıra sabit ve öngörülebilir olacak.

## Decisions

### Karar 1 — Düz metinler ayrı bir koleksiyonda, satır satır

Her aranabilir birim bir satır:

```
hesap   tur        not   aciklama   metin
-----   --------   ---   --------   ------------------------------
u1      baslik     n1    -          aggregate tasarimi
u1      govde      n1    -          olay akisi anlatiliyor
u1      govde      n2    -          aggregate tek transaction
u1      aciklama   n2    a7         burasi onemli
```

- `baslik` ve `govde`: not başına bir satır.
- `aciklama`: açıklama başına bir satır — işaretli cümle ve o
  açıklamanın halkalarının metni birlikte. Sonuç açıklamayı
  gösterebilmek için hangi açıklama olduğunu taşıyor.
- Etiket satırı YOK: etiket araması var olan uçları kullanıyor (karar 6).

**Niçin notun içinde bir alan değil:** ilk plan buydu ve kullanıcı da onu
onaylamıştı. Ölçüm kapattı: `$text` alana sınırlanamıyor, yani notun
içinde üç ayrı alan olsa bile arama üçünde birden arardı ve "başlıkta mı
gövdede mi bulundu" ayrılamazdı. İkinci bir metin dizini de kurulamıyor.

**Yan kazanç:** not kaydı büyümüyor, dolayısıyla not okuma yolu hiç
etkilenmiyor. Alan notun içinde olsaydı her not okumasında taşınacak ve
projeksiyonla elenmesi gerekecekti.

**Bedeli:** iki yazma tek işlem değil. Gövde kaydedilip arama satırı
yazılamazsa satır eskide kalır. Karşılığı karar 8.

### Karar 2 — Dizin `hesap + tür + metin` sırasıyla bileşik

```
{ userId: 1, kind: 1, text: "text" }   default_language: "turkish"
```

Ölçümde doğrulandı: `{userId, kind, $text}` sorgusu `TEXT_MATCH` →
`IXSCAN` ile dizinden çalışıyor, `indexPrefix` hesap ve türü taşıyor.

Bu sıranın ikinci bir faydası var ve tasarımın en değerli parçası o:
**önek eşitlikleri verilmeyen sorgu hata veriyor.**

```
hesap kimligi olmadan arama  ->  "failed to use text index to satisfy
                                  $text query (are equality predicates
                                  given for all prefix fields?)"
```

Yani kayıt sahipliğini unutan bir sorgu sessizce başkasının notunu
döndürmüyor, patlıyor. ADR-0027'nin kayıt sahipliği kuralını
veritabanı kendi zorluyor hâle geliyor.

**Elenen seçenek:** `{text: "text"}` tek anahtarlı dizin + sorguda
`userId` süzgeci. Çalışır ama hesap sınırı yalnız kodun dikkatine kalır.

### Karar 3 — Harf katlaması dizinin dilinden geliyor, Go'dan değil

`default_language: "turkish"` katlamayı yapıyor ve Türkçe kurallarına
göre yapıyor. Go tarafında hiçbir küçültme, hiçbir harf eşlemesi yok —
ADR-0034'ün kuralı yerinde kalıyor.

**Ölçülen tuzak:** `$text` sorgusuna `collation` verilebiliyor, hata
vermiyor, **uygulamıyor da.** Regex'te de aynı. Kodu okuyan "burada
Türkçe katlama var" sanabilir. ADR-0035 bu cümleyi yazacak.

**Elenen seçenek:** `golang.org/x/text/cases` ile Go tarafında katlayıp
katlanmış metni saklamak. Türkçe katlamanın iki ayrı uygulaması olurdu
(Go'da ve MongoDB'de) ve ikisinin her sürümde aynı cevabı vermesi
gerekirdi — ADR-0034'ün tam olarak elediği şey.

### Karar 4 — Tek uç, mod bir parametre

`GET /notes/search?q=<söz>&mode=<baslik|govde|aciklama>`

Dört mod aynı mekanizmayı kullanıyor, yalnız `kind` değeri değişiyor.
Mod başına ayrı uç (`/notes/search/body` gibi) dört rota, dört handler ve
aynı kodun dört kopyası demekti.

Yanıt: eşleşme listesi ve TOPLAM sayı. Toplam sayı ayrı geliyor çünkü
açılır liste sekiz satır gösterip "yirmi sonucun tümünü gör" yazacak.

### Karar 5 — Metin parçası sunucuda kesiliyor

Eşleşmenin geçtiği parça (`...bir aggregate tek transaction içinde...`)
sunucuda üretiliyor. İstemci notun gövdesine sahip değil — sahip olması
için her sonuç için notu indirmesi gerekirdi.

Vurgu İSTEMCİDE: eşleşen söz parçanın içinde React düğümleri olarak
çiziliyor. `innerHTML` yasak (ADR-0021) ve sunucudan işaretlenmiş metin
göndermek tam o yasağın engellediği şey.

### Karar 6 — Etiket modu var olan uçları kullanıyor

`GET /tags` hesabın bütün etiketlerini sayılarıyla döndürüyor; etiket
sayısı az ve liste zaten tek istekte geliyor. Etiket modu bu listeyi
süzüyor, sonuca tıklamak var olan `/e/<etiket>` görünümünü açıyor.

Yeni uç, yeni dizin, yeni satır türü yok. Etiket araması için `kind:
"etiket"` satırları açmak var olan iyi çalışan bir yolu ikiye bölerdi.

### Karar 7 — Arama satırları repository'de, gövdeyle aynı yerde yazılıyor

Gövde kodda yalnız iki yerde yazılıyor (`Create`, `UpdateBody`), not adı
bir yerde (`UpdateTitle`), açıklamalar dört yerde (`AddAnnotation`,
`AddTurn`, `UpdateTurn`, `DeleteTurn`). Arama satırının yazılması bu
noktalara bağlanıyor — application katmanına değil.

Sebep: application katmanı bir gün yeni bir yazma yolu açarsa oradaki
çağrıyı unutabilir; repository metodunun kendisi tek geçiş noktası.

### Karar 8 — Yeniden kurma betiği baştan var

`scripts/` altında arama satırlarını notlardan yeniden üreten bir komut
ilk sürümde yazılıyor, sonra ihtiyaç belirince değil. İki işi birden
yapıyor:

- Var olan notların satırlarını ilk kez dolduruyor (geçiş).
- Satırlar notlarla ayrı düştüğünde düzeltme yolu oluyor — karar 1'in
  bedelinin karşılığı.

### Karar 9 — Yazarken aranmıyor

Arama Enter ya da düğmeyle başlıyor. Harf başına arama her tuşta
veritabanına gider ve yarım yazılmış kelimenin sonucu yanıltıcı olur —
dizin kelime tuttuğu için "mimar" ile "mimari" ayrı şeyler.

### Karar 10 — Açılır listenin adresi yok, tam sayfanın var

Açılır liste geçici: Esc kapatıyor, dışına tıklamak kapatıyor, sayfa
yenilenince gitmesi beklenen davranış. Tam sayfa sonuç kalıcı bir görünüm,
adresi var: `/ara/<mod>/<sorgu>`.

07 ve 08'de öğrenilen ders adresi olan GÖRÜNÜMLER içindi; her geçici
katman için adres üretmek adres uzayını şişirirdi.

### Karar 11 — Mod değerleri İngilizce, kullanıcıya görünen adlar Türkçe

Saklanan ve adreste geçen değerler: `title`, `body`, `annotation`.
Ekranda görünen adlar Türkçe: "Not adı", "Not", "Açıklama".

```
veritabanindaki kind    title | body | annotation
ucun mode parametresi   title | body | annotation
adres                   /ara/body/aggregate
cipin uzerindeki yazi   Not
```

İlk taslakta değerler Türkçe yazılmıştı (`govde`, `baslik`). Dil kuralı
bunu kapatıyor: veritabanı şeması İngilizce (`CLAUDE.md` → Dil). Aynı şey
bir kere yaşanmış — okuma statüleri ilk sürümde Türkçe saklanıyordu ve
kural gereği `to-read` / `read` biçimine çevrildi (`reading_status.go`).

Üç değer, iki dil: tek sözlük yerine iki sözlük tutmak bir bedel, ama
kural bu bedeli zaten ödemiş durumda — statüler de böyle çalışıyor ve
görünen adı sunucu döndürüyor, istemci sabit yazmıyor.

### Karar 12 — Çipler her zaman görünür

Seçenekler açılır bir listenin içinde saklanmıyor. Üst şerit ~48
pikselden ~76 piksele çıkıyor; bu bilinçli bir takas: hangi kapsamda
arandığı her an görünür oluyor ve kapsam değiştirmek tek tıklama.

### Karar 13 — Satır yazma hatası yutulmuyor, gövdeden SONRA geliyor

Sıra: önce gövde (ya da ad, ya da açıklama), sonra arama satırı. Satır
yazılamazsa hata çağırana dönüyor.

```
govde yazildi  +  satir yazildi   ->  normal
govde yazildi  +  satir yazilamadi ->  cagiran hata goruyor,
                                       govde KAYITLI, satir eski
govde yazilamadi                   ->  satira hic gelinmiyor
```

Ortadaki durum kullanıcıya "kaydedilemedi" gösteriyor ama gövde aslında
kayıtlı — yanıltıcı. Buna rağmen hatayı yutmamayı seçtim: oto-kayıt 1,2
saniyede bir geçtiği için bir sonraki geçiş satırı da yazıyor, yani
durum kendini onarıyor. Hatayı yutmak ise aramanın sessizce eksik
çalışmasına yol açardı ve bunu hiçbir yerden fark etmezdik.

Ters sıra (önce satır, sonra gövde) elendi: gövde yazılamazsa satır,
notta olmayan bir metni aranabilir gösterirdi.

Depo bu projede log yazmıyor (logger enjekte edilmiyor), dolayısıyla
"sessizce logla ve devam et" üçüncü bir seçenek olarak mevcut değil.

### Karar 14 — Satırlar notun o anki hâlinden yeniden üretiliyor

Yedi yazma yolu var ve hiçbiri satırın metnini kendi elindeki parçadan
hesaplamıyor: hepsi notu okuyup satırların tamamını yeniden yazan tek
bir yoldan (`aramaTazele`) geçiyor.

Alternatif her yolda kendi hesabını yapmaktı: `AddTurn` yalnız o
halkanın metnini, `UpdateBody` yalnız gövdeyi. Daha az okuma, ama yedi
ayrı hesap demek — biri yanlış olduğunda arama sessizce eksik çalışır.

Bedeli ölçüldü: aynı testler satır yazma açıkken 4,76 saniye, kapalıyken
5,33 saniye. Fark gürültünün içinde.

Yan fayda: bu fonksiyon yeniden kurma betiğinin (karar 8) not başına
yaptığı işin aynısı, yani iki yerde iki ayrı mantık yok.

## Risks / Trade-offs

**Arama satırları notla ayrı düşebilir** → Yazma repository'de tek
noktada (karar 7) ve yeniden kurma betiği ilk sürümde var (karar 8).

**"isik" yazan "ışık"ı bulamaz** → Türkçe açısından doğru davranış, ama
Türkçe klavyesi olmayan kullanıcıyı zorlar. Sonuç çıkmadığında ne
yapabileceği ekranda yazıyor. Çare ileride parça aramaya düşmek olabilir;
bu aşamada bilinen sınır.

**Kelime ortası aranamıyor** → Kullanıcıya söyleniyor, gizlenmiyor.
İleride çare: sonuç boşsa parça aramaya düşmek.

**Düz metin ikinci kopya, disk iki katına yakın** → En uzun notta ~200
KB. Tek kullanıcılı bir defter için önemsiz; not okuma yolu hiç
etkilenmiyor.

**Oto-kayıt başına bir fazladan yazma** → Oto-kayıt yazma durduktan 1.2
saniye sonra çalışıyor, yani dakikada birkaç kez. Ölçülebilir bir yük
değil.

**Tek metin dizini sınırı ileride sıkıştırabilir** → Bu koleksiyonun tek
işi arama; başka bir metin dizinine ihtiyacı doğması beklenmiyor.

## Migration Plan

1. Koleksiyon ve bileşik dizin kuruluyor (modülün `Indexes` listesinden).
2. Yeniden kurma betiği çalıştırılıyor: var olan bütün notların başlık,
   gövde ve açıklama satırları üretiliyor.
3. Yeni uç ve yüzey açılıyor.

Geri dönüş: koleksiyon düşürülüp uç kapatılıyor. Not kayıtlarına hiç
dokunulmadığı için geri dönüş veri kaybı taşımıyor — karar 1'in bir
faydası daha.
