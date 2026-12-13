// Şifre kutusu: yazarken gizli, istenince görünür.
//
// NEDEN GEREKLİ. Şifre kutusu noktalarla çiziliyor ve yazarken hata
// yapmak serbest — kullanıcı yanlış yazdığını ancak sunucu reddedince
// anlıyor. "Yeni şifre" ve "tekrar" kutularında bedeli iki kat: ikisi
// birden görünmezken eşleşmeyen harfin hangisinde olduğu bulunamıyor.
//
// GÖSTERME VARSAYILAN DEĞİL. Kutu kapalı başlıyor; açmak kullanıcının
// bilinçli bir hareketi. Açık başlasaydı omuz üstünden bakan biri şifreyi
// kullanıcı fark etmeden okurdu.

import { useState } from "react";

import { field } from "../ui.js";

export function PasswordField({
  tag,
  value,
  onChange,
  autoComplete = "current-password",
  name,
}) {
  const [open, setAcik] = useState(false);

  return (
    <label className="block space-y-1">
      <span className="text-xs text-muted">{tag}</span>

      {/* Göz düğmesi kutunun İÇİNDE duruyor: yanında dursaydı kutu
          daralır ve uzun şifrenin sonu görünmezdi. Sağ dolgu
          (`pr-11`) düğmeye yer açıyor, yoksa yazı düğmenin altına
          giriyor. */}
      <span className="relative block">
        <input
          className={field + " pr-11"}
          type={open ? "text" : "password"}
          name={name}
          autoComplete={autoComplete}
          value={value}
          onChange={onChange}
        />

        <button
          type="button"
          // ETİKET DURUMA GÖRE değişiyor: ekran okuyucu kullanan biri
          // için "göz" ikonu hiçbir şey söylemiyor, düğmenin ne
          // YAPACAĞI söylenmeli.
          aria-label={open ? `${tag}: gizle` : `${tag}: göster`}
          aria-pressed={open}
          onClick={() => setAcik((v) => !v)}
          // tabIndex={-1}: Tab tuşu kutudan sonra doğrudan bir sonraki
          // kutuya gitsin. Araya göz düğmesi girseydi üç kutuluk formda
          // Tab'a altı kez basmak gerekirdi.
          tabIndex={-1}
          className={
            "absolute right-1 top-1/2 flex h-8 w-9 -translate-y-1/2 " +
            "items-center justify-center rounded-xl text-muted " +
            "hover:bg-mist hover:text-ink"
          }
        >
          <GozIkonu open={open} />
        </button>
      </span>
    </label>
  );
}

// GozIkonu, inline SVG. İkon yazı tipi yok ve emoji yazı tipinden yazı
// tipine değişiyor.
//
// KAPALI HÂL ÜSTÜ ÇİZİLİ GÖZ: ikisi de göz çizip yalnız rengi
// değiştirseydi hangisinin açık olduğu anlaşılmazdı.
function GozIkonu({ open }) {
  return (
    <svg
      width="17"
      height="17"
      viewBox="0 0 24 24"
      aria-hidden="true"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7-10-7-10-7z" />
      <circle cx="12" cy="12" r="3" />
      {!open && <path d="M3 3l18 18" />}
    </svg>
  );
}
