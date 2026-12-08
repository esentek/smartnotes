# Tasks

design.md'de açık soru yok; derinlik sınırı (20), ad tekilliği davranışı ve
kapsamın istemciyi içermesi change açılmadan karara bağlandı. Aşağıdaki liste
varsayım taşımıyor.

## 1. Modül iskeleti

- [x] 1.1 `modules/notes/` ağacını aç: `module.go` ve `internal/{api,application/{command,query},domain,infrastructure}` klasörleri. Her dosyaya `ROL` / `KALIP` başlığı ve başlıktan sonra boş satır koy; `gofmt -l` çıktısının boş olduğunu doğrula
- [x] 1.2 `go build ./...` ve `go test ./modules` geçtiğini doğrula — katman testi yeni ağacı tarıyor olmalı, taranan dosya sayısının arttığını log'dan gör

## 2. Domain

- [x] 2.1 `internal/domain/reading_status.go`: dört sabit (`to-reread`, `to-read`, `read`, `wont-read`) ve sabit sıralı liste. Listenin dört eleman taşıdığını ve değerlerin sözlükteki yazımla birebir aynı olduğunu doğrulayan test yaz
- [x] 2.2 `internal/domain/topic.go`: ad doğrulama — baştaki/sondaki boşluk kırpılır, kırpıldıktan sonra boş kalan ad reddedilir, en fazla 100 **karakter** (bayt değil). Boş, yalnız boşluk, normal ad, tam 100 karakter, 101 karakter ve tamamı Türkçe harflerden oluşan 100 karakter için test yaz
- [x] 2.3 `topic.go`: seviye hesabı `len(path) + 1` ve oluşturma sınırı kontrolü (`len(parent.path) + 2 <= 20`). 19., 20. ve 21. seviye için test yaz
- [x] 2.4 `topic.go`: taşıma sınırı kontrolü — `len(newParent.path) + 2 + altAgacYuksekligi <= 20`. Alt ağacı sınırı aşan ve tam sınırda kalan iki durum için test yaz
- [x] 2.5 `topic.go`: döngü kontrolü — hedef taşınanın kendisiyse ya da hedefin ata zinciri taşınanın kimliğini taşıyorsa reddet. Kendisi, doğrudan çocuğu ve torunu için test yaz
- [x] 2.6 `go test ./modules/notes/internal/domain` geçtiğini doğrula

## 3. Port'lar ve ortak tipler

- [x] 3.1 `internal/application/topic_repository.go`: konu başlığı deposu arayüzü — oluştur, kimlikle getir, ada göre kardeş kontrolü gerekmez (tekillik veritabanında), ağacı listele, alt ağacı getir, adı değiştir, taşı, sil, doğrudan çocuk sayısı. Her metot kullanıcı kimliğini parametre olarak alır
- [x] 3.2 `internal/application/note_counter.go`: bir konu başlığı altındaki not sayısını dönen ayrı arayüz. Ayrı port olmasının sebebini dosya başlığına yaz
- [x] 3.3 `internal/application/response.go`: dışa dönen konu başlığı tipi (`id`, `parentId`, `name`) ve statü tipi. `path` alanının yanıta **girmediğini** doğrulayan test yaz — iç yapı istemciye sızmamalı
- [x] 3.4 `internal/application/errors.go`: hata kurucuları — `topic.not_found`, `topic.name_taken`, `topic.name_invalid`, `topic.depth_exceeded`, `topic.cycle`, `topic.not_empty`, `topic.parent_not_found`. Her birinin `apperr` üzerinden doğru HTTP durumuna eşlendiğini doğrulayan test yaz
- [x] 3.5 `go test ./modules/notes/internal/application` geçtiğini doğrula

## 4. Durum değiştiren use case'ler

