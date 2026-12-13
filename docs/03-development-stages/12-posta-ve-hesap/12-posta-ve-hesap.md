# 12 — Posta gönderimi ve hesap sayfası

Change: `12-mail-and-account`. Yeni ADR:
[ADR-0037](../../02-architecture/adr/tr/0037-posta-gonderimi.md).

İki iş bir arada: doğrulama kodunun gerçekten e-postayla gitmesi, ve kullanıcının
kendi hesabını görüp yönetebildiği bir sayfa.

İkisi aynı change'te çünkü aynı yere bakıyorlar. "Şifremi unuttum" akışı posta
gönderimi olmadan kurulamıyor — kod bir yerden gelmek zorunda — ve şifre
değiştirme ile şifre sıfırlama aynı iki kuralı paylaşıyor: mevcut şifrenin
sorulması ve oturumların düşmesi.

## Ne bitti

```
posta gondericisi (net/smtp, TEK dosya)         BITTI
yapilandirma: smtp_host/port/from + env sirlari BITTI
acilista baglanti denemesi, kurulmazsa acilmaz  BITTI
kimlik bilgisi log'a ve hataya girmiyor         BITTI
gonderime zaman asimi                           BITTI
dogrulama kodunun AMACI (register/password-reset) BITTI
sifremi unuttum: kod isteme + sifirlama         BITTI
sifirlama BUTUN oturumlari dusuruyor            BITTI
sifirlama dev kipinde kapali                    BITTI
sifre degistirme: mevcut sifre + yeni sifre     BITTI
degistirme DIGER oturumlari dusuruyor           BITTI
defter ozeti sorgusu (dort sayi)                BITTI
ayarlar menusu: hesap ayarlari + ayri zeminde cikis BITTI
hesap sayfasi: sol menu, iki gorunum            BITTI
sifre degistirme formu                          BITTI
```

Ekranda çalışan hâli:

```
dişli -> [Hesap ayarlari] [Tema ayarlari] [Cikis (kirmizi zemin)]

/hesap
  sol menu            sag taraf
  ----------          ---------------------------------
  Kullanici bilgileri Ad, E-posta (salt okunur)
                      "adres hesabin kimligi, degismez"
                      Sifre degistir:
                        [mevcut] [yeni] [yeni tekrar]
  Defter ozeti        Not 12  Konu basligi 4
                      Aciklama 37  Etiket 9

/forgot-password
  [e-posta] -> [Dogrulama kodu gonder]
  -> [kod] [yeni sifre] [yeni sifre tekrar]
  -> [Sifremi degistir] -> girise doner, oturum ACILMAZ
```

## ADR-0020'nin düşen maddesi

ADR-0020 "arka uç internete **hiç** çıkmaz" diyordu. Gerçek posta gönderimi bunu
düşürüyor. Düşen **yalnız o madde**; ADR-0020'nin geri kalanı yürürlükte:

| Kural | Durum |
|---|---|
Kullanıcının verdiği adrese istek atılmaz | **yürürlükte** |
`titlefetch` yok, `pkg/httpclient` yok | **yürürlükte** |
Dil modeline çağrı yok | **yürürlükte** |
`http.Client` / `http.Get` / `http.NewRequest` yasağı ve testi | **yürürlükte** |
"Hiçbir yere çıkmaz" | **düştü** — tek bir posta sunucusuna çıkıyor |

Gönderim **SMTP**, HTTP API değil. Sebebi mekanik: `http.Client` yasağının testi
yerinde kalıyor ve sağlayıcı değiştirmek yalnız yapılandırma değişikliği oluyor.

## Üç karar

### 1. `smtp` kodu tek dosyada, ve bunu bir test zorluyor

`net/smtp` dizgesi yalnız `verification_sender_smtp.go` içinde geçebilir;
`modules/arch_test.go` bunu sınıyor. Test gerçekten çalışıyor: yazılırken
`clock.go` dosyasına geçici bir `net/smtp` import'u eklenip testin kırmızıya
döndüğü görüldü.

Neden gerekli: gönderim kodu dağılırsa "posta nereye gidiyor" sorusunun cevabı
beş dosyaya yayılır ve kimlik bilgisinin nereden okunduğu takip edilemez hâle
gelir.

### 2. Doğrulama kodunun bir AMACI var

Kayıt kodu ile şifre sıfırlama kodu **ayrı kayıtlar**. Kayıt `_id`'si artık
`purpose + ":" + email`.

