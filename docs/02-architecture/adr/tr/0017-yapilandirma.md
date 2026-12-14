# ADR-0017 — Yapılandırma

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0016](0016-yasam-dongusu.md), [ADR-0018](0018-log.md), [ADR-0027](0027-guvenlik-tabani.md)

## Bağlam

İlk sürümde yapılandırma `os.Getenv` çağrılarıyla dağınıktı ve varsayılan
değerler kodun içine gömülüydü:

```go
version := getenv("APP_VERSION", "0.2.1")
addr := getenv("HTTP_ADDR", ":18080")
if url := os.Getenv("DATABASE_URL"); url != "" { ... } else { bellek deposu }
```

Son satır tehlikeli: `DATABASE_URL` yanlış yazılırsa uygulama sessizce **bellek
deposuyla** açılıyor. Kullanıcı notunu yazıyor, uygulama kapanınca hepsi
kayboluyor ve hiçbir yerde uyarı yok.

Ayrıca `docker-compose.yml` içinde veritabanı şifresi düz metin duruyordu.

İki şey daha bu kararı şekillendiriyor:

**Ayar sayısı.** Oturum jetonu ömrü, kayan oturum davranışı, istek boyutu
sınırı, sayfalama varsayılanları, doğrulama kodu modu — liste yirmiye doğru
gidiyor. Ortam değişkeni yorum satırı kabul etmiyor; bir ayarın ne işe yaradığı
hiçbir yerde değerinin yanında yazılı olmuyor.

**İç içe ayar.** Ortam değişkeni düz bir liste; `server.request_timeout` gibi
gruplanmış bir yapıyı ifade edemiyor. `SERVER_REQUEST_TIMEOUT` yazılabilir ama o
yalnız bir adlandırma anlaşması olur, yapı olmaz.

## Karar

**İki kaynak, iki tür ayar:**

| Tür | Nerede | Örnek |
|---|---|---|
**Sır** | ortam değişkeni (`.env`) | MongoDB bağlantı dizgisi, jeton imza anahtarı |
**Davranış** | `config.yaml` | HTTP adresi, oturum ömrü, kapanış süresi, log seviyesi |

Ayrım ölçütü basit: **sızdığında zarar veren şey sırdır.** Sır depoya girmez;
`.env` `.gitignore`'dadır ve `.env.example` yalnızca anahtar adlarını listeler,
değer taşımaz.

**Okuma `github.com/spf13/viper` ile yapılır.** İki kaynağı birleştirme,
öncelik sırası, `time.Duration` çevirme ve iç içe anahtar çözme işi ona
bırakılır.

**Tek yerde okunur: `pkg/config`.** Başka hiçbir paket `os.Getenv` çağırmaz.
Okunan değerler tipli bir struct'ta döner.

**`Config` iç içe bölümlerden oluşur** ve `mapstructure` etiketleriyle eşlenir:

```go
type Config struct {
    App      App      `mapstructure:"app"`
    Server   Server   `mapstructure:"server"`
    Database Database `mapstructure:"database"`
    Log      Log      `mapstructure:"log"`
    Auth     Auth     `mapstructure:"auth"`     // sonradan eklendi
    Files    Files    `mapstructure:"files"`    // sonradan eklendi
    Secrets  Secrets  `mapstructure:"-"`
}
```

ADR dört davranış bölümü öngörmüştü; **altı oldu**. `Auth` oturum ve posta
ayarlarını topluyor ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md),
[ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md),
[ADR-0037](0037-posta-gonderimi.md)), `Files` resim deposunu
([ADR-0033](0033-resim-deposu.md)). Bölüm eklemek bu ADR'nin kuralını
bozmuyor: ikisi de davranış, ikisi de `config.yaml`'da, ikisinin de sırrı
`Secrets`'ta.

`Secrets` alanı `mapstructure:"-"` taşır: o bölüm **dosyadan hiç okunmaz**.
Etiket bir anlaşma değil, bir engel — yanlışlıkla `config.yaml`'a yazılan bir sır
struct'a dolmaz.

**Ortam değişkeni adı yolun büyük harfli hâlidir.** Nokta alt çizgiye çevrilir:

```
  server.request_timeout   ->   SERVER_REQUEST_TIMEOUT
  database.name            ->   DATABASE_NAME
  log.level                ->   LOG_LEVEL
```

Çeviri `v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))` ve
`v.AutomaticEnv()` ile kurulur.

**Sırlar açık açık bağlanır.** `AutomaticEnv` yalnız viper'ın bildiği anahtarlar
için çalışıyor; sırların `config.yaml`'da karşılığı olmadığı için varsayılanları
da yok. Bu yüzden her sır `v.BindEnv` ile adıyla bağlanır:

```go
v.BindEnv("secrets.mongo_uri", "MONGO_URI")
```

Bugün dört sır var ve bağlama tek bir tablo üzerinden dönüyor, tek tek
yazılmıyor:

| `Secrets` alanı | Ortam değişkeni | Ne |
|---|---|---|
`MongoURI` | `MONGO_URI` | veritabanı bağlantı dizgisi, şifre içeriyor |
`JWTSecret` | `AUTH_JWT_SECRET` | erişim jetonunun imza anahtarı (ADR-0029) |
`SMTPUsername` | `AUTH_SMTP_USERNAME` | posta sunucusu kullanıcı adı (ADR-0037) |
`SMTPPassword` | `AUTH_SMTP_PASSWORD` | posta sunucusu şifresi (ADR-0037) |

Adlar bu ADR'nin "yolun büyük harfli hâli" kuralını izliyor: üçü
`auth.` bölümünün altında olduğu için `AUTH_` önekini taşıyor. `MONGO_URI`
istisna — `database.` altında değil, kendi başına duruyor, çünkü viper'ın
bağlantı dizgisi için bir davranış karşılığı yok.

