// ROL:     COMPOSITION
//          Test koşucusunun ayarları.
// KALIP:   -

import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  test: {
    // jsdom: tarayıcı olmadan DOM sağlayan ortam. Testler gerçek bir
    // tarayıcı açmadan koşuyor; tarayıcıdaki uçtan uca doğrulama ayrı
    // bir adım (tasks → grup 12).
    environment: "jsdom",
    globals: true,

    // Varsayılan 5 saniye, makine yük altındayken taşıyor:
    // userEvent her tuş vuruşu arasında beklediği için uzun alan dolduran
    // testler yavaş makinede sınırı aşıyordu. Sınır testin NE sınadığını
    // değiştirmiyor, yalnız yavaş makinede yanlış alarm vermesini önlüyor.
    testTimeout: 20000,
    setupFiles: ["./src/test/setup.js"],
    include: ["src/**/*.test.{js,jsx}"],
  },
});
