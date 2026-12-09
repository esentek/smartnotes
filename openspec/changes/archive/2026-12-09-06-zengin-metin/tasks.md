# Tasks

Sıra bilinçli: **yerleşim önce.** Hiçbir karara bağlı değil, tarayıcıda
hemen görünüyor ve editörün oturacağı yeri açıyor. Arka uç editörden önce
geliyor, çünkü istemci kaydetmeye başladığında sunucunun belgeyi
anlaması gerekiyor.

## 1. Künye daralıyor, menü adın soluna

- [x] 1.1 `NotePage` künyesinde üç noktayı adın soluna, aynı satıra al;
      aradaki `mt-3` kutusu kalksın. Menünün adı aşağı itmediğini
      doğrula
- [x] 1.2 Künyenin dikey boşluklarını azalt (`pt-10 pb-5` daha dar).
      Başlık, kaynak ve menü üç satırdan iki satıra insin
- [x] 1.3 `NoteActions` menüsünün açılma yönünü düğmenin yeni yerine göre
      ayarla; menü ekranın dışına taşmasın
- [x] 1.4 Testle doğrula: menünün adla aynı satırda ve adın solunda
      olduğunu gösteren bir test yaz (`notes.test.jsx`)

## 2. Künyenin sağı: biçim araçları alanı

- [x] 2.1 Künyeyi ikiye böl: solda ad/kaynak/menü, sağda biçim araçları
      alanı; aralarına dikey `line` ayırıcı
- [x] 2.2 Sağ alan bu grupta BOŞ kalıyor — araçlar grup 6'da geliyor.
      Sahte "yakında" yazısı yazılmıyor
- [x] 2.3 Testle doğrula: dikey ayırıcının bulunduğunu ve künyenin iki
      bölmeli olduğunu gösteren test

## 3. Etiket rayı (boş kabuk)

- [x] 3.1 `ui/sidebarWidth.js`'i parametreli hâle getir: anahtar ve
      sınırlar çağırandan gelsin. İki ray için iki ayar tanımla
      (design → karar 8). `sidebarWidth.test.jsx` yeni imzaya göre
      güncellensin ve geçsin
- [x] 3.2 `security.test.js` içindeki anahtar listesine ikinci anahtarı
      **adıyla** ekle; deseni GENİŞLETME. Testi önce kırmızı gör, sonra
      adı ekleyip yeşile al
- [x] 3.3 `Desk.jsx` içine sağ etiket rayını ekle: künye çizgisinin
      altında, `# Etiketler` başlığı, sol kenarında `line` çizgisi.
      Genişliği `ResizeHandle` ile sürüklenebilir olsun
- [x] 3.4 Ray dar ekranda (`lg` altı) gizlensin — ağaç da öyle davranıyor
- [x] 3.5 Testle doğrula: rayın başlığıyla göründüğü, genişliğin
      saklandığı ve boş olmanın hata gibi gösterilmediği

## 4. Gövde iki rayın arasını dolduruyor

- [x] 4.1 Not sayfasının gövde bandından `olcu` sınırını kaldır; liste
      sayfasında kalsın (design → karar 7)
- [x] 4.2 Testle doğrula: not sayfasının gövde bandında okuma ölçüsü
      sınıfının bulunmadığı, liste sayfasında bulunduğu
- [x] 4.3 Tarayıcıda bak: gövde ağaç ile etiket rayının arasını
      dolduruyor, iki rayın genişliği değişince gövde de uyuyor

## 5. Arka uç: belge tipi ve beyaz liste

- [x] 5.1 `domain/document.go` yaz: `Document`, `Node`, `Mark`, `MarkAttrs`
      tipleri (design → karar 2). Tipler beyaz listenin kendisi olsun
- [x] 5.2 İzinli düğüm ve işaret tiplerini sabit küme olarak tanımla;
      `ValidateDocument` tanınmayanı ATSIN, hata döndürmesin
- [x] 5.3 Nitelik doğrulaması: renk yalnız `#rrggbb`; yazı tipi ve boyut
      sınırlı kümeden. `url(`, `expression(`, `var(` gibi hiçbir şey
      geçmesin
- [x] 5.4 `PlainText(doc)` yaz: metin düğümlerini birleştirir. Sınır
      sayımı bunun üzerinden yapılsın (design → karar 4)
- [x] 5.5 `ValidateBody` yerine belge doğrulaması gelsin; 100.000
      karakter sınırı metin içeriğine uygulansın