- [x] 4.1 `command/create_topic_handler.go`: ad doğrula → üst başlık varsa sahipliğini ve varlığını kontrol et → derinlik kontrolü → `path` hesapla → yaz. Kök ve alt başlık oluşturma için test yaz
- [x] 4.2 `create_topic_handler.go`: var olmayan ve başka hesaba ait üst başlık isteğinin reddedildiğini doğrulayan test yaz
- [x] 4.3 `create_topic_handler.go`: veritabanının döndürdüğü çift kayıt hatasının `topic.name_taken` olarak kullanıcıya döndüğünü doğrulayan test yaz
- [x] 4.4 `command/rename_topic_handler.go`: ad doğrula → sahiplikle birlikte güncelle. Adın değiştiğini, üst başlığın ve alt başlıklarının değişmediğini doğrulayan test yaz
- [x] 4.5 `rename_topic_handler.go`: aynı üst altındaki başka bir konu başlığının adına çevirmenin `topic.name_taken` ile reddedildiğini doğrulayan test yaz
- [x] 4.6 `command/move_topic_handler.go`: taşınanı ve alt ağacını oku → döngü kontrolü → derinlik kontrolü → tek komutla taşı. Tek seviye taşıma, çok seviyeli alt ağaç taşıma ve köke taşıma için test yaz
- [x] 4.7 `move_topic_handler.go`: kendi altına ve kendi torununun altına taşımanın reddedildiğini, **hiçbir kaydın yer değiştirmediğini** doğrulayan test yaz
- [x] 4.8 `move_topic_handler.go`: alt ağacı derinlik sınırını aşıracak taşımanın reddedildiğini doğrulayan test yaz
- [x] 4.9 `command/delete_topic_handler.go`: doğrudan çocuk sayısı ve not sayısı sıfırsa sil, değilse `topic.not_empty`. Alt başlığı olan, notu olan ve boş konu başlığı için üç test yaz
- [x] 4.10 `go test ./modules/notes/internal/application/command` geçtiğini doğrula

## 5. Yalnız okuyan use case'ler

- [x] 5.1 `query/list_topics_handler.go`: oturum sahibinin bütün konu başlıklarını düz liste olarak döner. Hiç konu başlığı yokken boş liste döndüğünü ve hata vermediğini doğrulayan test yaz
- [x] 5.2 `list_topics_handler.go`: iki hesabın konu başlıklarını varken yanıtın yalnız kendi konu başlıklarını içerdiğini doğrulayan test yaz
- [x] 5.3 `query/get_subtree_handler.go`: seçilen konu başlığını **ve** bütün torunlarını döner. Üç seviyeli ağaçta kökün alt ağacı, ara konu başlığının alt ağacı ve uç konu başlığının alt ağacı için test yaz
- [x] 5.4 `get_subtree_handler.go`: kardeş dalların sonuca girmediğini ve başka hesabın konu başlığını sorulduğunda `topic.not_found` döndüğünü doğrulayan test yaz
- [x] 5.5 `query/list_reading_statuses_handler.go`: dört statüyü sabit sırayla döner. Sıranın ve değerlerin beklendiği gibi olduğunu doğrulayan test yaz
- [x] 5.6 `go test ./modules/notes/internal/application/query` geçtiğini doğrula

## 6. Infrastructure

