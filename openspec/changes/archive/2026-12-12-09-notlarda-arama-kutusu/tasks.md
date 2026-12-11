# Tasks

Spec: `specs/note-search/spec.md` · Kararlar: `design.md` (karar numaraları
aşağıda anılıyor).

## 1. Arama satırı: koleksiyon ve dizin

- [x] 1.1 Arama satırının tipini ve `kind` değerlerini (`title`, `body`,
      `annotation`) domain'de tanımla; `kind` değerinin üçünden biri
      olduğunu doğrulayan testi yaz ve geçtiğini gör (karar 1, karar 11).
- [x] 1.2 Koleksiyonu ve bileşik dizini `{userId: 1, kind: 1, text:
      "text"}` + `default_language: "turkish"` olarak modülün `Indexes`
      listesine ekle; dizinin kurulduğunu `listIndexes` çıktısında
      doğrula (karar 2).
- [x] 1.3 Hesap kimliği verilmeyen aramanın HATA döndüğünü doğrulayan
      testi yaz; sorgudan `userId` süzgecini bilerek çıkarıp testin
      kırmızı olduğunu gör, geri koy (karar 2 — sahiplik kuralını
      veritabanının zorladığı yer).

## 2. Satırların yazılması

- [x] 2.1 `Create` ve `UpdateBody` gövde yazarken `body` satırını da
      yazsın; gövde kaydedildikten sonra o kelimenin arandığında
      bulunduğunu doğrulayan repository testini yaz (karar 7, spec →
      "Arama gövdenin son hâlini görür").
- [x] 2.2 Gövdeden silinen kelimenin sonraki aramada bulunmadığını
      doğrulayan testi yaz; satır yazma çağrısını `UpdateBody`'den
      bilerek kaldırıp testin kırmızı olduğunu gör, geri koy.
- [x] 2.3 `UpdateTitle` `title` satırını güncellesin; ad değişince eski
      adın bulunmadığını, yeni adın bulunduğunu doğrulayan testi yaz.
- [x] 2.4 `AddAnnotation`, `AddTurn`, `UpdateTurn`, `DeleteTurn`
      `annotation` satırını güncellesin; satır işaretli cümleyi ve
      halkaların metnini birlikte taşısın (karar 1). Açıklama yazıldıktan
      sonra bulunduğunu, son halkası silindiğinde satırın da gittiğini
      doğrulayan testleri yaz.
- [x] 2.5 Not silinince o nota ait bütün arama satırlarının silindiğini
      doğrulayan testi yaz; silinmiş notun kelimesinin aramada
      görünmediğini de aynı testte kontrol et.
- [x] 2.6 Biçim yüzünden parçalanmış söz dizisinin bulunduğunu doğrulayan
      testi yaz: gövdede kalın bir kelimenin ortasında geçtiği bir söz
      dizisi aransın (spec → "Gövde araması makalenin metnini bulur").

## 3. Yeniden kurma betiği

- [x] 3.1 `scripts/` altına arama satırlarını notlardan yeniden üreten
      komutu yaz; var olan satırları silip baştan kuran, kaç satır
      ürettiğini yazan bir komut olsun (karar 8).
- [x] 3.2 Betiği boş bir veritabanında ve dolu bir veritabanında çalıştır;
      ikinci çalıştırmanın aynı sonucu verdiğini (idempotent olduğunu)
      doğrula.

## 4. Arama sorgusu ve uç

- [x] 4.1 Arama outbound port'unu `application/` içinde tanımla: söz,
      mod, hesap kimliği girsin; eşleşme listesi ve toplam sayı dönsün
      (karar 4).
- [x] 4.2 Infrastructure'da sorguyu yaz; `{userId, kind, $text}` ile
      dizinden okuduğunu `explain` çıktısında `TEXT_MATCH` ve `IXSCAN`
      görerek doğrula (karar 2).
- [x] 4.3 Türkçe katlama testlerini yaz: `"IŞIK"` → "Işık" bulunur,
      `"cocuk"` → "Çocuk" bulunur, `"isik"` → bulunmaz, `"mim"` →
      "mimari" bulunmaz (spec → üç ayrı requirement).
- [x] 4.4 Metin parçasını (snippet) sunucuda kesen kodu yaz: eşleşmenin
      çevresinden sabit uzunlukta bir pencere, kelime ortasından
      kesmeyen. Parçanın eşleşmeyi içerdiğini doğrulayan testi yaz
      (karar 5).
- [x] 4.5 Query handler'ı `application/query/` altında yaz; boş sorgunun
      aranmadığını ve tanınmayan modun reddedildiğini doğrulayan
      testleri yaz (spec → "Arama açık bir hareketle başlar").
