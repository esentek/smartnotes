# ADR-0029 — Oturum: JWT erişim jetonu ve döner yenileme jetonu

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0013](0013-kimlik-dogrulama-ve-oturum.md), [ADR-0021](0021-istemci-guvenligi.md), [ADR-0027](0027-guvenlik-tabani.md), [ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)

## Neyi değiştiriyor, neyi değiştirmiyor

**DEĞİŞEN —** [ADR-0013](0013-kimlik-dogrulama-ve-oturum.md)'ün iki maddesi
düşüyor:

1. **Jeton biçimi.** Oturum artık tek bir opak jeton değil; kısa ömürlü bir JWT
   erişim jetonu ile uzun ömürlü, döner bir yenileme jetonu çifti.
2. **Taşıma yeri.** `Authorization: Bearer` + `localStorage` yerine `HttpOnly`
   çerez. Başlık ikinci yol olarak tarayıcı dışı istemciler için duruyor.

**DEĞİŞMEYEN —** ADR-0013'ün geri kalanı aynen yürürlükte:

- Şifre bcrypt ile özütlenir; şifrenin kendisi hiçbir yerde saklanmaz.
- Jeton doğrulama `identity` modülünün işidir; bir middleware kullanıcı
  kimliğini context'e koyar, `notes` modülü jetonu hiç görmez.
- Sıra değiştirilemez: önce kimlik doğrulama, sonra sahiplik kontrolü.
- Giriş hatası "e-posta bulunamadı" ile "şifre yanlış" arasında ayrım yapmaz.
- Çıkış gerçek çıkıştır: sunucu tarafındaki kayıt silinir.
- Oturum kaydı TTL index ile söner.

## Bağlam

ADR-0013 opak, sunucu tarafında saklanan tek bir jeton seçti ve JWT'yi iptal
edilemezliği yüzünden eledi. O gerekçe teknik olarak doğru ve hâlâ geçerli. İki
şey kararı yine açtı.

**Birincisi, uygulama herkese açılıyor.** Kayıt ekranı internete çıkıyor
([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)). ADR-0013 jetonu
`localStorage`'da bırakmış ve bedelini yazmıştı:

> Jeton `localStorage`'da; HTML enjeksiyonu açığı onu okuyabilir.

Tek kullanıcılı kişisel bir kurulumda bu kabul edilebilir bir bedeldi. Herkesin
kayıt olduğu bir kurulumda değil: saldırgan artık **kendi hesabını açıp** sisteme
içeriden içerik sokabiliyor ve bu içerik paylaşım yoluyla başkasının tarayıcısına
gidiyor. İlk sürümde bu açık gerçekten vardı
([ADR-0021](0021-istemci-guvenligi.md)).

**İkincisi, ADR-0013'ün `Bearer` gerekçesinin yarısı düştü.** ADR şöyle
yazmıştı:

> Yine de şimdilik `Bearer` başlığında kalındı: mevcut React istemcisi böyle
> çalışıyor ve hedeflenen masaüstü/mobil istemciler için başlık daha doğal.

Birinci gerekçe artık yok — o istemci yeniden yazılıyor. İkincisi duruyor ve
ciddi: çerez tarayıcı mekanizmasıdır, Qt ya da mobil bir istemci için doğal
değil.

## Karar

**Oturum iki jetondan oluşur.**

| | Biçim | Ömür | Nerede durur | Sunucuda kaydı |
|---|---|---|---|---|
**erişim** | JWT, HS256 | 15 dakika | `HttpOnly` çerez | yok |
**yenileme** | opak, `crypto/rand` 32 bayt | 15 gün | `HttpOnly` çerez | özütü `sessions`'ta |

```
  giris
    |
    +--> Set-Cookie: access   (15 dk, Path=/)
    +--> Set-Cookie: refresh  (15 gun, Path=/api/v1/auth/refresh)
    |
    v
  her istek: access'in IMZASI dogrulanir, veritabanina gidilmez
    |
    | 15 dk sonra -> 401
    v
  POST /auth/refresh : yenileme ozutu bulunur, SILINIR, yenisi verilir
```

**Erişim jetonu veritabanına sorulmaz.** JWT'nin tek kazancı budur ve burada
gerçekten alınıyor: istek başına sorgu yok.

**Yenileme jetonu her kullanımda döner (rotation).** Kullanılan kayıt
**silinmez, "kullanıldı" olarak işaretlenir**; yerine yeni bir kayıt yazılır.
İşaretli kayıtlar süresi dolunca TTL index ile kalkar.

İşaretlemek şart: kayıt silinseydi yeniden kullanılan bir jeton ile hiç var
olmamış bir jeton birbirinden ayırt edilemezdi, ikisi de "bulunamadı" olurdu.
Hırsızlığı yakalayan şey tam bu ayrım.

