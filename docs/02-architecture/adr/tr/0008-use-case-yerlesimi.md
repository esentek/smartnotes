# ADR-0008 — Use case yerleşimi: command ve query

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0002](0002-mimari-yaklasim.md), [ADR-0007](0007-inbound-port-ve-serve.md), [ADR-0022](0022-api-sozlesmesi.md)

## Bağlam

İlk sürümde bütün use case'ler tek `app.Services` struct'ının metotlarıydı:
yedi depo alanı, otuz metot, 700 satır. Bir use case'i test etmek için bütün
struct'ı kurmak gerekiyordu.

Daha somut bir örnek, aynı dosyadaki tek fonksiyon:

```go
UpdateNote(userID, noteID string,
           title, sourceURL, body *string,   // içerik
           headingID *string,                // taşıma
           status *ReadingStatus,             // statü
           confirmSpanDelete bool)            // onay
```

Sekiz parametre, beşi pointer, biri bayrak. İçinde beş ayrı iş kuralı var: ad
değiştirmek doğrulama istemiyor, taşımak hedef dizinin sahipliğini kontrol
ediyor, statü enum doğruluyor, gövde düzenlemek açıklama hizalaması ve onay
akışı tetikliyor.

## Karar

**Bir dosya = bir use case.** `service.go` yazılmaz.

**İki klasör: `command/` ve `query/`.**

```
application/
  command/        DURUM DEĞİŞTİRENLER
    create_heading_handler.go
    rename_heading_handler.go
    move_heading_handler.go
    delete_heading_handler.go
    create_note_handler.go
    update_note_content_handler.go
    move_note_handler.go
    change_note_status_handler.go
    delete_note_handler.go
    add_annotation_handler.go
    add_turn_handler.go
    replace_turn_handler.go
    delete_turn_handler.go
    delete_annotation_handler.go
    add_tag_handler.go
    remove_tag_handler.go
    share_note_handler.go
    unshare_note_handler.go
    set_recipient_status_handler.go
  query/          YALNIZ OKUYANLAR
    get_tree_handler.go
    get_note_handler.go
    list_annotations_handler.go
    list_heading_tags_handler.go
    get_tag_results_handler.go
    list_shares_handler.go
    list_shared_with_me_handler.go
```

**Ayrım ölçütü tek ve mekanik:** handler veritabanına **yazıyorsa** `command/`,
yalnız **okuyorsa** `query/`. Tartışma payı yok.

**Adlandırma zorunlu:**

| Ne | Kalıp | Örnek |
|---|---|---|
Dosya | `<use_case>_handler.go` | `change_note_status_handler.go` |
Struct | `<UseCase>Handler` | `ChangeNoteStatusHandler` |
Yapıcı | `New<UseCase>Handler` | `NewChangeNoteStatusHandler` |
İstek tipi | `<UseCase>Request` | `ChangeNoteStatusRequest` |

**Yanıt tipleri paylaşılır.** Aynı varlığı dönen command ve query aynı yanıt
tipini kullanır ve o tip `application/response.go` içinde durur:

```go
// application/response.go
type NoteResponse struct { ... }
type TreeResponse struct { ... }
type Empty struct{}
```

Sebep: `create_note` ile `get_note` aynı şekli döner. İki ayrı tip yazılsa
ayrışırlar ve istemci iki şekli ayrı ayrı çözmek zorunda kalır.

**Çok işli handler bölünür.** Yukarıdaki `UpdateNote` üçe ayrılıyor:

| Handler | Uç | İş kuralı |
|---|---|---|
`UpdateNoteContentHandler` | `PATCH /notes/:id` | gövde değişirse açıklama hizalaması + onay |
`MoveNoteHandler` | `PUT /notes/:id/heading` | hedef dizin sahipliği; statü korunur |
`ChangeNoteStatusHandler` | `PUT /notes/:id/status` | dört değerden biri olmalı |

