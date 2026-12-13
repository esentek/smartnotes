# Design

## Context

Gerekçe için `proposal.md` → Why.

Bugünkü durum:

- `Turn` yapısı `{ID, Seq, Kind, Payload Document}` taşıyor. `Payload` bir zengin
  metin belgesi; serbest halkanın biçimli yazısı orada duruyor.
- `TurnKindForm` sabiti tanımlı ama `ValidateTurn` onu reddediyor.
- `AnnotationSearchText` halkanın metnini `PlainText(t.Payload)` ile çıkarıyor.
  Dil notu belge taşımayacaksa bu fonksiyon onu göremez.
- `ThreadView` ipliği sabit bir düzende çiziyor: etiketler üstte, altında bütün
  halkalar tek liste hâlinde, hepsi açık. Sıra saklanmıyor, hesaplanıyor ve
  parçalama yok.

Bağlayıcı kısıtlar: arka uç dil modeline çıkmaz
([ADR-0020](../../../docs/02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)),
kullanıcı metni HTML olarak çizilmez
([ADR-0021](../../../docs/02-architecture/adr/tr/0021-istemci-guvenligi.md)),
açıklamalar notun kaydına gömülü kalır
([ADR-0011](../../../docs/02-architecture/adr/tr/0011-dokuman-sinirlari.md)).

## Goals / Non-Goals

**Goals:**

- Kopyala-yapıştır arada dururken sohbetin tamamını tek kayıtta toplamak.
- Kullanıcının kendi yazdığının, yeniden yapıştırmada silinmemesi.
- Kullanıcının kutuları kendi okuma sırasına göre dizebilmesi.

**Non-Goals:**

- Ayrıştırıcının her dil modelinin her çıktısını tanıması.
- Dil notunun alan alan düzenlenebilir olması. Yapıştırmadan önceki gözden geçirme
  kullanıcının elinde.

## Decisions

### 1. Giriş noktası ipliğin üst bandı, seçim balonu değil

Dil notu "Etiket ekle"nin yanından açılır. Seçim balonuna yeni düğme eklenmez.

**Neden.** Dil notu bir açıklamanın parçası, açıklamanın alternatifi değil. Seçim
balonundan açılsaydı, kullanıcı önce açıklama mı dil notu mu açacağına karar
etmek zorunda kalırdı; oysa dil notu her zaman bir açıklamanın içinde yaşıyor.
Yan etki: cümleye bağlı olmayan dil notu kendiliğinden imkânsız oluyor.

### 2. Önce uyarı, sonra kutu

"Dil notu ekle" doğrudan kutu açmaz; önce dil notunun ne olduğunu ve neden prompt
gerektiğini söyleyen bir uyarı çıkar.

**Neden.** Dil notu, uygulamanın **dışında** bir adım gerektiren tek özellik.
Kullanıcı kutuyu boş bulup "buraya ne yazacağım" demesin diye, işin şeklini
açılmadan önce söylüyoruz. Diğer bütün kutular kendi içinde tamamlanıyor; bu
tamamlanmıyor ve bunu ekranın söylemesi gerekiyor.

### 3. Prompt üretmek ile cevabı almak AYRI yerlerde

Prompt kutusu yalnız promptu üretir ve kopyalatır. Cevap, açıklama kutusundaki
**Dil notu** parçasına yapıştırılır.

**Neden ayrı.** İlk tasarımda ikisi aynı kutudaydı; gerekçesi "döngü tek yerde
kapansın" idi. Yanlış çıktı, iki sebeple:

1. **İki iş aynı anda olmuyor.** Promptu alıp uygulamadan çıkıyorsun; cevap
   dakikalar, bazen günler sonra geliyor. Aynı kutuda durmaları, hiçbir zaman
   birlikte kullanılmayan iki alanı yan yana koymak demekti.
2. **Kutu ne iş yaptığını söyleyemiyordu.** İçinde hem "şunu kopyala" hem "şunu
   yapıştır" olunca, kullanıcı hangisinin sırası olduğunu kutudan okuyamıyordu.

Şimdi her kutunun tek işi var: prompt kutusunda **tek** düğme (kopyala), dil notu
parçasında **tek** alan (yapıştır). Prompt kutusu kapanınca yapıştırma alanı açık
geliyor, yani sıradaki adım kendiliğinden gözün önünde.

Değerlendirilen alternatif: var olan "+ Açıklama ekle" kutusuna yapıştırmak. Yeni
bir alan gerektirmiyordu ama o kutu serbest yazı için kurulu; niyet ekranda
görünmüyordu. Zengin metin editörünün JSON'u bozup bozmayacağı da kontrol edildi —
`editorSchema.js` içinde `Typography` eklentisi yok, yani akıllı tırnak
uygulanmıyor ve karakterler korunuyor. Red sebebi teknik değil, anlaşılırlık.