- [x] 5.6 Domain testleri: boş belge, sınırdaki belge, sınırı aşan belge,
      tanınmayan düğümün atılması, `javascript:` bağlantısının
      reddedilmesi, serbest CSS'in geçmemesi, biçim yoğun ama metni kısa
      bir belgenin kabul edilmesi

## 6. Arka uç: saklama ve eski gövde toleransı

- [x] 6.1 `noteDocument.Body` alanını belge olarak sakla (BSON alt
      belgesi, design → karar 3)
- [x] 6.2 Okuma yolunda İKİ BİÇİMİ de kabul et: alan dize ise tek
      paragraflı belgeye sar (design → karar 5). Yazma yolu her zaman
      belge yazsın
- [x] 6.3 `UpdateBody` ucu belge alsın; `application/response.go`
      yanıt tipi belgeyi taşısın
- [x] 6.4 Handler testleri: belge kaydediliyor, tanınmayan tip atılıyor,
      sınır aşımı reddediliyor, başka hesabın notu `note.not_found`
- [x] 6.5 Infrastructure testleri (gerçek MongoDB): belge alt belge
      olarak yazılıyor ve aynen geri okunuyor; **dize olarak yazılmış
      eski bir gövde** belgeye sarılarak okunuyor
- [x] 6.6 `gofmt`, `go vet` ve bütün Go testleri geçsin

## 7. Editör ve biçim araçları

- [x] 7.1 TipTap paketlerini ekle: `@tiptap/react`, `@tiptap/starter-kit`
      ve gereken biçim eklentileri (design → karar 1). `npm run build`
      geçsin, `package.json` sürümleri sabitlensin
- [x] 7.2 `notes/BodyEditor.jsx` yaz: editörü kuran bileşen. Eklenti
      listesi İSTEMCİ beyaz listesi ve sunucudakiyle aynı küme olsun
- [x] 7.3 Biçim araç çubuğunu künyenin sağ bölmesine koy: kalın, altı
      çizili, yazı rengi, zemin rengi, boyut, yazı tipi
- [x] 7.4 Bağlantı eklentisini `http`/`https` ile sınırla — editörün
      varsayılanına güvenme (ADR-0021)
- [x] 7.5 Yapıştırma yolunu sınırla: yapıştırılan içerik de aynı beyaz
      listeden geçsin, tanınmayan biçim düz metne insin
- [x] 7.6 `rich.jsx` ve `rich.test.jsx` sil — editör onun yerine geçti.
      Hiçbir yerden çağrılmadığını `grep` ile doğrula
- [x] 7.7 Testler: seçilen parçanın kalınlaştığı, seçim yokken aracın bir
      şey yapmadığı, biçimin kaydedilip geri okunduğu, `javascript:`
      bağlantısının bağlantı olmadığı

## 8. Oto-kayıt belge ile

- [x] 8.1 Oto-kaydı belgeye uyarla: 1200 ms bekleme ve odak çıkışı aynen
      kalsın, "değişti mi" kontrolü serileştirilmiş belge üzerinden
      yapılsın (design → karar 6)
- [x] 8.2 Karakter sayımı istemcide de metin içeriği üzerinden olsun;
      aşım uyarısı çalışmaya devam etsin
- [x] 8.3 Testler: yazmanın hemen istek göndermediği, odak çıkışında
      kaydedildiği, değişmemiş belgenin iki kere gönderilmediği

## 9. Belgeler

- [x] 9.1 Yeni ADR yaz: zengin metin kararı, editör seçimi ve gerekçesi,
      beyaz listenin sunucuda olması, ADR-0021'in hangi maddelerinin
      yürürlükte kaldığı (design → karar 9). ADR indeksine ekle
- [x] 9.2 `docs/01-project-design/03-sozluk/` içindeki `gövde | düz metin`
      satırını güncelle
- [x] 9.3 `docs/01-project-design/02-yetenekler/` içindeki "Gövde
      düzenleme × açıklama konumu" bölümünü güncelle: aralık + `Realign`
      planı düştü, açıklama editörün işaret sistemine oturacak
- [x] 9.4 `docs/03-development-stages/` altına aşama kaydını yaz ve
      README tablosunu güncelle

## 10. Bütün doğrulama

- [x] 10.1 `npx vitest run` ve `npm run build` geçsin
- [x] 10.2 `npx vitest run src/security.test.js` — depo anahtarı listesi
      ve ham HTML taraması temiz; ikinci anahtar adıyla listede
- [x] 10.3 `go test ./...` geçsin (gerçek MongoDB testleri dahil)
- [x] 10.4 Tarayıcıda: metin seç, kalınlaştır, renk ver, boyut değiştir;
      sayfayı yenile, biçim yerinde dursun
