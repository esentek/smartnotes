# Proposal

## Why

Backend paketleri hexagonal `adapter` / `app` / `domain` dilini doğrudan klasöre basmış; Go sunucu yerleşimine ve DDD02’nin `api` / `app` / `domain` / `infra` katmanlarına uymuyor. Arayüzler `domain`’de yığılı, HTTP ile veritabanı aynı `adapter` kovasında. Kullanıcı yüzeyi değişmeden paket isimleri netleşmeli.

## What Changes

- `internal/adapter` kalkar. Yerine `internal/api` (HTTP) ve `internal/infra` (postgres, bellek, log, kripto, başlık çekme) gelir.
- `internal/domain` yalnızca tipler ve hatalar tutar; port/arayüz yığını `internal/app`’e taşınır.
- `internal/app` iş kurallarını ve dış dünya sözleşmelerini tutar.
- Giriş noktası `cmd/api` kalır; `pkg` eklenmez.
- HTTP API, veri modeli ve kullanıcı davranışı aynı kalır (**BREAKING yok**).

## Capabilities

### New Capabilities

- `backend-layout`: Go sunucusunun `cmd/api` + `internal/{api,app,domain,infra}` paket yerleşimi ve bağımlılık yönü

### Modified Capabilities

- (yok — ürün gereksinimleri değişmez)

## Impact

- `backend/internal/**`, `backend/cmd/api/main.go`, ilgili testler ve import yolları.
- Docker, Vite proxy, REST uçları, PostgreSQL şeması dokunulmaz.
- `CHANGELOG.md` yama notu (davranış değişmez).