- [x] 4.6 Rotayı `api/server.go`'ya ekle (`GET /notes/search`); oturumsuz
      isteğin 401 döndüğünü doğrulayan testi yaz.
- [x] 4.7 İki hesap kuran ve birinin aramasında ötekinin notunun hiçbir
      modda, hiçbir sayıda görünmediğini doğrulayan testi yaz (spec →
      "Arama yalnız kendi notlarını tarar").

Düşen görev — 4.8 (`openapi.yaml`): Bu projede öyle bir dosya YOK ve
olmaması bir karar. ADR-0022 sözleşmenin KODDA yaşamasına karar verdi
(rota tablosu + istek/yanıt tipleri) ve OpenAPI belgesini "koda
bırakılan" başlığı altında açık bıraktı. Yalnız bu uç için yarım bir
sözleşme belgesi açmak, hiç olmamasından kötü olurdu: okuyan onu tam
sanar. Belge yazılacaksa bütün uçlar için ayrı bir işte yazılır.

## 5. Mimari karar ve belgeler

- [x] 5.1 ADR-0035'i yaz: arama katlaması metin dizininin dilinden gelir;
      `collation` arama yolunda sessizce yok sayılır (ölçüm sonucu
      yazılır); ADR-0034'ün neyi değişmeden kaldığı açıkça söylenir
      (karar 3).
- [x] 5.2 ADR indeksine satır ve "Durum" bölümüne ADR-0035'i ekle;
      `docs/` içindeki bağlantıların kırık olmadığını tara.
- [x] 5.3 `CLAUDE.md`'deki dil kuralını genişlet: arama karşılaştırması
      metin dizininin diliyle yapılır, `collation` aramada çalışmaz.
- [x] 5.4 `document.go`'daki `PlainText` yorumunu düzelt: düz metin artık
      arama için saklanıyor, nerede ve niçin saklandığı yazılsın.
