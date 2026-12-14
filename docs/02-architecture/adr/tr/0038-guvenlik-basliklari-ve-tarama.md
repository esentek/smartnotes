# ADR-0038 — Güvenlik başlıkları ve bağımlılık taraması

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0021](0021-istemci-guvenligi.md),
  [ADR-0027](0027-guvenlik-tabani.md), [ADR-0028](0028-derleme-ve-calistirma.md),
  [ADR-0033](0033-resim-deposu.md)

## Bağlam

Uygulama herkese açık bir depoya konacak ve kiralanan bir sunucuda yayına
çıkacak. Bu iki şey, daha önce ertelenmiş iki soruyu şimdi sorulur hâle
getirdi.

**Birincisi: yanıtlarda hiçbir güvenlik başlığı yoktu.** Ne `nosniff`, ne
`X-Frame-Options`, ne CSP. Bunlar sunucuda bir şey engellemiyor; tarayıcıya
"bu yanıtla ne YAPMA" diyen talimatlar. Yokluklarında tarayıcı kendi
varsayılanlarıyla davranıyordu.

Burada somut bir açık var, teorik değil: kullanıcının yüklediği resimler
uygulamayla **aynı kaynaktan** servis ediliyor ([ADR-0033](0033-resim-deposu.md)).
`nosniff` yokken tarayıcı içeriğe bakıp "bu aslında HTML" diyebiliyor. Öyle
dediği an yüklenen dosya bir sayfa gibi çalışıyor ve aynı kaynakta olduğu
için oturum çerezine erişiyor.

**İkincisi: bağımlılıkların açıkları hiç taranmamıştı.** İlk tarama
`govulncheck` ile yapıldı ve Go standart kütüphanesinde **33 açık** çıktı.
Hepsi yama sürümlerinde kapanmış açıklardı; `go.mod` `1.26.0`'da sabit
kaldığı için hiçbiri alınmamıştı.

[ADR-0027](0027-guvenlik-tabani.md) bu iki soruyu "koda bırakılan" başlığı
altında açık bırakmıştı. Bu ADR onları kapatıyor.

## Karar

### 1. Güvenlik başlıkları İKİ yerde yazılır

Başlıklar hem Go tarafında (`pkg/httpserver/security_headers.go`) hem nginx
yapılandırmasında (`frontend/nginx.conf`) konuyor.

**İki yerde olması tekrar değil, zorunluluk.** HTML belgesi ve derlenmiş
JavaScript nginx'ten geliyor; Go'nun yanıtlarından hiç geçmiyor. CSP'nin en
çok işe yaradığı yer ise tam olarak HTML belgesinin kendisi — sayfayı
yükleyen yanıt, o sayfada nelerin çalışabileceğini söylüyor. Yalnız Go
tarafına konsaydı korumanın büyük kısmı uygulanmazdı.

Vekil yolunda nginx kendi başlıklarını **gizliyor** (`proxy_hide_header`),
yoksa aynı başlık iki kez giderdi. İki kez konan bir başlık bazı
tarayıcılarda en katı olanla değil ilkiyle değerlendiriliyor.

| Başlık | Ne diyor |
|---|---|
`X-Content-Type-Options: nosniff` | Content-Type'ı tahmin etme |
`X-Frame-Options: DENY` | Bu sayfayı çerçeveye alma |
`Referrer-Policy: same-origin` | Dış siteye tam adresi gönderme |
`Permissions-Policy` | Kamera, mikrofon, konum, ödeme kapalı |
`Content-Security-Policy` | Aşağıda |

### 2. CSP satır içi script'e izin VERMEZ, satır içi stile verir

```
script-src 'self'                      satır içi script ÇALIŞMIYOR
style-src  'self' 'unsafe-inline'      satır içi stil ÇALIŞIYOR
```

**Script tarafında taviz yok.** Bir HTML enjeksiyonu açığı bulunsa bile
enjekte edilen script koşmuyor. İstemci derlenmiş dosyalardan yükleniyor ve
satır içi script kullanmıyor, dolayısıyla taviz vermeye gerek de yok.

