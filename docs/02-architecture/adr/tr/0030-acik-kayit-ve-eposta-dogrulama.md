# ADR-0030 — Açık kayıt ve e-posta doğrulama

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi
- **İlgili:** [ADR-0013](0013-kimlik-dogrulama-ve-oturum.md), [ADR-0017](0017-yapilandirma.md), [ADR-0020](0020-disa-ag-cagrisi-yasagi.md), [ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)

## Neyi değiştiriyor, neyi değiştirmiyor

**DEĞİŞEN —** ürün kapsamı: kayıt herkese açık. Önceki varsayım tek kişilik
kişisel bir kurulumdu; artık kayıt ekranı internete çıkıyor.

**DEĞİŞMEYEN —** [ADR-0020](0020-disa-ag-cagrisi-yasagi.md) **yürürlükte.** Bu
fazda gerçek e-posta gönderilmiyor, dolayısıyla arka uç internete çıkmıyor.
`net/http` ve `net/url` yasağı `modules/` ağacında duruyor ve testle zorlanıyor.
Gerçek gönderim geldiği gün ADR-0020 ayrıca tartışılacak.

> **O gün geldi: [ADR-0037](0037-posta-gonderimi.md).** Gerçek gönderim
> yazıldı ve ADR-0020 tartışıldı — arka uç artık **yapılandırmadan gelen tek
> bir posta sunucusuna** çıkıyor. `net/http` ve `net/url` yasağı aynen
> duruyor; açılan delik yalnız `net/smtp` ve yalnız tek bir dosyada
> (`TestSMTPLivesInExactlyOneFile` bunun nöbetçisi).

## Bağlam

Uygulama yayına hazırlanıyor ve kayıt ekranı herkese açık olacak. Bu üç yeni
sorun getiriyor:

**Sahte hesap.** Açık bir kayıt ucu, bir betikle saniyede yüzlerce hesap
açılmasına izin verir.

**E-posta sahipliği.** Kullanıcı başkasının adresini yazabilir. Not paylaşımı
e-posta adresine göre çalıştığı için bu önemli: doğrulanmamış bir adres, o adrese
yapılan paylaşımları ele geçirmek demek.

**Şifre deneme yükü.** Şifre bcrypt ile özütleniyor ve bcrypt kasten yavaş
(~100 ms). Sınırsız giriş denemesi hem şifre tahmini hem işlemci doldurma
saldırısıdır.

Buna karşılık gerçek e-posta göndermek bu fazda istenmiyor: ürün henüz üretimde
değil ve ADR-0020 arka ucun internete çıkmasını yasaklıyor.

## Karar

**Kayıt herkese açıktır.** Davet kodu, beyaz liste ya da yönetici onayı yok.

**Kayıt formu dört alan ve bir doğrulama kodu alır:**

```
  Kullanici Ismi    displayName
  Mail              email
  Sifre             password
  Sifre Tekrar      (yalniz istemcide karsilastirilir, sunucuya gitmez)

  [Dogrulama Kodu Gonder]  ->  kod kutusu acilir
  [Kaydol]
```

**Akış iki adımdır ve hesap ikinci adımda açılır:**

```
  1) POST /api/v1/auth/verification-codes   { email }
         -> email_verifications kaydi olusur, kod uretilir
         -> HESAP ACILMAZ

  2) POST /api/v1/auth/register             { displayName, email, password, code }
         -> kod dogrulanir
         -> HESAP SIMDI ACILIR, oturum cerezleri verilir
```

Hesabın ikinci adımda açılması zorunlu. Birinci adımda açılsaydı veritabanı
doğrulanmamış kayıtla dolar ve bir saldırgan başkasının e-posta adresini
"rezerve" ederek o adresle kayıt olunmasını engelleyebilirdi.

**`email_verifications` koleksiyonu:**

| Alan | Niçin |
|---|---|
`_id` | e-posta adresi — adres başına tek açık kod |
`codeHash` | kod açık saklanmaz |
`expiresAt` | TTL index, 10 dakika |
`attempts` | yanlış deneme sayacı |

> **`_id` iki parçalı oldu: e-posta + amaç.** Şifre sıfırlama eklendiğinde
> ([ADR-0037](0037-posta-gonderimi.md)) aynı adrese iki farklı sebeple kod
> gönderilebilir hâle geldi: kayıt ve sıfırlama. Tek anahtar kalsaydı
> sıfırlama kodu istemek, bekleyen kayıt kodunu silerdi.
>
> Koleksiyonda bugün yedi alan var: `_id`, `email`, `purpose`, `codeHash`,
> `attempts`, `expiresAt`, `createdAt`. `_id`, `email` ile `purpose`'tan
> türetiliyor (`verificationID(email, purpose)`).

