# Tasks

Bu change **arşivlenmeden açık kalıyor**. Yüzeye ait her yeni iş buraya
yeni bir grup olarak ekleniyor. Arşivleme koşulu `proposal.md` içinde
yazılı: cümle seçip açıklama ekleme işine geçildiğinde kapanır.

## 1. Tasarım tokenları

- [x] 1.1 `tailwind.config.js` içine `card`, `line`, `muted` renklerini
      design.md → karar 1'deki değerlerle ekle; `accent`, `paper`, `mist`
      ve `ink`'e dokunma. `npm run build` geçsin — yapılandırma geçerli
      olsun. Sınıfların üretilen CSS'te göründüğü 7.2'de doğrulanıyor:
      Tailwind yalnızca kullanılan sınıfı üretiyor, token henüz kullanımda
      değil
- [x] 1.2 `tailwind.config.js` içine `fontFamily.content` yığınını
      design.md → karar 2'deki sırayla ekle; `fontFamily.sans`'a dokunma.
      `npm run build` geçsin
- [x] 1.3 `index.css` içinden `mark.ann` ve `.thread-block` kurallarını sil
      (design.md → karar 8). `grep -r "ann\|thread-block" src/` ile hiçbir
      yerden çağrılmadığını, sonra `npx vitest run` ile 198 testin
      geçtiğini doğrula
- [x] 1.4 `ui.js` içindeki `field`, `btnSoft` ve `ghost` sabitlerinde
      soğuk `stone` kenarlıklarını `line` ile, ikincil metin renklerini
      `muted` ile değiştir. Giriş ve kayıt ekranlarının testleri
      (`npx vitest run src/pages`) geçmeye devam etsin

## 2. Hiza: liste ve not sayfası aynı yerden başlar

- [x] 2.1 `NoteList.jsx` ve `NotePage.jsx` içindeki `mx-auto max-w-[42rem]`
      sarmalayıcılarını kaldır; genişlik sınırını iki dosyada da bırakma
- [x] 2.2 `Desk.jsx` içindeki `<main>` altına tek bir hiza sarmalayıcısı
      koy: sola yerleşik, `42rem` genişlik sınırlı (design.md → karar 7).
      Boş durum yazısı da bu sarmalayıcının içinde kalsın
- [x] 2.3 Testle doğrula: listeden nota geçildiğinde ve geri dönüldüğünde
      içeriği saran elemanın aynı olduğunu — yani iki sayfanın ayrı hiza
      kuralı taşımadığını — gösteren bir test yaz
      (`src/notes/notes.test.jsx`)
- [ ] 2.4 Tarayıcıda bak: nota tıklayınca metnin soldan başladığı yer
      kaymıyor

## 3. Alan adı çıkarma

- [x] 3.1 `src/notes/source.js` yaz: `domainOf(url)` adresten alan adını
      döndürsün, `www.` önekini atsın, çözülemeyen değerde boş dize
      döndürsün (design.md → karar 6)
- [x] 3.2 `src/notes/source.test.js` yaz: `https://medium.com/@biri/x`,
      `https://www.martinfowler.com/bliki/x.html`, boş dize, `undefined`
      ve bozuk bir değer için beklenen çıktıyı doğrula. `npx vitest run
      src/notes/source.test.js` geçsin

## 4. Liste sayfasının başlıkları

- [x] 4.1 `NoteList.jsx` başlık bölümünü yeniden düzenle: konu başlığı yolu
      üstte küçük ve `muted`, statü adı altında `content` yazı tipiyle
      büyük, yanında not sayısı
- [x] 4.2 Notların üstüne kendi başlığını ekle (`Notlar`) ve altına ince
      bir `line` ayırıcı koy
- [x] 4.3 Not ekleme bağlantısını liste doluyken de göster; boş liste
      durumundaki yönlendirme aynen kalsın
- [x] 4.4 Testle doğrula: dolu bir listede `Notlar` başlığının ve not
      ekleme bağlantısının bulunduğunu, boş listede boşluk açıklamasının
      durduğunu gösteren testleri `notes.test.jsx` içine ekle

## 5. Satırın üç hâli

- [x] 5.1 Satırın başına nokta işaretini düğmenin içinde bir eleman olarak
      koy; `ul` işaretsiz kalsın ve numara kullanılmasın (design.md →
      karar 5)
- [x] 5.2 Satır zeminini `card` yap ve `hover:bg-mist` sınıfını kaldır:
      zemin artık imleçten bağımsız
- [x] 5.3 Satıra her zaman duran bir çerçeve ver, dinlenme hâlinde saydam,
      imleç üstündeyken `line` renginde (design.md → karar 4). Kutu
      ölçüsünün iki hâlde de aynı kaldığını doğrula
- [x] 5.4 Açık olan notun satırına sol `accent` çubuğu koy; çerçeveyle
      birlikte görünebildiğini ve birbirlerini bozmadığını doğrula
- [x] 5.5 Satırda kaynağı `domainOf` ile yaz, tam adresi yazma; kaynağı
      olmayan notta kaynak satırını hiç çizme
