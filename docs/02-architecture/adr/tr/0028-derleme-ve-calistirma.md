# ADR-0028 — Derleme ve çalıştırma

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0017](0017-yapilandirma.md), [ADR-0019](0019-test-stratejisi.md)

## Bağlam

İlk sürüm `docker-compose.yml` ile çalışıyor: PostgreSQL, arka uç, ön uç. Bu
taraf iyi kurulmuş.

Eksikler başka yerde. `gofmt` denetlenmiyor: on üç Go dosyasından **sekizi**
biçimlendirilmemiş durumda. `go vet` çalıştırılmıyor. Derlenmiş `api.exe` (16 MB)
ve `web/dist/` depo klasöründe duruyor. Ve en önemlisi: **sürüm kontrolü yok** —
`.gitignore` yazılmış ama `git init` hiç yapılmamış.

## Karar

### Sürüm kontrolü

**`git init` yapılır ve ilk commit atılır.** Bu, kod yazmaya başlamadan önceki
tek önkoşuldur.

Gerekçe: 3.300 satır Go, 790 satır JavaScript ve iki aylık OpenSpec geçmişi tek
kopya hâlinde duruyor ve geri dönüş noktası yok. Bu değişiklik mevcut arka ucu
baştan yazıyor; yanlış giden bir adımdan dönmenin yolu olmalı.

**`.gitignore` kapsamı:**

```
  .env
  *.exe
  frontend/node_modules
  frontend/dist
```

Derlenmiş çıktı depoya girmez.

