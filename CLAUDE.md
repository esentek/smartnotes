# SmartNots

Tarayıcıda çalışan açıklamalı okuma defteri. Kullanıcı okuduğu metni kendi
defterine kopyalar, anlamadığı cümleleri seçip altına açıklama bağlar, bu
açıklamaları etiketleyip konu bazında toplar.

Tek binary, iki modül. Her hesabın defteri diğerlerinden yalıtılmıştır.

## Mimari kararlar

Bütün mimari kararlar `docs/02-architecture/adr/tr/` altındadır ve
**bağlayıcıdır**. Kod yazmadan önce ilgili ADR okunur. Bir ADR'ye aykırı kod
yazılması gerekiyorsa kod değil, ADR tartışılır.

**Yaşamış** bir ADR silinmez ve yerinde düzeltilmez; değişiklik yeni bir ADR
olarak yazılır:

- Kararın **tamamı** düşüyorsa eski ADR'nin başına `Superseded by NNNN` eklenir.
- Kararın **bir maddesi** düşüyorsa eski ADR'nin başına hangi maddenin hangi
  ADR'ye taşındığı yazılır, gövdesine dokunulmaz; yeni ADR de neyi değiştirip
  neyi yürürlükte bıraktığını açıkça yazar.

Ölçüt tek soru: **o maddeye dayanan** bir kod, commit ya da tamamlanmış change
var mı? Ölçülen şey dosyanın commit edilmiş olması değil, maddenin bir şeyi
yönetmiş olması; madde ile düzeltmesi aynı commit'te geldiyse hiçbir şeyi
yönetmemiştir. Dayandıysa yeni ADR yazılır.
Dayanmadıysa (aynı yazım turunda düzeltiliyorsa) ADR'nin kendisi yeniden yazılır
ve ayrı ADR açılmaz — yoksa kararın önüne, kararı okumadan önce okunması gereken
bir yama birikiyor. Ayrıntı:
[ADR-0001](docs/02-architecture/adr/tr/0001-adr-sablonu.md).

İndeks: [docs/02-architecture/adr/tr/README.md](docs/02-architecture/adr/tr/README.md)

## Katmanlar ve bağımlılık yönü

```
api  ->  application  ->  domain  <-  infrastructure
```

- `domain/` hiçbir şey import etmez. Üçüncü parti kütüphane yasak, `context`
  dahil altyapı kaygısı taşıyan stdlib paketi yasak.
- `application/` fiber ve mongo-driver import etmez.
- Bu kural `modules/arch_test.go` içindeki import testiyle zorlanır
  ([ADR-0005](docs/02-architecture/adr/tr/0005-katmanlar.md)).

## Modüller

İki bounded context var ([ADR-0004](docs/02-architecture/adr/tr/0004-modul-siniri.md)):

| Modül | Sorumluluğu |
|---|---|
`identity` | Hesap, şifre, oturum. Kimin kim olduğu. |
`notes` | Defter: konu ağacı, not, bölüm, açıklama, dil notu, etiket, arama, paylaşım. |

`notes` kullanıcı tablosunu okumaz. İstekten gelen `UserID`'yi parametre olarak
alır; o değeri jetondan çözen taraf `identity`'dir.

## Modül yerleşimi

Her modül aynı ağacı kullanır:

```
modules/<module>/
  module.go                              modülün composition root'u — dışa açık tek dosya
  internal/
    api/server.go                        rota tablosu + Handlers{Commands, Queries}
    application/<entity>_repository.go    outbound port arayüzleri
    application/response.go              command ve query'nin paylaştığı yanıt tipleri
    application/command/<uc>_handler.go  DURUM DEĞİŞTİRENLER — create, update, delete
    application/query/<uc>_handler.go    YALNIZ OKUYANLAR — get, list
    domain/
    infrastructure/
```

- Adlandırma zorunlu: dosya `<use_case>_handler.go`, struct `<UseCase>Handler`,
  yapıcı `New<UseCase>Handler`, istek tipi `<UseCase>Request`
  ([ADR-0008](docs/02-architecture/adr/tr/0008-use-case-yerlesimi.md)).
- Ayrım ölçütü: handler veritabanına **yazıyorsa** `command/`, yalnız
  **okuyorsa** `query/`.
- `service.go` ve `api/handler.go` yazılmaz. Tekrar eden controller kodu yok;
  her uç `pkg/httpserver.Serve[I,O]` ile bağlanır
  ([ADR-0007](docs/02-architecture/adr/tr/0007-inbound-port-ve-serve.md)).
- Outbound port dosyası `port.go` değil `<entity>_repository.go` adını alır
  ([ADR-0006](docs/02-architecture/adr/tr/0006-outbound-port-yerlesimi.md)).
