# SmartNots — değişiklik öncesi denetim (ADR-0028)
#
# Dört adım sırayla koşar ve İLK HATADA durur. Yeşil geçmeden değişiklik
# bitmiş sayılmaz.
#
# Kullanım:  .\scripts\kontrol.ps1

$ErrorActionPreference = "Stop"

$backend = Join-Path $PSScriptRoot "..\smartnots\backend"
if (-not (Test-Path $backend)) {
    Write-Host "HATA: backend klasoru bulunamadi: $backend" -ForegroundColor Red
    exit 1
}

Push-Location $backend
try {
    # --- 1. gofmt ---
    #
    # gofmt bir tercih degil, Go'nun tek bicimidir. Bicimlendirilmemis dosya
    # kabul edilmez. Ilk surumde 13 dosyadan 8'i bicimlendirilmemisti; bu adim
    # o borcun birikmesini engelliyor.
    Write-Host "[1/4] gofmt" -ForegroundColor Cyan
    $bicimsiz = & gofmt -l .
    if ($bicimsiz) {
        Write-Host "HATA: bicimlendirilmemis dosyalar:" -ForegroundColor Red
        $bicimsiz | ForEach-Object { Write-Host "  $_" -ForegroundColor Red }
        Write-Host "Duzeltmek icin: gofmt -w ." -ForegroundColor Yellow
        exit 1
    }
    Write-Host "      temiz" -ForegroundColor Green

    # --- 2. go vet ---
    Write-Host "[2/4] go vet" -ForegroundColor Cyan
    & go vet ./...
    if ($LASTEXITCODE -ne 0) {
        Write-Host "HATA: go vet basarisiz" -ForegroundColor Red
        exit 1
    }
    Write-Host "      temiz" -ForegroundColor Green

    # --- 3. go test ---
    #
    # Zaman asimi sinirli: asili kalan bir test CI'da saatlerce bekler.
    Write-Host "[3/4] go test" -ForegroundColor Cyan
    & go test -timeout 120s ./...
    if ($LASTEXITCODE -ne 0) {
        Write-Host "HATA: testler basarisiz" -ForegroundColor Red
        exit 1
    }
    Write-Host "      gecti" -ForegroundColor Green
}
finally {
    Pop-Location
}

# --- 4. frontend derlemesi ---
#
# Frontend henuz tasinmadi (01-foundation kapsam disi). Tasindiginda bu adim
# devreye girer; o zamana kadar atlandigi GORUNUR olsun.
$frontend = Join-Path $PSScriptRoot "..\smartnots\frontend"
$paket = Join-Path $frontend "package.json"

Write-Host "[4/4] frontend derlemesi" -ForegroundColor Cyan
if (-not (Test-Path $paket)) {
    Write-Host "      ATLANDI: smartnots/frontend henuz bos" -ForegroundColor Yellow
}
else {
    Push-Location $frontend
    try {
        & npm run build
        if ($LASTEXITCODE -ne 0) {
            Write-Host "HATA: frontend derlemesi basarisiz" -ForegroundColor Red
            exit 1
        }
        Write-Host "      gecti" -ForegroundColor Green
    }
    finally {
        Pop-Location
    }
}

Write-Host ""
Write-Host "Butun adimlar gecti." -ForegroundColor Green
