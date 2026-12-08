// ROL:     COMPOSITION
//          Geliştirme sunucusu ve derleme ayarları.
// KALIP:   -

import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// API_TARGET, geliştirmede /api isteklerinin yönlendirildiği arka uç.
//
// Vekil (proxy) ŞART ve yalnız kolaylık için değil: oturum çerezi
// SameSite=Strict taşıyor, yani tarayıcı onu başka bir kaynağa (origin)
// giden istekle göndermiyor. İstemci doğrudan http://localhost:8080'e
// istek atsaydı çerez hiç gitmezdi. Vekil sayesinde tarayıcının gözünde
// her şey tek kaynakta (localhost:5173) oluyor.
//
// Varsayılan, depodaki .env dosyasındaki API_PORT ile aynı. Başka bir port
// kullanılıyorsa VITE_API_TARGET ile ezilir.
const API_TARGET = process.env.VITE_API_TARGET || "http://localhost:18090";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/api": API_TARGET,
    },
  },
});