### 4. Taşıyıcı biçim: önce JSON, yedekte etiket

Yapıştırılan metin sırayla denenir:

```
  1. JSON blogu bul ve ayristir   --> dil notu
  2. yoksa etiketli metin ara     --> dil notu
  3. o da yoksa                   --> REDDET, sebebini soyle
```

**Neden JSON birincil.** İçerik iç içe: kelime şemasında diğer anlamlar bir
liste, örnek cümleler bir liste, çok sözcüklü deyimde parçalar ayrı ayrı sonra
birleşik. Düz etiketlerle bu yapı taşınmıyor. Ek olarak sohbet araçları kod
bloğuna kopyala düğmesi koyuyor; kullanıcı elle seçim yapmıyor.

**Neden üçüncü kademe artık serbest halka değil, ret.** Önceki tasarımda
yapıştırma "+ Açıklama ekle" yolundan geçiyordu ve tanınmayan metnin serbest
halkaya düşmesi doğru davranıştı. Kutu artık yalnız dil notu için var: oraya
tanınmayan bir metin gelirse kullanıcı yanlış kutuya yapıştırmıştır. Sessizce
serbest halka yapmak, istemediği yere kayıt açmak olurdu. Serbest yazının kendi
yolu duruyor.

### 5. Kümülatif JSON, tek yapıştırma

Dil modeli her cevabında bütün kayıt listesini yeniden üretir. Kullanıcı tatmin
olduğunda bir kez yapıştırır.

**Neden.** Kullanıcı beğenmediği cevapları yapıştırmıyor; sohbette gidip geliyor,
sonunda elindekini alıyor. Kümülatif çıktıda JSON her an hazır — yarıda bırakılsa
bile elindeki geçerli, ayrı bir "topla" adımı yok.

Değerlendirilen alternatifler:

- **Her cevabı ayrı yapıştırmak.** Bozulma riski sıfır ama kullanıcı beğenmediği
  cevapları da yapıştırmak ya da sonradan üç ayrı bloğu tek tek kopyalamak zorunda.
- **Sonda "hepsini topla" promptu.** Reddedildi: o tek an bir **özetleme** işi, ve
  bozulma tam orada oluyor. Kümülatif kopyalama mekanik bir iş; üstelik hatası her
  turda gözle görülüyor.

### 6. Baş ve kuyruk

```
  BAS     bir kez yazilir, takip cevaplarinda TEKRARLANMAZ
  KUYRUK  her soruda bir kayit eklenir; iki semada da AYNI
```

Cümle başı: İngilizce metin → Türkçe çeviri → Türkçe açıklama. Bu sıra okuma
sırası: önce metnin kendisi, sonra ne dediği, sonra neden öyle dediği. Kullanıcı
sonradan değiştirebiliyor (karar 10), ama geldiği hâl bu.

Kelime başı: kelimenin geçtiği cümle → cümlenin Türkçesi → anlamı → diğer sık
anlamları → örnek cümleler → çok sözcüklüyse sözcükler ve birleşik anlam.

### 7. Kayıtlar türe ayrılmaz

Kayıt `{soru, cevap, başlık}` taşır. `gramer`, `çeviri`, `anlam` gibi alanlara
bölünmez.

**Neden.** Kullanıcı gramer dışında da soruyor: "bu nasıl çevrilmiş", "burada ne
demek istiyor", "şu kalıp niye böyle". Özellikle paragraf uzunluğunda bir cümlede
baştan, ortadan ve sondan ayrı ayrı soru çıkıyor. Alan adı `gramer` olsaydı bu
soruların çoğu yanlış kutuya düşerdi. Soruyu kaydın içinde saklamak, cevabın neye
cevap olduğunu da koruyor.

**Sonuç:** "gramer kutusu" diye sabit bir kutu yok. Gramer sorusu bir kayıttır ve
kayıt kutusunda, kendi başlığıyla görünür.

### 8. Bir açıklamada tek dil notu

Yeniden yapıştırma var olan dil notunu **tazeler**, yenisini eklemez.

**Neden.** Kullanıcı üç cevap sonra yapıştırıp sohbete devam edebiliyor, beş cevap
sonra tekrar yapıştırabiliyor. Her yapıştırma yeni halka olsaydı aynı içerik
iplikte iki kez dururdu.

Kullanıcının kendi yazısı ayrı bir serbest halkada yaşıyor, böylece tazeleme onu
silmiyor. Sonuç: iplik **bir dil notu + N serbest halka** taşıyor.

### 9. İplik üç parçaya ayrılıyor ve parçalar kapalı geliyor

