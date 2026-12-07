# ADR-0029 — Yapılandırma dosyası ve viper

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0017](0017-yapilandirma.md)

## Neyi değiştiriyor, neyi değiştirmiyor

**DEĞİŞEN —** [ADR-0017](0017-yapilandirma.md)'nin iki maddesi düşüyor:

1. Viper'ın elenmesi. Artık `github.com/spf13/viper` kullanılıyor.
2. Yapılandırma dosyasının yazılmaması. `config.yaml` gerçekten okunuyor.

**DEĞİŞMEYEN —** ADR-0017'nin geri kalanı aynen yürürlükte:

- Sır / davranış ayrımı: sızdığında zarar veren şey ortam değişkeninden okunur,
  `config.yaml`'a yazılmaz.
- Öncelik sırası: ortam değişkeni > dosya > kodda yazılı varsayılan.
- Zorunlu bir ayar eksikse uygulama açılmaz; sessiz varsayılana düşmek yasak.
- Ayarlar tek yerde okunur (`pkg/config`); başka hiçbir paket ortam değişkeni
  okumaz.
- `.env` sürüm kontrolüne girmez; `.env.example` yalnız ad listeler.

## Bağlam

ADR-0017 iki kaynak tanımladı ama `01-foundation` fazında yalnız ortam
değişkeni uygulandı. Gerekçesi şuydu (`design.md` → karar 7): o fazda yalnız
dört davranış ayarı vardı ve hepsinin makul bir varsayılanı mevcuttu, dolayısıyla
YAML çözücü eklemenin çözdüğü bir problem yoktu.

ADR-0017 Viper'ı da ayrıca eledi: "ihtiyaç duyulan şey on ayarı okumak. Viper
büyük bir bağımlılık ve getirdiği esneklik burada kullanılmayacak."

İki şey bu gerekçeyi geçersiz kıldı.

**Birincisi, ayar sayısı.** Sonraki fazlar şunları getiriyor: oturum jetonu
ömrü, kayan oturum davranışı, istek boyutu sınırı, sayfalama varsayılanları,
açıklama ipliği sınırları. Ortam değişkeni listesi yirmiye doğru gidiyor ve
`docker-compose.yml` içinde yirmi satır `KEY: value` okunmaz hâle geliyor.
Ortam değişkeni yorum satırı kabul etmiyor; bir ayarın ne işe yaradığı hiçbir
yerde yazılı olmuyor.

**İkincisi, iç içe ayar.** Ortam değişkeni düz bir liste; `server.request_timeout`
gibi gruplanmış bir yapıyı ifade edemiyor. `SERVER_REQUEST_TIMEOUT` yazılabilir
ama o yalnız adlandırma anlaşması olur, yapı olmaz.

Kullanıcı ayrıca FullEntegre'nin kurulumunun aynısını istedi; o proje viper
v1.21.0 kullanıyor ve iki kaynağı birleştirme işini ona bırakıyor.

## Karar

**Yapılandırma `github.com/spf13/viper` ile okunur.**

**İki kaynak, tek struct:**

```
  config.yaml          davranış ayarları — sürüm kontrolünde yaşar
  ortam değişkeni      sırlar + dosyadaki her ayarın ezilmesi
```

**`Config` iç içe bölümlerden oluşur** ve `mapstructure` etiketleriyle
eşlenir:

```go
type Config struct {
    App      App      `mapstructure:"app"`
    Server   Server   `mapstructure:"server"`
    Database Database `mapstructure:"database"`
    Log      Log      `mapstructure:"log"`
    Secrets  Secrets  `mapstructure:"-"`
}
```

`Secrets` alanı `mapstructure:"-"` taşır: o bölüm **dosyadan hiç okunmaz**.
Etiket bir anlaşma değil, bir engel — yanlışlıkla `config.yaml`'a yazılan bir
sır struct'a dolmaz.

**Ortam değişkeni adı yolun büyük harfli hâlidir.** Nokta alt çizgiye çevrilir:

```
  server.request_timeout   ->   SERVER_REQUEST_TIMEOUT
  database.name            ->   DATABASE_NAME
  log.level                ->   LOG_LEVEL
```

Çeviri `v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))` ve
`v.AutomaticEnv()` ile kurulur.

