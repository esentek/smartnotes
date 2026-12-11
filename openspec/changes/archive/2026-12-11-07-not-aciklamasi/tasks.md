# Tasks

Bu change **açık kalıyor** ve gruplar hazır oldukça ekleniyor.

```
  grup 1-4   adres durumu            BITTI
  grup 5     aciklama                BITTI
  grup 6     resim                   tasarimi yapildi, siradaki is
  grup 7     kaynaklar               tasarimi yapildi
  grup 8     dogrulama

  skill formu -> ayri bir change     tasarim konusmasi BEKLIYOR
  video       -> YUKLENMIYOR         baglanti olarak gomuluyor (ADR-0033)
```

**ETIKET BU CHANGE'DEN CIKTI** ve `08-etiket` oldu. Sebebi: 07 görsel
ve video için açık kalıyor, etiket o beklemeye takılırsa spec'i ana
spec'e hiç geçemezdi.

## 1. Yollar

- [x] 1.1 `routes.jsx` içine üç yolu ekle: `/`, `/t/:topicId/:status`,
      `/n/:noteId`. Üçü de `RequireAuth` altında kalsın —
      oturum kuralı değişmiyor
- [x] 1.2 Tanınmayan adres bugünkü gibi `/` adresine düşsün; oturumsuz
      kullanıcıyı `RequireAuth` girişe göndermeye devam etsin
- [x] 1.3 Testle doğrula: üç yolun da `Desk`'i çizdiği, oturumsuz
      kullanıcının girişe gittiği

## 2. Durum adresten okunuyor

- [x] 2.1 `Desk` içindeki `secim` ve `noteId` durumlarını kaldır;
      ikisini de adres parametrelerinden türet (design → karar 2)
- [x] 2.2 `statuSec` ve `notSec` artık `useState` yerine adrese yazsın
      (`navigate`); seçim tek yönlü aksın
- [x] 2.3 `selTopic` (ağaçta seçili başlık) adresten türesin: liste
      yolunda doğrudan, not yolunda not yüklendikten sonra onun
      `topicId`'sinden (design → karar 4)
- [x] 2.4 Statü adreste ADIYLA dursun; tanınmayan statü adı boş ekrana
      düşsün
- [x] 2.5 Testle doğrula: liste adresine gidince o liste çekiliyor, not
      adresine gidince o not çekiliyor

## 3. Geçersiz adres

- [x] 3.1 Var olmayan not kimliği BOŞ EKRANA düşsün; "bulunamadı" ya da
      "yetkiniz yok" ayrımı YAPILMASIN (design → karar 3, ADR-0012)
- [x] 3.2 Var olmayan başlık kimliği ve tanınmayan statü de aynı şekilde
- [x] 3.3 Testle doğrula: üç geçersiz adres de boş ekran veriyor ve
      ekranda kaydın varlığını ele veren bir ifade yok


## 4. Grup 1 doğrulama

- [x] 4.1 `npx vitest run` ve `npm run build` geçsin
- [x] 4.2 Tarayıcıda: bir not aç, **sayfayı yenile** — aynı not açık
      gelsin, ağaçta aynı başlık ve statü seçili kalsın
- [x] 4.3 Tarayıcıda: nota gir, **geri düğmesine** bas — geldiğin liste
      gelsin, uygulamadan çıkma; sonra **ileri** düğmesi notu geri
      getirsin
- [x] 4.4 Tarayıcıda: notun adresini kopyala, yeni sekmede aç — o not
      açılsın
- [x] 4.5 Tarayıcıda: adrese uydurma bir not kimliği yaz — boş ekran
      gelsin, hata ekranı değil

## 5. Açıklama

### 5a. Sunucu

- [x] 5.1 `domain/annotation.go`: açıklama ve halka kuralları —
      kesişme yasağı, halka sırası, `selectedText`, etiket dizisi
      (design → karar 12)
- [x] 5.2 `domain/document.go` beyaz listesine `annotation` işareti:
      tek niteliği `id`, biçimi doğrulanıyor. İstemci şemasıyla
      karşılaştıran test de güncellenmeli — ikisi aynı anda değişmek
      zorunda (ADR-0032)
- [x] 5.3 Gövde kaydında **gövde kazanır** kuralı: işareti olmayan
      iplik atılıyor, ipliği olmayan işaret gövdeden siliniyor
      (design → karar 10)