İplik kutusu üç parça taşıyor: Etiketler, Açıklamalar, Dil notu. Açıklamalar ve
Dil notu açılıp kapanıyor ve **kapalı** geliyor.

**Neden kapalı.** Bir açıklamada hem birkaç serbest halka hem de yirmi kayıtlık
bir dil notu olabiliyor. Hepsi birden açık gelirse kutu ekranı dolduruyor ve
okunan makale gözden kayboluyor — oysa iplik gövdenin akışında duruyor, metnin
üstüne binmiyor; bu tasarımın temeli.

İki incelik kapalı gelmeyi yaşanır kılıyor:

- **Boş parça hiç çizilmez.** Tek serbest halkası olan bir açıklamada üç kapalı
  başlık görünmez; yalnız Açıklamalar parçası durur.
- **Niyetle açılan parça açık gelir.** `ThreadView` bugün `baslangic` ile hangi iş
  için açıldığını biliyor ("aciklama" / "etiket"); dil notu da buna ekleniyor.
  Kullanıcı "Dil notu ekle"den geldiyse Dil notu parçası açık doğuyor.

### 10. Sıra saklanıyor, iki seviyede

| Seviye | Ne diziliyor | Sıra neye göre saklanıyor |
|---|---|---|
| İplik | üç parça: Etiketler, Açıklamalar, Dil notu | parça adı |
| Dil notu başı | İngilizce / Türkçe / açıklama kutuları | **alan adı** |

İkisi de **ad** üzerinden saklanıyor, konum üzerinden değil. Adlar şemadan geliyor
ve sabit, yani dil notu yeniden yapıştırıldığında sıra tutuyor. Saklanan sıra
eksik ya da tanınmıyorsa varsayılana düşülüyor.

Parçaların içindeki halkalar kendi `Seq` numaralarında duruyor ve sıra değiştirmek
bu numaralara dokunmuyor — `Seq` bir halkayı tek başına işaret eden kimlik ve ömrü
boyunca aynı kalmak zorunda.

Önceki tasarımda her halka ayrı ayrı taşınabilen bir bloktu. Parçalama bunu
gereksiz kıldı ve **sadeleştirdi**: taşınan şey üç parça, tek tek halkalar değil.

### 11. Kayıtlar gruplanabiliyor, grup içi kronolojik kalıyor

Kullanıcı bir başlık açıp kayıtları altında topluyor. Gruplar sıralanabiliyor;
grup içindeki kayıtlar kronolojik sırada kalıyor.

**Neden serbest sıralama değil, gruplama.** Kullanıcının kendi gözlemi şuydu:
anlama sırayla birikiyor, son cevap tek başına konuyu anlatmıyor, akışı okumak
gerekiyor. Kayıtları tek tek dizmek bu akışı bozar. Ama aynı kullanıcı şunu da
söyledi: bir gramerden, bir anlamdan, bir çeviriden sorulunca liste karışıyor.
Gruplama ikisini birden çözüyor — karışıklık başlıklarla toplanıyor, akış grup
içinde korunuyor.

**Gruplama nasıl kalıcı oluyor.** Grup, kayıtların **soru metinlerini** taşıyor,
sıra numaralarını değil. Tazelemede eşleşen kayıtlar gruplarında kalıyor,
eşleşmeyenler gruplanmamış listeye düşüyor.

Değerlendirilen alternatifler:

- **Kayıt sırasına (indeks) bağlamak.** Kuyruk ekleme-sadece: şablon dil modeline
  "yalnız sona ekle" diyor, yani indeksler kural gereği kaymıyor. Ama dil modeli
  bu kuralı çiğnediğinde — bir kaydı atladığında — indeksler sessizce kayıyor ve
  kayıtlar **yanlış grupta** görünüyor. Metne bağlamak aynı durumda gruptan
  düşürüyor; yanlış göstermektense göstermemek doğru.
- **Dil modelinden kayıt kimliği istemek.** Turlar arasında kimlik üretmesi
  güvenilir değil; uydurduğu bir kimlik sessizce her şeyi bozar.

**Bedeli:** grup bilgisi kayıtların soru metinlerinin bir kopyasını taşıyor. Karar
13'teki 30.000 karakterlik sınır bunu kaldırıyor.

### 12. Form alanları düz metin

Alanlar biçimli belge değil, düz metin taşır. Satır sonları korunur; kalın yazı,
liste ve link yok.

**Neden.** İçerik dil modelinden geliyor, yani güvenilmeyen kaynaktan. Düz metin
olduğunda beyaz liste ve temizleme yükü hiç doğmuyor ve
[ADR-0021](../../../docs/02-architecture/adr/tr/0021-istemci-guvenligi.md)'in
yüzeyi küçülüyor. Çizim React elemanına ayrıştırılarak yapılır.

### 13. Dil notu için ayrı karakter sınırı