**Sırlar açık açık bağlanır.** `AutomaticEnv` yalnız viper'ın bildiği
anahtarlar için çalışıyor; sırların `config.yaml`'da karşılığı olmadığı için
varsayılanları da yok. Bu yüzden her sır `v.BindEnv` ile adıyla bağlanır:

```go
v.BindEnv("secrets.mongo_uri", "MONGO_URI")
```

**`config.yaml` bulunamazsa hata değildir.** Ortam değişkenleri ve
varsayılanlar yeterli olabilir. Ama dosya bulunup da **okunamıyorsa** (bozuk
YAML) hata döner ve uygulama açılmaz — yanlış yazılmış bir dosyanın sessizce
atlanması, ayarların hiç uygulanmaması demek olurdu.

**Dosyanın yeri `CONFIG_DIR` ile verilir**, varsayılanı çalışma klasörü.
Konteynerde `config.yaml` imaja kopyalanır ve `CONFIG_DIR` onu gösterir.

**Doğrulama viper'ın işi değildir.** Viper değerleri okuyor; "zorunlu mu",
"aralıkta mı", "geçerli bir log seviyesi mi" sorularını `pkg/config` kendisi
cevaplıyor. Bütün hatalar birden bildirilir — kullanıcı tek tek düzeltip
yeniden başlatmasın.

## Neden diğerleri değil

### Yalnız ortam değişkeninde kalmak

`01-foundation` fazının yaptığı. Bağımlılık sıfır, 12-factor ile uyumlu.

Elenme sebebi yukarıda: ayar sayısı yirmiye gidiyor ve ortam değişkeni yorum
kabul etmiyor. Bir ayarın ne işe yaradığı `.env.example` yorumlarında kalıyor,
oysa gerçek değerin yanında durması gerekiyor.

### Küçük bir YAML çözücü yazmak (`gopkg.in/yaml.v3` + elle birleştirme)

Viper'dan küçük bir bağımlılık. İki kaynağı birleştirme ve tip çevirme işi elle
yazılır.

Elenme sebebi: yazılacak kod tam olarak viper'ın yaptığı iş — öncelik sırası,
`time.Duration` çevirme, iç içe anahtar yolu çözme, ortam değişkeni adı eşleme.
Bunun elle yazılmış hâli viper kadar denenmiş olmaz. ADR-0039 ölçütü (kaynağı
belli, yaygın, bakımlı kütüphane) viper için sağlanıyor.

### `env` etiketli bir kütüphane (`caarlos0/env`, `kelseyhightower/envconfig`)

Struct etiketinden ortam değişkeni okuyor. Viper'dan hafif.

Elenme sebebi: dosya desteği yok. İhtiyacın yarısını çözüyor.

### Ayarları veritabanından okumak

Kullanıcının panelden değiştirdiği ayarlar. Şu an öyle bir ayar yok; gerekirse
ayrı bir karar olur. ADR-0017 bunu da elemişti ve o eleme yürürlükte.

## Sonuçlar

**İyi yönü**

- Her ayarın ne işe yaradığı değerinin yanında, yorum satırı olarak yazılı.
- İç içe yapı mümkün: `server`, `database`, `log` bölümleri ayrı.
- Ortam değişkeni hâlâ her ayarı ezebiliyor; konteyner kurulumunda tek
  müdahale yolu korunuyor.
- `Secrets` bölümünün `mapstructure:"-"` taşıması, sırrın dosyadan okunmasını
  **engelliyor** — anlaşmaya değil koda dayanıyor.
- FullEntegre ile aynı kurulum; iki proje arasında geçiş yapmak kolay.

**Bedeli**

- Viper ve dolaylı bağımlılıkları (`mapstructure`, `yaml`, `pflag`, `afero`)
  geliyor. On dolayında dolaylı paket.
- İki kaynak var; bir ayarın nerede tanımlı olduğunu bilmek gerekiyor. Ölçüt
  yazılı: sır ortamda, davranış dosyada.
- Viper anahtar adlarında büyük/küçük harf duyarsız; `config.yaml`'a yanlış
  harfle yazılan bir anahtar sessizce okunabiliyor. Doğrulama bu yüzden
  `pkg/config`'in işi.
- `config.yaml` imaja kopyalanıyor; ayar değiştirmek imajı yeniden kurmayı
  gerektiriyor. Ortam değişkeniyle ezilebilir olması bunu dengeliyor.

**Koda bırakılan**

- Yok.