> Bugünkü liste dört satır daha taşıyor ve her biri sonradan eklendi:
> `smartnots/.env` (sırların gerçek yeri — kök `.env` değil),
> `smartnots/backend/server` (Linux'ta derlenen uzantısız ikili, `*.exe`
> yakalamıyor), `smartnots/.data/` (MongoDB'nin kalıcı birimi) ve
> `referans/` (öğrenme için tutulan dış projeler; yayımlanmıyor).
>
> `.env` hiçbir zaman commit edilmedi — git geçmişinde gizli dosya adı
> taşıyan tek bir kayıt yok.

### Çalıştırma

**`docker compose up` ile ayağa kalkar.** Üç servis: `mongo`, `api`, `web`.

MongoDB compose içinde gelir; ayrıca kurulum gerekmez. Kalıcı birim (volume)
kullanılır, yoksa her `down` veritabanını siler.

**Tek binary.** Arka uç tek çalıştırılabilir dosyadır; `cmd/server/main.go`
derlenir ([ADR-0004](0004-modul-siniri.md)).

**Sırlar `.env`'den gelir** ([ADR-0017](0017-yapilandirma.md)). `docker-compose.yml`
içinde düz metin şifre durmaz; `.env.example` yalnız anahtar adlarını listeler.

### Denetim

**Her değişiklikten önce dört adım geçer:**

```
  1. gofmt -l .        çıktı BOŞ olmalı
  2. go vet ./...      temiz olmalı
  3. go test ./...     hepsi geçmeli
  4. frontend build    geçmeli
```

`gofmt` bir tercih değil, Go'nun tek biçimidir. Biçimlendirilmemiş dosya kabul
edilmez.

**Betik: `scripts/kontrol.ps1`** (Windows'ta geliştirme yapılıyor). Dört adımı
sırayla koşturur ve ilk hatada durur.

### Sürüm numarası

**Semantic versioning** ve `CHANGELOG.md`. İlk sürüm `0.2.1`'de; bu yeniden
yazım `0.3.0` olur — davranış korunuyor, yapı değişiyor.

> **`1.0.0` oldu, `0.3.0` değil.** Sebep: yeniden yazım "davranış korunuyor"
> varsayımıyla planlanmıştı ama öyle olmadı. Zengin metin
> ([ADR-0032](0032-zengin-metin-govde.md)), bölüm
> ([ADR-0036](0036-not-bolumleri.md)), arama
> ([ADR-0035](0035-arama-karsilastirmasi.md)), resim
> ([ADR-0033](0033-resim-deposu.md)), açık kayıt
> ([ADR-0030](0030-acik-kayit-ve-eposta-dogrulama.md)) ve hesap yönetimi
> eklendi; uç sayısı 25'ten 60'a çıktı
> ([ADR-0022](0022-api-sozlesmesi.md)). Bu bir yama değil, ilk tam sürüm.

Sürüm numarası ayrıca `/health/live` yanıtında döner ve her log kaydına eklenir
([ADR-0018](0018-log.md)).

## Neden diğerleri değil

### `git init`'i sonraya bırakmak

Kullanıcı "commit atmayalım, projeyi tepetaklak değiştiriyoruz" dedi — gerekçe
anlaşılır: yarım bir yapıyı commit etmek istemiyor.

Ama bu ikisi ayrı şey. `git init` ve ilk commit, **mevcut** durumu kaydediyor;
yeni yapıyı commit etmek değil. Tersi daha riskli: geri dönülecek nokta olmadan
3.300 satırı yeniden yazmak.

Karar şu: `git init` yapılır, mevcut hâl bir kez commit edilir, sonra yeniden
yazım dallarda yürür. Commit atma kararı yine kullanıcınındır
(CLAUDE.md → Git).

### Makefile

Yaygın ve standart. Elenme sebebi: Windows'ta `make` yok. PowerShell betiği
ortama uyuyor.

### CI (GitHub Actions)

Dört adımı her gönderimde otomatik koşturmak.

Elenmedi, **ertelendi**. Depo henüz uzak bir kaynağa bağlı değil. Bağlandığında
`scripts/kontrol.ps1` ile aynı adımları koşturan bir iş akışı yazılır.

> **Yazıldı.** `.github/workflows/ci.yml` üç iş çalıştırıyor: `backend`
> (`gofmt` · `go vet` · `go test ./... -timeout 40m`), `frontend`
> (`npm ci` · `prettier --check` · `vitest` · `build`) ve `guvenlik`
> (`govulncheck` · `npm audit`). Gerekçesi
> [ADR-0038](0038-guvenlik-basliklari-ve-tarama.md) içinde.
>
> `scripts/kontrol.ps1` kaldırılmadı: yerel döngü hâlâ onunla koşuyor.
> İkisinin aynı adımları çalıştırması bilinçli bir tekrar — yerelde geçmeyen
> bir şeyin CI'da da geçmemesi isteniyor.

### `golangci-lint`

Çok sayıda linter'ı birlikte koşturuyor.

Elenmedi, **ertelendi**. `gofmt` ve `go vet` tabanı kuruyor; ek linter'lar
gürültü üretebiliyor ve her birinin ayrı ayrı değerlendirilmesi gerekiyor. Kod
yazıldıktan sonra eklenir.

### Derlenmiş çıktıyı depoda tutmak

İlk sürümün yaptığı (`backend/api.exe`, `web/dist/`). Elenme sebebi: 16 MB'lık
ikili her değişiklikte yeniden yazılıyor ve depo geçmişi şişiyor. Ayrıca
derlenmiş dosya hangi kaynaktan geldiği belirsiz.

## Sonuçlar

**İyi yönü**

- Geri dönülecek nokta var.
- `docker compose up` tek komutla her şeyi ayağa kaldırıyor.
- Biçim ve statik denetim her değişiklikte koşuyor; `gofmt` borcu birikmiyor.
- Depo yalnız kaynak taşıyor.

**Bedeli**

- Dört adımlı denetim her değişiklikte zaman alıyor; depo testleri Docker
  gerektirdiği için en uzun adım `go test`
  ([ADR-0019](0019-test-stratejisi.md)).
- `scripts/kontrol.ps1` Windows'a bağlı; başka ortamda çalışmaz.

**Koda bırakılan**

- Çok aşamalı Docker derlemesinin (multi-stage build) kullanılıp kullanılmayacağı.
  İmaj boyutunu küçültüyor; ilk sürümde zaten vardı.

  **Kod şöyle bağladı — kullanıldı, ikisinde de.** Arka uç
  `golang:1.26.12-alpine` içinde derlenip `alpine:3.21` üzerine kopyalanıyor;
  istemci `node:22-alpine` içinde derlenip `nginx:alpine` üzerine kopyalanıyor.
  Sonuç: çalışan imajda ne Go araç zinciri ne `node_modules` var.

  Bir tutarsızlık duruyor: Go imajı yama düzeyinde sabit (`1.26.12`)
  ([ADR-0038](0038-guvenlik-basliklari-ve-tarama.md)) ama `node:22-alpine` ve
  `nginx:alpine` kayan etiketler. İkisi de yalnız **derleme** ve **sunum**
  aşamasında; yine de aynı gerekçe oraya da uygulanabilir.