Tek kayıt olsaydı: kullanıcı şifresini sıfırlamak için kod ister, bu arada bir
yerde kayıt kodu istenir ve sıfırlama kodu sessizce ölür. Daha kötüsü, kayıt için
üretilmiş bir kod şifre sıfırlamada kabul edilirdi.

### 3. Şifre değiştirince diğer oturumlar düşüyor — nasıl

"Şunu koru, ötekileri sil" diyebilmek isteği yapan oturumun kimliğini bilmeyi
gerektirir. O kimlik yenileme jetonunun özütü ve yenileme çerezi **yalnız**
`/auth/refresh` yoluna gidiyor ([ADR-0029](../../02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)),
yani şifre ucuna hiç ulaşmıyor.

Çerezin yolunu genişletmek on beş günlük bir jetonu her isteğe bindirmek olurdu.
Onun yerine: **bütün** oturumlar siliniyor, sonra bu istek için **yeni** bir
oturum açılıyor ve jetonları çereze yazılıyor. Dışarıdan görünen davranış
spec'in istediği: öteki cihazlar düşüyor, bu tarayıcı açık kalıyor.

## Testin yakaladığı gerçek hata

`ErrCurrentPasswordInvalid` ilk yazımda **401** dönüyordu — "yetkisiz" semantik
olarak doğru görünüyordu.

İstemci her 401'i "oturum söndü" sayıyor: önce sessizce yenilemeyi deniyor,
olmazsa kullanıcıyı giriş ekranına atıyor (`api/client.js`). O dal yerinde ve
gerekli — erişim çerezi söndüğünde sunucu "jeton yok" diyor, yani 401 gerçekten
oturum sönmesinin işareti.

Sonuç: kullanıcı mevcut şifresini **bir kez** yanlış yazdığında uygulamadan
atılıyordu. Hatayı ürün kodu değil, hesap sayfasının çizim testi gösterdi —
beklenen uyarı yerine ekranda giriş sayfası vardı.

Düzeltme: **400**. İki test nöbetçi duruyor; biri sunucuda ("401 dönmemeli"),
biri istemcide ("400 gelince form açık kalıyor").

## Dosyalar

Arka uç — kimlik:

```
modules/identity/internal/
  infrastructure/verification_sender_smtp.go   SMTP gondericisi (TEK dosya)
  domain/verification.go                       Purpose alani
  application/command/code_consumer.go         kod dogrulamanin ortak adimi
  application/command/request_password_reset_handler.go
  application/command/reset_password_handler.go
  application/command/change_password_handler.go
  api/server.go                                 /auth/password-reset-codes
                                                /auth/password-reset
                                                /account/password
```

Arka uç — notlar:

```
modules/notes/internal/
  application/desk_summary.go                  ozet port'u
  infrastructure/desk_summary.go               uc koleksiyon, iki sorgu
  application/query/get_desk_summary_handler.go
  api/server.go                                 GET /notes/summary
```

İstemci:

```
src/pages/ForgotPasswordPage.jsx    sifremi unuttum, iki adim
src/pages/AccountPage.jsx           hesap sayfasi, sol menu, iki gorunum
src/ui/AccountMenu.jsx              hesap ayarlari girisi, ayri zeminde cikis
src/api/auth.js                     requestPasswordReset, resetPassword,
                                    changePassword
src/api/notes.js                    summary
src/routes.jsx                      /forgot-password, /hesap
```

## Uçlar

| Uç | Oturum | Hız sınırı |
|---|---|---|
`POST /auth/password-reset-codes` | hayır | kod isteme |
`POST /auth/password-reset` | hayır | giriş |
`POST /account/password` | **evet** | giriş |
`GET /notes/summary` | **evet** | — |

Şifre değiştirme `/auth` altında **değil**. Koruma tablosu `/api/v1/auth`
önekini komple serbest bırakıyor; uç oraya konsaydı tabloya bir istisna satırı
girerdi ve bir sonraki okuyan "auth serbest" kuralına bakıp ucun korumasız
olduğunu sanırdı. `/account` öneki tablonun varsayılan **korumalı** dalına
düşüyor.

## Doğrulama

```
gofmt -l .                                       bos
go vet ./...                                     temiz
go test ./... -timeout 40m                       geciyor
npx vitest run                                   646 test gecti
npm run build                                    geciyor
openspec validate "12-mail-and-account" --strict   valid
uctan uca surucu (dev kipi)                      25 kontrol, 0 hata
smtp kipinde acilis + gercek Gmail gonderimi     elle dogrulandi
```

