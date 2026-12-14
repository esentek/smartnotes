// İstemcinin giriş noktası.

import React from "react";
import { createRoot } from "react-dom/client";

// YAZI TİPLERİ PAKETTEN GELİYOR, GOOGLE'DAN DEĞİL.
//
// Google Fonts'un dağıtım ağından çekmek, her sayfa açılışında
// kullanıcının tarayıcısının Google'a istek atması demekti: burası
// gizli bir defter ve hangi notu ne zaman açtığı dışarı sızmamalı.
// `@fontsource` paketleri aynı yazı tiplerini npm üzerinden
// getiriyor ve dosyalar bizim sunucumuzdan iniyor — dışarıya hiçbir
// istek gitmiyor.
//
// DEĞİŞKEN (variable) sürümler: tek dosya bütün kalınlıkları
// taşıyor. Ayrı ayrı indirilseydi altı yedi dosya gerekirdi.
//   Literata  okumak için tasarlandı (Google Play Books'un yazı tipi)
//   Inter     arayüz için: küçük boyutta da okunuyor
//   Manrope   başlık etiketleri için: harf araları geniş, büyük
//             harfle yazılan küçük başlıklarda Inter'den okunaklı
import "@fontsource-variable/literata";
import "@fontsource-variable/literata/wght-italic.css";
import "@fontsource-variable/inter";
import "@fontsource-variable/manrope";

import { App } from "./routes.jsx";
import { applyTheme, readTheme } from "./ui/theme.js";
import "./index.css";

// TEMA ÇİZİMDEN ÖNCE UYGULANIYOR.
//
// React'in içinde uygulansaydı sayfa önce varsayılan temayla çizilir,
// hemen ardından seçilen temaya geçerdi — her açılışta gözle görülen
// bir renk sıçraması olurdu.
//
// `temaCiz`, `temaKaydet` değil: burada saklanacak yeni bir karar yok,
// saklanmış olan okunuyor.
applyTheme(readTheme());

createRoot(document.getElementById("root")).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
);
