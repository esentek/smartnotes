# ADR-0013 — Kimlik doğrulama ve oturum

> **İki maddesi [ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)'a taşındı:**
> jeton **biçimi** (tek opak jeton → JWT erişim jetonu + döner yenileme jetonu)
> ve **taşıma yeri** (`Bearer` + `localStorage` → `HttpOnly` çerez; başlık
> tarayıcı dışı istemciler için ikinci yol olarak kaldı).
>
> Biçim değişikliğinin bir sonucu burada ayrıca yazılmalı, çünkü aşağıdaki
> "Bağlam" bölümü tam o eksikten şikâyet ediyor: **jeton artık veritabanında
> açık metin durmuyor.** `sessions._id` yenileme jetonunun kendisi değil,
> `sha256` özütü (`session_start.go` içindeki `hashRefreshToken`). Veritabanı
> kopyası sızsa bile oradaki değerle giriş yapılamıyor.
>
> Bu ADR'nin **geri kalanı yürürlükte**: bcrypt, jeton doğrulamanın `identity`
> modülünde olması, kimlik doğrulama → sahiplik sırası, giriş hatasının ayrım
> yapmaması, çıkışın sunucu kaydını silmesi, TTL ile sönme. Gövdeye dokunulmadı
> — aşağıdaki "Neden diğerleri değil → JWT" bölümü tarihsel kayıt olarak
> kalıyor ve ADR-0029 o gerekçeye açıkça cevap veriyor.

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0004](0004-modul-siniri.md), [ADR-0012](0012-kayit-sahipligi.md), [ADR-0027](0027-guvenlik-tabani.md)

## Bağlam

Her hesabın kendi defteri var ve defterler birbirinden yalıtık. Bunun için iki
şey gerekiyor: şifrenin güvenli saklanması ve isteğin kime ait olduğunun
anlaşılması.

İlk sürümde her ikisi de vardı ama bir eksikle: oturum jetonu veritabanında
**açık metin** duruyordu ve **son kullanma tarihi yoktu**. Kullanıcı çıkış
yapmazsa jeton sonsuza kadar geçerliydi.

## Karar

**Şifre: bcrypt** (`golang.org/x/crypto/bcrypt`), varsayılan maliyetle.

> Maliyet sonradan **yapılandırmaya** taşındı: `auth.bcrypt_cost`, varsayılan
> `10` — yani bcrypt'in kendi varsayılanıyla aynı değer. Taşınma sebebi
> güvenlik değil test süresi: her hesap açan test varsayılan maliyette saniyeler
> harcıyordu ([ADR-0017](0017-yapilandirma.md)).

Şifrenin kendisi hiçbir yerde saklanmaz, log'a yazılmaz, hata mesajına girmez.
Saklanan `passwordHash` alanıdır.

**Oturum: sunucu tarafında saklanan rastgele jeton.**

```
  crypto/rand ile 32 bayt  ->  onaltılık dizge (64 karakter)
```

Jeton `sessions` koleksiyonunda `_id` olarak durur. İstemci her istekte
`Authorization: Bearer <jeton>` başlığıyla gönderir.

**Jeton TTL index ile söner.**

```
  sessions   { expiresAt: 1 }   expireAfterSeconds: 0
```

MongoDB `expiresAt` geçmiş olan dokümanları kendisi siler. Temizlik işi yazmak
gerekmiyor; süresi geçen oturum veritabanından kalkıyor ve bir sonraki istek
yeniden giriş istiyor.

**Jeton doğrulama `identity` modülünün işidir.** Bir middleware jetonu çözer,
kullanıcı kimliğini isteğin context'ine koyar. `notes` modülü o kimliği alır;
jetonu hiç görmez ([ADR-0004](0004-modul-siniri.md)).

**Sıra değiştirilemez:** önce kimlik doğrulama, sonra yetki. Sahiplik kontrolü
kullanıcıyı context'ten okur, onu oraya koyan middleware'dir
([ADR-0012](0012-kayit-sahipligi.md)).

**Giriş hatası ayrım yapmaz.** "E-posta bulunamadı" ile "şifre yanlış" aynı
mesajı döner: hangi e-postanın kayıtlı olduğu bilgisi sızmaz.