`-timeout` olmadan koşmuyor: `notes/internal/infrastructure` paketi gerçek
MongoDB konteynerine karşı koşuyor. Bu change yazılırken soğuk başlangıçta 617
saniye sürüp Go'nun 10 dakikalık varsayılanını aştı ve çıktı bir panik yığını
olarak düştü; imaj sıcakken aynı paket 393 saniyede geçti. Hata değil, süre.

## Change dışında bulunan iki eksik

Tarayıcıda elle kontrol için uygulama ayağa kaldırılırken çıktılar. İkisi de
bu change'in konusu değildi; burada kayda geçiyorlar.

**`web` servisi `docker-compose.yml`'de yoktu.** `frontend/Dockerfile` ve
`frontend/nginx.conf` depoda duruyordu ama compose yalnız `mongo` ve `api`
tanımlıyordu — yani `docker compose up` sonrası tarayıcıda açılacak bir adres
yoktu. ADR-0028 üç servis diyor; eksik olan compose'du. Eklendi, portu
`WEB_PORT` (varsayılan 18091).

**İstemci imajı makinedeki `node_modules` ile derleniyordu.**
`frontend/.dockerignore` yoktu, dolayısıyla `COPY . .` adımı makinedeki
`node_modules`'ü konteynerin kendi kurduklarının üzerine yazıyordu. İki bedeli
vardı: derleme dakikalarca sürüyordu, ve imaj makinede ne varsa onunla
derleniyordu — bazı npm paketleri işletim sistemine göre derlenmiş ikili dosya
taşıyor ve Windows'ta kurulmuş bir paket Alpine konteynerinde çalışmıyor.

`.dockerignore` eklendi; kurulum `npm install` yerine **`npm ci`** oldu ve
`package-lock.json` imaja kopyalanıyor. `npm install` package.json'daki
aralıkları yeniden çözüyor, yani imaj test edilenden farklı sürümlerle
derlenebiliyordu.

## Tarayıcıda bulunan üçüncü hata: kimlik ucunda 401

Elle kontrol sırasında giriş "istek başarısız" dedi. Asıl sebep o an
konteynerlerin yeniden başlatılmasıydı, ama mesajın kendisi iki gerçek hatayı
ortaya çıkardı.

**1. Giriş ucundaki 401 "oturum söndü" sanılıyordu.**

`api/client.js` her 401'de sessiz yenileme deniyor ve başarısız olursa oturumu
kapatıyor. Dal yerinde — erişim çerezi söndüğünde sunucu "jeton yok" diyor.
Ama giriş, kayıt ve şifre sıfırlama uçlarında 401 bambaşka bir şey söylüyor:
**yazdığın bilgi yanlış**. O uçlar zaten oturum açmak için çağrılıyor.

Bedeli teorik değil: yenileme jetonu tek kullanımlık ve dönüyor, işaretli bir
jeton ikinci kez gelirse sunucu bunu hırsızlık sayıp hesabın **bütün**
oturumlarını düşürüyor (ADR-0029). Yani başka bir sekmede oturumu açıkken
giriş sayfasında şifresini yanlış yazan kullanıcı, çalışan oturumunu da
kaybedebilirdi. Ayrıca hiç oturumu olmayan ziyaretçiye "oturumunuz doldu"
uyarısı çıkıyordu.

Düzeltme: altı kimlik ucu listelendi ve onlarda 401 doğrudan çağırana
dönüyor. Korunan uçlarda sessiz yenileme aynen çalışmaya devam ediyor; üç test
nöbetçi.

**2. Hata mesajı sunucu yanıt veremediğinde anlamsızdı.**

`ApiError` bir mesaj bulamadığında "istek başarısız" yazıyordu. Kullanıcı
şifresini mi yanlış yazdığını, yoksa sunucunun mu kapalı olduğunu anlayamıyordu
— oysa birinde yazdığını düzeltmesi, ötekinde beklemesi gerekiyor.

Mesaj artık duruma göre ayrışıyor: ağa hiç çıkılamadığında "Sunucuya
ulaşılamadı", 5xx'te "Sunucu şu an yanıt veremiyor". Ayrıca `fetch`'in
fırlattığı ağ hatası yakalanıyor — yakalanmasaydı kullanıcıya tarayıcının
İngilizce "Failed to fetch" yazısı görünürdü.
