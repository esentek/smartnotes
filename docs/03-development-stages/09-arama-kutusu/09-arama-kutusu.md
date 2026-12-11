# 09 — Notlarda arama kutusu

Change: `09-notlarda-arama-kutusu`.

Header'ın ortasında bir arama kutusu, altında dört kapsam çipi. Ne
arayacağını seçiyorsun, yazıyorsun, Enter'a basıyorsun; sonuçlar kutunun
altından iniyor. Bu aşamadan önce defterde arama diye bir şey yoktu — ne
bir uç, ne bir ekran.

## Ne bitti

```
header ortasinda arama kapsulu             BITTI
dort kapsam cipi, hep gorunur              BITTI
kapsama gore degisen yonlendirme yazisi    BITTI
Enter ya da ara dugmesi                    BITTI
acilir sonuc listesi, 8 satir              BITTI
eslesen sozun vurgulanmasi                 BITTI
"tumunu gor" + tam sayfa sonuc + adresi    BITTI
sonuc yoksa diger kapsamlari onerme        BITTI
GET /notes/search ucu                      BITTI
aranabilir duz metin + Turkce metin dizini  BITTI
yeniden kurma komutu                        BITTI
```

Ekranda çalışan hâli:

```
kutuya tikla       -> cipler zaten orada: Not | Not adi | Aciklama | Etiket
cipi sec           -> kutudaki yazi degisir ("Notlarin icinde ara...")
yaz + Enter        -> sonuclar kutunun altinda, en cok 8 satir
satira tikla       -> not acilir, liste kapanir
cip degistir       -> ayni soz yeni kapsamda YENIDEN aranir
Esc                -> liste kapanir, yazdigin kalir
"20 sonucun tumunu gor" -> /ara/body/<soz> tam sayfa
```

## Dört kapsam, dört ayrı arama

```
KAPSAM      NEREDE ARAR              NE DONER
Not adi     notun adi                not listesi
Not         govdenin metni           not + govdede bulunan parca
Aciklama    isaretli cumle + halkalar aciklama + kaynak not
Etiket      etiket adlari            etiket + eslesme sayisi
```

Çip sırası soldan sağa budur; **açılışta seçili olan "Not"**. Sıra ile
varsayılan ayrı iki şey: insan not adını en dar ve en kesin arama
sanıyor, o yüzden önce o duruyor; ama en sık aranan şey gövde.

"Etiket ara" **yeni arka uç istemedi**: var olan `/tags` ucu zaten bütün
etiketleri sayılarıyla döndürüyor, sonuca tıklamak 08'de yazılmış etiket
sonuç sayfasını açıyor.

## Gövdeyi aranabilir yapan şey

Gövde düz yazı değil, belge olarak saklanıyor. Biçim değişen her yerde
cümle ayrı düğümlere bölünüyor:

```
"Aggregate tek **transaction** icinde kaydedilir"

veritabaninda:  "Aggregate tek " + "transaction" + " icinde kaydedilir"
                                    (kalin oldugu icin ayri dugum)
```

Veritabanı bu ağacın içinde "transaction içinde" dizisini göremiyor. O
yüzden aynı metnin **düz hâli** ayrı bir koleksiyonda satır satır
duruyor:

```
hesap   tur          not   aciklama   metin
u1      title        n1    -          Aggregate Tasarimi
u1      body         n1    -          Aggregate tek transaction icinde...
u1      annotation   n1    a7         tek transaction icinde / burasi onemli
```

**Niçin notun içinde bir alan değil:** MongoDB'nin metin araması tek bir
alana sınırlanamıyor (`{title: {$text: ...}}` → "unknown operator") ve bir
koleksiyonda tek metin dizini olabiliyor. Notun içine üç alan konsa arama
üçünde birden arardı ve "başlıkta mı gövdede mi bulundu" ayrılamazdı —
dört kapsam tek kapsama çökerdi. Ayrıntı: ADR-0035.

Satırlar notun yazıldığı yedi yolun hepsinde tazeleniyor (gövde, ad,
açıklama ekleme, halka ekleme/değiştirme/silme, not oluşturma) ve hepsi
tek bir fonksiyondan geçiyor — satırın metni yedi ayrı yerde
hesaplanmıyor.

## Türkçe harfler: ölçüldü, tahmin edilmedi

Boş bir deneme veritabanında MongoDB 8'in Türkçe metin dizini sınandı,
sonra aynı davranış canlı sunucuda doğrulandı:

```
ARANAN    SONUC        NOT
"IŞIK"    bulundu      "Işık hızı sabittir" notunu getiriyor
"ışık"    bulundu
"Işık"    bulundu
"cocuk"   bulundu      "Çocuk" — sapka ve noktalar onemsiz
"COCUK"   bulundu
"isik"    BULUNMADI    Turkce'de baska bir kelime
"aggre"   BULUNMADI    dizin KELIME tutuyor, parca degil
```

Katlamayı **veritabanı** yapıyor, dizinin dili üzerinden
(`default_language: "turkish"`). Go tarafında hiçbir küçültme yok.

Yolda bir tuzak bulundu: `collation` arama yolunda **hata vermeden**
yok sayılıyor. Kodu okuyan "burada Türkçe katlama var" sanabilir. ADR-0035
bunu yazıya geçirdi.