**Stil tarafında taviz var ve bilinçli.** React satır içi stil yazıyor;
`unsafe-inline` kaldırılsaydı istemcinin baştan yazılması gerekirdi. Stil
enjeksiyonunun zararı script enjeksiyonunun yanında küçük: sayfanın görünümü
bozulabilir, kod çalışmaz.

`frame-ancestors 'none'` ile `X-Frame-Options` birlikte yazılıyor. Eski
tarayıcılar CSP'nin bu maddesini tanımıyor, yeniler `X-Frame-Options`'ı
önemsemiyor.

### 3. Bağımlılık taraması derleme hattının parçası

```
govulncheck ./...            kirmizi yapar
npm audit --omit=dev         kirmizi yapar
npm audit (gelistirme)       yalniz uyarir
```

**`govulncheck` seçildi, `gosec` değil.** İkisi farklı iş yapıyor:
`govulncheck` bilinen açıkları tarıyor ve kodun o açığı **gerçekten çağırıp
çağırmadığına** bakıyor; `gosec` kalıp arıyor ve yanlış alarmı bol.
Çağrı yoluna bakması, "bu sürümde açık var" diyen bir listeden çok daha az
gürültü üretiyor.

**Üretim ve geliştirme bağımlılıkları ayrı.** Üretimdeki bir açık
kullanıcının tarayıcısına iniyor; geliştirmedeki inmiyor. İkisini aynı
kefeye koymak, `vitest`'teki bir açık yüzünden yayını durdurmak olurdu.

### 4. Go sürümü yama düzeyinde sabitlenir

`go.mod` artık `go 1.26.12` diyor, `1.26.0` değil. Dockerfile temel imajı da
aynı sürüme sabitlendi (`golang:1.26.12-alpine`).

**Yama düzeyini yazmak zorunlu**, çünkü `go.mod`'daki sürüm araç zincirini
de belirliyor: `1.26.0` yazılı kaldığı sürece makinede hangi Go kurulu
olursa olsun derleme `1.26.0` ile yapılıyor ve kapanmış açıklar alınmıyor.

Bunun bedeli: sürüm elle yükseltilmek zorunda. Tarama derleme hattında
olduğu için unutulduğunda görünür hâle geliyor.

## Sonuç

İlk taramada 33 açık vardı; şimdi **sıfır**. Rakam `govulncheck ./...`
çıktısıdır ve derleme hattında her itmede yeniden ölçülüyor.

## Reddedilenler

**`helmet` benzeri bir kütüphane.** Başlıkları koyan kod otuz satır ve her
satırın gerekçesi projeye özel. Kütüphane, gerekçeyi gizleyip yerine
yapılandırma koyardı.

**CSP'yi `report-only` ile başlatmak.** Geçişli bir uygulamada doğru yol
budur: önce raporla, sonra zorla. Burada gerek yok — istemci zaten satır içi
script kullanmıyor ve test takımı başlıkların varlığını sınıyor.

**`gosec`'i de eklemek.** Yanlış alarmı bol ve her alarmı susturmak için
koda `#nosec` yorumları girmesi gerekiyor. Tarama değeri taşıyan kısmı
zaten `go vet` ve derleyici yakalıyor.

## Koda bırakılan

- TLS sonlandırma kurulumun kendi işi: alan adı ve sertifika sağlayıcısı
  kurulumdan kuruluma değişiyor, depoya gömülecek bir şey değil. `Secure`
  çerez HTTPS olmadan gitmiyor ve üretim ayarı bunu zaten zorluyor
  ([ADR-0029](0029-oturum-jwt-ve-doner-yenileme.md)).
- `Strict-Transport-Security` başlığı TLS kurulduktan sonra eklenir. Şimdi
  eklenseydi HTTP üzerinden geliştirme yapmayı kırardı.
