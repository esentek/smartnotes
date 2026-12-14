# ADR-0037 — Posta gönderimi ve ADR-0020'nin birinci cümlesi

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-13
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0020](0020-disa-ag-cagrisi-yasagi.md),
  [ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md),
  [ADR-0017](0017-yapilandirma.md), [ADR-0027](0027-guvenlik-tabani.md)

## Bağlam

Uygulama kendi kiralanan sunucusunda çalışacak ve web üzerinden erişilecek.
Bu, e-posta doğrulamasını zorunlu kılıyor — tercih değil, önkoşul:

[ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md) `app.environment` üretim
değerindeyken `verification_mode: dev` ise uygulamanın **açılmamasını**
emrediyor. Yani sunucuya çıkmak `smtp` kipini gerektiriyor ve o kipin gövdesi
hiç yazılmadı.

Gerçek e-posta göndermek bir ağ bağlantısı açmak demek.
[ADR-0020](0020-disa-ag-cagrisi-yasagi.md)'nin birinci cümlesi ise şöyle:

> **Arka uç internete hiç çıkmaz.**

Bu cümle kategorik ve bugünkü ihtiyaçla çatışıyor. ADR-0030 bu günü zaten
öngörmüş ve "ADR-0020 tartışması" diye not düşmüştü.

Çatışan şey cümlenin **mutlaklığı**, özü değil. ADR-0020 bir kazadan doğdu:
ilk sürümde uygulama kullanıcının verdiği adrese istek atıyordu ve bu bir
güvenlik açığıydı (SSRF). O tehlike kullanıcı girdisinin ağ hedefini
belirlemesinden geliyordu. Yapılandırmadan gelen sabit bir posta sunucusuna
bağlanmak bu tehlikeyi taşımıyor.

## Karar

**ADR-0020'nin "arka uç internete hiç çıkmaz" maddesi düşüyor.** Yerine şu
geçiyor:

> Arka uç yalnızca **yapılandırmadan gelen tek bir posta sunucusuna** çıkar.
> Başka hiçbir dışa bağlantı açılmaz.

**ADR-0020'nin geri kalan maddeleri aynen yürürlükte.** Düşmeyenler:

- Kullanıcının verdiği bir adrese istek atan kod yazılmaz.
- `titlefetch` paketi ve `fetch-title` ucu geri gelmez; kaynak linki yalnızca
  künyedir.
- `pkg/httpclient` yazılmaz.
- Uygulama içinden dil modeli (LLM) API'si çağrılmaz.
- `modules/` ağacında `http.Client`, `http.Get`, `http.NewRequest` yasağı ve
  onu zorlayan test **olduğu gibi kalır**.

**Protokol SMTP, HTTP API değil.** Gönderim stdlib `net/smtp` ile yapılır.

**Hedef kullanıcı girdisinden türetilmez.** Sunucu adresi, port, kullanıcı adı
ve şifre yalnızca yapılandırmadan gelir. İstekten gelen hiçbir değer bağlantı
hedefini etkilemez. Alıcı adresi kullanıcıdan gelir ama o bir **hedef değil**,
mesajın içeriğidir.

**Kimlik bilgisi ortam değişkeninden gelir** ([ADR-0017](0017-yapilandirma.md)),
log'a yazılmaz, hata mesajında geçmez
([ADR-0027](0027-guvenlik-tabani.md)).

**`smtp` kipinde bağlantı açılışta denenir.** Kurulamıyorsa uygulama açılmaz.

Deneme **yapıcının içinde** yapılıyor: `NewSMTPVerificationSender` sunucuya
bağlanıp kimlik doğruluyor, bağlantıyı kapatıyor ve ancak başarılıysa nesneyi
dönüyor. Ayrı bir "sağlık kontrolü" adımı yazılmadı — yazılsaydı çağırmayı
unutmak mümkün olurdu. Modül kurulumu hata dönünce `main.go` uygulamayı
açmıyor ([ADR-0016](0016-yasam-dongusu.md)).
Sessizce çalışıp posta göndermeyen bir uygulama, açılmayan bir uygulamadan
kötüdür: kullanıcı kod bekler, kod hiç gelmez ve kimse sebebini bilmez
([ADR-0016](0016-yasam-dongusu.md)).

**`dev` kipi kalıyor.** Geliştirme ve test onunla yürüyor; üretimde yasak oluşu
ADR-0030'daki gibi devam ediyor.

## Neden diğerleri değil

### HTTP API'li bir sağlayıcı (Resend, SendGrid, Mailgun)

Modern sağlayıcıların birincil arayüzü HTTP. Kurulumu SMTP'den kolay ve
teslimat raporları daha iyi.

Elenme sebebi iki tane. Birincisi: `modules/` ağacındaki `http.Client` yasağı
ve onu zorlayan test de düşerdi. O test ADR-0020'nin yaptırımı ve bu kararın
**değiştirmek istemediği** kısmı. İkincisi: sağlayıcıyı değiştirmek kod
değişikliği gerektirirdi. SMTP'de sağlayıcı değişimi yapılandırmadan ibaret —
Gmail'den Brevo'ya geçmek dört ortam değişkeni.