- [x] 5.5 Yeniden kurma komutunu ADR-0035'in "Sonuçlar" bölümünde anlat:
      ne yapar, ne zaman çalıştırılır, nasıl çalıştırılır. Ayrı bir
      çalıştırma belgesi yok ve ADR-0028 yerinde düzeltilemez; komut
      bağlayıcı kararın parçası olarak oraya yazılıyor. (3.3'ten taşındı.)

## 6. Ön yüz: arama kapsülü ve çipler

- [x] 6.1 Kapsülü `Desk.jsx` header'ının ortasına yerleştir; `SmartNots`
      solda, hesap ve `Çıkış` sağda kalsın. Oturumsuz sayfalarda
      görünmediğini doğrulayan testi yaz (spec → "Arama kutusu her
      ekranda durur").
- [x] 6.2 Dört çipi kapsülün altına koy; hep görünür, seçili olan dolu
      zeminde, yazı tipi `font-label`. Açılışta `body` seçili olduğunu
      ve dördünün birden göründüğünü doğrulayan testleri yaz (karar 12).
- [x] 6.3 Kutudaki yönlendirme yazısının seçili çipe göre değiştiğini
      doğrulayan testi yaz; yazının çipe bağlı olduğu satırı bilerek
      sabitleyip testin kırmızı olduğunu gör, geri al.
- [x] 6.4 Enter ve ara düğmesinin aradığını, yalnız yazmanın aramadığını,
      boş sorgunun aranmadığını doğrulayan testleri yaz (karar 9).
- [x] 6.5 Kutuda yazı varken çip değiştirmenin aramayı yenilediğini
      doğrulayan testi yaz (spec → "Kapsam değişikliği aramayı
      yeniler").

## 7. Ön yüz: açılır sonuç listesi

- [x] 7.1 Sonuç listesini kapsülün altında aç; en çok sekiz satır. Dokuz
      sonuç dönen bir durumda sekiz satır çizildiğini doğrulayan testi
      yaz.
- [x] 7.2 Sonuç satırını çiz: not adı `font-content`, konu başlığı
      `font-sans` muted, metin parçası altta. Üçünün de çizildiğini
      doğrulayan testi yaz (spec → "Sonuç satırı bulunan yeri
      gösterir").
- [x] 7.3 Eşleşen sözü parçanın içinde vurgula — metni parçalayıp React
      düğümleri olarak çiz, `innerHTML` KULLANMA. `security.test.js`'in
      geçtiğini gör (karar 5, ADR-0021).
- [x] 7.4 Satıra tıklamanın notu açtığını ve listeyi kapattığını
      doğrulayan testi yaz.
- [x] 7.5 Sonuç yoksa iletiyi ve diğer kapsamların tek hareketle
      denenebildiğini çiz; testini yaz (spec → "Sonuç yoksa başka kapsam
      önerilir").
- [x] 7.6 Esc'in listeyi kapattığını ve kutudaki yazıyı KORUDUĞUNU,
      dışına tıklamanın da kapattığını doğrulayan testleri yaz.
- [x] 7.7 Etiket modunda listenin `GET /tags` çıktısını süzdüğünü,
      sonuçta etiket adı ve sayısının göründüğünü, tıklamanın
      `/e/<etiket>` görünümünü açtığını doğrulayan testleri yaz
      (karar 6).

## 8. Ön yüz: tam sayfa sonuç

- [x] 8.1 `/ara/:mod/:sorgu` adresini `routes.jsx`'e ekle; adresin
      doğrudan açıldığında aramayı çalıştırdığını doğrulayan testi yaz
      (karar 10, 11).
- [x] 8.2 Tam sayfa sonuç görünümünü yaz; satır biçimi açılır listeyle
      PAYLAŞILSIN, ikinci bir kopya yazılmasın.
- [x] 8.3 Açılır listenin altındaki "tümünü gör" satırını bağla; toplam
      sayıyı yazdığını ve o adrese gittiğini doğrulayan testi yaz.
- [x] 8.4 Sayfa yenilenince aynı sonucun geldiğini ve geri düğmesinin
      geldiği yere döndürdüğünü doğrulayan testleri yaz (spec → "Bütün
      sonuçların kendi adresi olur").

## 9. Uçtan uca kontrol

- [x] 9.1 `go build ./...` ve `go test ./...` tam geçsin.
- [x] 9.2 `npx vitest run` tam geçsin; `npm run build` geçsin.
- [x] 9.3 Yeniden kurma komutunu gerçek veritabanında çalıştır, sonra
      dört modu da CANLI SUNUCUDA dene: gövdede kalın bir kelimenin
      içinde geçtiği söz dizisi, bir not adı, kendi yazdığın bir
      açıklama, bir etiket. Dördünün de doğru sonucu getirdiğini gör.
- [x] 9.4 Canlı sunucuda Türkçe harf kontrolü: büyük harfle yazılan bir
      sorgu ve şapkasız yazılan bir sorgu notu bulsun; bilinen iki sınır
      ("isik", kelime ortası) gerçekten bulmasın.
- [x] 9.5 Aşama belgesini `docs/03-development-stages/09-.../` altına yaz:
      ne bitti, nasıl çalışıyor, bilinen sınırlar ("isik" ≠ "ışık",
      kelime ortası aranmıyor).
- [x] 9.6 `docs/03-development-stages/README.md`'yi güncelle: 09 tabloya
      girsin, "Sırada" bölümü 10'dan başlasın, yetenek tablosuna
      `note-search` eklensin.

Tarayıcıda kalan kontroller — bunlar OTOMATİKLEŞTİRİLEMEZ, insanda:
jsdom hiçbir şeyi ölçmüyor, dolayısıyla yerleşim ve okunurluk yalnız
gerçek tarayıcıda görülebilir. Davranış tarafının hepsi otomatik
sınanıyor; sınanamayan şey şunlar (09 aşama belgesinde de yazılı):

- [x] Çipler ve kapsül şeritte düzgün duruyor mu; ~76 piksel notu fazla
      daraltıyor mu. **Geçti.**
- [x] Vurgulu parça okunur görünüyor mu (`accentSoft` zemin,
      yuvarlatılmış). **Geçti.**
- [x] Sekiz satırın üstüne "tümünü gör" eklendiğinde liste ekrandan
      taşıyor mu. **Geçti.**

9.3 ve 9.4 canlı sunucuda HTTP üzerinden doğrulandı (dört kapsam +
Türkçe harfler + iki bilinen sınır).

Üç kontrol de geçti ama aynı bakışta OTOMATİK TESTLERİN GÖREMEDİĞİ bir
hata çıktı: açılır liste not yüzeyinin ALTINDA boyanıyordu (şeritte
`backdrop-blur` yığın bağlamı açıyor, listenin kendi `z-50`'si dışarıyla
karşılaştırılmıyordu). Şeride `relative z-30` verildi; nöbetçisi
`Desk.test.jsx` içinde, yalnız sınıfın yerinde durduğuna bakıyor.

Aynı bakışta çip sırası da değişti: "Not adı" artık "Not"tan önce.
Varsayılan kapsam değişmedi, gövde olarak kaldı (spec → "Açılışta gövde
seçili").
