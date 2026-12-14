# ADR-0005 — Katmanlar ve import testi

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0002](0002-mimari-yaklasim.md), [ADR-0006](0006-outbound-port-yerlesimi.md), [ADR-0019](0019-test-stratejisi.md)

## Bağlam

Hexagonal architecture'ın tek gerçek kuralı bağımlılık yönüdür: dış katman iç
katmanı bilir, iç katman dışı bilmez. Kural yazılı olmazsa bir süre sonra
kaçınılmaz olarak kırılır — birisi `domain/` içinde bir veritabanı tipine
ihtiyaç duyar ve import eder; o günden sonra çekirdek veritabanına bağlanmış
olur ve kimse farketmez.

İlk sürümde bu kısmen yaşandı: arayüzler `domain/` içinde toplandı, HTTP ile
veritabanı aynı `adapter` klasöründe durdu, ve düzeltmek için bütün ağaç
dolaşıldı (0.2.1 sürümü).

## Karar

**Dört katman, tek yön:**

```
  api  ->  application  ->  domain  <-  infrastructure
```

| Katman | Ne yapar | Ne import edebilir |
|---|---|---|
`api/` | HTTP rota tablosu; isteği use case'e bağlar | application, domain, pkg, fiber |
`application/` | Use case'ler ve dışarıya ihtiyaç arayüzleri | domain, stdlib |
`domain/` | Model ve iş kuralları | **hiçbir şey** |
`infrastructure/` | Arayüzleri karşılayan adapter'lar | application, domain, pkg, mongo-driver |

**`domain/` hiçbir şey import etmez.** Üçüncü parti kütüphane yasak. Altyapı
kaygısı taşıyan standart kütüphane paketi de yasak — `context` dahil: iptal ve
zaman aşımı bir altyapı kavramıdır, iş kuralı değil.

`domain/`'in import edebildikleri: `errors`, `fmt`, `strings`, `time`, `unicode`
gibi saf yardımcılar.

**`application/` fiber ve mongo-driver import etmez.** Veritabanına ihtiyaç
duyuyorsa arayüz tanımlar, HTTP'ye ihtiyaç duymaz.

**`infrastructure/` arayüzü import etmez.** Go'da örtük uyum var: bir tip,
arayüzün metot imzalarını karşıladığı sürece o arayüzü sağlar. Adapter
`application` paketindeki arayüzü görmek zorunda değil — yalnız aynı imzaya sahip
metotlar yazar. (Pratikte `domain` tiplerini parametre olarak aldığı için
`domain`'i import eder; arayüzün kendisini değil.)

**Kural import testiyle zorlanır.** `modules/arch_test.go` ağaçtaki her `.go`
dosyasının import listesini tarar ve ihlali testi kırmızıya düşürür. Kuralın
mantığı `pkg/archcheck/` içinde yaşar ve **kendi testine sahiptir** — hiç ihlal
yakalamayan bir denetleyici, olmayan denetleyiciden kötüdür, çünkü güven verir.

```
  modules/arch_test.go      kuralı ağaca uygular
  pkg/archcheck/            kuralın mantığı + kendi testleri
```

**Klasör adları mimari terimi taşımaz.** `ports/`, `adapters/`, `usecases/` gibi
klasör yazılmaz. Hexagonal eşlemesi dosya başlığı yorumunda yaşar
([ADR-0023](0023-dosya-basligi-kurali.md)).

## Neden diğerleri değil

### Kuralı yalnızca yazılı bırakmak

CLAUDE.md'ye yazıp insana güvenmek. İlk sürümde yapılan buydu ve kural kırıldı.
Yazılı kural, kırıldığında kimsenin farketmediği kuraldır.

### Linter kuralı (`depguard`, `golangci-lint`)

`golangci-lint` içindeki `depguard` paket bazlı import yasağı koyabiliyor.

Elenme sebebi: yapılandırması dolaylı ve katman kuralını ifade etmesi zor —
"`*/internal/domain/**` altındaki her paket hiçbir dış paketi import etmesin"
demek için desen yazmak gerekiyor ve desen yanlış yazıldığında sessizce hiçbir
şeyi denetlemiyor. Go'da yazılan bir test hem okunabiliyor hem kendi testine
sahip olabiliyor.

Linter ayrıca ayrı kurulum istiyor; `go test ./...` her zaman çalışıyor.

### Üç katman (`api` / `core` / `infra`)

`application` ile `domain`'i `core` altında birleştirmek. Daha az klasör.

Elenme sebebi: ikisinin import kuralı farklı. `application` `context` kullanır ve
sayfalama parametresi taşır; `domain` kullanmaz. Tek klasörde bu ayrımı
denetlemek mümkün değil.

### Arayüzleri `domain/` içinde tutmak

Klasik DDD yerleşimi ve ilk sürümün yaptığı. Ayrıntılı gerekçe
[ADR-0006](0006-outbound-port-yerlesimi.md) içinde.

## Sonuçlar

**İyi yönü**

- Çekirdek veritabanından ve HTTP'den bağımsız; PostgreSQL'den MongoDB'ye geçiş
  yalnızca `infrastructure/` yazmak demek.
- İhlal derleme değil **test** zamanında yakalanıyor ve hangi dosyada olduğu
  yazıyor.
- `domain/` testleri hiçbir kurulum istemiyor: ne veritabanı, ne HTTP, ne mock.

**Bedeli**

- `domain/`'in `context` kullanamaması, iptal edilebilir uzun işlemleri domain'e
  koyamamak demek. Bu projede uzun işlem yok; olursa `application`'da durur.
- Dört katman küçük bir işlem için uzun yol: "notu sil" bir handler, bir arayüz
  metodu, bir adapter metodu demek.
- `pkg/archcheck/` yazılacak ve bakılacak bir paket daha.

**Koda bırakılan**

- `archcheck`'in yasaklı paket listesi: `domain/` için beyaz liste mi (yalnız
  şunlar serbest) yoksa kara liste mi (şunlar yasak) tutulacak. Beyaz liste daha
  güvenli ama bakımı sıkı; kod yazılırken karara bağlanacak.

  **Kod şöyle bağladı — kara liste.** Kural `modules/arch_test.go` içinde dört
  satır: `archcheck.ForbidThirdParty("context")` `domain/` için üçüncü parti her
  paketi ve ek olarak `context`'i yasaklıyor; `archcheck.ForbidPrefixes(...)`
  `application/` için fiber, mongo sürücüsü, zap, `pkg/httpserver`, `pkg/logger`,
  `pkg/mongodb`, `golang-jwt` ve `x/crypto`'yu adıyla sayıyor;
  `archcheck.Combine(...)` birden çok yasağı zincirliyor.

  `domain/` için seçilen biçim kara liste ama etkisi beyaz listeye eşit:
  `ForbidThirdParty` "üçüncü parti olan her şey" dediği için geriye yalnız
  standart kütüphane kalıyor. Yani güvenliği beyaz listeden, bakım kolaylığı
  kara listeden alınıyor — yeni bir kütüphane projeye girdiğinde `domain/`
  kuralına dokunmak gerekmiyor.
