# ADR-0020 — Dışa ağ çağrısı yasağı

> **Bir maddesi [ADR-0037](0037-posta-gonderimi.md)'ye taşındı:** "Arka uç
> internete **hiç** çıkmaz" cümlesinin mutlaklığı. Yerine "yalnızca
> yapılandırmadan gelen tek bir posta sunucusuna çıkar" geçti. Sebep:
> uygulama kendi sunucusuna çıkıyor ve
> [ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md) üretimde `dev` doğrulama
> kipini yasakladığı için gerçek e-posta zorunlu hâle geldi.
>
> Bu ADR'nin **geri kalanı yürürlükte**: kullanıcının verdiği adrese istek
> atılmaması (asıl güvenlik kuralı), `titlefetch` ve `fetch-title` ucunun geri
> gelmemesi, kaynak linkinin yalnızca künye olması, `pkg/httpclient`
> yazılmaması, uygulama içinden dil modeli çağrılmaması, ve `modules/`
> ağacındaki `http.Client` / `http.Get` / `http.NewRequest` yasağı ile onu
> zorlayan test. Gövdeye dokunulmadı.

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi
- **İlgili:** [ADR-0021](0021-istemci-guvenligi.md), [ADR-0027](0027-guvenlik-tabani.md)

## Bağlam

İlk sürümde arka uçta bir dışa çağrı vardı: not eklenirken kaynak linki
verildiğinde sunucu o adrese gidiyor, HTML'i indiriyor ve `<title>` etiketinden
notun adını çıkarıyordu (`internal/infra/titlefetch`).

Bu özellik **hiç istenmemişti.** Arşivdeki ilk proposal'da yazan tek şey şu:

> "**Not** eklenir: isteğe bağlı kaynak linki, isteğe bağlı yapıştırılmış gövde,
> sonradan zenginleştirme."

Başlık çekmekten söz yok. Spec'e ise şu madde girmiş:

> "Adres verildiğinde sistem sayfa başlığını almayı MUST dener."

`design.md` dosyasında konu hiç geçmiyor — sıfır satır. Yani davranış
proposal'da yoktu, tasarımda tartışılmadı, spec'te `MUST` oldu ve kod yazıldı.

Sonuçları iki tane. Birincisi işlevsel: kullanıcı zaten o sayfada, adını da
linkini de kendisi kopyalayabiliyor; sunucunun aynı sayfayı yeniden indirmesinin
hiçbir karşılığı yok. İkincisi güvenlik: kullanıcının verdiği adrese sunucunun
gitmesi bir **SSRF** (server-side request forgery — sunucu tarafı istek
sahtekârlığı) açığıdır.

SSRF şöyle çalışıyor. Sunucunun ağı kullanıcının ağından farklıdır; sunucu,
kullanıcının erişemeyeceği yerlere erişebilir:

```
  Kullanıcı:  POST /api/notes/fetch-title
              { "url": "http://127.0.0.1:27017" }
                        ^^^^^^^^^^^^^^^^^^^^^ sunucunun kendi MongoDB'si

  Sunucu:     o adrese gider, cevabı okur, kullanıcıya döner
```

Bulutta çalışıyorsa `http://169.254.169.254/...` — makine kimlik bilgilerinin
durduğu adres. Yönlendirme de sinsi: kamuya açık bir adres `302` ile iç bir
adrese yönlendirebiliyor, dolayısıyla yalnızca ilk adresi kontrol etmek
yetmiyor.

## Karar

**Arka uç internete hiç çıkmaz.** Kullanıcının verdiği bir adrese istek atan kod
yazılmaz.

**`titlefetch` paketi, `POST /api/notes/fetch-title` ucu ve `TitleFetcher`
arayüzü kaldırılır.**

**`pkg/httpclient` paketi yazılmaz.** Çağıranı olmayan paket açılmaz.

**Kaynak linki yalnızca künyedir.** Saklanır ve not sayfasında tıklanabilir
biçimde gösterilir; içeriği çekilmez. Not adını ve gövdeyi kullanıcı girer.

Spec'teki madde şöyle olur:

```
  Kaynak adresi yalnızca saklanır ve not sayfasında açılabilir biçimde
  gösterilir. Sistem bu adrese istek atmaz.
```

**Uygulama içinden dil modeli (LLM) API'si çağrılmaz.** Bu yasak ilk
proposal'da zaten vardı ve burada da geçerlidir. Skill çıktısını kullanıcı kendi
aracında üretir ve yapıştırır; uygulama yalnızca etiketleri tanıyıp forma çevirir.

**Tarayıcıdaki video gömme bu yasağın dışındadır.** Açıklamaya yazılan
YouTube/Vimeo linki için **kullanıcının tarayıcısı** bir `iframe` çiziyor; sunucu
YouTube'a gitmiyor. Bu özellik ilk proposal'da açıkça var ve kalıyor.

**Yasağın yaptırımı test ile konur.** İlk sürümde bunun bir örneği zaten vardı
(`TestAyrisitiriciDisAPICagirmaz`, yasaklı dizgeleri tarıyor). Aynı yaklaşım
genişletilir: `modules/` ağacında `http.Client`, `http.Get`, `http.NewRequest`
geçen bir dosya varsa test kırmızıya düşer.