- [x] 10.5 Tarayıcıda: 05'ten kalan düz metin bir notu aç — gövde
      kaybolmasın, düzenleyip kaydet, belgeye dönüştüğünü gör
- [x] 10.6 `curl` ile: beyaz listede olmayan bir düğüm tipi ve
      `javascript:` bağlantısı gönder; birincisinin atıldığını,
      ikincisinin bağlantı olarak saklanmadığını doğrula
- [x] 10.7 Tarayıcıda: iki rayı sürükle, gövdenin arada kalan alanı
      doldurduğunu ve genişliklerin yenilemeden sonra hatırlandığını gör

## Workflow follow-up
## 11. Katlanabilir raylar ve künye çizgisi

Kullanıcı isteği üzerine eklendi; zengin metne geçmeden önce yerleşimi
bitiriyor.

- [x] 11.1 Etiket rayının zemini kalksın: rayı ayıran şey zemin değil sol
      kenarındaki çizgi olsun
- [x] 11.2 `ui/RailToggle.jsx` yaz: iki rayın paylaştığı ızgara düğmesi.
      Üç çizgi SVG olsun — metin karakteri (≡) yazı tipine göre kalınlık
      ve hiza değiştiriyor
- [x] 11.3 `sidebarWidth.js` içine açık/kapalı durumu ekle: her rayın
      kendi anahtarı. `security.test.js` anahtar listesine ikisini de
      **adıyla** ekle, deseni genişletme
- [x] 11.4 Konu ağacı katlanabilir olsun; ızgara "Başlık / Not ekle"nin
      yanında dursun. KAPALIYKEN ince bir şerit kalsın ve düğme orada
      dursun — tamamen kaybolsaydı geri açmanın yolu başka bir yere
      taşınırdı
- [x] 11.5 Etiket rayı katlanabilir olsun; ızgara `Etiketler` başlığının
      sağında dursun, kapalıyken şeritte kalsın
- [x] 11.6 Künye çizgisi künyenin ORTASINA gelsin (iki bölme de
      `flex-1`) ve BOYDAN uzasın (`items-stretch`, sabit yükseklik yok).
      Ayırıcı kendi elemanı olsun, araç bölmesinin kenarlığı değil
- [x] 11.7 Başlık uzayınca alta sarsın (`truncate` kalksın) ve künye
      onunla yükselsin; başlık çizgiyi geçmesin
- [x] 11.8 Testler: iki rayın da kapanıp açıldığı, kapalılığın
      hatırlandığı, kapalıyken tutamağın olmadığı, her rayın kendi
      anahtarını kullandığı, çizginin ortada ve boydan olduğu, uzun
      başlığın kesilmeyip sardığı. `Desk.jsx`'in ilk testleri bu grupta
      yazıldı
- [x] 11.9 Sert kutuları yumuşat: ağaç ve not yüzeyi `paper` üstünde
      yüzen iki yuvarlak kart olsun, aralarını sert çizgi değil boşluk
      ve gölge ayırsın
- [x] 11.10 Raylar katlanırken genişlik GEÇİŞLE değişsin; kart unmount
      edilmesin, yoksa animasyon çalışmaz ve ray zıplar
- [x] 11.11 Izgara düğmesi yuvarlak olsun, imleç tepkisi renk geçişiyle
      gelsin; sürükleme tutamağı dolu çizgi olmaktan çıkıp imleçte
      beliren yuvarlak bir çubuğa dönsün
- [x] 11.12 Tarayıcıda: iki rayı da katla ve aç, sayfayı yenile,
      durumun hatırlandığını gör; uzun adlı bir not aç ve çizginin
      başlıkla birlikte uzadığını doğrula

## Workflow follow-up

- Arşivlemeden önce karar 5'teki borç kontrol edilir: veritabanında dize
  olarak kalmış gövde var mı. Yoksa okuma yolundaki dal ayrı bir
  change'de silinir.
- Doğrulama sırasında bulunan ve düzeltilen israf: `Node.Attrs` değer
  tipiydi ve `omitempty` yapı tipinde çalışmadığı için niteliksiz her
  düğüm `"attrs":{}` taşıyordu. İşaretçiye çevrildi; beş bin metin
  düğümlü bir notta her kayıt ve her okuma onlarca kilobayt daha hafif.
- Arşivlemeden önce karar 5'teki borç kontrol edilir: veritabanında dize
  olarak kalmış gövde var mı. Yoksa okuma yolundaki dal ayrı bir
  change'de silinir.
- Bu change bitince `07-inline-annotations` açılır.
- **Bu change kullanıcı açıkça söylemeden ARŞİVLENMEYECEK.**