**Kod altı hanedir ve `crypto/rand` ile üretilir.** `math/rand` kullanılmaz;
tahmin edilebilir dizi üretiyor.

**Kodun özütü bcrypt ile alınır.** Altı hane yalnızca bir milyon olasılık
demek; hızlı bir özüt (SHA-256) sızdığında saniyeler içinde geri çevrilir.
Yenileme jetonu için SHA-256 yeterliydi çünkü o 32 bayt rastgele
([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)); burada entropi düşük,
dolayısıyla yavaş özüt gerekiyor.

**En fazla beş yanlış deneme.** Beşinciden sonra kayıt silinir; yeni kod
istenmesi gerekir. Yoksa altı haneli kod çevrimiçi kaba kuvvetle kırılır.

**Kod gönderme sınırı:** aynı adrese 60 saniyede bir. Giriş ucunda da sınır
var: adres ve kaynak adres başına.

> **Mekanizma jeton kovası (token bucket), günlük kota değil.** Her sınır bir
> `Every` (bir jetonun ne kadarda dolduğu) ve bir `Burst` (kovanın kapasitesi)
> çiftinden oluşuyor (`modules/identity/module.go`):
>
> ```
>   kod isteme · e-posta başına     Every 60s   Burst 5
>   kod isteme · kaynak adres       Every  6s   Burst 10
>   giriş      · e-posta başına     Every 12s   Burst 5
>   giriş      · kaynak adres       Every  3s   Burst 20
> ```
>
> Okunuşu: bir kullanıcı art arda beş kod isteyebiliyor, sonrası dakikada
> bire düşüyor. Kova seçilmesinin sebebi, parmağı kayan gerçek bir
> kullanıcının ilk denemede duvara çarpmaması; "günde beş" olsaydı bir hata
> bütün günü kapatırdı.
>
> **İki eksenin ikisi birden gerekli.** Yalnız e-posta ile sınırlansaydı
> saldırgan her denemede farklı adres yazarak sınırı geçerdi; yalnız kaynak
> adresle sınırlansaydı ortak ağ arkasındaki masum kullanıcılar birbirini
> engellerdi.

**Gönderim bir arayüzün arkasındadır ve modu yapılandırma seçer:**

```yaml
auth:
  verification_mode: dev        # dev | smtp
  dev_code: "11111"
```

| Mod | Davranış |
|---|---|
`dev` | E-posta gönderilmez. Kod `dev_code`'dur. İstemci "kodu 11111 girin" uyarısı gösterir |
`smtp` | Gerçek e-posta gönderilir. **Bu fazda gövdesi yazılmaz**; seçilirse uygulama açılmaz |

> **`smtp` kipi yazıldı** ([ADR-0037](0037-posta-gonderimi.md)). Seçilince
> uygulama artık açılıyor ve gerçekten posta gönderiyor; uygulamanın bugün
> çalıştığı kip bu. Açılmama durumu yer değiştirdi: `smtp` seçili ama sunucu
> adresi, gönderen adresi, kullanıcı adı ya da şifre eksikse **modül
> kurulamıyor** ve uygulama açılmıyor.

**Kod koda gömülmez.** `dev` modun kodu yapılandırmadan gelir.

**`dev` modun üretime kaçması engellenir.** İki önlem:

1. Açılışta log'a uyarı düşer.
2. `app.environment` üretim değerindeyse ve mod `dev` ise **uygulama açılmaz**.
   Açılmayan bir uygulama, herkesin herhangi bir adresle hesap açabildiği bir
   uygulamadan iyidir ([ADR-0016](0016-yasam-dongusu.md)).

**Kod gönderme ucu adresin kayıtlı olup olmadığını söylemez.** Yanıt her
durumda aynıdır. Kayıt ucu ise kodu doğru girene "bu adres zaten kayıtlı" der —
o noktada kişi posta kutusuna erişebildiğini kanıtlamış olur, dolayısıyla bilgi
sızması değil.

Bu özellik `dev` modda geçerli değildir: kod sabit olduğu için kimse bir şey
kanıtlamıyor. Üretimde `dev` modun yasak olmasının ikinci sebebi bu.

**Şifre kuralları:** en az 10, en çok 72 bayt. Üst sınır bcrypt'in kendi
sınırıdır — bcrypt 72 bayttan sonrasını sessizce atıyor, dolayısıyla sınır
açıkça konuyor ve daha uzun şifre reddediliyor.

**Kullanıcı ismi** 2–50 karakter, görüntüleme amaçlı, tekil değil. Giriş
e-posta ile yapılır; iki kullanıcının aynı ismi taşıması sorun değil.

**Şifre tekrarı sunucuya gönderilmez.** İki alanın eşitliği bir form
doğrulamasıdır, iş kuralı değil.

## Neden diğerleri değil

### Doğrulama olmadan kayıt