**İşaretli bir yenileme jetonu ikinci kez gelirse o hesabın bütün oturumları
iptal edilir.** Bu durumun masum bir açıklaması yok: jeton ya çalınmış ya
kopyalanmış. Kullanıcı yeniden giriş yapar.

**Yenileme jetonu veritabanında açık durmaz, özütü durur.** Özüt için SHA-256
yeterli, bcrypt gerekmiyor — jeton 32 bayt rastgele, yani kaba kuvvetle
tahmin edilemez. Bcrypt'in yavaşlığı düşük entropili girdileri (şifre, altı
haneli kod) korumak için vardır; burada korunacak düşük entropi yok.

**Çerez ayarları:** `HttpOnly`, `Secure`, `SameSite=Strict`. Yenileme çerezi
yalnız `/api/v1/auth/refresh` yolunda gönderilir — sıradan bir istekle birlikte
ağa çıkmaz.

Kodda (`modules/identity/internal/api/cookie.go`):

```go
accessCookieName  = "snt_access"    Path: "/"
refreshCookieName = "snt_refresh"   Path: "/api/v1/auth/refresh"
```

`Secure` bayrağı yapılandırmadan geliyor (`auth.cookie_secure`), çünkü
geliştirmede `http://localhost` üzerinden çalışılıyor ve `Secure` çerez orada
hiç gönderilmezdi. Üretim ortamında `false` verilirse **uygulama açılmıyor**
(`TestInsecureCookieIsRefusedInProduction`).

**Tarayıcı dışı istemciler için `Authorization: Bearer` ikinci yol olarak
kabul edilir.** Sunucu erişim jetonunu önce çerezde, yoksa başlıkta arar:

```go
func readAccessToken(c fiber.Ctx) string {
    if token := c.Cookies(accessCookieName); token != "" {
        return token          // tarayıcı
    }
    ...Bearer öneki ayıklanır   // masaüstü / mobil
}
```

Sıra önemli: çerez önce bakılıyor, böylece tarayıcıda bir betik
`Authorization` başlığı ekleyerek çerezi atlayamıyor.
Masaüstü ve mobil istemci çerez yönetmek zorunda kalmıyor; tarayıcı ise jetona
JavaScript ile hiç dokunmuyor.

**İmza algoritması sabitlenir.** Jeton çözülürken yalnız `HS256` kabul edilir.
Algoritmayı jetonun kendi başlığından okumak, saldırganın `alg: none` yazarak
imzayı atlamasına yol açan bilinen bir hatadır.

**İmza anahtarı sırdır** ([ADR-0017](0017-yapilandirma.md)): ortam
değişkeninden okunur, `config.yaml`'a yazılmaz, en az 32 bayt olmak zorundadır
ve yoksa uygulama açılmaz.

**Jetonun içine kişisel veri yazılmaz.** Taşınan alanlar: `sub` (kullanıcı
kimliği), `jti`, `iat`, `exp`. E-posta ve kullanıcı ismi yazılmaz — JWT
şifrelenmiş değil, yalnız imzalı; içeriğini jetonu eline geçiren herkes okur.

Kodda tam olarak bu dört alan var ve başka hiçbir şey yok:

```go
jwt.RegisteredClaims{
    Subject:   userID,
    ID:        fmt.Sprintf("%s.%d", userID, now.UnixNano()),   // jti
    IssuedAt:  jwt.NewNumericDate(now),
    ExpiresAt: jwt.NewNumericDate(expiresAt),
}
```

Doğrulama tarafı da yalnız `Subject`'i okuyup dönüyor; jetondan başka hiçbir
bilgi alınmıyor. Alınsaydı o bilgi 15 dakika boyunca eskiyebilirdi — örneğin
kullanıcı ismi değiştiğinde jetondaki ad eski kalırdı.

**Çıkış yenileme kaydını siler ve iki çerezi de boşaltır.** Erişim jetonu
kalan ömrü boyunca (en çok 15 dakika) teknik olarak geçerlidir; bu bilinçli bir
bedeldir, aşağıda yazılı.

## Neden diğerleri değil

### ADR-0013'ün opak jetonunda kalmak

Çalışan, basit, iptal edilebilir bir tasarım. İstek başına bir `_id` sorgusu.

Elenme sebebi tek başına JWT değil, **taşıma**: `localStorage` açık kayıt
dünyasında kabul edilemez hâle geldi. Dürüst olmak gerekirse bu ADR'nin
güvenlik kazancının büyük kısmı çerezden geliyor, JWT'den değil. JWT'nin
kazancı performans: istek başına bir sorgu kalkıyor.

### JWT'yi `localStorage`'da taşımak

En yaygın öğretici kalıbı.

