# Proposal

## Why

Kullanıcı yabancı dilde makale ve video üzerinden çalışıyor. Anlamadığı bir
cümleyi ya da kelimeyi kendi dil modeline soruyor, dönen cevabı okuyor, anlamadığı
yerleri tekrar soruyor. Bu soru-cevap akışı bugün SmartNots'un dışında kalıyor:
cevaplar sohbet penceresinde yaşıyor, iki hafta sonra bulunamıyor.

Açıklama ipliği bu içeriği taşıyabilir ama bugün taşıyamıyor. `TurnKindForm`
tanımlı, ayrıştırıcısı olmadığı için `ValidateTurn` onu reddediyor. Yani kapı
bilerek kilitli bırakılmış; bu change kilidi açıyor.

Uygulama dil modeline **çıkmaz**
([ADR-0020](../../../docs/02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)).
Kullanıcı promptu kopyalar, kendi aracında çalıştırır, dönen cevabı yapıştırır.

## What Changes

**Giriş noktası: ipliğin üst bandı**

- Seçim balonu **değişmiyor**: "Açıklama ekle", "Etiket ekle", "Parçaya bağla"
  olduğu gibi kalıyor.
- İpliğin üst bandında, "Etiket ekle"nin yanına **"Dil notu ekle"** gelir. Yani
  dil notu önce bir açıklamanın açılmasını gerektirir; cümleye bağlı olmayan dil
  notu yoktur.

**Uyarı adımı**

- "Dil notu ekle" doğrudan kutu açmaz. Önce dil notunun ne olduğunu söyleyen bir
  uyarı çıkar: bu notu doldurmak için önce yapay zeka sohbet aracına verilecek bir
  prompt hazırlamak gerekir.
- Uyarının içinde promptu hazırlamaya götüren tek bir yol bulunur.

**Prompt kutusu yalnız promptu üretir**

- Açılan kutuda önce şema seçilir: **cümle** ya da **kelime / deyim**.
- İki yazılabilir alan vardır: incelenen **metin** (seçim yapıldıysa hazır gelir)
  ve kullanıcının **sorusu**.
- Üretilen prompt salt okunur gösterilir, yanında metne dokunulmaması gerektiğini
  söyleyen bir uyarı durur.
- Kutunun **en altında tek bir işlem** vardır: promptu panoya kopyalamak. Yanında
  bundan sonra ne yapılacağı yazılıdır — promptu kendi aracına ver, dönen cevabı
  açıklama kutusundaki **Dil notu** parçasına yapıştır.
- Kutu yapıştırma almaz. Prompt üretmek ile cevabı almak iki ayrı iş ve iki ayrı
  zamanda oluyor.

**Yapıştırma açıklama kutusunun içinde**

- Dil notu parçası bir **yapıştırma alanı** ve bir ekleme işlemi taşır.
- Prompt kutusu kapandığında bu alan açık gelir: kullanıcı promptu almıştır,
  sıradaki iş cevabı yapıştırmaktır.
- Dil notu zaten varsa aynı alan **tazelemek** için kullanılır.
- Alan, prompt üretilmeden de açılabilir: cevap elde edildikten günler sonra da
  yapıştırılabilir.

**İki şema, ürün tanımlar**

- `sentence` ve `word`. Kullanıcı kendi şemasını yazamaz.
- Her şema bir **baş** ve bir **kuyruk** taşır.
- Cümle başı sırası: İngilizce metin → Türkçe çeviri → Türkçe açıklama.
- Kelime başı: kelimenin geçtiği İngilizce cümle → cümlenin Türkçesi →
  kelimenin anlamı → diğer sık anlamları → örnek cümleler. Birden çok sözcükten
  oluşuyorsa her sözcük tek tek, sonra birleşince ne anlama geldiği.
- Kuyruk iki şemada da aynıdır: sıralı **soru-cevap kayıtları**. Her kayıt
  kullanıcının sorusunu, dil modelinin cevabını ve kısa bir başlığı taşır.
- Kayıtlar türe ayrılmaz. Kullanıcı gramer de sorabilir, "bu nasıl çevrildi" de,
  "burada ne demek istiyor" da; hepsi aynı alana girer.

**İplik üç parçadan oluşur**

- İplik kutusu üç parçaya ayrılır: **Etiketler**, **Açıklamalar**, **Dil notu**.
- Açıklamalar ve Dil notu parçaları açılıp kapanır ve **kapalı gelir**. Kullanıcı
  dil notunu okurken açıklamaları görmek zorunda kalmaz; kutu da ekranı
  doldurmaz.
- Boş parça hiç çizilmez.
- Üç parçanın **sırası değiştirilebilir**. Parçanın içindeki halkalar kendi sıra
  numaralarında kalır.

**Her baş alanı kendi kutusunda ve sırası değiştirilebilir**

- Dil notunun baş kısmındaki her alan **ayrı bir kutu** olarak çizilir: İngilizce
  metin bir kutu, Türkçe çeviri bir kutu, açıklama bir kutu.
- Kullanıcı bu kutuların sırasını değiştirebilir. Sıra saklanır ve dil notu
  yeniden yapıştırıldığında korunur.

**Dil notunun kendi adı**