Form dolduruldu, hesap açıldı. En az kod.

Elenme sebebi: e-posta sahipliği kanıtlanmıyor. Paylaşım adrese göre çalıştığı
için başkasının adresiyle açılan hesap, o adrese gelen paylaşımları alır.

### Kullanıcıyı `emailVerified: false` ile açıp sonra işaretlemek

Yaygın kalıp. Kayıt tek adım olur, doğrulama sonra yapılır.

Elenme sebebi iki tane: veritabanı doğrulanmamış kayıtla doluyor ve bir
saldırgan başkasının adresini rezerve ederek gerçek sahibinin kayıt olmasını
engelliyor. Ayrıca "doğrulanmamış kullanıcı neyi yapabilir" sorusu her uçta
yeniden cevaplanmak zorunda kalıyor.

### Doğrulama kodu yerine bağlantı (magic link)

Posta kutusuna tıklanabilir bağlantı göndermek. Kullanıcı kod kopyalamıyor.

Elenmedi, **ertelendi**. Kullanıcının istediği akış kod kutusu. Bağlantı ayrıca
e-posta istemcisinin bağlantıyı önceden açmasına karşı ek önlem gerektiriyor.

### Kodu doğrudan koda gömmek (`if code == "11111"`)

İstenen davranışın en kısa yolu.

Elenme sebebi: gerçek kayıt açıldığı gün o satır orada kalır ve herkes herhangi
bir adresle hesap açar. Bu, en sessiz biçimde üretime kaçan hata türü.
Yapılandırma + üretimde açılmama engeli bunu mekanik olarak kapatıyor.

### CAPTCHA eklemek

Bot kaydını azaltıyor.

Elenme sebebi: hepsi dışa ağ çağrısı gerektiriyor
([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)) ve kullanıcının verisini üçüncü bir
tarafa gönderiyor. Hız sınırı bu fazda yeterli.

### Kapalı kayıt (davet kodu)

Sahte hesap sorununu tamamen çözüyor.

Elenme sebebi: istenen şeyin tersi. Uygulama herkese açılıyor.

## Sonuçlar

**İyi yönü**

- Doğrulanmamış hesap hiç oluşmuyor; veritabanında yarım kayıt yok.
- E-posta sahipliği kanıtlanıyor, dolayısıyla paylaşım adresine güvenilebiliyor.
- `dev` modun üretime kaçması kodla engelliyor, dikkatle değil.
- Arka uç hâlâ internete çıkmıyor; ADR-0020 bozulmadan duruyor.
- Kod kaba kuvvetle kırılamıyor: beş deneme, on dakika, yavaş özüt.

**Bedeli**

- Kayıt iki istek: önce kod, sonra kayıt. Arayüz bunu taşımak zorunda.
- `email_verifications` ikinci bir koleksiyon ve kendi TTL index'i.
- Gerçek e-posta günü ayrı iş: SMTP istemcisi, ADR-0020 tartışması, gönderim
  hatasında ne olacağı, yerel bir posta yakalayıcıyla test düzeni.
- Hız sınırı durumu bellekte tutuyor; tek kurulum olduğu için yeterli, ama iki
  kopya çalıştırılırsa sınır kopya başına uygulanır.
- `dev` modda kimse e-posta sahipliğini kanıtlamıyor; bu fazda açılan hesaplar
  gerçek sayılmaz.

**Koda bırakılan**

- Hız sınırının `pkg` altında ortak bir ara katman mı olacağı yoksa `identity`
  içinde mi duracağı. Şimdilik yalnız `identity` kullanıyor.

  **Kod şöyle bağladı — `identity` içinde kaldı.**
  `identity/internal/infrastructure/rate_limiter.go` ve onu uçlara bağlayan
  `identity/internal/api/rate_limit.go`. `pkg/` altına taşınmadı çünkü ikinci
  bir kullanıcısı çıkmadı; defter uçlarında hız sınırı yok.

  Bunun bilinen bir sınırı var ve kodda yazılı: sınır **bellekte** tutuluyor.
  Uygulama yeniden başlayınca sıfırlanıyor ve iki kopya çalıştırılırsa sınır
  kopya başına uygulanıyor. Tek kurulum olduğu için kabul edilen bedel.

- `app.environment` ayarının adı ve kabul ettiği değerler.

  **Kod şöyle bağladı.** Anahtar `app.environment`, kabul edilen iki değer
  `development` ve `production`; başka bir değer verilirse yapılandırma hata
  dönüyor (`TestInvalidEnvironmentReturnsError`). `production` seçiliyken iki
  şey uygulamayı açtırmıyor: `verification_mode: dev`
  (`TestDevVerificationModeIsRefusedInProduction`) ve `cookie_secure: false`
  (`TestInsecureCookieIsRefusedInProduction`).