**Bayrak parametresi yazılmaz.** `confirmSpanDelete bool` gibi davranışı
dallandıran boolean, handler imzasına girmez. Onay bir istek alanıdır ve
handler'ın tek işini değiştirmez, yalnızca reddedip reddetmeyeceğini belirler.

## Neden diğerleri değil

### Tek `service.go`

İlk sürümün yaptığı. Az dosya, kolay bulunur.

Elenme sebebi SOLID'in tek sorumluluk ilkesi (S) ve test maliyeti. Bir use
case'i test etmek için yedi depoyu sahtelemek gerekiyordu; biri değişince otuz
testin hepsi etkileniyordu.

### Varlık başına tek dosya (`note_handlers.go`)

Orta yol: `note` ile ilgili bütün handler'lar bir dosyada.

Elenme sebebi: `note` dosyası dokuz handler taşıyacak ve 600 satırı aşacak. İlk
sürümün hatasının küçük ölçekte tekrarı.

### Yetenek başına klasör (`heading/`, `note/`, `annotation/`)

Dosyaları alan terimine göre gruplamak. DDD01 projesi böyle yapıyor
(`application/shipment/`).

Elenme sebebi: command/query ayrımı kaybolur. Bu ayrım bu projede bir bilgi
taşıyor — bir dosyanın `query/` içinde olması "bu kod hiçbir şey yazmıyor"
demek ve okurken doğrudan güven veriyor. Yetenek grubu zaten dosya adında var
(`create_heading_...`, `move_note_...`).

### Tam CQRS

Ayrı okuma modeli, ayrı veritabanı ya da en azından ayrı okuma şeması.

Elenme sebebi: çözdüğü problem (okuma ve yazma yüklerinin ayrı ölçeklenmesi)
burada yok. Ayrım bu projede yalnızca **klasör düzeyinde** — aynı veritabanı,
aynı doküman, aynı depo arayüzü ([ADR-0002](0002-mimari-yaklasim.md)).

### Mediator (MediatR benzeri)

`bus.Send(CreateNoteCommand{...})` ile handler'ı çalışma anında bulmak.

Elenme sebebi: Go'da metot tip parametresi alamıyor, dolayısıyla tip güvenli bir
mediator yazmak `any` taşımak ve tip dönüştürmek demek. Ayrıca hangi çağrının
hangi handler'a gittiği kodda görünmez oluyor. Doğrudan çağrı daha az kod ve daha
okunabilir.

## Sonuçlar

**İyi yönü**

- Bir handler'ın bağımlılığı yapıcısında görünüyor; testinde yalnız onu
  sahtelemek gerekiyor.
- Dosya adı ne yaptığını söylüyor; ağacı okumak uç listesini okumak gibi.
- `query/` klasöründeki bir dosyanın hiçbir şey yazmadığı yerleşiminden belli.
- Her handler tek iş yaptığı için `if x != nil` yığını yok.

**Bedeli**

- Yirmi altı dosya. İlk sürümdeki iki dosyanın yerine.
- Uç sayısı artıyor: `PATCH /notes/:id`'nin beş işi yerine üç ayrı uç. Mevcut
  React istemcisinin çağrı noktaları güncellenecek
  ([ADR-0022](0022-api-sozlesmesi.md)).
- Benzer handler'lar arasında küçük tekrar oluyor: her biri kendi sahiplik
  kontrolünü yapıyor. Ortak yardımcıya çıkarılabilir ama o zaman handler'lar
  arası bağ doğuyor; tekrar bilinçli olarak kabul ediliyor.

**Koda bırakılan**

- Sahiplik kontrolünün ortak bir yardımcıya mı çıkacağı, yoksa her handler'ın
  kendi deposundan mı okuyacağı. İkincisi tekrar, birincisi bağ. Kod yazılırken
  karara bağlanacak ([ADR-0012](0012-kayit-sahipligi.md)).
