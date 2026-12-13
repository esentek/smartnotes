# ADR-0027 — Güvenlik tabanı

> **ADR-0038 iki açık soruyu kapattı.** Bu ADR'nin "koda bırakılan"
> başlığı altında duran iki madde — güvenlik başlıkları ve `gosec` /
> `govulncheck`'in derleme adımına girip girmeyeceği — karara bağlandı:
> [ADR-0038](0038-guvenlik-basliklari-ve-tarama.md). Bu ADR'nin 29
> kuralı aynen yürürlükte; hiçbiri düşmedi.

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi
- **İlgili:** [ADR-0012](0012-kayit-sahipligi.md), [ADR-0013](0013-kimlik-dogrulama-ve-oturum.md), [ADR-0020](0020-disa-ag-cagrisi-yasagi.md), [ADR-0021](0021-istemci-guvenligi.md), [ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md), [ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)

## Bağlam

Güvenlik kararları birkaç ADR'ye dağılmış durumda. Kod yazarken "hangi
kurallara uymam gerekiyor" sorusuna tek yerden cevap veren bir liste gerekiyor.

İlk sürümde iki gerçek açık bulundu ve ikisi de yazılı bir kural olmadığı için
doğdu:

1. **SSRF** — kullanıcının verdiği adrese sunucunun gitmesi
   ([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)).
2. **Depolanmış XSS** — kullanıcı metninin HTML olarak çizilmesi; paylaşım
   yoluyla hesaplar arası geçiyordu
   ([ADR-0021](0021-istemci-guvenligi.md)).

## Karar

Aşağıdaki kurallar bağlayıcıdır. Her biri ya bu ADR'de ya da atıf verilen ADR'de
gerekçesiyle duruyor.

### Kimlik ve yetki

1. Korunan hiçbir uç kimlik doğrulaması olmadan çalışmaz. Tek istisna
   `/health/live` ve `/health/ready` ([ADR-0016](0016-yasam-dongusu.md)).
2. **Hiçbir sorgu yalnız `_id` ile çalışmaz.** Her sorgu kullanıcı kimliğiyle
   birlikte çalışır — okuma, güncelleme ve silme dahil
   ([ADR-0012](0012-kayit-sahipligi.md)).
3. Başkasının kaydı için `404` döner, `403` değil. `403` kaydın var olduğunu
   söyler ([ADR-0012](0012-kayit-sahipligi.md)).
4. Sıra değiştirilemez: önce kimlik doğrulama, sonra sahiplik kontrolü. Sahiplik
   kontrolü kullanıcıyı context'ten okur
   ([ADR-0013](0013-kimlik-dogrulama-ve-oturum.md)).
5. Paylaşılan not sahipsiz okunabilir — ama yalnızca paylaşım kaydı
   doğrulandıktan sonra ve her zaman salt okunur
   ([ADR-0012](0012-kayit-sahipligi.md)).
6. Alıcının yapabildiği tek yazma işlemi kendi okuma statüsünü değiştirmektir.
   Salt okunurluk sunucuda zorlanır; arayüzde düğme gizlemek yetmez.
7. Not oluştururken ve taşırken hedef dizinin sahipliği doğrulanır.

### Şifre ve oturum

8. Şifre bcrypt ile özütlenir. Şifrenin kendisi hiçbir yerde saklanmaz
   ([ADR-0013](0013-kimlik-dogrulama-ve-oturum.md)).
9. Oturum jetonu `crypto/rand` ile üretilir, en az 32 bayt.
10. Jetonun son kullanma tarihi vardır ve TTL index ile veritabanından silinir.
11. Çıkış jetonu siler; aynı jeton bir daha kullanılamaz.
12. Giriş hatası "e-posta yok" ile "şifre yanlış" arasında ayrım yapmaz.

### Dışa açılan yüzey

13. **Arka uç internete hiç çıkmaz.** Kullanıcının verdiği bir adrese istek atan
    kod yazılmaz ([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)).
14. Uygulama içinden dil modeli API'si çağrılmaz
    ([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)).
15. 13 ve 14 testle zorlanır: `modules/` ağacında `http.Client`, `http.Get`,
    `http.NewRequest` geçerse test kırmızıya düşer.

### İstemci

16. **`dangerouslySetInnerHTML` ve `innerHTML` yasaktır.** İstisnası yoktur
    ([ADR-0021](0021-istemci-guvenligi.md)).
17. Kullanıcı metni React elemanlarına ayrıştırılarak çizilir; HTML metni
    üretilmez.
18. Bağlantı şeması yalnızca `http` ve `https` olabilir. `javascript:` ve
    `data:` reddedilir.
19. Dış bağlantılar `rel="noopener noreferrer"` taşır.
20. `iframe` adresine kullanıcı metni geçmez; tanınan desenden kimlik çıkarılıp
    sabit şablona yerleştirilir ([ADR-0021](0021-istemci-guvenligi.md)).
21. İstemci doğrulaması güvenlik sınırı değildir; sunucu her şeyi yeniden
    doğrular ([ADR-0015](0015-dogrulama-yerlesimi.md)).

### Sır ve veri

