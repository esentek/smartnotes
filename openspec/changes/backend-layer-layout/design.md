# Design

## Context

Mevcut ağaç: `backend/cmd/api` + `internal/{adapter,app,domain}`. `adapter` hem HTTP (`httpapi`) hem kalıcılık/log/kripto tutar. `domain/ports.go` tüm arayüzleri yığar. `domain/hex_test.go` domain’in `/adapter/` importunu yasaklar. Davranış `proposal.md` ve `specs/backend-layout`.

## Goals / Non-Goals

**Goals:**

- Paket yollarını `internal/api`, `internal/app`, `internal/domain`, `internal/infra` yapmak
- Arayüzleri `app`’e almak; domain’de yalnız model/hata bırakmak
- Import tarama testini yeni yollara güncellemek
- `go test ./...` yeşil

**Non-Goals:**

- `app`’i `note`/`heading` özellik paketlerine bölmek
- `pkg` eklemek
- REST, şema, Flutter/React yüzeyi
- Yeni bağımlılık

## Decisions

### 1. Dört katman `internal/` içinde, giriş `cmd/api`

Resmi Go sunucu yerleşimi (`go.dev/doc/modules/layout`): iş `internal`, program `cmd`. Kullanıcının kilitlediği isimler `api` / `app` / `domain` / `infra`. Hedef:

```
backend/
  cmd/api/main.go
  internal/
    api/          # eski adapter/httpapi
    app/          # servisler + ports.go
    domain/       # model.go, errors.go
    infra/
      postgres/
      memory/
      logger/
      crypto/
      titlefetch/
```

Alternatif kökte dört klasör (ekranda görülen gibi, `internal` yok): sunucu kütüphane değil; resmi metin `internal` ister. Alternatif `adapter` adı: kullanıcı reddetti.

### 2. `adapter` ikiye ayrılır

HTTP gelen kenar → `api`. Giden kenar (DB, bellek, log, kripto, URL başlığı) → `infra`. `cmd/api` yalnızca bağlar.

### 3. Arayüzler `app` paketinde

DDD02: Repository, kullanan pakette. `domain/ports.go` → `app/ports.go`. `infra` ve `api` `app` sözleşmelerini uygular. `var _ domain.Logger` doğrulamaları `app.Logger` olur.

Alternatif arayüzü domain’de bırakmak: mevcut hexagonal iz; kullanıcı bunu istemedi.

### 4. Taşıma, yeniden yazma değil

Dosyalar taşınır, `package` ve import yolu güncellenir. `Services` gövdesi aynı kalır.

### 5. Import testi

`hex_test.go` domain’de kalır; yasak liste `api`, `infra`, `database/sql`, `pgx`. `adapter` yolu kalkar.

### 6. Sürüm

Davranış aynı: `CHANGELOG` 0.2.1 yama. `APP_VERSION` varsayılanı ve sağlık sürümü 0.2.1.

## Risks / Trade-offs

- [Eski import kalan dosya] → `go test ./...` ve grep `internal/adapter`
- [httpapi paket adı `api` ile çakışır] → klasör `internal/api`, paket adı `api`
- [Testler `adapter/memory` import eder] → hepsi `infra/memory` olur

## Migration Plan

Tek commitlik taşıma. Geri alma: git ile önceki ağaç. Çalışan süreçler `cmd/api` yeniden derlenir; Docker imajı sonraki build’de yeni yolları alır.

## Open Questions

Yok. Özellik bazlı `app/product` bölmesi sonraki değişiklik.
