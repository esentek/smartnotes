# Tasks

## 1. Domain

- [x] 1.1 `domain/note.go`: `Note` tipi — `ID`, `UserID`, `TopicID`, `Title`,
      `SourceURL`, `Body`, `Status`, `UpdatedAt`
- [x] 1.2 `ValidateTitle`: kırpma, boş reddi, 200 karakter sınırı; sayım
      `utf8.RuneCountInString` ile
- [x] 1.3 `ValidateBody`: boş kabul, 100.000 karakter sınırı, karakter sayımı
- [x] 1.4 `ValidateSourceURL`: boş kabul; yalnız `http://` ve `https://`
      önekleri; dizge üzerinden, `net/url` KULLANMADAN (ADR-0020 yasağı)
- [x] 1.5 Domain testleri: Türkçe harflerin sınırı daraltmadığı, sınır
      değerlerinin (200 / 201, 100.000 / 100.001) doğru davrandığı,
      `javascript:` ve `data:` adreslerinin reddedildiği

## 2. Application port'ları ve yanıt tipleri

- [x] 2.1 `application/note_repository.go`: port arayüzü — her metot
      `userID` alır (ADR-0012)
- [x] 2.2 `application/response.go`'ya `NoteResponse` ve `NoteCountResponse`
      ekle; `UserID` yanıta GİRMEZ
- [x] 2.3 `application/errors.go`'ya not hataları: `note.not_found`,
      `note.title_invalid`, `note.body_too_long`, `note.source_url_invalid`,
      `note.status_invalid`, `note.topic_required`
- [x] 2.4 Mesajları konu başlığı mesajlarıyla aynı üslupta yaz: büyük harfle
      başlar, noktayla biter, ne yapılacağını söyler

## 3. Command handler'ları

- [x] 3.1 `create_note_handler.go`: başlık zorunlu, başlık sahipliği
      doğrulanır, yeni not Okunacaklar statüsüyle ve boş gövdeyle açılır
- [x] 3.2 `rename_note_handler.go`
- [x] 3.3 `update_body_handler.go`
- [x] 3.4 `set_status_handler.go`: dört değerden biri değilse reddeder
- [x] 3.5 `move_note_handler.go`: hedef başlık sahipliği doğrulanır, statü
      DEĞİŞMEZ
- [x] 3.6 `delete_note_handler.go`
- [x] 3.7 Command testleri: sahipliğin her handler'da kontrol edildiği,
      başka hesabın notunun `not_found` döndüğü, taşımanın statüyü koruduğu

## 4. Query handler'ları

- [x] 4.1 `list_notes_handler.go`: başlık + statü; en son güncellenen önce;
      yalnız o başlığın doğrudan notları
- [x] 4.2 `get_note_handler.go`
- [x] 4.3 `count_notes_handler.go`: `topicId + status` kırılımı, tek istek
- [x] 4.4 Query testleri: alt başlığın notlarının karışmadığı, boş listenin
      boş döndüğü, sayıların doğru gruplandığı

## 5. Mongo deposu

- [x] 5.1 `infrastructure/note_repository.go`: CRUD ve liste
- [x] 5.2 Sayı sorgusu: `userId` filtresi + `topicId, status` gruplaması
- [x] 5.3 `updatedAt` yalnız içerik değişince güncellensin — okuma sırayı
      bozmaz
- [x] 5.4 Index'ler: `userId + topicId + status + updatedAt` (son alan
      azalan), `userId + topicId`
- [x] 5.5 `module.go`'da index setine ekle; açılışta kurulduğunu doğrula
- [x] 5.6 Gerçek Mongo'ya karşı testler: sıralama, sayfa sahipliği, sayı
      gruplaması, index'lerin kurulduğu

## 6. Dolu başlık silme kuralı gerçek veriyle

- [x] 6.1 `note_counter` adaptörünün gerçek `notes` koleksiyonunu saydığını
      doğrula — bugüne kadar hep `0` dönen bir koleksiyona bakıyordu
- [x] 6.2 Test: notu olan başlık silinemiyor, not silinince silinebiliyor
- [x] 6.3 Test: bir başlığın altında aynı anda not ve alt başlık bulunabiliyor

## 7. Uçlar