**Çıkış jetonu siler.** `sessions` kaydı kalkar; aynı jeton bir daha
kullanılamaz.

## Neden diğerleri değil

### JWT (JSON Web Token)

Durumsuz, veritabanı sorgusu gerektirmiyor, ölçekleniyor.

Elenme sebebi **iptal edilemezlik**. JWT imzalıdır; süresi dolana kadar
geçerlidir ve sunucu onu geri alamaz. "Çıkış yap" gerçekten çıkış olmaz, yalnızca
istemcinin jetonu atması olur. Çalınmış bir jeton süresi bitene kadar çalışır.

Karşı çözüm bir iptal listesi tutmaktır — ama o liste veritabanında durur ve
JWT'nin tek avantajı (sorgu yapmamak) kaybolur. O hâlde doğrudan sunucu tarafı
oturum daha basit.

Ölçeklenme gerekçesi de bu projede yok: tek kurulum, az kullanıcı.

### Çerez (cookie) tabanlı oturum

Tarayıcıda `HttpOnly` çerez. `localStorage`'dan daha güvenli: JavaScript erişemez,
dolayısıyla bir HTML enjeksiyonu açığı jetonu okuyamaz.

Bu gerçek bir avantaj ve [ADR-0021](0021-istemci-guvenligi.md) ile ilişkili. Yine
de şimdilik `Bearer` başlığında kalındı: mevcut React istemcisi böyle çalışıyor
ve hedeflenen masaüstü/mobil istemciler için başlık daha doğal. Çerez kullanmak
ayrıca CSRF korumasını gerektiriyor.

Karar bilinçli ve bedeli yazılı: jeton `localStorage`'da durduğu için HTML
enjeksiyonu açığı onu okuyabilir. Bu yüzden
[ADR-0021](0021-istemci-guvenligi.md) `innerHTML` kullanımını tamamen yasaklıyor
— iki karar birbirine bağlı.

### OAuth / dış kimlik sağlayıcı

Google ile giriş. Şifre saklamaktan kurtarıyor.

Elenme sebebi: dışa ağ çağrısı gerektiriyor
([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)) ve kişisel bir okuma defterini dış
bir hesaba bağlıyor.

### Şifre için SHA-256 ya da benzeri hızlı özüt

Elenme sebebi: hızlı olmak burada kusurdur. Kaba kuvvet saldırısında saniyede
milyarlarca deneme yapılabilir. bcrypt kasten yavaş.

## Sonuçlar

**İyi yönü**

- Çıkış gerçekten çıkış: jeton silinir, bir daha çalışmaz.
- Süresi geçen oturum veritabanının işi; temizlik kodu yazılmıyor.
- `notes` modülü kimlik altyapısını hiç görmüyor; testinde sahte bir `userID`
  yeterli.

**Bedeli**

- Her istek bir `sessions` sorgusu yapıyor. `_id` üzerinden olduğu için ucuz ama
  sıfır değil.
- Jeton `localStorage`'da; HTML enjeksiyonu açığı onu okuyabilir. Karşı önlem
  [ADR-0021](0021-istemci-guvenligi.md).
- "Beni hatırla", çok oturumlu yönetim, "bütün cihazlardan çık" gibi özellikler
  yok.

**Koda bırakılan**

- Jeton ömrü: kaç gün. Yapılandırmadan okunacak
  ([ADR-0017](0017-yapilandirma.md)); varsayılan değer kod yazılırken
  kararlaşacak.

  **[ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md) karara bağladı.** Tek ömür
  yerine iki ömür var: erişim jetonu `auth.access_token_ttl`, yenileme jetonu
  `auth.refresh_token_ttl`.

- Her istekte `expiresAt`'in ileri sarılıp sarılmayacağı (kayan oturum). Sarmak
  kullanıcı deneyimi için iyi, her istekte bir yazma demek.

  **Döner yenileme bu soruyu ortadan kaldırdı.** Her istekte değil, her
  **yenilemede** yeni bir kayıt açılıyor ve eskisi kullanılmış işaretleniyor;
  yani oturum kullanıldıkça uzuyor ama yazma her isteğe değil, on beş dakikada
  bire düşüyor ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
