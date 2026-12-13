# Design

## Context

Gerekçe için `proposal.md` → Why. Kararı
[ADR-0037](../../../docs/02-architecture/adr/tr/0037-posta-gonderimi.md) verdi.

Bugünkü durum:

- `verification_mode` yapılandırmada var ve iki değer alıyor; `smtp` seçilirse
  uygulama açılmıyor çünkü gövdesi yazılmadı.
- Doğrulama kodu `dev` kipinde **yanıtta** dönüyor (`devCode`), istemci onu
  ekranda gösteriyor.
- Yenileme jetonu her kullanımda dönüyor ve kullanılmış bir jeton ikinci kez
  gelirse o hesabın **bütün oturumları düşüyor**
  ([ADR-0029](../../../docs/02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)).
  Yani "bütün oturumları düşür" mekanizması zaten var.
- `notes` kullanıcı tablosunu okumuyor, `identity` notlardan haberdar değil
  ([ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md)).

## Goals / Non-Goals

**Goals:**

- Posta gönderimi tek bir dosyada toplansın; `net/smtp` başka hiçbir yerde
  geçmesin.
- Gönderim çalışmıyorsa bu **açılışta** belli olsun, kullanıcı kod beklerken
  değil.
- Şifre sıfırlama, kayıt doğrulamasından ayırt edilebilir olsun.

**Non-Goals:**

- Gönderimin kuyruğa alınması, yeniden deneme, gönderim raporu.
- Posta gövdesinin biçimlendirilmesi.

## Decisions

### 1. Gönderici bir arayüzün arkasında, `net/smtp` tek dosyada

`dev` ve `smtp` kipleri aynı arayüzü karşılıyor. Kipi `module.go` seçiyor;
use case'ler hangi kipte olduklarını **bilmiyor**.

**Neden.** Kipi use case'in içinde dallandırmak, her yeni posta gönderen
akışın (kayıt, şifre sıfırlama, ileride başka bir şey) aynı `if` ile
başlaması demekti. Arayüz o dallanmayı kurulum anına taşıyor.

`net/smtp` yalnız `infrastructure` altındaki tek bir dosyada geçiyor. Böylece
ADR-0037'nin "tek hedef" sınırı grep'lenebilir bir yerde duruyor.

### 2. Açılışta bağlantı denenir, kurulamazsa uygulama açılmaz

**Neden.** Alternatifi şu: uygulama açılır, kullanıcı kayıt olur, kod ister,
kod hiç gelmez ve kimse sebebini bilmez. Kullanıcı posta kutusuna bakar,
spam'e bakar, tekrar dener. Sorun sunucudadır ama belirtisi kullanıcıdadır.

Açılışta patlamak bunu tersine çeviriyor: hata, onu düzeltebilecek kişinin
önünde çıkıyor. Aynı ilke yapılandırmanın geri kalanında da var — eksik sır,
üretimde `dev` kipi, `Secure` olmayan çerez; hepsi açılışı engelliyor
([ADR-0016](../../../docs/02-architecture/adr/tr/0016-yasam-dongusu.md)).

### 3. Kod `smtp` kipinde yanıtta DÖNMEZ

`dev` kipinde yanıt `devCode` taşıyor ve istemci onu ekranda gösteriyor.
`smtp` kipinde bu alan hiç gelmiyor.

**Neden söylemeye gerek var.** Yanıtta dönmeye devam etseydi kod **ağ
üzerinden görünür** olurdu ve posta kutusuna erişimi olmayan biri de kodu
öğrenirdi — doğrulamanın tamamı anlamını yitirirdi.

İstemci bunu alanın varlığından anlıyor: `devCode` geldiyse göster, gelmediyse
"posta kutunu kontrol et" de. Ayrı bir "hangi kiptesin" ucu açılmıyor; kip bir
sunucu ayrıntısı ve istemciye söylenmesi gerekmiyor.

### 4. Doğrulama kodunun bir AMACI var

Kod kaydında `purpose` alanı duruyor: `register` ya da `password-reset`.
Doğrulama hem kodu hem amacı karşılaştırıyor.

**Neden.** Tek bir kod havuzu olsaydı, kayıt için istenen bir kod şifre
sıfırlamada kullanılabilirdi. Pratikte saldırganın yine posta kutusuna erişmesi
gerekiyor — yani açık değil. Ama iki akışın kodları birbirinin yerine geçiyorsa
ileride biri değişince (ömür, deneme sayısı, hız sınırı) ötekinin ne olacağı
belirsiz kalır. Alan bir satır, belirsizlik kalıcı.

### 5. Şifre değişince oturumlar düşer — biri hariç

| Akış | Ne oluyor |
|---|---|
| Şifremi unuttum | Hesabın **bütün** oturumları düşer; kullanıcı yeni şifreyle girer |
| Şifre değiştirme | **Diğer** oturumlar düşer; işlemi yapan oturum açık kalır |

**Neden sıfırlamada hepsi.** O akışın varlık sebebi "şifremi bilmiyorum" ya da
"şifrem çalındı". İkincisinde hırsızın oturumu açık kalırsa sıfırlama hiçbir
işe yaramaz.

**Neden değiştirmede biri kalıyor.** Kullanıcı kendi oturumundan, kendi
isteğiyle şifre değiştiriyor. Onu da atmak, her şifre değişiminden sonra
yeniden giriş yaptırmak demek — koruma değil, zahmet.

Uygulaması: bütün oturumlar silinir, ardından isteği yapan oturum için yeni bir
jeton çifti kurulup çerezler yazılır. Mekanizma yeni değil; `ADR-0029`'un
"bütün oturumları düşür" yolu zaten var.