- [x] 6.1 `internal/infrastructure/topic_repository.go`: MongoDB uyarlaması. `topics` koleksiyonu, dokümanda `_id`, `userId`, `parentId`, `name`, `path`
- [x] 6.2 Index'leri tanımla: `userId + parentId`, `userId + path`, ve `userId + parentId + name` **tekil** index `locale: "tr"`, `strength: 2` collation ile. `module.go` üzerinden `EnsureIndexes`'e verildiğini doğrula
- [x] 6.3 Collation testleri (testcontainers): `Mimari` varken `MİMARİ` eklemenin reddedildiğini, `Islak` varken `ISLAK`'ın reddedildiğini, `Mimari` varken `Mîmarî`'nin **kabul edildiğini** doğrula — şapkalı harf ayrı kelime
- [x] 6.4 Farklı üst başlıklar altında aynı adın kabul edildiğini ve farklı kullanıcıların aynı adı kullanabildiğini doğrulayan test yaz
- [x] 6.5 `topic_repository.go`: taşıma — tek `updateMany` ve aggregation pipeline. Taşınan konu başlığının `parentId` ve `path`'i ile alt ağacın `path`'leri aynı komutta güncellenir. Pipeline'ı adım adım yorumla
- [x] 6.6 Taşıma testleri (testcontainers): tek seviye, çok seviyeli alt ağaç, köke taşıma. Her torunun `path`'inin doğru ön eki taşıdığını ve taşınandan sonraki kısmın korunduğunu doğrula
- [x] 6.7 Alt ağaç sorgusunun `$or: [{_id: id}, {path: id}]` ile seçilen konu başlığını de döndürdüğünü doğrulayan test yaz
- [x] 6.8 `internal/infrastructure/note_counter.go`: `notes` koleksiyonunda `userId + topicId` sayar. **Koleksiyon yokken `0` döndüğünü** ve elle yazılmış bir not dokümanıyla silmenin reddedildiğini doğrulayan test yaz
- [x] 6.9 Her deponun kullanıcı kimliği olmadan çalışmadığını doğrula: başka hesabın kimliğiyle yapılan okuma, güncelleme ve silme isteklerinin boş döndüğünü gösteren test yaz
- [x] 6.10 `go test ./modules/notes/internal/infrastructure` geçtiğini doğrula

## 7. API katmanı ve bağlama

