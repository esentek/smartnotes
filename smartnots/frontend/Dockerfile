# İstemci imajı: derle, sonra yalnız çıktıyı sun.
#
# İKİ AŞAMALI. Son imajda Node yok, yalnız nginx ve derlenmiş dosyalar var:
# tek aşamalı olsaydı imaj node_modules'ü ve derleyiciyi de taşırdı.
FROM node:22-alpine AS build
WORKDIR /app

# ÖNCE yalnız bağımlılık dosyaları kopyalanıyor, sonra kaynak. Böylece
# kaynak değiştiğinde npm adımı yeniden koşmuyor — Docker katmanı
# önbellekten geliyor.
#
# KİLİT DOSYASI DA KOPYALANIYOR ve kurulum `npm ci`. `npm install`
# package.json'daki aralıkları yeniden çözüyor, yani imaj test edilenden
# FARKLI sürümlerle derlenebiliyor. `npm ci` kilit dosyasına birebir uyuyor
# ve uymazsa hata veriyor.
COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