22. Hiçbir kimlik bilgisi (şifre, jeton, bağlantı dizgisi) koda, belgeye, log'a
    ya da commit'e yazılmaz.
23. Sır ortam değişkeninde durur; `.env` sürüm kontrolüne girmez
    ([ADR-0017](0017-yapilandirma.md)).
24. Log'a şifre, jeton, bağlantı dizgisi, e-posta adresi, not gövdesi ve
    açıklama metni yazılmaz. Hata ayıklamak için kaydın kimliği yazılır
    ([ADR-0018](0018-log.md)).
25. Kullanıcıya dönen hata mesajı iç ayrıntı sızdırmaz: yığın izi, sorgu metni,
    dosya yolu istemciye gitmez ([ADR-0014](0014-hata-yonetimi.md)).

### Süreç

26. Zorunlu bir ayar eksikse uygulama açılmaz; sessiz varsayılana düşmek yasak
    ([ADR-0017](0017-yapilandirma.md)).
27. Index'ler kurulmadan istek kabul edilmez
    ([ADR-0016](0016-yasam-dongusu.md)).
28. Bir handler panikleyince süreç ölmez; `recover` middleware'i kurulur
    ([ADR-0016](0016-yasam-dongusu.md)).

### Kapsam

29. **Proposal'da olmayan hiçbir `MUST` spec'e girmez.** İlk sürümdeki iki
    açıktan biri doğrudan bu kuralın yokluğundan doğdu
    ([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)).

### Oturum ve açık kayıt

Bu bölüm [ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md) ve
[ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md) ile eklendi. Önceki kuralların
numaraları değiştirilmedi — koda ve belgelere numarayla atıf verilmiş durumda.

30. Erişim jetonu `HttpOnly`, `Secure`, `SameSite=Strict` çerezde taşınır.
    Jeton `localStorage`'a yazılmaz
    ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
31. JWT çözülürken **yalnız `HS256`** kabul edilir; algoritma jetonun kendi
    başlığından okunmaz ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
32. JWT içine e-posta, kullanıcı ismi ya da başka kişisel veri yazılmaz. JWT
    şifreli değil, yalnız imzalı
    ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
33. İmza anahtarı en az 32 bayttır, sır olarak yönetilir ve yoksa uygulama
    açılmaz ([ADR-0017](0017-yapilandirma.md),
    [ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
34. Yenileme jetonu her kullanımda döner; kullanılan kayıt silinmez,
    "kullanıldı" olarak işaretlenir. İşaretli bir yenileme jetonu ikinci kez
    gelirse o hesabın **bütün** oturumları iptal edilir
    ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
35. Kural 9, 10 ve 11 yenileme jetonu için geçerlidir: `crypto/rand` ile en az
    32 bayt, veritabanında yalnız özütü, TTL ile sönme, çıkışta silme
    ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
36. Doğrulama kodu `crypto/rand` ile üretilir ve bcrypt ile özütlenir; açık
    saklanmaz ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)).
37. Doğrulama kodunda en fazla beş deneme vardır; aşılınca kayıt silinir
    ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)).
38. Hesap kod doğrulandıktan **sonra** açılır; doğrulanmamış kullanıcı kaydı
    oluşmaz ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)).
39. Giriş ve kod gönderme uçlarında hız sınırı vardır
    ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)).
40. Kod gönderme ucu bir adresin kayıtlı olup olmadığını söylemez
    ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)).
41. Doğrulama `dev` modundayken üretim ortamında uygulama açılmaz
    ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)).
42. Şifre en az 10, en çok 72 bayttır. Üst sınır bcrypt'in kendi sınırıdır;
    fazlası sessizce atılacağı için açıkça reddedilir
    ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)).

## Neden diğerleri değil

### Kuralları yalnızca ilgili ADR'lerde bırakmak

Tekrar olmaz, tek kaynak korunur.

Elenme sebebi: kod yazarken "güvenlik için neye uymam gerekiyor" sorusunun
cevabı on ADR'ye dağılmış olur ve kimse hepsini okumaz. Bu liste bir **indeks**;
gerekçe yine atıf verilen ADR'de duruyor, burada tekrarlanmıyor.

### Güvenlik denetimini araca bırakmak

`gosec` gibi bir tarayıcı. Elenmedi, **ertelendi**: faydalı olurdu ama bu
listedeki kuralların çoğunu (sahiplik filtresi, `404` yerine `403`) bir araç
yakalayamıyor. Proje mantığına özgü kurallar.

## Sonuçlar

**İyi yönü**

- Kod yazarken okunacak tek liste var.
- Her kuralın gerekçesi atıfla bulunabiliyor.
- Üç kural (15, 16, 29) yaptırımı olan kurallar — testle ya da süreçle
  zorlanıyor.

**Bedeli**

- Bir güvenlik kararı değişirse iki yer güncellenmeli: ilgili ADR ve bu liste.
  Liste yalnız atıf taşıdığı için risk sınırlı.

**Koda bırakılan**

- `gosec` ve `govulncheck`'in derleme adımına eklenip eklenmeyeceği
  ([ADR-0028](0028-derleme-ve-calistirma.md)).