- Kullanıcı dil notuna bir **ad** verebilir; ad parçanın başlığında görünür.
- Ad verilmemişse başlıkta şema ve kaç soru sorulduğu yazar.
- Ad kullanıcının kendi işidir: yeniden yapıştırmada korunur ve aranabilir metne
  girer.

**Kayıtlar gruplanabilir**

- Kullanıcı bir **başlık** açıp kayıtları o başlığın altında toplayabilir: gramer
  soruları bir grupta, çeviri soruları başka bir grupta.
- Grupların sırası değiştirilebilir. **Grup içindeki kayıtlar kronolojik sırada
  kalır** — anlama sırayla biriktiği için grup içinde sıra bozulmaz.
- Hiçbir gruba konmamış kayıtlar gruplardan sonra, düz liste olarak durur.
- Gruplama, kayıtların soru metinlerine bağlanarak saklanır. Dil notu yeniden
  yapıştırıldığında eşleşen kayıtlar gruplarında kalır, eşleşmeyenler gruplanmamış
  listeye düşer.

**Cevabın yapıştırılması**

- Dil modelinin cevabı kümülatiftir: her turda bütün kayıtları yeniden üretir,
  kullanıcı tatmin olduğunda **bir kez** yapıştırır.
- Yapıştırılan metin üç kademeyle ayrıştırılır: önce JSON bloğu, bulunamazsa
  etiketli metin, o da bulunamazsa yapıştırma **reddedilir** ve sebebi söylenir —
  bu kutu dil notu içindir, serbest yazı için "Açıklama ekle" duruyor.
- Form alanları düz metin taşır; kalın yazı, liste ve link taşımaz.

**Dil notunun yaşam döngüsü**

- Bir açıklamada en fazla bir dil notu bulunur. Yeniden yapıştırma onu tazeler.
- Tazeleme serbest halkalara dokunmaz: kullanıcının kendi notu ayrı halka olarak
  yaşar ve silinmez.
- Dil notu tek tek silinebilir; silinmesi açıklamanın kendisini ve diğer halkaları
  etkilemez.

**Sınır ve arama**

- Dil notunun metin sınırı serbest halkanınkinden yüksektir; kümülatif kayıt
  listesi 10.000 karakteri aşıyor
  ([ADR-0011](../../../docs/02-architecture/adr/tr/0011-dokuman-sinirlari.md)).
- Dil notunun metni açıklama aramasına girer. Bu yeni bir kural değil;
  `note-search` zaten "açıklama halkalarının metni aranır" diyor, dil notu da bir
  halkadır.

**Şablon dosyaları**

- Prompt artık kodda üretildiği için `skills/` klasöründeki şablon dosyaları
  kalkar. İki dosya aynı soruya cevap vermez.

## Capabilities

### New Capabilities

- `skill-forms`: Prompt üretimi, yapıştırılan çıktının ayrıştırılması, iki form
  şeması, dil notunun gösterimi ve kutu sıralaması.

### Modified Capabilities

- `inline-annotations`: İki kural değişiyor. "Halka biçimli metin taşır" bugün her
  halkanın biçimli metin olduğunu varsayıyor; iki halka türü ayırt edilecek.
  "İplik halkalardan oluşur" ise ipliği tek bir halka listesi sayıyor; iplik üç
  parçaya ayrılıyor, parçalar açılıp kapanıyor ve sıraları değiştirilebiliyor.

## Impact

**Arka uç** — `notes` modülü:

- `domain/annotation.go`: `ValidateTurn` dil notunu artık reddetmez; `Turn` şema
  alanlarını taşır; dil notu için ayrı karakter sınırı; ipliğin parça sırası, baş
  kutularının sırası ve kayıt grupları saklanır.
- `domain/search.go`: `AnnotationSearchText` bugün yalnız `PlainText(t.Payload)`
  okuyor; dil notunun alanlarını da gezmesi gerekiyor, yoksa içeriği sessizce
  aranamaz olur.
- Halka uçlarına ekleme, güncelleme, silme ve **sıra değiştirme** girer.

**İstemci** — React:

- Uyarı adımı, prompt ve yapıştırma kutusu, dil notunun çizimi, üç parçalı iplik
  düzeni ve açılıp kapanma, kutu sıralaması, kayıt gruplama, yapıştırma
  ayrıştırıcısı — hepsi yeni.
- `ThreadView` bugün etiketleri sabit üstte, halkaları tek liste olarak çiziyor;
  bu düzen üç parçaya ayrılıyor.
- Yapıştırılan metin React elemanına ayrıştırılarak çizilir; HTML olarak çizilmez
  ([ADR-0021](../../../docs/02-architecture/adr/tr/0021-istemci-guvenligi.md)).

**Değişmeyenler:** seçim balonu, veritabanı şeması (açıklamalar nota gömülü
kalır), kayıt sahipliği, oturum, dışa ağ çağrısı yasağı.

## Kapsam dışı

- Kullanıcının kendi şemasını yazması.
- Kayıtların grup içinde tek tek sıralanması. Gruplar sıralanır, grup içi
  kronolojik kalır.
- Kayıtların tek tek silinmesi ya da düzenlenmesi. Kullanıcı yapıştırmadan önce
  JSON'u kendisi gözden geçiriyor.
- Hiçbir cümleye bağlı olmayan dil notu. Dil notu bir açıklamanın içinde yaşar.
- Uygulama içinden dil modeli çağırmak.
