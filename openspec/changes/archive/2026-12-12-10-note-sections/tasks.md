# Tasks

Spec'ler ne yapılacağını, `design.md` nasıl yapılacağını söylüyor. Her grup
kendi testini bırakıyor; son grup yalnız bütünleşme kontrolü.

`design.md` → Open Questions'taki tek soru (yetim bölüm temizliği) ne
yapılacağını değiştirmiyor; göreve çevrilmiyor.

## 1. Domain: bölüm tipi ve kuralları

- [x] 1.1 `domain/section.go` oluştur: `Section` tipi (`ID`, `UserID`, `NoteID`, `Order`, `Title`, `Body`, `Annotations`) ve `ROL: DOMAIN` başlığı. `go build ./...` ve `gofmt -l .` temiz olmalı
- [x] 1.2 Bölüm adı doğrulaması yaz: boş reddediliyor, baştaki sondaki boşluk kırpılıyor, uzunluk sınırı not adıyla aynı. Birim testi boş ad, yalnız boşluk ve sınır üstü adı reddettiğini doğrulamalı
- [x] 1.3 Aynı notta aynı adın iki bölümde durabildiğini doğrulayan birim testi yaz (ad tekilliği YOK — `note-sections` spec'i)
- [x] 1.4 `MaxSectionsPerNote = 100` sabitini ekle ve sınır aşıldığında ekleme reddeden doğrulamayı yaz. Birim testi sınırdaki ve sınır üstü durumu ayırmalı
- [x] 1.5 Bölüm gövdesini var olan `document.go` doğrulamasına bağla — ikinci bir gövde yolu YAZMA. Birim testi beyaz liste dışı düğümün atıldığını ve çocuklarının korunduğunu doğrulamalı
- [x] 1.6 Bölümün açıklama sayısı sınırını `MaxAnnotationsPerNote` ile aynı tut ve birim testiyle doğrula

## 2. Beyaz liste: bölüm referansı işareti

- [x] 2.1 Sunucu beyaz listesine `sectionRef` işaretini ekle; tek niteliği `sectionId` ve yalnız 24 haneli değer kabul edilsin. Birim testi geçersiz uzunluk ve biçimdeki değerin işareti düşürdüğünü, sardığı metnin korunduğunu doğrulamalı
- [x] 2.2 Sunucunun hedefin VARLIĞINI doğrulamadığını birim testiyle sabitle: biçimi geçerli ama var olmayan `sectionId` kabul edilmeli, istek hata döndürmemeli
- [x] 2.3 İstemci şemasına (`editorSchema.js`) aynı işareti ekle ve istemci/sunucu beyaz listesini karşılaştıran var olan testi yeşile getir. Test kırmızıyken tek taraflı değişikliği yakaladığını kırarak doğrula

## 3. Depo: `sections` koleksiyonu

- [x] 3.1 `application/section_repository.go` outbound port arayüzünü yaz (`ROL: OUTBOUND PORT`). `modules/arch_test.go` import testi temiz kalmalı
- [x] 3.2 Mongo adaptörünü yaz (`ROL: DRIVEN ADAPTER`) ve `{ userId: 1, noteId: 1, order: 1 }` indeksini açılışta kur. Index'in `userId` ile başladığını doğrulayan test yaz (ADR-0012)
- [x] 3.3 Gövdesiz liste sorgusunu yaz: `title` ve `order` projeksiyonu, `order` ile sıralı. Testcontainers testi dönen belgede `body` ve `annotations` alanlarının BULUNMADIĞINI doğrulamalı
- [x] 3.4 Tek bölüm okuma, ekleme, ad güncelleme, gövde güncelleme işlemlerini yaz. Her biri `userId` + `noteId` ile çalışmalı; test başka hesabın kimliğiyle erişilemediğini doğrulamalı
- [x] 3.5 Sıra değiştirmeyi `bulkWrite` ile yaz (tam sayı `order`, etkilenen aralık yeniden numaralanıyor). Test üçüncü bölümü birinci sıraya taşıyıp kalanların sırasını doğrulamalı
- [x] 3.6 Bölüm silmeyi yaz; silinen bölümden sonraki sıraların boşluk bırakmadan kaydığını testle doğrula
- [x] 3.7 Not silmeyi **önce not, sonra bölümler** sırasına göre güncelle (`design.md` karar 3). Test, bölüm silme başarısız olsa bile notun gittiğini ve kullanıcıya boş not GÖSTERİLMEDİĞİNİ doğrulamalı

## 4. Uçlar

- [x] 4.1 `application/command/create_section_handler.go` yaz ve `module.go` içinde kur. Handler testi geçmeli
- [x] 4.2 `rename_section_handler.go`, `update_section_body_handler.go`, `reorder_section_handler.go`, `delete_section_handler.go` yaz; adlandırma kuralına uy (`<UseCase>Handler`, `<UseCase>Request`)
- [x] 4.3 `application/query/list_sections_handler.go` (gövdesiz) ve `get_section_handler.go` (gövdeli) yaz
- [x] 4.4 Rota tablosuna yedi ucu ekle (`design.md` karar 9), her biri `httpserver.Serve` ile. `openapi.yaml` ve sözleşme testi varsa güncelle
- [x] 4.5 Her uç için sahiplik testi yaz: başka hesabın notuna ait bölüm kimliğiyle gelen istek reddedilmeli ve yanıt var olmayan kimlikle AYNI olmalı
- [x] 4.6 Bölümün açıklama uçlarını bağla (ekleme, silme, etiketleme) ve testlerini yaz; davranış notun açıklamalarıyla aynı olmalı

## 5. Arama: sayfa başına gövde satırı

- [x] 5.1 `domain/search.go` içinde `SearchKindBody` satırına `SectionID` alanı ekle; boş olması birinci sayfa demek. Birim testi boş ve dolu durumu ayırmalı
- [x] 5.2 Bileşik metin dizininin `{ userId, kind, text }` olarak DEĞİŞMEDİĞİNİ doğrulayan test yaz (ADR-0035 ön eşitlikleri)
- [x] 5.3 Bölüm gövdesi yazıldığında/silindiğinde arama satırının üretilip kaldırıldığını testcontainers testiyle doğrula
- [x] 5.4 Aynı kelime iki sayfada geçince iki ayrı sonuç satırı döndüğünü doğrulayan test yaz
- [x] 5.5 Sonuç satırının hangi sayfada bulunduğunu taşıdığını ve bölüm adını döndürdüğünü testle doğrula
- [x] 5.6 Silinmiş bölümün sonuç satırına gidildiğinde kaydın varlığını sızdırmayan yanıt döndüğünü testle doğrula

## 6. Etiket: iki koleksiyon taraması

- [x] 6.1 Bütün etiketler sorgusunu `sections` tarafını da tarayacak şekilde genişlet (`design.md` karar 11); birleştirme **ad** üzerinden olmalı. Test yalnız bölümde kullanılan etiketin listeye girdiğini doğrulamalı
- [x] 6.2 Eşleşme sayımının iki kaynağı topladığını doğrulayan test yaz (notta bir, bölümde iki ⇒ üç)
- [x] 6.3 Etiket sonuç görünümünü bölüm açıklamalarını da döndürecek şekilde genişlet; test aynı etiketin not ve bölümdeki iki eşleşmesinin birlikte geldiğini doğrulamalı
- [x] 6.4 Eşleşmenin hangi sayfada olduğunu döndür; test bölümdeki eşleşmede bölüm adının geldiğini, birinci sayfada gelmediğini doğrulamalı
- [x] 6.5 Alt ağaca göre süzülen etiket sorgusunun bölümleri not kimlikleri üzerinden süzdüğünü doğrula — bölüme `topicId` KOPYALANMAYACAK (`design.md` karar 11'de elendi)

## 7. İstemci: not listesinde bölüm kutusu

- [x] 7.1 Not kartının yanına ayrı kutu çiz: "Bölüm ekle" ve "Bölümler". Test kutunun her not satırında çizildiğini doğrulamalı
- [x] 7.2 Not satırının kendi tıklanabilirliğinin bozulmadığını testle doğrula: satıra tıklamak birinci sayfaya gitmeli, bölüm listesini açmamalı
- [x] 7.3 "Bölümler"e tıklanınca listenin aynı ekranda aşağı açıldığını ve bir bölüme tıklanınca o sayfaya gidildiğini testle doğrula
- [x] 7.4 Bölümsüz notta listenin boş olduğunu yazdığını, hata dili kullanmadığını testle doğrula
- [x] 7.5 Bölüm ekleme penceresini yaz: yalnız ad alanı olacak, sıra/numara alanı BULUNMAYACAK. Test numara alanının yokluğunu doğrulamalı
- [x] 7.6 Sınıra ulaşıldığında ekleme reddini ve sebebinin yazıldığını testle doğrula

## 8. İstemci: bölüm sayfası

- [x] 8.1 Bölüm sayfası için adres tanımla ve gövdeyi var olan editörle çiz. Test adresin doğrudan açılınca o bölümün gövdesini çizdiğini doğrulamalı
- [x] 8.2 Geri düğmesinin sayfalar arasında çalıştığını testle doğrula
- [x] 8.3 Tanınmayan ya da başka hesaba ait bölüm adresinin kaydın varlığını sızdırmadığını testle doğrula
- [x] 8.4 Bölüm adını değiştirme ve bölümü silme işlemlerini sayfaya bağla; silme onayı gövdenin uzunluğunu ve açıklama sayısını yazmalı
- [x] 8.5 Bölümün sırasını değiştirme arayüzünü yaz ve numaraların kendiliğinden kaydığını testle doğrula

## 9. İstemci: konu ağacında sayfa listesi

- [x] 9.1 Ara başlıkları gövde belgesinden türeten fonksiyonu yaz (saklama YOK). Birim testi başlık ekleme, silme, sıra ve "başlık yok" durumunu kapsamalı
- [x] 9.2 Açık notu konu başlığının altında, bölümlerini onun altında, ara başlıkları bölümün altında çiz. Test yalnız AÇIK notun sayfalarının listelendiğini doğrulamalı
- [x] 9.3 Başka nota geçilince listenin yeni notun altına taşındığını testle doğrula
- [x] 9.4 Bölüm satırına tıklamanın sayfa değiştirdiğini, ara başlığa tıklamanın kaydırdığını ve sayfayı DEĞİŞTİRMEDİĞİNİ testle doğrula
- [x] 9.5 Açık olmayan bir bölümün ara başlığına tıklanınca önce sayfanın açıldığını, sonra kaydırıldığını testle doğrula
- [x] 9.6 Bölüm satırında konu başlığı işlemlerinin (taşıma, alt başlık ekleme, silme) BULUNMADIĞINI ve satırın görsel olarak ayrıştığını testle doğrula
- [x] 9.7 Bölüm ve ara başlık satırlarının üst başlık seçicisinde çıkmadığını testle doğrula

## 10. İstemci: bölüm referansı

- [x] 10.1 Seçim baloncuğuna "bölüme bağla" eylemini ekle. Test seçim yokken eylemin başlamadığını doğrulamalı
- [x] 10.2 Referans seçicisini yaz: yalnız bulunulan notun bölümleri, bulunulan sayfa hariç. Test başka notun bölümlerinin listelenmediğini doğrulamalı
- [x] 10.3 Bölümsüz notta seçicinin boş olduğunu yazdığını ve referans eklemediğini testle doğrula
- [x] 10.4 Referansın seçili metni sardığını ve metni değiştirmediğini testle doğrula
- [x] 10.5 Referansa tıklamanın hedef bölümün sayfasını açtığını ve geri düğmesinin dönüşü sağladığını testle doğrula
- [x] 10.6 Kırık referansın (hedef silinmiş ya da başka notta) düz metin olarak çizildiğini, hata göstermediğini ve yeniden kaydedildiğinde metnin durduğunu testle doğrula
- [x] 10.7 Referansı kaldırmanın metni yerinde bıraktığını testle doğrula

## 11. Silme onayları ve etiket rayı

- [x] 11.1 Not silme onayını bölümleri ve bölümlerin içindekilerini sayacak şekilde güncelle. Test üç bölümlü bir notta bölüm sayısının yazıldığını doğrulamalı
- [x] 11.2 Hiç bölümü, açıklaması, resmi ve kaynağı olmayan notta dökümün gösterilmediğini ama geri alınamazlığın yazıldığını testle doğrula
- [x] 11.3 Etiket rayını notun bütün sayfalarının etiketlerini gösterecek şekilde güncelle; test bir bölümün sayfasındayken listenin değişmediğini doğrulamalı

## 12. Bütünleşme kontrolleri

- [x] 12.1 `go build ./...`, `go vet ./...`, `gofmt -l .` temiz; `modules/arch_test.go` yeşil
- [x] 12.2 Bütün Go testleri ve bütün istemci testleri (`npx vitest run`) yeşil; `npm run build` geçiyor
- [x] 12.3 Her yeni dosyanın `ROL` / `KALIP` başlığı var ve başlıktan sonra boş satır duruyor (ADR-0023)
- [x] 12.4 Göç olmadığını doğrula: bölümsüz var olan bir not açılıp düzenlendiğinde gövdesi ve açıklamaları değişmeden duruyor
- [x] 12.5 Tarayıcıda uçtan uca kontrol: nota üç bölüm ekle, sırasını değiştir, birinde açıklama yap ve etiketle, etiket sayfasında o eşleşmeyi bul, gövdeden ikinci bölüme referans ver ve referansa tıklayarak git

      **Sunucu tarafı bu akışın tamamı gerçek API'ye karşı koşuldu ve
      geçti** (üç bölüm, sıra değiştirme, açıklama, etiket, etiket
      sayfası, iki sayfada arama, geçerli ve bozuk referans, dolu bölüm
      silme, not silme şelalesi). Tarayıcıdaki kontrolü kullanıcı kendi
      yaptı ve geçtiğini bildirdi (2026-12-12).
- [x] 12.6 Her yeni korumanın kırarak sınanması: ilgili sınıf/koşul silinince testin kırmızıya düştüğü görülüp geri alınıyor (ev pratiği)

## Workflow follow-up

- Geliştirme aşaması kaydı `docs/03-development-stages/10-not-bolumleri/` altına yazılır (insan için; uygulamanın davranışını belirlemez).
- Change, uygulama bittikten sonra arşivlenir ve delta spec'ler ana spec'lere geçirilir.