- [x] 5.4 Depo: gömülü `annotations` dizisinde ekleme, halka ekleme,
      halka güncelleme, halka silme. Her sorgu **kullanıcı**
      kimliğiyle (ADR-0012). Açıklama silmenin UCU YOK: istemci işareti
      kaldırıyor ve gövde kaydı ipliği düşürüyor (design → karar 13)
- [x] 5.5 Uçlar: açıklama ekle, halka ekle/güncelle/sil. Bu projede
      `openapi.yaml` YOK; uç listesi ADR-0022'de ve ADR düzeltilmiyor.
      Korunan önek `/api/v1` olduğu için koruma tablosuna satır
      eklenmiyor — testle doğrulanıyor
- [x] 5.6 Testle doğrula: kesişen açıklama reddediliyor; başka hesabın
      notuna açıklama eklenemiyor ve yanıt kaydın varlığını
      sızdırmıyor; işareti olmayan iplik kayıtta kalmıyor

### 5b. İstemci

- [x] 5.7 `editorSchema.js`: `annotation` işareti, **metnin altına
      çizgi ve sonunda (i) ikonu**, zemin YOK (design → karar 5)
- [x] 5.8 Seçim balonuna "Açıklama ekle" düğmesi; kesişme varsa düğme
      pasif ve sebebi yazılı (design → karar 6, karar 7)
- [x] 5.9 İplik görünümü: işarete tıklayınca seçimin hemen altında,
      paragraf akışının içinde açılıyor; tekrar tıklayınca kapanıyor,
      işaret kalıyor
- [x] 5.10 Halka ekleme, düzenleme, silme. Halka editörü gövdenin araç
      çubuğunu kullanıyor ama çubuk halkanın İÇİNDE değil, odaklanınca
      ÜSTÜNDE yüzüyor (design → karar 11)
- [x] 5.11 Silme onayı: `filterTransaction` ile tek yerde yakalanıyor;
      işaretli son karakter gidecekse "N açıklama silinecek" penceresi.
      Kısmi silme onay İSTEMİYOR (design → karar 8)
- [x] 5.12 Yapıştırmada `annotation` işareti düşüyor, metin geliyor
      (design → karar 9)
- [x] 5.13 Testle doğrula: alt çizgi vurguyla birlikte durabiliyor;
      kesişen seçimde düğme pasif; kısmi silme onay istemiyor, tam
      silme istiyor; üç açıklamalı bölgede TEK pencere çıkıyor;
      yapıştırılan metin açıklamasız geliyor
- [x] 5.14 Her yeni korumayı BOZARAK sına — koruma ısırmıyorsa test
      değersiz

### 5c. Doğrulama

- [x] 5.15 `npx vitest run`, `npm run build` ve `go test ./...` geçsin
- [x] 5.16 Tarayıcıda: bir cümle seç, açıklama ekle, üç halka yaz,
      kapat, aç — hepsi yerinde olsun
- [x] 5.17 Tarayıcıda: açıklamalı cümlenin başına kelime ekle — işaret
      metinle birlikte kaysın (yeniden hizalama kodu YOK, ADR-0032)
- [x] 5.18 Tarayıcıda: açıklamalı cümleyi sil — onay çıksın; vazgeç,
      her şey kalsın; sonra onayla, gitsin
- [x] 5.19 Tarayıcıda: açıklamalı cümleyi kopyalayıp başka nota
      yapıştır — alt çizgi GELMESİN

## 6. Resim

### 6a. Depo ve sunucu

- [x] 6.1 Yapılandırma: depo kökü (`FILES_ROOT`). `docker-compose.yml`'e
      **bind mount** — konteynerin içinde DEĞİL, her derlemede silinir
      (ADR-0033)
- [x] 6.2 `files` koleksiyonu ve kaydı: `userId`, `noteId`, `mime`,
      `size`, `createdAt`. Index: `userId` + `noteId`
- [x] 6.3 Yükleme ucu `POST /notes/:id/images` (multipart). Tip dosyanın
      **içeriğinden** okunuyor, istemcinin söylediğinden değil; 10 MB
      ve dört resim tipi sınırı (design → ADR-0033)