Bağlama başarısız olursa hata dönüyor ve uygulama açılmıyor — sessizce boş
sırla devam etmiyor.

**Öncelik sırası:** ortam değişkeni > `config.yaml` > kodda yazılı varsayılan.
Ortamın kazanması gerekiyor çünkü konteyner kurulumunda tek müdahale yolu o.

**Kodda yazılı varsayılan yalnızca zararsız ayarlar için olur:** log seviyesi,
kapanış süresi. Bağlantı dizgisi gibi bir ayarın varsayılanı olmaz.

**`config.yaml` bulunamazsa hata değildir.** Ortam değişkenleri ve varsayılanlar
yeterli olabilir. Ama dosya bulunup da **okunamıyorsa** (bozuk YAML) hata döner
ve uygulama açılmaz — yanlış yazılmış bir dosyanın sessizce atlanması, ayarların
hiç uygulanmaması demek olurdu.

**Dosyanın yeri `CONFIG_DIR` ile verilir**, varsayılanı çalışma klasörü.
Konteynerde `config.yaml` imaja kopyalanır ve `CONFIG_DIR` onu gösterir.

**Zorunlu bir ayar eksikse uygulama açılmaz.** Sessiz varsayılana düşmek yasak:

```
  YASAK:  bağlantı dizgisi yoksa belleğe düş
  DOĞRU:  bağlantı dizgisi yoksa hata yaz, çıkış kodu 1
```

Bellek deposu yalnızca **testlerde** kullanılır ve testler onu doğrudan kurar;
çalışma anında bir yedek yol olarak bulunmaz.

**Doğrulama viper'ın işi değildir.** Viper değerleri okuyor; "zorunlu mu",
"aralıkta mı", "geçerli bir log seviyesi mi" sorularını `pkg/config` kendisi
cevaplıyor. Bütün hatalar birden bildirilir — kullanıcı tek tek düzeltip yeniden
başlatmasın.

**Sır log'a yazılmaz.** Bağlantı dizgisi log'a basılmaz; basılacaksa şifre kısmı
maskelenir ([ADR-0018](0018-log.md)).

## Neden diğerleri değil

### Her şeyi ortam değişkeninde tutmak

12-factor yaklaşımı, konteynerle uyumlu, tek mekanizma, bağımlılık sıfır.

Elenme sebebi: ayar sayısı arttıkça `docker-compose.yml` okunmaz hâle geliyor ve
hangi değerin ne anlama geldiği hiçbir yerde yazılı olmuyor. Ortam değişkeni
yorum kabul etmiyor; açıklama `.env.example` içinde kalıyor, oysa gerçek değerin
yanında durması gerekiyor. İç içe yapı da kurulamıyor.

### Her şeyi `config.yaml`'da tutmak

Tek dosya, okunabilir.

Elenme sebebi: sır dosyaya girer ve bir gün depoya commit edilir. Ayrım fiziksel
olmalı.

### Küçük bir YAML çözücü yazmak (`gopkg.in/yaml.v3` + elle birleştirme)

Viper'dan küçük bir bağımlılık. İki kaynağı birleştirme ve tip çevirme işi elle
yazılır.

Elenme sebebi: yazılacak kod tam olarak viper'ın yaptığı iş — öncelik sırası,
`time.Duration` çevirme, iç içe anahtar yolu çözme, ortam değişkeni adı eşleme.
Bunun elle yazılmış hâli viper kadar denenmiş olmaz. Kütüphane ölçütü (kaynağı
belli, yaygın kullanılan, bakımlı) viper için sağlanıyor.

### `env` etiketli bir kütüphane (`caarlos0/env`, `kelseyhightower/envconfig`)

Struct etiketinden ortam değişkeni okuyor. Viper'dan hafif.

Elenme sebebi: dosya desteği yok. İhtiyacın yarısını çözüyor.

### Veritabanından ayar okumak

Kullanıcının panelden değiştirdiği ayarlar. Elenme sebebi: şu an öyle bir ayar
yok. Gerekirse ayrı bir karar olur.

## Sonuçlar

**İyi yönü**

- Her ayarın ne işe yaradığı değerinin yanında, yorum satırı olarak yazılı.
- İç içe yapı mümkün: `server`, `database`, `log` bölümleri ayrı.
- Yanlış yazılmış bir ayar sessizce yutulmuyor; uygulama açılmıyor.
- Sır dosyadan ayrı; depoya sızma yolu kapalı. `Secrets` bölümünün
  `mapstructure:"-"` taşıması bunu anlaşmaya değil koda dayandırıyor.
- Ortam değişkeni hâlâ her ayarı ezebiliyor; konteyner kurulumunda tek müdahale
  yolu korunuyor.
- Veri kaybına yol açan "sessizce belleğe düşme" yolu kapandı.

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
- `.env.example` bakımı gerekiyor; yeni bir sır eklenince oraya da satır
  eklenmeli.

**Koda bırakılan**

- `config.yaml`'ın `embed.FS` ile binary'ye gömülüp gömülmeyeceği. Gömülürse tek
  dosya dağıtım kolaylaşır ama ayar değiştirmek yeniden derleme ister.

  **Kod şöyle bağladı — gömülmedi.** `embed` hiçbir yerde kullanılmıyor.
  `config.yaml` Docker imajına kopyalanıyor ve `CONFIG_DIR` ile gösteriliyor
  ([ADR-0028](0028-derleme-ve-calistirma.md)). Gömülmemesinin sebebi bu ADR'nin
  kendi kuralı: ortam değişkeni her ayarı ezebiliyor, dolayısıyla dosya
  değişmeden de davranış değiştirilebiliyor — gömmenin getireceği kolaylık
  zaten var.
