# SmartNots

Tarayıcıda çalışan, tek kullanıcılık **açıklamalı okuma defteri**. Okuduğun
metni içine alıyor, cümlelerine açıklama bağlıyor, etiketliyor ve arıyorsun.

Kişisel bir araç olarak yazıldı: bir kurulum bir kişiye ait, paylaşım yok.
Uygulama kullanıcının verisini hiçbir üçüncü tarafa göndermiyor — tek dışa
bağlantısı kendi posta sunucusu (aşağıda).

---

## Ne yapıyor

| | |
|---|---|
**Konu ağacı** | İç içe başlıklar, taşıma, dört okuma statüsü (okunacak / okunuyor / okundu / okunmayacak) ve statü başına not sayısı
**Not** | Zengin metin gövde, otomatik kayıt, birden çok kaynak linki
**Bölümler** | Uzun not sayfalara ayrılıyor; her bölüm kendi adresi olan bir sayfa, gövdedeki başlıklardan ara başlık türüyor, bölümden bölüme referans verilebiliyor
**Açıklama** | Gövdede bir cümle seçiliyor, yanında bir "iplik" açılıyor; açıklama cümleye bağlı kalıyor
**Etiket** | Açıklamaya takılan ad; bütün etiketler listesi ve her etiketin kendi sonuç sayfası
**Arama** | Dört kapsam (not adı, gövde, açıklama, hepsi), açılır liste ve tam sayfa sonuç, Türkçe metin dizini
**Dil notu** | Yabancı dildeki bir cümle için uygulama bir prompt hazırlıyor; kullanıcı onu kendi yapay zeka aracında çalıştırıp dönen JSON'u yapıştırıyor, uygulama onu forma çeviriyor
**Hesap** | Kayıt ve e-posta doğrulama, giriş, şifremi unuttum, şifre değiştirme, defter özeti, tema seçimi

**Uygulama hiçbir dil modeline bağlanmıyor.** Dil notu akışında promptu
hazırlayan taraf uygulama, çalıştıran taraf kullanıcı. Arka uç yalnız tek bir
yere çıkıyor: yapılandırmada yazan posta sunucusu.

---

## Nasıl kurulu

```
tarayıcı  ──►  nginx  ──►  tek binary  ──►  MongoDB
               (istemci)   (API)
                  │
                  └─ /api/ isteklerini API'ye geçiriyor
```

- **Arka uç:** Go 1.26, Fiber v3, MongoDB. Tek çalıştırılabilir dosya; modüler
  monolit — `identity` ve `notes` iki bounded context.
- **İstemci:** React + Vite + Tailwind. Derlenmiş çıktıyı nginx sunuyor.
- **Çalışma:** üç konteyner (veritabanı + API + istemci).

**İstemci ile API neden aynı kaynakta görünüyor.** Oturum çerezi
`SameSite=Strict` taşıyor, yani tarayıcı onu başka bir kaynağa (origin) giden
istekle **göndermiyor**. İstemci doğrudan API'nin portuna istek atsaydı çerez
hiç gitmez ve kullanıcı giriş yaptıktan sonra bile oturumsuz görünürdü. Bu
yüzden `/api/` isteklerini üretimde nginx, geliştirmede Vite vekil olarak
geçiriyor.

Her modül aynı ağacı kullanıyor ve bağımlılık oku hep içeri bakıyor:

```
api  ──►  application  ──►  domain  ◄──  infrastructure
```

`domain/` hiçbir şey import etmiyor, `application/` veritabanını ya da HTTP
kütüphanesini görmüyor. Bu bir niyet değil, bir **test**: `modules/arch_test.go`
import listelerini okuyup kural ihlalinde kırılıyor.

### Kararlar

39 mimari karar `docs/02-architecture/adr/tr/` altında, Türkçe ve
numaralanmış. Eski bir karar silinmiyor ve yerinde düzeltilmiyor; değişiklik
yeni bir ADR olarak yazılıyor ve eskisinin başına hangi maddenin nereye
taşındığı düşülüyor. Örnek:
[ADR-0020](docs/02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md) →
[ADR-0037](docs/02-architecture/adr/tr/0037-posta-gonderimi.md).

Başlangıç noktası:
[ADR indeksi](docs/02-architecture/adr/tr/README.md).

---

## Çalıştırma

Gereken: Docker.

```bash
cd smartnots
cp .env.example .env     # sırlar BURAYA yazılır
docker compose up -d --build
```

`.env` olmadan **açılmıyor**: `MONGO_URI` ve `AUTH_JWT_SECRET` eksikse compose
hata veriyor. Varsayılan bir şifre konmadı — konsaydı kurulumların bir kısmı o
şifreyle çalışır hâlde kalırdı.

Tarayıcıda açılacak adres: **`http://127.0.0.1:18091`** (`.env` içindeki
`WEB_PORT`).

API'nin kendi portu (`API_PORT`, varsayılan 8080) yalnız teşhis içindir;
tarayıcıda o adres açılmaz — yukarıdaki çerez sebebiyle.

### İki doğrulama kipi