- [x] 6.4 Yol ÜRETİLİYOR: `<kök>/<userId>/<fileId>.<uzantı>`. Kullanıcı
      yazısı yola GİRMİYOR — yol aşımı böyle imkânsız
- [x] 6.5 Dosya ucu `GET /files/:id`: oturum ister, sahiplik kontrol
      eder, yoksa 404 (403 değil — ADR-0012)
- [x] 6.6 `domain/document.go` beyaz listesine `image` düğümü: `src`
      yalnız KENDİ dosya ucumuzun biçimini kabul ediyor, serbest adres
      DEĞİL (design → karar 16). İstemci şemasıyla karşılaştıran test
      de güncellenmeli — `image`'in YASAK olduğunu sınayan satır var
- [x] 6.7 Testle doğrula: sınırı aşan dosya reddediliyor; resim olmayan
      dosya reddediliyor; başka hesabın dosyası 404; serbest adresli
      `img` gövde kaydında düşüyor

### 6b. İstemci

- [x] 6.8 `editorSchema.js`: `image` düğümü, sunucuyla AYNI kurallar
- [x] 6.9 Yapıştırma: panoda dosya varsa yükle, sonra düğümü koy. Sıra
      bu yönde — yükleme başarısızsa gövdeye hiçbir şey konmuyor
      (design → karar 15)
- [x] 6.10 Sayfa kopyasındaki `img`'ler düşüyor ve şerit bunu SÖYLÜYOR:
      "Resimler gelmedi — resme sağ tıklayıp ayrıca yapıştır"
      (design → karar 14)
- [x] 6.11 Testle doğrula: yükleme başarısızken gövde değişmiyor;
      yapıştırılan sayfanın resimleri gelmiyor; yüklenen resim gövdeye
      adresiyle giriyor
- [x] 6.12 Her yeni korumayı BOZARAK sına

### 6c. Hiza ve boyut

- [x] 6.13 Sunucu: `image` düğümüne `width` (yüzde, 10-100) ve
      `textAlign`. Aralık dışı KIRPILMIYOR, düşüyor
      (design → karar 16)
- [x] 6.14 İstemci: `width` yalnız KENDİ niteliğimizden
      (`data-width`); yapıştırılan `width` alınmıyor — o piksel,
      bizimki yüzde
- [x] 6.15 İstemci: resim SATIR İÇİ düğüm oldu — yanına yazılabiliyor,
      imleçle itilebiliyor, paragrafıyla hizalanıyor
      (design → karar 16)
- [x] 6.16 İstemci: köşeden sürükleyerek boyutlandırma; belgeye
      yalnız fare bırakılınca yazılıyor (design → karar 20)
- [x] 6.17 Eski blok resimler okuma yolunda paragrafa alınıyor;
      eski hiza paragrafa taşınıyor
- [x] 6.18 Testle doğrula: aralık dışı genişlik düşüyor; aralık
      İÇİNDEKİ yapıştırılmış `width` de alınmıyor; resim paragrafın
      içinde; göçen belge yüklenebiliyor
- [x] 6.19 İstemci: büyüteç düğmesi ve tam ekran görünüm; katman
      gövdenin DIŞINDA çiziliyor (design → karar 21)
- [x] 6.20 Her yeni korumayı BOZARAK sına

## 7. Kaynaklar

- [x] 7.1 `Note.sources []Source` (`id`, `url`, `label`). Şema
      doğrulaması bugünkü `sourceUrl` kuralının aynısı
- [x] 7.2 Taşıma: `sourceUrl` dolu notlarda o adres listenin İLK öğesi
      oluyor; alan kalkıyor (design → karar 18)
- [x] 7.3 Uçlar: kaynak ekle / sil
- [x] 7.4 İstemci: gövdenin ALTINDA kaynaklar bölümü; her satırda adres,
      adı ve sil; altında "Kaynak ekle" (design → karar 19)
- [x] 7.5 Künyedeki "Kaynak:" satırı KALKIYOR — iki ayrı yerde kaynak
      göstermek kullanıcının hangisine bakacağını bilememesi demek
- [x] 7.6 Testle doğrula: iki kaynak birlikte duruyor; geçersiz şema
      reddediliyor; silinen kaynak diğerlerini etkilemiyor; eski
      `sourceUrl` taşınıyor