- `main.go` modüle yalnız iki şey verir: veritabanı bağlantısı ve API router'ı.
  Handler'ları `module.go` kurar — `main.go` `internal/`'ı import edemez.

## Dosya başlığı kuralı

**Yalnızca Go tarafında.** Hexagonal eşlemesi arka ucun mimarisi; istemci
dosyalarında `ROL` / `KALIP` başlığı yazılmaz. ADR-0023 zaten Go'dan
bahsediyor (`package` satırı, Go yolları) — istemciye alışkanlıkla
taşınmıştı, 2026-12-09'da geri alındı.

İstemci dosyalarının başında yalnız **ne işe yaradığını** söyleyen düz bir
yorum durur, rol etiketi değil.

Go tarafında her kod dosyasının başında, `package` satırından önce:

```go
// ROL:     DRIVEN ADAPTER
//          application/note_repository.go'daki NoteRepository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package mongodb
```

`ROL` şunlardan biri: `DRIVING ADAPTER` · `INBOUND PORT` · `OUTBOUND PORT` ·
`DRIVEN ADAPTER` · `DOMAIN` · `COMPOSITION`.
`KALIP` uygulanan GoF kalıbı ya da `-`.

**Başlıktan sonra boş satır zorunlu.** Boş satır olmazsa başlık paket
dokümantasyonu sayılıyor ve `gofmt` girintili satırları kod bloğuna çeviriyor.
Boş satırla ayrıldığında `gofmt` dokunmuyor ve başlık `go doc` çıktısına
girmiyor — doğrusu da bu, çünkü bu bir dosya notu, paket dokümantasyonu değil.

Klasör ve dosya **adları** "port" / "adapter" kelimelerini içermez. Hexagonal
eşlemesi yalnızca yorum satırlarında yaşar
([ADR-0023](docs/02-architecture/adr/tr/0023-dosya-basligi-kurali.md)).

## Dil

| Ne | Dil |
|---|---|
| Paket, tip, fonksiyon, değişken, koleksiyon ve alan adları | İngilizce |
| Kod içindeki yorum satırları, `ROL` / `KALIP` başlıkları | Türkçe |
| ADR ve `docs/01-project-design/` belgeleri | Türkçe |
| Log ve kullanıcıya dönen hata mesajları | Türkçe |

İş teriminin İngilizce karşılığı kodda tek başına seçilmez; önce
[docs/01-project-design/03-sozluk/](docs/01-project-design/03-sozluk/03-sozluk.md)
içine yazılır. Ayrıntı:
[ADR-0024](docs/02-architecture/adr/tr/0024-kod-ve-belge-dili.md).

Bu proje için özellikle kritik: Türkçede **üç ayrı şeye "başlık"** deniyor
(ağaçtaki düğüm, notun adı, web sayfasının adı). Kodda üçü ayrı terimdir.
Sözlüğe bakmadan bu kelimeler kullanılmaz.

**Kullanıcının yazdığı metne `strings.ToLower` uygulanmaz.** Türkçede
`I/ı` ve `İ/i` ayrı çiftler; Go'nun Unicode varsayılanı bunu bilmiyor ve
sessizce yanlış cevap veriyor. Harf büyüklüğünü yok sayan karşılaştırma
veritabanına yaptırılır (`collation {locale: "tr", strength: 2}`).
`strings.EqualFold` yalnız bir tarafı ASCII sabit olan karşılaştırmada
kullanılır. Ayrıntı:
[ADR-0034](docs/02-architecture/adr/tr/0034-turkce-metin-karsilastirma.md).

**Aramada `collation` çalışmaz.** `$text` ve `$regex` ona hata vermeden,
sessizce yok sayıyor. Aramada katlama metin dizininin dilinden geliyor
(`default_language: "turkish"`). Yeni bir arama sorgusu yazarken
collation vermek işe yaramaz — dizinin kendisi doğru dille kurulmuş
olmalı. Ayrıntı:
[ADR-0035](docs/02-architecture/adr/tr/0035-arama-karsilastirmasi.md).

## Kütüphane kuralı

Kütüphane seçiminin ölçütü **alan değil güvenilirliktir**: kaynağı belli,
yaygın kullanılan ve bakımlı bir kütüphane kullanılabilir; kaynağı belirsiz, az
kullanılan, denenmemiş kütüphane reddedilir.

Standart kütüphane bir iş için en doğru araçsa orada kalır: şifre özütü
`golang.org/x/crypto/bcrypt`, rastgele değer `crypto/rand`, sabit zamanlı
karşılaştırma `crypto/subtle`.

Serbest olanlar: Fiber v3, zap, mongo-driver, go-playground/validator,
testcontainers-go.

**Yasak:** uygulama içinden bir dil modeli (LLM) API'si çağırmak
([ADR-0020](docs/02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)). Skill
çıktısını kullanıcı kendi aracında üretir ve yapıştırır.