| `AUTH_VERIFICATION_MODE` | Ne oluyor |
|---|---|
`dev` | Doğrulama kodu e-posta yerine **yanıtta** dönüyor. Posta sunucusu gerekmiyor. Üretimde bu kip uygulamayı **açtırmıyor**.
`smtp` | Kod gerçekten e-postayla gidiyor. Beş ayar zorunlu: `AUTH_SMTP_HOST`, `AUTH_SMTP_PORT`, `AUTH_SMTP_FROM`, `AUTH_SMTP_USERNAME`, `AUTH_SMTP_PASSWORD`. Bağlantı **açılışta** deneniyor; kurulamıyorsa uygulama açılmıyor.

Şifremi unuttum akışı `dev` kipinde **kapalı**: kod sabit olduğu için kimse
adresin sahibi olduğunu kanıtlamıyor olurdu.

### Üretim

```bash
APP_ENVIRONMENT=production
AUTH_VERIFICATION_MODE=smtp
AUTH_COOKIE_SECURE=true
```

Üçü birden gerekiyor ve uygulama bunu zorluyor: `production` ortamında `dev`
kipi ya da `AUTH_COOKIE_SECURE=false` açılışı reddettiriyor.

`Secure` çerez yalnız HTTPS üzerinden gittiği için üretimde istemcinin önünde
TLS sonlandıran bir katman olmak zorunda. Depodaki `nginx.conf` bunu
**yapmıyor**: yalnız dosya sunuyor ve `/api/`'yi vekil geçiriyor. Sertifika ve
yönlendirme kurulumun kendi işi — alan adı ve sertifika sağlayıcısı kurulumdan
kuruluma değişiyor ve depoya gömülecek bir şey değil.

Davranış ayarlarının tamamı yorumlarıyla birlikte
[`smartnots/backend/config.yaml`](smartnots/backend/config.yaml) içinde; `.env`
yalnız sırları ve ezmek istenen ayarları taşıyor.

---

## Geliştirme

```bash
# arka uç
cd smartnots/backend
gofmt -l .                 # boş olmalı
go vet ./...
go test ./... -timeout 40m # depo testleri gerçek MongoDB konteynerine karşı koşuyor

# istemci
cd smartnots/frontend
npm install
npx vitest run             # 667 test
npm run build
```

`-timeout` **gerekiyor**: `notes` depo testleri testcontainers ile gerçek bir
MongoDB kaldırıyor. İmaj sıcakken paket ~7 dakika sürüyor, soğuk başlangıçta
Go'nun 10 dakikalık varsayılanını aşıyor. Aştığında çıktı bir panik yığını
gibi görünüyor ama hata değil, süre.

Depo testleri Docker yoksa **atlanıyor**, kırmızıya düşmüyor — ama atlandıkları
çıktıda görünüyor.

---

## Güvenlik

[ADR-0027](docs/02-architecture/adr/tr/0027-guvenlik-tabani.md) kuralları
listeliyor. Kodda en çok yer tutan ikisi:

- **Kayıt sahipliği.** Hiçbir sorgu yalnız `id` ile çalışmıyor; her sorgu
  kullanıcı kimliğiyle birlikte çalışıyor ve her index `userId` ile başlıyor
  ([ADR-0012](docs/02-architecture/adr/tr/0012-kayit-sahipligi.md)).
- **Oturum.** Jeton `HttpOnly`, `Secure`, `SameSite=Strict` çerezde ve
  `localStorage`'a hiç girmiyor; yenileme çerezi yalnız `/auth/refresh` yoluna
  gidiyor ([ADR-0029](docs/02-architecture/adr/tr/0029-oturum-jwt-ve-doner-yenileme.md)).

Hiçbir kimlik bilgisi koda, belgeye, log'a ya da commit'e yazılmıyor.

---

## Belgeler

| Klasör | Hangi soruya cevap veriyor |
|---|---|
[`docs/01-project-design/`](docs/01-project-design/) | Ürün nedir, ne değildir?
[`docs/02-architecture/adr/`](docs/02-architecture/adr/tr/README.md) | Niçin böyle kurulu?
[`openspec/specs/`](openspec/specs/) | Hangi davranış zorunlu?
[`docs/03-development-stages/`](docs/03-development-stages/README.md) | Ne bitti ve nasıl çalışıyor?

Kod İngilizce, yorumlar ve belgeler Türkçe
([ADR-0024](docs/02-architecture/adr/tr/0024-kod-ve-belge-dili.md) ve
sözlük: [`docs/01-project-design/03-sozluk/`](docs/01-project-design/03-sozluk/)).

---

## Kapsam dışında

**Salt okunur not paylaşımı** bilinçli olarak sürüm 1'in dışında. Paylaşım
uygulamayı tek kullanıcılıktan çok kullanıcılıya geçiriyor; bu bir özellik
eklemesi değil bir model değişikliği. Gerekçe ve neyin baştan düşünülmesi
gerektiği
[`docs/03-development-stages/README.md`](docs/03-development-stages/README.md)
içinde.