### Kendi posta sunucusunu kurmak (postfix vb.)

Dışa bağımlılık olmazdı ve ADR-0020'ye hiç dokunulmazdı.

Elenme sebebi teslimat. Yeni bir sunucu adresinden gönderilen posta çoğu
sağlayıcıda spam'e düşüyor; SPF, DKIM ve DMARC kayıtları kurulsa bile adresin
itibarı zamanla oluşuyor. Tek kullanıcılı bir defter için haftalarca süren bir
işletme işi.

### Doğrulamayı tamamen kaldırmak

Kayıt sırasında e-posta sahipliği hiç kanıtlanmasaydı posta gönderimine gerek
kalmazdı.

Elenme sebebi: uygulama dışarı açık bir sunucuda duracak. Doğrulama olmadan
herkes herhangi bir adresle hesap açabilir, üstelik "şifremi unuttum" akışının
dayanağı da kalmaz.

### ADR-0020'yi yerinde düzeltmek

Birinci cümleyi silip yenisini yazmak en kısa yoldu.

Elenme sebebi kuralın kendisi ([ADR-0001](0001-adr-sablonu.md)): yaşamış bir
ADR yerinde düzeltilmez. ADR-0020'ye dayanan kod, commit ve tamamlanmış change
var — `titlefetch` kaldırıldı, yasak testi yazıldı, dil notu onun üstüne
kuruldu. Gövdesi değiştirilseydi o kararların niçin öyle alındığı okunamaz
hâle gelirdi.

## Sonuçlar

**İyi yönü**

- Uygulama kendi sunucusuna çıkabiliyor; ADR-0030'un üretim kilidi artık bir
  duvar değil.
- "Şifremi unuttum" akışının önü açıldı: ADR-0030 onu `dev` kipinde geçersiz
  sayıyordu.
- Yasağın özü duruyor. Kullanıcı girdisi hâlâ hiçbir ağ hedefini
  belirleyemiyor; `http.Client` yasağı ve testi yerinde.
- Sağlayıcı değişimi yapılandırmadan ibaret.

**Bedeli**

- Arka ucun artık bir dışa bağlantısı var. "Hiç çıkmaz" diyen tek cümlelik
  güvence yerini "tek hedefe çıkar"a bıraktı; bu ikincisi okunurken dikkat
  istiyor.
- Açılış artık posta sunucusuna bağlı: sağlayıcı erişilemezse uygulama
  açılmıyor. Bilinçli tercih ama bir bağımlılık.
- Kimlik bilgisi yönetimi girdi. Uygulama şifresi sızarsa gönderim hakkı
  başkasının eline geçer.
- Gönderim gecikmesi kullanıcıya yansıyor: kod isteme ucu artık ağ bekliyor.

**Koda bırakılan**

- Gönderimin istek içinde mi yoksa arka planda mı yapılacağı. İstek içinde
  yapmak basit ama SMTP yavaşsa kullanıcı bekliyor; arka plana almak bir kuyruk
  ve "gönderilemedi" durumunu yönetmeyi gerektiriyor.

  **Kod şöyle bağladı — istek içinde.** Kod isteme ucu postayı gönderip
  sonucunu bekliyor. Kuyruk yazılmadı çünkü kuyruk "gönderilemedi" durumunu
  **görünmez** yapardı: istek 200 döner, kullanıcı kodu bekler, kod hiç gelmez
  ve kimse sebebini bilmez. İstek içinde gönderince gönderim hatası doğrudan
  kullanıcıya dönüyor.

  Bedeli ölçülü tutuldu: zaman aşımı 10 saniye, yani en kötü hâlde kullanıcı o
  kadar bekliyor.

- Zaman aşımı değerleri.

  **Kod şöyle bağladı — 10 saniye, sabit.** `smtpTimeout` yapılandırmadan
  gelmiyor; kurulum başına değişen bir değer değil ve ayar listesini uzatmanın
  karşılığı yok. Sınır olmak zorunda: yanıt vermeyen bir posta sunucusu, zaman
  aşımı yoksa isteği süresiz bekletir.

- Mesajın gövdesi: düz metin mi, HTML mi. Düz metin yeterli görünüyor.

  **Kod şöyle bağladı — düz metin.** `Content-Type: text/plain; charset=UTF-8`.
  HTML gövdenin karşılığı yok: mesaj bir koddan ve iki cümleden ibaret.

  Bir ayrıntı burada not edilmeli: **konu satırı ASCII** (`SmartNots dogrulama
  kodu`), gövde ise tam Türkçe. Sebep biçimsel — posta başlıkları doğrudan
  Türkçe karakter taşıyamıyor, RFC 2047 kodlaması gerekiyor. Gövdede
  `charset=UTF-8` bildirildiği için orada sorun yok. Konu satırını da
  düzeltmek ayrı ve küçük bir iş.