Elenme sebebi: iki yöntemin kötü yanlarını birleştiriyor. Jeton hem HTML
enjeksiyonuna açık hem iptal edilemez.

### Yenileme jetonunu da JWT yapmak (FullEntegre'nin yaptığı)

Tek mekanizma, tek kütüphane.

Elenme sebebi: yenileme jetonunun **zaten** veritabanında olması gerekiyor —
döndürmek, silmek ve yeniden kullanımı yakalamak için. Veritabanında duran bir
şeyi imzalamanın kazancı yok, yalnız ikinci bir doğrulama yolu ekliyor.

### Erişim jetonunu da iptal listesiyle iptal edilebilir yapmak

FullEntegre bunu yapıyor: her istekte `IsRevoked` sorgusu
(`modules/identity/internal/api/middleware.go`).

Elenme sebebi: JWT'nin tek avantajı olan "sorgu yapmamak" o satırla ödeniyor.
Böyle bir tasarımda JWT kullanmanın anlamı kalmıyor; ADR-0013 bunu zaten
öngörmüştü. FullEntegre için yanlış değil — orada jetonun içinde rol taşımak
ayrı bir kazanç. SmartNots'ta rol yok.

### Erişim jetonunu uzun ömürlü yapıp yenileme jetonunu hiç yazmamak

Tek jeton, tek çerez, daha az kod.

Elenme sebebi: iptal edilemeyen uzun ömürlü bir jeton, çalındığında haftalarca
çalışır. Çıkış da gerçek çıkış olmaz.

### Çerez yerine yalnız başlıkta kalıp XSS'i tamamen ADR-0021'e bırakmak

ADR-0013'ün yaptığı. `innerHTML` yasağı testle zorlanıyor, dolayısıyla savunma
gerçek.

Elenme sebebi: tek katmanlı savunma. Yasağın bir gün bir yerde ihlal edilmesi
hâlinde `HttpOnly` ikinci duvar olarak duruyor. Açık kayıtta bu ikinci duvar
gerekli.

## Sonuçlar

**İyi yönü**

- Jetona JavaScript erişemiyor; bir HTML enjeksiyonu açığı oturumu çalamıyor.
- CSRF `SameSite=Strict` ile kapanıyor ve yenileme çerezi yol kısıtlı.
- İstek başına veritabanı sorgusu yok.
- Çalınan bir yenileme jetonu ikinci kullanımda yakalanıyor ve bütün oturumlar
  iptal oluyor.
- Çıkış gerçek çıkış: yenileme kaydı siliniyor.
- Tarayıcı dışı istemci çerez yönetmiyor; başlık yolu duruyor.

**Bedeli**

- **Erişim jetonu en çok 15 dakika iptal edilemez.** Çıkış yapılmış bir
  kullanıcının elindeki jeton o süre boyunca geçerli. Kabul ediliyor: 15 dakika
  dar bir pencere ve alternatifi istek başına sorgu.
- İmza anahtarı sır olarak yönetiliyor; sızarsa bütün jetonlar taklit
  edilebilir. Anahtar değişince bütün oturumlar düşer.
- Çerez kullanımı `Secure` gerektiriyor, yani üretimde HTTPS zorunlu.
  Geliştirmede `localhost` muaf.
- Üç uç yerine dört: `login`, `logout`, `me`, `refresh`.
- İstemci tarafında 401 yakalayıp bir kez `refresh` deneyen merkezî bir katman
  yazılması gerekiyor. Yazılmazsa oturum sönünce kullanıcının yazdığı sessizce
  kaybolur.

**Koda bırakılan**

- Erişim jetonu ömrünün 15 dakika mı kalacağı — yapılandırmadan okunacak
  ([ADR-0017](0017-yapilandirma.md)).

  **Kod şöyle bağladı — 15 dakika kaldı ve ayardan geliyor.**
  `auth.access_token_ttl: 15m`, `auth.refresh_token_ttl: 360h` (15 gün).

- `sessions` kaydında kullanıcı aracısı (user agent) ve adres tutulup
  tutulmayacağı. Tutulursa "cihazlarım" özelliği mümkün olur; kişisel veri
  saklamak demek. Şimdilik tutulmuyor.

  **Kod şöyle bağladı — tutulmuyor.** `sessionDocument` altı alan taşıyor:
  `_id` (jetonun SHA-256 özütü), `userId`, `familyId`, `usedAt`, `expiresAt`,
  `createdAt`. Ne tarayıcı bilgisi ne IP adresi var.

  Sonucu: "cihazlarım" ekranı yazılamıyor ve çıkış yalnız o cihazı etkiliyor.
  Buna karşılık veritabanı kopyası sızsa bile oradan kimsenin nereden
  bağlandığı okunamıyor. Kişisel bir okuma defteri için doğru taraf bu.