- [x] 7.1 `internal/api/server.go`: rota tablosu — yedi uç, her biri doğrudan `httpserver.Serve` ile. Kabuk YAZILMAZ: kimliği handler'ın kendisi `authctx`'ten okuyor (identity'deki kalıp), dolayısıyla `Serve` sarmaya gerek yok
- [x] 7.2 `module.go`: modülün composition root'u — `Options`, `Module{Indexes}`, `New`. `main.go`'nun `internal/`'ı import etmediğini doğrula
- [x] 7.3 `cmd/server/main.go`: `notes` modülünü bağla ve index'lerini `EnsureIndexes`'e ekle. Açılış log'unda index sayısının arttığını doğrula
- [x] 7.4 `/api/v1/topics` önekinin koruma tablosu tarafından gerçekten korunduğunu doğrulayan test yaz — oturumsuz istek `auth.no_session` almalı. Varsayma, test et
- [x] 7.5 API testleri: her ucun doğru durum kodunu döndürdüğünü ve hata kodlarının gövdede okunabilir olduğunu doğrula
- [x] 7.6 ATLANDI — projede `openapi.yaml` yok; uç sözleşmesi spec dosyasında yaşıyor
- [x] 7.7 `go test ./modules/notes/... ./cmd/server` ve `go vet ./...` geçtiğini doğrula

## 8. Eski spec temizliği

- [x] 8.1 `openspec/specs/topic-tree/spec.md` eski dosyasını sil — ilk sürümün davranışını anlatıyor, terimleri sözlükle çelişiyor (proposal → Capabilities). Silmeden önce içeriğini okuyup bu change'in spec'inde karşılığı olmayan bir davranış kalmadığını doğrula
- [x] 8.2 `docs/01-project-design/02-yetenekler/02-yetenekler.md`: "Yedi yetenek var" sayısını düzelt — `platform/configuration` ve `platform/service-lifecycle` listede yok. `openspec list --specs` çıktısıyla belgenin aynı sayıyı söylediğini doğrula

## 9. İstemci veri katmanı

- [x] 9.1 `src/api/topics.js`: yedi uç için istek fonksiyonları. Hepsi `api/client.js` üzerinden geçer; doğrudan `fetch` kullanılmadığını `security.test.js` taramasıyla doğrula
- [x] 9.2 `src/topics/tree.js`: düz listeyi ağaca çeviren saf fonksiyon. Boş liste, tek kök, çok seviyeli ağaç ve sıralamanın ada göre olduğunu doğrulayan test yaz
- [x] 9.3 `tree.js`: üst başlığı listede bulunmayan kaydın sessizce kaybolmadığını — ya köke alındığını ya da hata verdiğini — doğrulayan test yaz. Davranışı seç ve yorumda gerekçelendir
- [x] 9.4 `npx vitest run` geçtiğini doğrula

## 10. İstemcide ağaç görünümü

- [x] 10.1 `src/topics/TopicTree.jsx`: iç içe ağaç. Alt başlığı olan konu başlığı açılıp kapanabilir; alt başlığı olmayanda açma oku görünmez
- [x] 10.2 Her konu başlığının altında dört okuma statüsünün göründüğünü doğrulayan test yaz. Statüler `/api/v1/reading-statuses` yanıtından gelir, istemcide sabit yazılmaz
- [x] 10.3 Hiç konu başlığını olmayan kullanıcıya boş durum gösterildiğini ve konu başlığı eklemeye yönlendirildiğini doğrulayan test yaz
- [x] 10.4 `Desk.jsx` içine ağacı yerleştir; mevcut tasarım dilini koru. Oturumsuz ziyaretçinin ağacı hiç görmediğini doğrula
- [x] 10.5 `npx vitest run` ve `npm run build` geçtiğini doğrula

## 11. İstemcide konu başlığı işlemleri

- [x] 11.1 `src/topics/AddTopicDialog.jsx`: yalnız ad ve üst başlık sorar, üst başlık seçenekleri arasında kök var, pencerede not alanı **yok**. Not alanının bulunmadığını doğrulayan test yaz
- [x] 11.2 Eklenen konu başlığının sayfa yeniden yüklenmeden ağaçta doğru yerde göründüğünü doğrulayan test yaz
- [x] 11.3 Sunucunun `topic.name_taken` reddinin pencerede okunabilir biçimde gösterildiğini ve pencerenin kapanmadığını doğrulayan test yaz
- [x] 11.4 Yeniden adlandırma: yerinde düzenleme ya da küçük bir pencere. Ad değişikliğinin ağaçta göründüğünü doğrulayan test yaz
- [x] 11.5 Taşıma: menüden "Taşı" → üst başlık seçme penceresi. Taşınan konu başlığının alt ağacıyla birlikte yeni yerde göründüğünü doğrulayan test yaz
- [x] 11.6 Taşıma penceresinde konu başlığının kendisi ve torunları hedef olarak **seçilemez** olduğunu doğrulayan test yaz — sunucu da reddediyor, ama kullanıcıya baştan gösterilmemesi gerekiyor
- [x] 11.7 Silme: onay istenir, vazgeçilince silinmez. `topic.not_empty` reddinin "önce içini boşalt" olarak gösterildiğini doğrulayan test yaz
- [x] 11.8 Derinlik sınırı reddinin kullanıcıya ne yapması gerektiğini söyleyecek biçimde gösterildiğini doğrulayan test yaz
- [x] 11.9 `npx vitest run`, `npm run build` ve `security.test.js` taramasının geçtiğini doğrula

## 12. Uçtan uca doğrulama

- [x] 12.1 `docker compose up` ile ayağa kaldır; `/health/ready` 200 döndüğünü ve açılış log'unda `topics` index'lerinin kurulduğunu doğrula
- [x] 12.2 Tarayıcıda üç seviyeli bir ağaç kur (Yazılım / Mimari / DDD); her seviyenin doğru yerde göründüğünü doğrula
- [x] 12.3 Tarayıcıda "Mimari"yi "Go"nun altına taşı; "DDD"nin onunla birlikte taşındığını ve eski yerde görünmediğini doğrula
- [x] 12.4 Taşımadan sonra "Go" için alt ağaç sorgusunun taşınan dalın tamamını döndürdüğünü `curl` ile doğrula
- [x] 12.5 Tarayıcıda dolu bir konu başlığını silmeyi dene; reddedildiğini ve uyarının okunabilir olduğunu doğrula. Sonra içini boşaltıp sil
- [x] 12.6 Aynı üst altında aynı adı ikinci kez girmeyi dene (bir kez aynı yazımla, bir kez büyük harfle); ikisinin de reddedildiğini doğrula
- [x] 12.7 İki ayrı hesapla giriş yapıp birinin diğerinin konu başlıklarını hiç görmediğini doğrula
- [x] 12.8 Oturumsuz `curl` ile `/api/v1/topics` çağır; `auth.no_session` döndüğünü doğrula
- [x] 12.9 Yanıt gövdelerinde `path` alanının hiç görünmediğini doğrula — iç yapı istemciye sızmıyor
- [x] 12.10 Sayfayı yenile: ağacın açık hâlinin kaybolmadığını ya da kaybolmasının bilinçli bir karar olduğunu yaz

## 13. Ekleme akışı ve okunabilirlik

Bu grup, 12. gruptaki tarayıcı doğrulamasından çıkan geri bildirimdir
(design → karar 11, 12, 13).

- [x] 13.1 `ParentPicker`'ı ağaç biçimine çevir: `topicOptions` yerine
      `buildTree` + `flattenVisible` kullan, girintiyi derinlikten üret, yolu
      ayraçla yazmayı bırak
- [x] 13.2 `ParentPicker` testleri: iç içe girinti çizildiğini, satırda yol
      ayracı kalmadığını, `exclude` verilen konu başlığının ve torunlarının listede
      olmadığını doğrula
- [x] 13.3 `AddTopicDialog`'a bağlam ayrımı ekle: üst başlık verildiyse
      seçici çizilmez, "<yol> altına eklenecek" yazılır; verilmediyse ağaç
      seçici çizilir ve kök seçilebilir
- [x] 13.4 `AddTopicDialog` testleri: satırdan açıldığında seçicinin
      bulunmadığını ve hedef yolun yazılı göründüğünü, üstten açıldığında
      seçicinin çizildiğini doğrula
- [x] 13.5 Satır ekleme düğmesini iki seçenekli menüye çevir: "Konu başlığı Ekle" ve
      "Not Ekle"; "Konu başlığı Ekle" o satırı üst başlık olarak geçirir
- [x] 13.6 "Not Ekle" için kapalı durum penceresi: notun sonraki fazda geldiği
      yazılır, hiçbir istek gönderilmez
- [x] 13.7 `Desk.jsx` içindeki üst düğmenin "Not Ekle" dalını aynı kapalı
      duruma bağla; ölü `api.createNote` çağrısını ve ona bağlı pencereyi
      kaldır
- [x] 13.8 Testler: her iki giriş noktasının iki seçenek sunduğunu, satırdan
      gelen eklemenin o konu başlığını üst aldığını, "Not Ekle"nin ağ isteği
      göndermediğini doğrula
- [x] 13.9 Satır biçimini düzelt: ad gövde metni boyutunda, düğmeler akıştan
      çıkıp sağ kenarda üstte, görünürlük `group-hover` + `focus-within` +
      seçili satır + `@media (hover: none)`, girinti 12px → 10px
- [x] 13.10 Testler: düğmelerin her durumda DOM'da ve erişilebilir ad ile
      bulunabildiğini, girintinin yeni ölçüye göre arttığını doğrula
- [x] 13.11 Kaldırılan `topicOptions` ve artık çağrılmayan yardımcıları
      `tree.js` ile testlerinden temizle; ölü kod bırakma
- [x] 13.12 `npx vitest run` ve `npm run build` geçsin; `security.test.js`
      taraması temiz kalsın
- [x] 13.13 Tarayıcıda doğrula: konu başlığı adları okunabilir boyutta, düğmeler
      imleç satıra gelince ve seçili satırda görünüyor, derin bir konu başlığının adı
      kesilmiyor
- [x] 13.14 Tarayıcıda doğrula: satırdaki ekleme düğmesinden "Konu başlığı Ekle" →
      pencere üst başlık sormuyor, hedef yol yazılı, kaydedilen konu başlığı doğru
      yerde görünüyor
- [x] 13.15 Tarayıcıda doğrula: üstteki düğmeden "Konu başlığı Ekle" → ağaç
      seçicisinden bir konu başlığı seçilebiliyor, kök de seçilebiliyor
- [x] 13.16 Tarayıcıda doğrula: "Not Ekle" seçilince açıklama çıkıyor, ağ
      sekmesinde hiçbir istek görünmüyor
- [x] 13.17 Tarayıcıda doğrula: "Taşı" penceresindeki seçici ağaç biçiminde ve
      taşınan konu başlığının dalı listede yok

## 14. Silme penceresi

Tarayıcının onay kutusu ve ağacın altındaki çıplak hata yazısı yerine tek bir
uygulama içi pencere (design → karar 14).

- [x] 14.1 Sunucudaki `topic.not_empty` mesajını düzelt: önce neden, sonra ne
      yapılacağı, düzgün cümlelerle
- [x] 14.2 `DeleteTopicDialog` yaz: konu başlığı adı, geri alınamazlık uyarısı,
      Vazgeç / Sil
- [x] 14.3 Sunucunun reddini aynı pencerede göster; pencere kapanmasın, silme
      düğmesi kalksın, yerine Kapat gelsin
- [x] 14.4 `TopicsPanel`'den `window.confirm` ve ağacın altındaki hata
      satırını kaldır
- [x] 14.5 Testler: onay penceresinin açıldığı, vazgeçince istek gitmediği,
      onaylayınca DELETE gittiği, reddin pencerede kaldığı ve silme düğmesinin
      kalktığı
- [x] 14.6 `npx vitest run`, `npm run build` ve Go testleri geçsin
- [x] 14.7 Tarayıcıda doğrula: boş konu başlığı silinince pencere kapanıyor; dolu
      konu başlığında uyarı okunabilir ve pencere açık kalıyor

## 15. Terim değişikliği: dizin → konu başlığı, `Heading` → `Topic`

- [x] 15.1 ADR-0031 yaz: terimin gerekçesi, eski adların eşlemesi, hangi
      kararların DEĞİŞMEDİĞİ; ADR indeksine satır ekle
- [x] 15.2 Sözlükte terimi değiştir; "başlık konu ağacına, ad nota aittir"
      ayırıcı kuralını yaz
- [x] 15.3 Arka uçta dosya ve tip adlarını değiştir: `topic.go`,
      `topic_repository.go`, `*_topic_handler.go`, `Topic`, `TopicIndexes`
- [x] 15.4 Uçları `/api/v1/topics`, hata kodlarını `topic.*`, Mongo
      koleksiyonunu `topics` yap
- [x] 15.5 Kullanıcıya dönen mesajları tek üsluba getir: cümle büyük harfle
      başlar, noktayla biter, ne yapılacağını söyler
- [x] 15.6 İstemcide dosya ve bileşen adlarını değiştir: `api/topics.js`,
      `topics/`, `TopicTree`, `TopicsPanel`, `AddTopicDialog`,
      `RenameTopicDialog`, `MoveTopicDialog`, `DeleteTopicDialog`
- [x] 15.7 Arayüz metinlerini değiştir: "Konu Başlığı Ekle", "Başlık adı",
      "En üst (kök başlık)", "Başlık / Not ekle"
- [x] 15.8 Change'i ve spec yeteneğini yeniden adlandır: `03-topic-tree`,
      `specs/topic-tree`
- [x] 15.9 Mongo'daki `headings` koleksiyonunu `topics` olarak yeniden
      adlandır; kayıt sayısının korunduğunu doğrula
- [x] 15.10 Geliştirme aşaması kayıtlarında ve kalan belgelerde terimi
      güncelle; eski ADR'lere DOKUNMA
- [x] 15.11 `gofmt`, `go vet`, Go testleri, `npx vitest run` ve `npm run build`
      geçsin

## 16. Ada tıklayınca açılıp kapanma

- [x] 16.1 Ad düğmesine tıklamayı hem seçme hem açma/kapatma yap
- [x] 16.2 Okun yalnız açıp kapattığını, seçimi değiştirmediğini koru
- [x] 16.3 Testler: kapalı ada tıklayınca açıldığı ve seçildiği, açık ada
      tıklayınca kapandığı, oka tıklayınca seçimin değişmediği

## 17. Notlar düğümü

- [x] 17.1 `tree.js`: her başlığın çocuk listesinin başına sanal `Notlar`
      düğümü ekle; `pickerRows` onu DIŞARIDA bıraksın
- [x] 17.2 `TopicTree`: Notlar satırını konu başlıklarından ayrı çiz — soluk
      renk, ayrı ikon, `⋯` ve `+` düğmesi yok
- [x] 17.3 Notlar satırına (i) bilgi ipucu ekle: "Bu başlığa ait notlar"
- [x] 17.4 Dört statüyü Notlar düğümünün altına taşı; "yalnız seçili başlıkta
      göster" özel durumunu kaldır
- [x] 17.5 Testler: Notlar'ın alt başlıklardan önce geldiği, statülerin onun
      altında olduğu, seçimden bağımsız göründüğü, işlem düğmesi olmadığı,
      üst başlık seçicisinde çıkmadığı

## 18. Kenar çubuğu genişliği

- [x] 18.1 Kenara sürükleme tutamağı ekle; alt ve üst sınır koy
- [x] 18.2 Genişliği `localStorage`'a yaz ve açılışta oku; bozuk değeri
      yok say
- [x] 18.3 Testler: sürükleyince genişlediği, sınırların dışına çıkmadığı,
      kaydedilen genişliğin okunduğu
- [x] 18.4 Güvenlik taramasındaki depo kuralını ADR-0027 kural 30 ile hizala:
      jeton yasağı kalsın, izinli dosya tek tek yazılsın ve ne sakladığı
      ayrı bir testle sınırlansın

## 19. Turkuaz tema

- [x] 19.1 `accent` rengini turkuaza çevir; kontrastı koru
- [x] 19.2 Tarayıcıda gözden geçir: düğmeler, seçili satır, bağlantılar,
      hata kutusu

## 20. Yeni işlerin uçtan uca doğrulaması

- [x] 20.1 Tarayıcıda: başlık adına tıklayınca açılıyor, tekrar tıklayınca
      kapanıyor; ok seçimi değiştirmiyor
- [x] 20.2 Tarayıcıda: her başlığın altında Notlar düğümü var, en üstte, dört
      statü onun altında
- [x] 20.3 Tarayıcıda: Notlar düğümünde işlem menüsü yok, (i) ipucu okunuyor
- [x] 20.4 Tarayıcıda: kenar çubuğu sürüklenip genişliyor ve yenilemeden
      sonra aynı kalıyor
- [x] 20.5 Tarayıcıda: terim her yerde "konu başlığı"; hiçbir ekranda "dizin"
      kelimesi kalmamış
- [x] 20.6 `RegisterPage` testlerindeki 5 sn zaman aşımı makine yük altındayken
      taşıyor (bu değişiklikle ilgisi yok, tek başına ve boştaki makinede
      geçiyor); eşiği yükselt ya da yazma adımını hızlandır

## Workflow follow-up

- `03-topic-tree` tamamlanınca delta spec'i ana spec'lere senkronla ve change'i arşivle.
- Arşivden sonra `openspec list --specs` çıktısında `topic-tree`'nin yeni gereksinim sayısıyla göründüğünü doğrula.
- `docs/03-development-stages/03-konu başlığı-agaci/` altına aşama kaydını yaz.
