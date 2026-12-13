# Çok aşamalı derleme: derleyici imajı 800 MB'ın üzerinde, çıktı tek binary.
# Sonuç imajda Go araç zinciri bulunmuyor.

FROM golang:1.26.12-alpine AS derle

WORKDIR /src

# Bağımlılıklar ayrı katmanda: kaynak değiştiğinde yeniden indirilmiyor.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO kapalı: statik binary üretiliyor, çalışma imajında libc bağımlılığı yok.
# -trimpath derleme yolunu binary'den çıkarır (dosya sistemi yapısı sızmasın).
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/server ./cmd/server

FROM alpine:3.21

# Kök olmayan kullanıcı: bir açık bulunursa saldırganın yetkisi sınırlı kalır.
RUN adduser -D -u 10001 smartnots

# Sağlık kontrolü ve hata ayıklama için gerekli en az araç.
RUN apk add --no-cache ca-certificates wget

COPY --from=derle /out/server /usr/local/bin/server

# Davranış ayarları imaja kopyalanıyor (ADR-0029). Sır İÇERMEZ; bağlantı
# dizgisi MONGO_URI ortam değişkeninden gelir.
#
# Buradaki her ayar ortam değişkeniyle ezilebilir, dolayısıyla bir ayarı
# değiştirmek için imajı yeniden kurmak zorunlu değil.
COPY config.yaml /etc/smartnots/config.yaml
ENV CONFIG_DIR=/etc/smartnots

USER smartnots

EXPOSE 8080

# Sağlık kontrolü hazırlık ucunu sorar: süreç ayakta ama veritabanı yoksa
# konteyner "unhealthy" görünür (ADR-0016).
HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health/ready || exit 1

ENTRYPOINT ["/usr/local/bin/server"]