- [x] 5.6 Not adını `content` yazı tipiyle çiz
- [x] 5.7 Testle doğrula: satırda alan adının göründüğünü ve tam adresin
      görünmediğini, kaynağı olmayan notun satırının bozulmadığını, açık
      notun satırının diğerlerinden ayırt edilebildiğini gösteren testleri
      `notes.test.jsx` içine ekle

## 6. Not sayfasının tipografisi

- [x] 6.1 Not adını ve gövdeyi `content` yazı tipiyle çiz; statü seçici,
      düğmeler ve pencereler arayüz yazı tipinde kalsın
- [x] 6.2 Gövde ölçüsünü design.md → karar 2'deki boyut ve satır
      aralığına getir; düzenleme kipindeki `textarea` da aynı ölçüyü
      kullansın, yoksa kaydedince metin boyu değişiyor
- [x] 6.3 Boş gövde ekranını ve "Metni düzenle" düğmesinin yerini düzenle:
      düğme gövdenin altında kaybolmasın
- [x] 6.4 Kaynak linkinin `target="_blank"` ve `rel="noopener noreferrer"`
      taşımaya devam ettiğini gösteren mevcut testin geçtiğini doğrula
      (`npx vitest run src/notes`)

## 7. Bütün doğrulama

- [x] 7.1 `npx vitest run` — bütün testler geçsin, yeni testler dahil
- [x] 7.2 `npm run build` geçsin ve üretilen CSS içinde `bg-card`,
      `border-line`, `text-muted` ve `font-content` sınıflarının
      bulunduğunu doğrula (1.1 ve 1.2'den devredilen kontrol)
- [x] 7.3 `npx vitest run src/security.test.js` — `localStorage` ve ham
      HTML taraması temiz kalsın
- [ ] 7.4 Tarayıcıda baştan sona: statü seç, liste açılsın; satırların
      zemini dolu olsun, imleçle çerçeve çıksın, nota tıkla, açık notun
      çubuğu görünsün, geri dön, hiza kaymasın
- [ ] 7.5 Tarayıcıda: kaynağı olan ve olmayan iki notu aynı listede gör;
      birinde alan adı yazsın, diğerinde kaynak satırı hiç olmasın
- [x] 7.6 `docs/03-development-stages/` altına bu aşamanın kaydını yaz ve
## 8. Kaynak linki ucu (arka uç)

Bu grup **arka uca dokunuyor**. Yeni change açılmadı: arşivleme koşulu
"cümle seçme işine geçilince" diye yazılı, "herhangi bir arka uç işi"
diye değil. Kaynak linkini değiştirmek yüzeyin eksik parçasıydı.

- [x] 8.1 `application/note_repository.go` içine `UpdateSourceURL` portu
      ekle; `go build ./...` geçsin
- [x] 8.2 `infrastructure/note_repository.go` içinde uygula; `set()`
      yardımcısını kullan ki `updatedAt` tazelenmeyi unutmasın
- [x] 8.3 `command/update_source_handler.go` yaz: şemayı
      `domain.ValidateSourceURL` doğrulasın, sahiplik güncellemeden ÖNCE
      kontrol edilsin
- [x] 8.4 `api/server.go` içine `PATCH /notes/:id/source` ekle,
      `module.go` içinde bağla; rota testi 200 dönsün
- [x] 8.5 Handler testleri: link değişiyor, boşaltılabiliyor, yasak şema
      reddediliyor, başka hesabın notu `note.not_found` dönüyor
- [x] 8.6 Infrastructure testleri (gerçek MongoDB): link yazılıyor, boş
      dize alanı gerçekten temizliyor, başka hesap yazamıyor
- [x] 8.7 `api/notes.js` içine `updateSource` ekle

## 9. Üç nokta menüsü ve doğrudan yazılabilir gövde

- [x] 9.1 `notes/NoteActions.jsx` yaz: üç nokta düğmesi, açılır menü,
      dört statü işaretli liste, yeniden adlandır / linki düzenle / taşı
      / sil. Dışarı tıklama ve `Escape` ile kapansın
- [x] 9.2 `NotePage.jsx` künyesini kutudan çıkar: ad solda, altında
      kaynak, yanında menü, altında tam genişlikte çizgi
- [x] 9.3 "Metni Düzenle" düğmesini ve `editing` durumunu KALDIR; gövde
      her zaman yazılabilir olsun
- [x] 9.4 Oto-kayıt: yazma durduktan 1200 ms sonra ve odak çıkınca
      kaydet. Aynı metni iki kere gönderme; not değişirken bekleyen
      kaydı iptal et; kayıt durumunu göster
- [x] 9.5 Boş gövde kutusunu kaldır, yerine yer tutucu koy; imleç
      ekranın çoğunu kaplayan bir alanda yanıp sönsün
- [x] 9.6 `EditSourceDialog` yaz: linkin yalnız künye olduğu ve boş
      bırakılabileceği pencerede yazılı olsun
- [x] 9.7 Testler: düzenleme düğmesinin olmadığı, yazmanın hemen istek
      göndermediği, odak çıkınca kaydedildiği, aynı gövdenin iki kere
      gönderilmediği, menünün statüyü işaretlediği, `Escape` ile
      kapandığı, linkin menüden değiştirildiği ve boşaltıldığı

## 10. Palet serinletme

- [x] 10.1 Paleti camgöbeği ailesine çevir: `paper`, `card`, `mist`,
      `line`, `muted`, `ink` yeni değerler + `accentSoft` eklendi.
      Sıcak krem kalktı
- [x] 10.2 `index.css` içindeki gövde zemini ve metin rengini yeni
      değerlere getir
- [x] 10.3 `Desk.jsx` içindeki soğuk `stone` sınıflarını kaldır; üst
      bantta ince bir renk geçişi olsun. `grep stone src/Desk.jsx` boş
      dönsün
- [x] 10.4 Liste sayfasında not sayısını `accentSoft` etiketine al,
      statü adını büyüt, yolu küçük büyük harfe çevir
- [x] 10.5 `npx vitest run` ve `npm run build` geçsin

## 11. Devredilen doğrulama

- [ ] 11.1 Tarayıcıda: üç noktaya tıkla, beş işlem ve işaretli statü
      görünsün; `Escape` ile kapansın
- [ ] 11.2 Tarayıcıda: nota gir, doğrudan yaz, odağı başka yere al,
      "Kaydedildi" görünsün; sayfayı yenileyince yazdığın dursun
- [ ] 11.3 Tarayıcıda: menüden linki düzenle, kaydet, künyede yeni adres
      görünsün; boşaltınca kaynak satırı kaybolsun
- [ ] 11.4 Tarayıcıda: üç yüzeyin birbirinden ayrıldığını onayla — ağaç
      rayı, beyaz not yüzeyi, `card` zeminli not satırları
- [ ] 11.5 Tarayıcıda: uzun bir makale yapıştır — kutu kendi içinde
      kaymasın, SAYFA kaysın; künye çizgisi raylın kenarından sayfanın
      sonuna kadar uzasın

## 12. Beyaz not yüzeyi, tam genişlikte header

- [x] 12.1 Not yüzeyini **beyaz** yap; ağaç railine ayrı bir ton ver
      (yeni token) ve ağaç satırlarının seçili/imleç tonlarını rail
      üstünde görünür hâle getir. Üç yüzey birbirinden ayırt edilsin:
      rail / beyaz yüzey / `card` zeminli not satırları
- [x] 12.2 Yazı kenardan değil içeriden başlasın: yatay boşluk ve okuma
      ölçüsü `ui.js` içinde PAYLAŞILAN iki sabite taşınsın, iki sayfa da
      onları kullansın
- [x] 12.3 Kaynak linkinin önüne `Kaynak:` etiketi
- [x] 12.4 Üç nokta düğmesini başlık ve linkin ALTINA al; kutu biçimi
      imleçle değil her zaman görünsün; menü sola hizalı açılsın
- [x] 12.5 Künyeyi gövdeden ayıran çizgi **tam genişlikte** olsun —
      yatay boşluğun dışına çıksın, raylın kenarından sayfanın sonuna
      kadar uzasın. Sağ yarısı 06'da araç çubuğuna ayrılacak, bugün boş
      kalıyor (sahte "yakında" paneli çizilmiyor)
- [x] 12.6 Gövdenin altındaki çizgiyi ve karakter sayacını kaldır; kayıt
      göstergesi kalsın. Sınır 06'da zengin metinle yeniden tanımlanacak
- [x] 12.7 Yazı kutusu içeriğe göre büyüsün: kutunun kendi scroll'u
      olmasın, **sayfa** kaysın. Kutuda `overflow-hidden` dursun
- [x] 12.8 `npx vitest run` ve `npm run build` geçsin; hiza testi iki
      sayfanın AYNI sabitleri kullandığını doğrulasın

## Workflow follow-up

- Bu change grup 12 ile kapanıyor ve **arşivlenecek**. Zengin metin işi
  (Lexical ya da TipTap, saklama biçiminin belgeye dönmesi, sunucu
  tarafında beyaz liste doğrulaması, yeni ADR) `06-zengin-metin` olarak
  ayrı açılıyor: gövdenin saklanan biçimini değiştiriyor ve
  `inline-annotations`'ın planını baştan yazıyor, bu change'in içine
  sığmaz.
- Açıklama (`inline-annotations`) 06'dan SONRA geliyor: editör işaretleri
  metne yapışık yaşadığı için aralık tabanlı saklama ve `Realign` planı
  düşüyor. Spec'i bir kere yazmak için sıra böyle.
- Arşivlemeden önce design.md → Open Questions'daki soru cevaplanır:
  tipografi ve palet ADR-0032 olarak yazılacak mı.
- `identity` tarafında bir test düzeltildi (`token_issuer_test.go`): sabit
  bir tarihle üretilen jeton ertesi gün süresi dolmuş sayılıyor ve test
  takvim ilerledikçe kendiliğinden kırmızıya dönüyordu. 05'in kapsamında
  değildi ama bütün testlerin geçmesini engelliyordu.