> **Kodda dizge taraması yerine import yasağı kondu** — daha sıkı bir yaptırım.
> `modules/arch_test.go` içindeki `forbidOutboundNetwork()` iki paketi birden
> yasaklıyor:
>
> ```go
> "net/http": "arka uç internete çıkmaz (ADR-0020); " +
>     "sunucu tarafı için Fiber kullanılır",
> "net/url":  "dışa ağ çağrısı yasak olduğu için adres çözümlemeye " +
>     "ihtiyaç yok (ADR-0020)",
> ```
>
> Dizge taramasından niçin daha iyi: `http.Get` yazmayan ama `net/http`
> import eden bir dosya dizge taramasından geçerdi. Paket import edilemiyorsa
> o paketin hiçbir fonksiyonu çağrılamıyor — yasak bütün biçimleri kapsıyor.
> Yasak `api/`, `application/`, `infrastructure/` katmanlarının üçünde de
> geçerli.
>
> [ADR-0037](0037-posta-gonderimi.md)'nin açtığı tek delik için ikinci bir
> nöbetçi var: `TestSMTPLivesInExactlyOneFile`, `net/smtp` import eden tek
> dosyanın `verification_sender_smtp.go` olduğunu doğruluyor ve o dosyanın
> hâlâ yerinde durduğunu ayrıca kontrol ediyor — taşınsaydı test sessizce boş
> geçer ve nöbetçi görevini bırakırdı.

## Neden diğerleri değil

### Başlık çekmeyi SSRF korumasıyla sürdürmek

Özelliği bırakıp güvenliği eklemek: DNS çözümleyip çıkan IP'yi özel aralıklara
karşı kontrol etmek, her yönlendirmede tekrar kontrol etmek, yanıt boyutunu ve
içerik türünü sınırlamak.

Bu yapılabilir ve yaklaşık otuz satır. Elenme sebebi bedel-fayda dengesi:

```
  FAYDA:  not adını yazmaktan kurtulmak. Bir Ctrl+V.

  BEDEL:  pkg/httpclient paketi
          bir outbound port + bir adapter
          bir HTTP ucu
          SSRF koruması ve testleri
          pratikte sık başarısızlık (paywall, Cloudflare, JavaScript ile
          çizilen sayfalar)
```

Ve asıl gerekçe: kullanıcı o sayfada, sekmede adı yazıyor. Sunucunun aynı
sayfayı yeniden indirmesi gereksiz bir dolambaç.

### Üçüncü parti üstveri servisi kullanmak

`microlink` gibi bir servise URL verip başlığı almak. SSRF riski servise geçer.

Elenme sebebi gizlilik: kullanıcının kaydettiği **her link** bir başkasına
gönderilmiş olur. Kişisel bir okuma defteri için kabul edilemez.

### Tarayıcı eklentisi ya da bookmarklet ile çözmek

Tarayıcıda başlık zaten var; eklenti onu linkle birlikte gönderir. Sunucu hiç
gitmez, SSRF yok.

Elenmedi, **ertelendi**. Doğru çözüm bu ama yeni bir yetenek ve ayrı bir change.
Şimdi kapsamı büyütmenin anlamı yok.

### Yasağı yalnızca yazılı bırakmak

CLAUDE.md'ye yazıp insana güvenmek. Elenme sebebi: bu açık tam olarak yazılı
olmayan bir kuralın ihlaliyle doğdu. Test ile konuyor.

## Sonuçlar

**İyi yönü**

- Arka ucun dışa açılan hiçbir yüzeyi kalmıyor; SSRF diye bir konu yok.
- `pkg/httpclient`, bir port ve bir adapter yazılmıyor.
- Uygulama kullanıcının verisini hiçbir yere göndermiyor — kişisel bir defter
  için gerçek bir özellik.
- Ağ hatası, zaman aşımı, devre kesici gibi dayanıklılık konuları hiç doğmuyor.

**Bedeli**

- Kullanıcı not adını kendisi yazıyor.
- İleride gerçekten dışa çağrı gereken bir özellik gelirse (örnek: "linki
  arşivle") bu ADR'nin değiştirilmesi ve `pkg/httpclient`'ın o zaman yazılması
  gerekiyor.

**Koda bırakılan**

- Yasaklı dizge taramasının `pkg/archcheck` içine mi gireceği yoksa ayrı bir
  test mi olacağı. Aynı mekanizma olduğu için `archcheck` içinde durması
  mantıklı.

  **Kod şöyle bağladı — `archcheck` mekanizmasının içinde.** Kuralın
  *mantığı* `pkg/archcheck` içinde (`ForbidPrefixes`), kuralın *kendisi*
  `modules/arch_test.go` içinde. Ayrım bilinçli: hangi paketin yasak olduğu bu
  projenin kararı, denetleyicinin değil ([ADR-0005](0005-katmanlar.md)).

  Tek istisna `net/smtp` nöbetçisi: o ayrı bir test olarak yazıldı, çünkü
  `archcheck` katman bazlı çalışıyor ve buradaki soru katman değil **tek
  dosya** — "`net/smtp`'yi yalnız şu dosya import edebilir" kuralı katman
  diliyle ifade edilemiyor.