- [x] 7.1 `api/server.go`'ya yedi uç ekle:
      `POST /notes`, `GET /notes/:id`, `PATCH /notes/:id/title`,
      `PATCH /notes/:id/body`, `PATCH /notes/:id/status`,
      `PATCH /notes/:id/topic`, `DELETE /notes/:id`
- [x] 7.2 Liste ve sayı uçları: `GET /topics/:id/notes?status=...`,
      `GET /notes/counts`
- [x] 7.3 `cmd/server/main.go` koruma tablosunda `/api/v1/notes` önekinin
      kapsandığını doğrula — yoksa uç sessizce korumasız kalır
- [x] 7.4 API testleri: durum kodları (201 / 200 / 204), oturumsuz istekte
      `auth.no_session`, yanıt gövdesinde `userId` bulunmadığı

## 8. İstemci — veri katmanı

- [x] 8.1 `src/api/notes.js`'i gerçek uçlara göre yeniden yaz; ilk sürümden
      kalan tanımları kaldır
- [x] 8.2 Sayıları ağaca dağıtan saf fonksiyon ve testi

## 9. İstemci — not ekleme

- [x] 9.1 `src/notes/AddNoteDialog.jsx`: kapalı durumun yerine gerçek form —
      ad, kaynak linki, üst başlık (bağlam yoksa ağaç seçici)
- [x] 9.2 Hiç başlık yoksa başlık eklemeye yönlendir
- [x] 9.3 Eski kapalı pencereyi `src/topics/` altından kaldır
- [x] 9.4 Testler: üç alanın sorulduğu, bağlamlı açılışta üst başlık
      sorulmadığı, sunucu reddinin pencerede kaldığı

## 10. İstemci — liste ve ağaç bağlantısı

- [x] 10.1 `TopicTree`: statü satırlarına sayı ekle ve tıklanabilir yap
- [x] 10.2 "Boş" yazısını kaldır
- [x] 10.3 `src/notes/NoteList.jsx`: orta kolonda liste, başlıkta hangi
      başlık ve statü olduğu, boş durum yönlendirmesi
- [x] 10.4 Testler: sayının göründüğü, tıklayınca listenin açıldığı, ağaçta
      not satırı belirmediği, boş durumun yönlendirdiği

## 11. İstemci — not sayfası

- [x] 11.1 `Desk.jsx` içindeki ilk sürümden kalma `NotePage`'i kaldır
- [x] 11.2 `src/notes/NotePage.jsx`: ad, kaynak linki, gövde düzenleme
- [x] 11.3 Statü değiştirme, taşıma (ağaç seçici), silme (onaylı pencere)
- [x] 11.4 Kaynak linki `target="_blank"` ve `rel="noopener noreferrer"` ile
- [x] 11.5 Gövde alanında karakter sayacı — kullanıcı sınırı kaydetmeden
      önce görsün
- [x] 11.6 Testler: gövde kaydetme, statü değişimi, taşımanın statüyü
      korudukça listeyi güncellediği, silme onayı, bağlantının `noopener`
      taşıdığı

## 12. Doğrulama

- [x] 12.1 `gofmt`, `go vet`, bütün Go testleri geçsin
- [x] 12.2 `npx vitest run`, `npm run build` ve `security.test.js` taraması
      geçsin
- [x] 12.3 Tarayıcıda: not ekle, gövdeyi doldur, statüsünü değiştir, başka
      başlığa taşı, sil
- [x] 12.4 Tarayıcıda: ağaçtaki sayıların not eklenince/silinince değiştiği
- [x] 12.5 Tarayıcıda: notu olan başlığı silmeyi dene — reddedildiğini gör
- [x] 12.6 `curl` ile: başka hesabın notunu okumaya çalış, `not_found` gelsin
- [x] 12.7 `curl` ile: `javascript:` kaynak linki gönder, reddedilsin
- [x] 12.8 Yanıt gövdelerinde `userId` alanının hiç görünmediğini doğrula

## Workflow follow-up

- `04-reading-notes` tamamlanınca delta spec'leri ana spec'lere senkronla ve
  change'i arşivle.
- Arşivden sonra `openspec list --specs` çıktısında `reading-notes`'un
  göründüğünü ve `topic-tree`'nin gereksinim sayısının arttığını doğrula.
- `docs/03-development-stages/04-not/` altına aşama kaydını yaz.