## Hesap sınırını veritabanı zorluyor

Dizin `{userId: 1, kind: 1, text: "text"}` sırasıyla kurulu. MongoDB
bileşik metin dizininde önek anahtarları için eşitlik şartı istiyor:

```
hesap kimligi verilmeyen arama
  -> "failed to use text index to satisfy $text query"
```

Yani kayıt sahipliğini unutan bir sorgu sessizce başkasının notunu
döndürmüyor, **patlıyor**. Bu kuralın kod incelemesine değil veritabanına
bağlandığı ilk yer.

## Yeniden kurma komutu

```
docker compose run --rm api -rebuild-search
```

Bütün notları tarar, arama satırlarını baştan üretir, kaç satır yazdığını
log'a yazar. Not kayıtlarına dokunmaz. İki kez çalıştırmak güvenli.

Ayrı bir çalıştırılabilir dosya **değil**, var olan binary'ye bir bayrak:
ADR-0028 arka ucun tek binary olmasını söylüyor. Yan faydası, düz metni
üreten kodun tek yerde kalması.

Bu aşamada bir kere çalıştırıldı: 09 öncesinde yazılmış notların hiç
arama satırı yoktu.

## Üç hata uçtan uca kontrolde çıktı

Birim testleri üçünü de kaçırdı; üçünün de artık nöbetçisi var.

**1. Arama ucu `/notes/:id` rotasına takılıyordu.** Rota ilk yazımda en
sona konmuştu; Fiber rotaları kayıt sırasına göre eşlediği için "search"
bir not kimliği sanıldı ve uç 404 döndü. İlginç olan: kodda tam bu
uyarının yazılı olması — `/notes/counts` aynı sebeple `/:id`'den önce
kayıtlıydı ve yorumu da duruyordu.

Birim testleri yakalamadı çünkü handler kendi testinde doğru çalışıyordu,
ona hiç gelinmiyordu. Koruma testi de yakalamadı: oturum kontrolü rotadan
önce koşuyor ve 401 dönüyordu.

**2. "1 sonuç" yazıp hiçbir şey göstermiyordu.** Nota bağlanma `$facet`
içindeydi: yalnız gösterilecek satırlar nota bağlanıyordu, `total` ise
bağlanamayan satırları da sayıyordu. Bağlanma facet'ten öne alındı; artık
notu olmayan satır sayıya da girmiyor.

**3. Açılır liste notun ALTINDA kalıyordu.** Listenin arkası zaten beyaz
ve donuktu; sorun saydamlık değil boyama sırasıydı. Notun yazıları
listenin önüne geçiyor, ikisi iç içe okunuyordu.

```
serit  backdrop-blur var, z-index YOK
  |
  +-- acilir liste  z-50   <-- bu sayi SERIDIN ICINDE kaliyor
not yuzeyi          z-index YOK

backdrop-blur seritte yeni bir yigin baglami aciyor. Icerideki z-50
disaridaki hicbir seyle karsilastirilmiyor; karsilastirilan sey
seridin KENDI yuksekligi ve o yoktu.
```

Şeride `relative z-30` verildi: not yüzeyinin üstünde, mobil çekmecenin
(z-40) ve tam sayfa katmanlarının (z-50) altında.

Nöbetçisi zayıf ve bunu kendi içinde yazıyor: jsdom boyama yapmadığı
için test yalnız sınıfın yerinde durduğuna bakıyor. Silinmesini yakalar,
yanlış sayı seçilmesini yakalamaz.

## Bilinen sınırlar

```
1  "isik" yazan "ışık"i bulamaz
   Turkce'de dogru davranis ama Turkce klavyesi olmayani zorlar.

2  Kelime ortasi aranamaz, bosluk da atlanamaz
   "aggre" -> "aggregate" yok. Dizin TAM KELIME tutuyor.
   NOT ADINDA daha cok batiyor: "Deneme 3" adli notu "Deneme3" diye
   arayan bulamiyor, cunku dizinde iki ayri kelime duruyor.

3  Sonuc parcasinda eslesen kelime gorunmeyebilir
   Parcayi kesmek icin eslesmenin YERINI bulmak gerekiyor ve o arama
   harf duyarli (Go'da katlama yapilmiyor). Istemcideki VURGU bundan
   etkilenmiyor: o dile duyarli katlama kullaniyor.

4  Mobil yerlesim tasarlanmadi
   Bilerek birakildi; mobil kendi zamaninda.
```

Üçü de teste yazıldı: biri bir gün düzeltilirse ilgili test kırmızıya
düşüyor ve kararın bilinçli değiştiğini gösteriyor.

## Tarayıcıda yapılan kontroller

Otomatik testlerin ulaşamadığı üç şey insanda sınandı:

```
1  Cipler ve kapsul seritte duzgun duruyor mu    GECTI
2  Vurgulu parca okunur gorunuyor mu             GECTI
3  Liste ekrandan tasiyor mu                     GECTI
```

Üçü de geçti; aynı bakışta yukarıdaki 3. hata çıktı. Yerleşim ve
okunurluk jsdom'da ölçülmüyor, bu yüzden bu bakış otomatik testin yerine
geçmiyor — onun göremediği yeri görüyor.