- [x] 7.7 Her yeni korumayı BOZARAK sına

## 8. Doğrulama

- [x] 8.1 `npx vitest run`, `npm run build` ve `go test ./...` geçsin
- [x] 8.2 Tarayıcıda: resme sağ tık → kopyala, nota sağ tık → yapıştır;
      resim gelsin, sayfayı yenileyince dursun
- [x] 8.3 Tarayıcıda: makalenin tamamını yapıştır — metin gelsin,
      resimler gelmesin, şerit sebebini yazsın
- [x] 8.4 Tarayıcıda: iki kaynak ekle, birini sil, sayfayı yenile
- [x] 8.5 Tarayıcıda: resme tıkla — köşesinde tutamak çıksın;
      sürükleyerek boyutlandır, sayfayı yenile — boyut dursun
- [x] 8.6 Tarayıcıda: resmin yanına yazı yaz, önüne boşluk koyup
      sağa it, geri tuşuyla geri çek
- [x] 8.7 Tarayıcıda: resmin paragrafını ortala — resim ortalansın
- [x] 8.8 Tarayıcıda: büyütece tıkla — resim tam ekran açılsın;
      Esc ile kapansın

## Workflow follow-up

- **Etiket `08-etiket` change'ine taşındı.** Spec deltası
  (`specs/tag-index/`) ve dokuz görevi oraya gitti. Burada kalan iş
  yok.

- **Görsel ve video** grubu açılmadan önce tasarım konuşması yapılır:
  dosya deposunun yeri (konteynerin içinde DEĞİL), klasör düzeni, boyut
  ve tip sınırı, not başlığının klasör adı olmasının yol aşımı riski.
  Ürün tanımındaki *"Video ve resim yüklenmez"* maddesi düşecek; yeni
  ADR gerekiyor.
- **Skill formu** grubu açılmadan önce konuşulur: iki şema (serbest
  açıklama, dil anlatımı), etiket ayrıştırıcısı, tanınmayan etiketin
  serbest halkaya düşmesi.
- **ADR-0011 belge borcu** bu change'in dışında: ADR-0032 aralık
  tabanlı saklamayı düşürdü ama ADR-0011'e haber vermedi ve orada hâlâ
  `start, length` yazılı. Nasıl düzeltileceği (yeni ADR mi, eski ADR'nin
  başına not mu) ayrı bir karar — design → Open Questions.
- **Yayına alma** bu change'in dışında ama onu etkiliyor: arka uç şu an
  ön yüzü HİÇ sunmuyor, derin adres yalnız Vite geliştirme sunucusunda
  çalışıyor. Go tarafı `dist/`'i sunmaya başladığı gün `/n/<id>` ve
  `/t/<b>/<s>` için index.html'e düşen bir karşılık (SPA fallback)
  gerekiyor; olmazsa yenileme hatası ÜRETİMDE geri geliyor.
- **Koruma testleri `main.go`'yu sınamıyor** ve bu 03'ten beri böyle:
  `cmd/server` testlerindeki `newTestApp` / `newTestModule` koruma
  tablosunu main.go'dan almıyor, YENİDEN kuruyor. Deneyle doğrulandı:
  main.go'daki koruma satırına `/annotations` muafiyeti eklendiğinde
  bütün koruma testleri yeşil kaldı. Uçlar bugün korunuyor; risk, o
  satır bir gün yanlış değiştirilirse hiçbir testin uyarmaması.
  Düzeltmesi korumayı hem main.go'nun hem testlerin çağırdığı bir
  fonksiyona çıkarmak. 07'nin kapsamı dışında.
- **Kesişme ölçümünün gerekliliği kanıtlanamadı**: `kesisiyorMu`
  içindeki örtüşme hesabı kaldırıldığında test kırmızıya düşmedi
  (`nodesBetween` sıfır örtüşen düğümü zaten vermiyor). Kod duruyor,
  yorumu da kanıtlanmamış olduğunu söylüyor.
- **`setContent`'in onay işareti kanıtlanamadı**: not değişince editör
  sökülüyor, yani o yol bugün hiç koşmuyor. Savunma olarak duruyor ve
  yorumu bunu yazıyor.
- **Bu change kullanıcı açıkça söylemeden ARŞİVLENMEYECEK.**