## Güvenlik

Kuralların tamamı
[ADR-0027](docs/02-architecture/adr/tr/0027-guvenlik-tabani.md) içinde. En sık
ihlal edilen beşi:

1. **Kayıt sahipliği.** Hiçbir sorgu yalnız `_id` ile çalışmaz; her sorgu
   kullanıcı kimliğiyle birlikte çalışır. Her index `userId` ile başlar
   ([ADR-0012](docs/02-architecture/adr/tr/0012-kayit-sahipligi.md)).
2. **Dışa ağ çağrısı yok.** Arka uç internete hiç çıkmaz. Kullanıcının verdiği
   bir adrese istek atan kod yazılmaz
   ([ADR-0020](docs/02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)).
3. **HTML enjeksiyonu yok.** Kullanıcı metni asla HTML olarak çizilmez;
   `dangerouslySetInnerHTML` ve `innerHTML` yasaktır
   ([ADR-0021](docs/02-architecture/adr/tr/0021-istemci-guvenligi.md)).
4. **Kimlik bilgisi sızdırmama.** Hiçbir kimlik bilgisi (şifre, jeton, bağlantı
   dizgisi) koda, belgeye, log'a ya da commit'e yazılmaz.
5. **Oturum çerezde durur.** Jeton `localStorage`'a yazılmaz; çerez `HttpOnly`,
   `Secure`, `SameSite=Strict` taşır. JWT çözülürken yalnız `HS256` kabul
   edilir, algoritma jetonun başlığından okunmaz
   ([ADR-0029](docs/02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)).

## Anlatım

Geliştiricinin profesyonel yazılım tecrübesi yok. Teorik bilgisi okuma ve video
izlemeden geliyor.

- **Karar sorusu sormadan önce konuyu öğret.** Önce "bu nedir, ne işe yarar",
  sonra seçenekler, en son onay isteği.
- Kısaltma açılmadan kullanılmaz (CLI, DTO, TLS, PR, TTL, SSRF, XSS).
- Kısa yaz. Madde madde yaz. Uzun paragraf okunamıyor.
- Kararı iki seçeneğe indir, her birinin bedelini bir cümleyle söyle.
- Bir karar değişirse NE değişti / NE değişmedi ayrı yazılır.
- **Açıklama tarzı:** Ne uzun uzun detaylara boğ, ne de 1-2 kelimelik slayt
  cümleleri kur. Bağlamı ver, sebebi anlat, ama lafı uzatma.

## Kapsam disiplini

**Proposal'da olmayan hiçbir `MUST` spec'e girmez.** Bir davranış gerekliyse ya
kullanıcının tarifinde olacak, ya da sorulup onay alınacak.

Mevcut davranışın zorunlu sonucu olan **türetilmiş kurallar** (örnek: "üst üste
binen iki seçim kabul edilmez") ayrıca işaretlenir ve ayrıca onaylanır. Türetilmiş
kural yalnızca ait olduğu yeteneğin spec'inde yaşar; genel kural hâline
getirilmez.

Bu kural bir ihlalden doğdu: ilk sürümde "sistem sayfa başlığını almayı dener"
maddesi proposal'da yokken spec'e girdi, `design.md`'de hiç tartışılmadı ve kod
yazıldı. Sonuç: gereksiz bir dışa ağ çağrısı ve bir güvenlik açığı
([ADR-0020](docs/02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)).

## Belge disiplini

- Bir dosya = bir soruya cevap. İki dosya aynı soruya cevap veriyorsa biri ölür.
- Konuşma dosyada yapılmaz. Karar dosyaya yazılır; değişirse dosya yeniden
  yazılır, altına ekleme yapılmaz.
- Terimler İngilizce, anlatım Türkçe.
- Diyagramlar Mermaid olarak yaşar. Otomatik yerleşim okları birbirine
  sokuyorsa elle yazılmış SVG kullanılır.
- Aforizma, vurucu tek cümle, benzetme zinciri yazılmaz. Düz teknik anlatım.

`docs/03-development-stages/` insan için tutulur; başka hiçbir işte okunmaz.

## Git

- Commit mesajlarına AI attribution eklenmez. `Co-Authored-By`,
  "Generated with Claude Code" gibi satırlar yazılmaz.
- Commit yalnızca açıkça istendiğinde atılır.

## OpenSpec

Kod değişiklikleri OpenSpec üzerinden yürür: `openspec/changes/<ad>/`.
Explore modunda dosya yazılmaz.

ADR ve `docs/` belgeleri change **dışında** yazılır: bunlar kararın kendisidir,
change'in girdisidir. Change o kararları koda çevirir ve proposal'ında ilgili ADR
numaralarına atıf verir.
