// Giriş sayfası. Kayıt ayrı bir sayfada (spec → "Kayıt ve giriş ayrı
// sayfalardır").

import { useState } from "react";
import { Link, Navigate, useLocation } from "react-router-dom";

import { AUTH_AUTHENTICATED } from "../auth/AuthProvider.jsx";
import { useAuth } from "../auth/useAuth.js";
import { btn, field } from "../ui.js";

export function LoginPage() {
  const { status, login, expired, dismissExpired } = useAuth();
  const location = useLocation();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [err, setHata] = useState("");
  const [gonderiliyor, setGonderiliyor] = useState(false);

  if (status === AUTH_AUTHENTICATED) {
    const hedef = location.state?.from || "/";
    return <Navigate to={hedef} replace />;
  }

  async function gonder(e) {
    e.preventDefault();
    setHata("");
    dismissExpired();
    setGonderiliyor(true);
    try {
      await login(email, password);
    } catch (ex) {
      // Sunucu "e-posta yok" ile "şifre yanlış" arasında AYRIM YAPMIYOR
      // ve istemci de yapmıyor: ayrım saldırgana hangi adreslerin kayıtlı
      // olduğunu söylerdi (ADR-0027 kural 12).
      setHata(ex.message || "Giriş yapılamadı.");
    } finally {
      setGonderiliyor(false);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-paper p-6">
      <form
        onSubmit={gonder}
        className="w-full max-w-sm rounded-2xl border border-stone-200 bg-white/90 p-8 shadow-sm space-y-4"
      >
        <div>
          <h1 className="text-2xl font-medium tracking-tight">SmartNots</h1>
          <p className="text-sm text-stone-500 mt-1">
            Açıklamalı okuma defteri
          </p>
        </div>

        {expired && (
          <p
            role="status"
            className="rounded-2xl bg-mist px-3 py-2 text-sm text-stone-700"
          >
            Oturumunuzun süresi doldu. Lütfen yeniden giriş yapın.
          </p>
        )}

        <label className="block space-y-1">
          <span className="text-sm text-stone-600">E-posta</span>
          <input
            className={field}
            type="email"
            name="email"
            autoComplete="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </label>

        <label className="block space-y-1">
          <span className="text-sm text-stone-600">Şifre</span>
          <input
            className={field}
            type="password"
            name="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>

        {err && (
          <p role="alert" className="text-sm text-red-700">
            {err}
          </p>
        )}

        <button
          type="submit"
          className={btn + " w-full"}
          disabled={gonderiliyor}
        >
          {gonderiliyor ? "Giriliyor…" : "Giriş yap"}
        </button>

        <p className="text-center text-sm text-stone-500">
          Hesabın yok mu?{" "}
          <Link to="/register" className="text-accent">
            Kayıt ol
          </Link>
        </p>

        <p className="text-center text-sm text-stone-500">
          <Link to="/forgot-password" className="text-accent">
            Şifremi unuttum
          </Link>
        </p>
      </form>
    </div>
  );
}
