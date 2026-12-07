# Tasks

## 1. Klasör taşıma

- [x] 1.1 `adapter/httpapi` paketini `internal/api` altına taşı (paket adı `api`) ve klasörün durduğunu doğrula
- [x] 1.2 postgres, memory, logger, crypto, titlefetch paketlerini `internal/infra/` altına taşı; `internal/adapter` kalmadığını doğrula

## 2. Sözleşmeler

- [x] 2.1 `domain/ports.go` içeriğini `app/ports.go` yap; domain’de arayüz dosyası kalmadığını doğrula
- [x] 2.2 Domain import tarama testini `api`/`infra`/`pgx` yasaklayacak biçimde güncelle ve testin geçtiğini doğrula

## 3. Import ve derleme

- [x] 3.1 `cmd/api` ve tüm Go dosyalarındaki eski `adapter` / `domain.Logger` yollarını yeni paketlere çek; `internal/adapter` aramasının boş kaldığını doğrula
- [x] 3.2 `backend` içinde `go test ./...` komutunun geçtiğini doğrula

## 4. Sürüm ve dış sözleşme

- [x] 4.1 `CHANGELOG.md` 0.2.1 yama notunu yaz; `APP_VERSION` ve sağlık sürümünü 0.2.1 yap ve dosyada durduğunu doğrula
- [x] 4.2 `/api/health` yanıtının `status` ve `version` alanlarını koruduğunu doğrula
- [x] 4.3 `openspec validate backend-layer-layout --type change` komutunun geçtiğini doğrula

## Workflow follow-up

- Uygulama gözden geçirilince `/opsx-archive` ile arşivle.
