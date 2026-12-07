# ADR-0002 — Mimari yaklaşım: hexagonal, clean, DDD-lite

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0009](0009-domain-modeli.md)

## Bağlam

SmartNots alan karmaşıklığı **düşük** bir uygulamadır. Yedi yeteneğin tamamı
şuna indirgenebilir: bir ağaç tut, altına kayıt ekle, kaydın içindeki bir aralığa
başka kayıt bağla, bunları etiketle ve filtrele. Hesaplama yok, çok adımlı iş
akışı yok, para yok, dış sistemle uzlaşma yok.

Buna karşın yapısal karmaşıklık **gerçek**: dört istemci yüzeyi hedefleniyor,
veritabanı bir kez değişti (PostgreSQL → MongoDB), ilk sürümde klasör yerleşimi
iki kez bozuldu ve bütün iş mantığı tek bir `Services` struct'ında yığıldı.

Yani çaba alanın modellenmesine değil, yapının temizliğine harcanmalı. Soru şu:
hangi mimari yaklaşım, hangi derinlikte?

## Karar

**Hexagonal architecture tam uygulanır.** İş mantığı dış dünyadan arayüzlerle
ayrılır: HTTP ve veritabanı birer adapter'dır, ikisi de çekirdeğin içine girmez.
Çekirdek tek başına derlenir ve test edilir.

**Clean architecture'ın bağımlılık kuralı tam uygulanır.** Bağımlılık yönü her
zaman içe doğrudur; dış katman iç katmanı bilir, iç katman dışı bilmez
([ADR-0005](0005-katmanlar.md)).

**Domain-driven design "lite" uygulanır.** Alınan ve alınmayan şunlar:

| Alınan | Alınmayan |
|---|---|
Domain katmanı: iş kuralı verinin yanında | Aggregate root ve aggregate sınırı |
Repository soyutlaması | Domain event, event sourcing |
Ubiquitous language: sözlük zorunlu | Value object, entity ayrımı |
Bounded context: iki modül | Context map, anti-corruption layer |
Command / query ayrımı (dosya düzeyinde) | CQRS: ayrı okuma modeli, ayrı veritabanı |
| | Domain service, specification kalıbı |
| | Mediator, event bus, outbox |

`domain/` klasöründe `model` benzeri tipler ve iş kuralları olur. "Bu bir
aggregate root mu, şu value object mi" tartışması yapılmaz
([ADR-0009](0009-domain-modeli.md)).

**Modüler monolit "ileriye hazır" kurulur.** Şimdilik iki modül var ve tek
binary olarak çalışır. Modül sınırı `internal/` ile fiziksel olarak kapalıdır, ama
mikroservise bölme hedefi **yoktur** ([ADR-0004](0004-modul-siniri.md)).

**SOLID her katmanda gözetilir.** Somut karşılıkları:

```
  S  bir dosya = bir use case                        -> ADR-0008
  O  yeni uç = yeni dosya + bir satır; Serve'e dokunulmaz -> ADR-0007
  L  repository arayüzünü mongo da bellek de karşılar -> ADR-0006
  I  tek dev Repository yok; varlık başına ayrı arayüz -> ADR-0006
  D  handler arayüze bağlı, mongo arayüzü karşılıyor  -> ADR-0005
```

## Neden diğerleri değil

### Tam DDD

Aggregate root, value object, domain event, outbox, event bus. FullEntegre bunu
yapıyor ve orada doğru: dokuz bounded context, para hesabı, pazaryeri uzlaşması,
tutarlılık problemleri var.

SmartNots'ta bu yapıların koruduğu bir şey yok. "Not" bir aggregate root ilan
edilse neyi kazanırız? Tutarlılık sınırı zaten doküman sınırı
([ADR-0011](0011-dokuman-sinirlari.md)). Domain event üretilse kim dinler? İkinci
bir modül yok. Outbox hangi iki yazmayı atomik yapar? Tek doküman yazıyoruz.

Karşılığı olmayan yapı, öğrenme maliyeti artı bakım maliyeti demek. Boş kalan bir
`events/` klasörü, hiç tetiklenmeyen bir event bus ve her handler'da `PopEvents()`
çağrısı.

### Katmanlı mimari (N-tier)

`controller -> service -> repository`. Basit ve yaygın. Ama ilk sürüm tam bunu
yaptı ve sonucu görüldü: `app.Services` struct'ı yedi repoyu ve bütün use
case'leri tek yerde topladı, 500 satırı aştı, test etmek için her şeyi kurmak
gerekti.

Asıl sorun bağımlılık yönü: bu yerleşimde `service` katmanı somut repository'yi
bilir, dolayısıyla veritabanı değişince iş mantığı değişir. PostgreSQL'den
MongoDB'ye geçerken bu bedel ödendi.

### Transaction script

Her uç için tek fonksiyon, iş mantığı doğrudan içinde, soyutlama yok. CRUD
uygulaması için yeterli ve hızlı.

Elenme sebebi mimari değil, projenin amacı: bu proje öğrenme amacıyla da
yazılıyor. Yapı kurma pratiği hedefin parçası.

### Mikroservis

İki modül için iki servis. Ağ çağrısı, dağıtık transaction, iki kurulum, iki
izleme. Tek kullanıcılı bir okuma defteri için hiçbir karşılığı yok.

## Sonuçlar

**İyi yönü**

- Çekirdek veritabanından bağımsız: MongoDB'den başkasına geçmek yalnızca
  `infrastructure/` yazmak demek.
- İş mantığı testleri veritabanı istemiyor; bellek adapter'ı yeterli.
- DDD ritüeli olmadığı için yeni bir use case yazmak bir dosya açmak kadar.

**Bedeli**

- Hexagonal'in dolaylılığı küçük bir işlem için fazla gelebilir: "notu sil" için
  bir handler, bir arayüz metodu, bir adapter metodu yazılıyor.
- Alan modeli zayıf kaldığı için bazı kurallar handler'da duruyor; büyürse
  domain'e taşınması gerekecek.
- "DDD-lite" sınırı yazılı olmasa kayardı. Bu yüzden
  [ADR-0009](0009-domain-modeli.md) sınırı ayrıca çiziyor.

**Koda bırakılan**

- Yok.
