# ADR-0023 — Dosya başlığı kuralı

> **Bir maddesi [ADR-0039](0039-dosya-basligi-kapsami.md)'a taşındı:** başlığın
> **kapsamı**. "Her kod dosyasının başında" yerine "her **üretim** dosyasının
> başında" geçti; `*_test.go` dosyaları başlık taşımıyor, düz bir açıklama
> yorumuyla başlıyor. Sebep: aşağıdaki altı `ROL` değerinden hiçbiri bir test
> dosyasına uymuyor.
>
> Bu ADR'nin **geri kalanı yürürlükte**: başlığın biçimi, altı `ROL` değeri,
> `KALIP` satırı, boş satır zorunluluğu ve teknik gerekçesi, başlığın Türkçe
> yazılması, klasör adlarının mimari terim taşımaması. Üretim tarafında kural
> aynen sıkı — 118 dosyanın 118'i başlık taşıyor. Gövdeye dokunulmadı.

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0006](0006-outbound-port-yerlesimi.md), [ADR-0024](0024-kod-ve-belge-dili.md)

## Bağlam

Bu proje hexagonal architecture ile kuruluyor, ama klasör ve dosya adları
mimari terim taşımıyor ([ADR-0005](0005-katmanlar.md)): `ports/`, `adapters/`,
`usecases/` gibi klasör yok.

Bu bir sorun doğuruyor: bir dosyayı açtığında onun hexagonal şemasındaki yerini
nereden bileceksin? `infrastructure/note_repository.go` bir driven adapter mı,
yoksa bir port mu? Ad söylemiyor.

Ayrıca proje bir öğrenme aracı. Mimari eşlemenin kodda görünür olması hedefin
parçası.

## Karar

**Her kod dosyasının başında, `package` satırından önce bir başlık durur:**

```go
// ROL:     DRIVEN ADAPTER
//          application/note_repository.go'daki NoteRepository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package mongodb
```

**`ROL` altı değerden biridir:**

| ROL | Hangi dosyalar |
|---|---|
`DRIVING ADAPTER` | `api/server.go`, `pkg/httpserver/serve.go` |
`INBOUND PORT` | `Handler[I,O]` arayüzünün durduğu dosya |
`OUTBOUND PORT` | `application/<entity>_repository.go` |
`DRIVEN ADAPTER` | `infrastructure/` altındaki her şey |
`DOMAIN` | `domain/` altındaki her şey |
`COMPOSITION` | `module.go`, `cmd/server/main.go`, `arch_test.go` |

Use case handler'ları `INBOUND PORT`'u **karşılayan** taraftır; onların `ROL`
satırı da `INBOUND PORT` olur ve açıklama satırında hangi port'u karşıladığı
yazılır.

**`KALIP` uygulanan GoF kalıbını söyler** ya da yoksa `-` olur. Örnekler:
`Adapter`, `Facade`, `Repository (DDD) + Strategy (GoF)`, `Template Method`.

**Başlıktan sonra boş satır zorunludur.**

Bu teknik bir zorunluluk, biçim tercihi değil. Boş satır olmazsa Go başlığı
**paket dokümantasyonu** sayıyor ve iki şey oluyor:

1. `gofmt` girintili satırları kod bloğu sanıp yeniden biçimlendiriyor.
2. Başlık `go doc` çıktısına giriyor — oysa bu bir dosya notu, paketin
   dokümantasyonu değil.

Boş satırla ayrıldığında `gofmt` dokunmuyor ve `go doc` görmüyor.

**Başlık Türkçe yazılır** ([ADR-0024](0024-kod-ve-belge-dili.md)). `ROL` ve
`KALIP` değerleri İngilizce kalır, çünkü bunlar mimari literatürün terimleri.

**Klasör ve dosya adları "port" ya da "adapter" kelimesini içermez.** Hexagonal
eşlemesi yalnızca bu başlıkta yaşar.

## Neden diğerleri değil

### Hiç başlık yazmamak

İlk sürümün hâli. En az gürültü.

Elenme sebebi: klasör adları mimari terim taşımadığı için eşleme hiçbir yerde
görünmüyor. Yeni bir dosya yazarken "bu hangi katman, ne import edebilir"
sorusunun cevabı ağacın yerine bakmakla sınırlı kalıyor.

### Klasör adlarını mimari terim yapmak

`ports/`, `adapters/driving/`, `adapters/driven/`. Eşleme ağaçta görünür.

Elenme sebebi [ADR-0005](0005-katmanlar.md) içinde: klasör adı alan terimi
taşımalı, mimari terimi değil. `infrastructure/mongodb/` ne olduğunu söylüyor;
`adapters/driven/persistence/` yalnızca mimari sözlüğü tekrar ediyor.

### Paket dokümantasyonuna yazmak (`doc.go`)

Go'nun deyimsel yolu. `go doc` çıktısına giriyor.

Elenme sebebi: bu bir **dosya** notu, paket notu değil. Aynı pakette iki farklı
rolde dosya olabiliyor (`pkg/httpserver/serve.go` hem inbound port hem driving
adapter taşıyor). Ayrıca `go doc` çıktısı kütüphane kullanıcısı için; bu başlık
kodu okuyan geliştirici için.

### Linter ile zorlamak

Başlığı olmayan dosyayı reddeden bir kural yazmak.

Elenmedi, **ertelendi**. `pkg/archcheck` zaten dosyaları tarıyor
([ADR-0005](0005-katmanlar.md)); başlık kontrolü oraya eklenebilir. Şimdilik
kural yazılı, yaptırım yok.

## Sonuçlar

**İyi yönü**

- Bir dosyayı açtığında hexagonal şemadaki yeri ilk üç satırda yazıyor.
- Katman kuralını hatırlatıyor: `DOMAIN` yazan bir dosyada import eklemeye
  kalkıldığında kural akla geliyor.
- Klasör adları alan terimlerinde kalıyor.
- Öğrenme aracı: mimari terim kodun içinde, ezberden değil.

**Bedeli**

- Her üretim dosyasına dört-beş satır. 118 dosyada yaklaşık beş yüz satır
  yorum.
- Dosyanın rolü değişirse başlığın güncellenmesi gerekiyor; güncellenmezse
  yanıltıyor.
- Boş satır kuralı unutulursa `gofmt` başlığı bozuyor ve niçin bozulduğu belli
  olmuyor.

**Koda bırakılan**

- Başlık varlığının `archcheck` ile zorlanıp zorlanmayacağı.

  **Kod şöyle bağladı — zorlanmadı.** Başlığı denetleyen hiçbir test yok.
  Pratikte kuralın tuttuğu görülüyor (118 üretim dosyasının 118'i başlık
  taşıyor), ama bu bir yaptırım değil, bir alışkanlık.

  **Bu madde hâlâ açık.** Yazılmamış olmasının bir maliyeti var: yeni eklenen
  bir dosyanın başlığı unutulursa hiçbir şey hata vermiyor. Yazılmasının bir
  maliyeti de var: denetleyici "başlık var mı" diye bakabilir ama "başlık
  **doğru** mu" diye bakamaz — yanlış `ROL` yazan bir dosya testten geçer. Bu
  ADR'nin "güncellenmezse yanıltıyor" dediği asıl risk denetlenemiyor.