Serbest halka sınırı 10.000 karakter. Kümülatif kayıt listesinde kayıt başına
kabaca 1.000–1.500 karakter düşüyor; yedi derin soruda sınır doluyor. Dil notu
için sınır 30.000 karaktere çıkıyor — baş artı yaklaşık yirmi kayıt.

Alternatif, sınırı korumak ve aşıldığında reddetmekti. Reddedildi: kullanıcıyı tam
işi bitmişken duvara çarptırıyor.

### 14. Şablon dosyaları kodda yaşar

Prompt artık kutuda üretildiği için `skills/` klasöründeki şablon dosyaları
kalkıyor. Aynı soruya iki dosya cevap vermez.

### 15. Ayrıştırma sunucuda, JSON anahtarları İngilizce

İstemci yapıştırılan **ham metni** gönderiyor; JSON'u ve etiketleri sunucu
ayrıştırıyor.

**Neden sunucu.** Tanıma kuralları tek yerde yaşıyor ve Go testleriyle
sınanıyor. İstemci ayrıştırsaydı iki kademeli düşüş, etiket eşlemesi ve ret
mesajı JavaScript'te dururdu; sunucu ham metni hiç görmediği için de "bu gerçekten
o şema mı" sorusunun tek cevabı istemcinin sözü olurdu. Halkanın TÜRÜNÜ sunucunun
belirlemesi zaten yerleşik bir kural
(`TestSectionTurnKindComesFromServerNotRequest`).

**Neden İngilizce anahtar.** Promptu biz ürettiğimiz için anahtarları biz
seçiyoruz; saklanan alan adları da İngilizce (ADR-0024). Aynı adı kullanmak
araya bir eşleme katmanı koymuyor.

Ayrıştırıcı yine de **Türkçe anahtarları da tanıyor** (`ceviri`, `anlatim`,
`kelimeler` gibi). Sebebi tek: kullanıcı elindeki eski bir çıktıyı ya da elle
düzenlediği bir metni yapıştırabilir. Ucuz bir sigorta, ve bağışlayıcı ayrıştırıcı
ilkesiyle aynı yönde.

İkinci kademe olan **etiketli metin Türkçe kalıyor** (`[ceviri]`, `[anlatim]`):
o biçim kullanıcının gözüyle okunmak için var, kod adı değil.

## Risks / Trade-offs

- **[Dil modeli eski kayıtları kısaltır]** → Şablona açık kural: "önceki kayıtları
  değiştirmeden birebir kopyala, yalnız sona ekle, hiçbirini kısaltma." Ek
  güvence: kullanıcı JSON'u her turda görüyor, bozulmayı fark edince
  düzelttirebiliyor.
- **[Cevap ortadan kesilir, JSON bozuk gelir]** → Yapıştırma reddedilir ve sebebi
  söylenir. Kullanıcının elindeki metin kaybolmuyor; sohbetinde duruyor, tekrar
  üretebiliyor.
- **[Sohbet uzayınca biçim savrulur]** → Promptun kendisi kalıcı talimat taşıyor:
  "Bu sohbetteki BÜTÜN cevaplarında bu biçimi kullan. Takip sorusu sorduğumda da
  aynı biçimde cevap ver."
  **Ayrı bir "takip promptu" ÜRETİLMİYOR.** Önce vardı ve kutuda bir seçenek
  olarak duruyordu; kaldırıldı. Sebebi: problemi birinci prompt zaten çözüyor, ve
  kullanıcı ikinci soruyu sormak için uygulamaya dönmüyor — sohbet penceresinde
  yazıyor. Ekrana açıklanması gereken bir düğme koymak, çözülmüş bir probleme
  ikinci çözüm eklemekti.
- **[Yapıştırılan içerik güvenilmeyen kaynaktan]** → Düz metin alanlar, React
  elemanı olarak çizim, sunucu tarafında doğrulama.
- **[Parçalama ipliğin çizimini sabit düzenden saklanan düzene çeviriyor]** →
  `ThreadView` bugün etiketleri sabit üstte, halkaları tek liste olarak çiziyor;
  bu varsayım kalkıyor. Eksik ya da tanınmayan sıra kaydında varsayılan düzene
  (Etiketler, Açıklamalar, Dil notu) düşülür.
- **[Parçalar kapalı gelince kullanıcı içerik olmadığını sanabilir]** → Kapalı
  başlık kaç halka taşıdığını yazar; boş parça hiç çizilmez; niyetle açılan parça
  açık doğar.
- **[Dil modeli bir kaydı atlayınca gruplama bozulur]** → Gruplama soru metnine
  bağlı, indekse değil: eşleşmeyen kayıt yanlış grupta görünmez, gruplanmamış
  listeye düşer.