### 6. Defter özeti `notes` modülünde, `identity`'de değil

Hesap sayfası iki uçtan besleniyor:

```
  GET /me                identity   ad, e-posta
  GET /notes/summary     notes      not, konu basligi, aciklama, etiket sayisi
```

**Neden ayrı.** `notes` kullanıcı tablosunu okumuyor, `identity` notlardan
haberdar değil (ADR-0004). Tek bir "hesap özeti" ucu yazmak bu sınırı delerdi:
ya `identity` notları sayacaktı ya `notes` kullanıcıyı okuyacaktı.

İki istek atmanın bedeli bir ağ turu; modül sınırını delmenin bedeli kalıcı.

### 7. Sayıları sunucu sayıyor

İstemci elindeki listeden saymıyor.

**Neden.** İstemcinin elinde yalnız **açık olan** konu başlığının notları var;
ağacın tamamı yüklü değil. Oradan sayılan "not sayısı" yanlış olurdu ve
yanlışlığı fark edilmezdi.

### 8. Çıkış menüde ayrı zeminde

**Neden.** Menüdeki diğer girişler bir yere götürüyor; Çıkış **bir şeyi
bitiriyor**. Aynı görünümde durdukları sürece yanlışlıkla tıklanıyor. Aynı
ayrım iplikteki "Kaldır" ve "Sil" düğmelerinde de var.

### 9. Şifre değiştirme ucu `/auth` altında DEĞİL, `/account` altında

`POST /api/v1/account/password`.

**Neden.** `cmd/server/main.go`'daki koruma tablosu `/api/v1/auth` önekini
**komple** serbest bırakıyor; altındaki uçların hepsi oturumsuz çalışmak
zorunda (giriş, kayıt, yenileme, çıkış, şifre sıfırlama). Şifre değiştirme ise
oturum istiyor.

Uç `/auth` altına konsaydı tabloya bir **istisna satırı** girerdi. Bedeli tek
satır değil: tabloyu sonra okuyan biri "auth serbest" kuralına bakıp ucun
korumasız olduğunu sanardı — oysa tablonun varlık sebebi tam olarak korumanın
tek bakışta görünmesi (karar 1).

`/account` öneki tablonun **varsayılan korumalı** dalına düşüyor, yani tabloya
hiç dokunulmuyor. Sonraki hesap uçları da oraya ekleniyor.

### 10. Yanlış mevcut şifre 401 değil, 400 döner

**Neden.** İstemci her 401'i "oturum söndü" sayıyor: önce sessizce yenilemeyi
deniyor, olmazsa kullanıcıyı giriş ekranına atıyor (`frontend/src/api/client.js`).
O dal yerinde ve gerekli — erişim çerezi söndüğünde tarayıcı onu hiç
göndermiyor ve sunucu "jeton yok" diyor, yani 401 gerçekten oturum sönmesinin
işareti.

Bu hata ise oturumla ilgili değil: oturum açık ve geçerli, yanlış olan gövdedeki
bir alan. 401 dönseydi kullanıcı mevcut şifresini **bir kez** yanlış yazdığında
uygulamadan atılırdı.

İlk yazımda 401'di ve hatayı hesap sayfasının çizim testi gösterdi: beklenen
uyarı yerine ekranda giriş sayfası vardı. İki nöbetçi test kaldı — biri
sunucuda ("401 dönmemeli"), biri istemcide ("400 gelince form açık kalıyor").

Girişteki `auth.invalid_credentials` **401 kalıyor**: orada çağıran gerçekten
kimliklendirilmemiş durumda.

## Risks / Trade-offs

- **[Posta sağlayıcısı erişilemezse uygulama açılmıyor]** → Bilinçli (karar 2).
  Bedeli: sağlayıcının kesintisi uygulamanın kesintisi oluyor. Kabul ediliyor
  çünkü alternatifi sessizce bozuk çalışmak.
- **[Gönderim isteğin içinde, kullanıcı bekliyor]** → Zaman aşımı konuyor.
  Kuyruğa almak ilk sürümün işi değil; gerekirse ayrı bir change.
- **[Uygulama şifresi sızarsa gönderim hakkı başkasına geçer]** → Ortam
  değişkeninde duruyor, log'a ve hata mesajına girmiyor, `.gitignore`'da.
- **[`smtp` kipinde kodu kimse göremiyor, hata ayıklamak zorlaşıyor]** →
  Geliştirme `dev` kipinde kalıyor; `smtp` yalnız sunucuda.
- **[İki uç iki istek]** → Karar 6'nın bilinçli bedeli.
- **[Şifre sıfırlamada yanıt SÜRESİ ayrışıyor]** → Yanıtın durum kodu ve
  gövdesi aynı, ama kayıtlı adres için posta gönderiliyor ve bu bir ağ turu
  sürüyor; kayıtsız adres için gönderilmiyor. Yani süreyi ölçen biri adresin
  kayıtlı olduğunu anlayabilir.
  **Eşitlenmedi ve bu bilinçli.** Eşitlemenin yolu gönderimi arka plana almak;
  o da bir kuyruk ve "gönderilemedi" durumunu yönetmeyi gerektiriyor
  (karar 2'nin dışında bıraktığı iş). Tek kullanıcılı, kendi sunucusunda duran
  bir defterde bu sızıntının karşılığı yok.
  Spec bu yüzden yalnız **durum kodu ve gövdenin** aynılığını istiyor;
  sağlamadığımız bir güvenceyi yazmaktansa sınırı yazmak doğru.

## Open Questions

- Posta gövdesinin metni. Kod, ömrü ve "bu isteği siz yapmadıysanız yok sayın"
  cümlesi yeterli görünüyor; kesinleşmesi kod yazarken.
