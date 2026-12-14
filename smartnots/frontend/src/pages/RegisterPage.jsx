// Kayıt sayfası. İki adımlı akış: önce doğrulama kodu istenir, sonra
// kodla birlikte kayıt tamamlanır (ADR-0030).

import { useState } from "react";
import { Link, Navigate } from "react-router-dom";

import { auth } from "../api/auth.js";
import { AUTH_AUTHENTICATED } from "../auth/AuthProvider.jsx";
import { useAuth } from "../auth/useAuth.js";
import { PasswordField } from "../ui/PasswordField.jsx";
import { btn, btnSoft, field } from "../ui.js";

// Şifre sınırları sunucudakiyle aynı. İstemci doğrulaması bir GÜVENLİK
// SINIRI DEĞİL — sunucu her şeyi yeniden doğruluyor (ADR-0015). Buradaki
// amacı kullanıcıyı boşuna sunucuya gidip gelmekten kurtarmak.
const MIN_PASSWORD = 10;
const MAX_PASSWORD = 72;

export function RegisterPage() {
  const { status, register } = useAuth();

  const [form, setForm] = useState({
    displayName: "",
    email: "",
    password: "",
    passwordRepeat: "",
    code: "",
  });

  // kodIstendi, kod kutusunun açılıp açılmadığını tutar. Kutu baştan
  // görünmüyor: kullanıcı önce adresini yazıp kodu istiyor
  // (spec → "Kod gönderilince kutu açılır").
  const [codeRequested, setCodeRequested] = useState(false);
  const [notice, setNotice] = useState("");
  const [err, setError] = useState("");
  const [running, setRunning] = useState(false);

  if (status === AUTH_AUTHENTICATED) {
    return <Navigate to="/" replace />;
  }

  function change(field) {
    return (e) => setForm((f) => ({ ...f, [field]: e.target.value }));
  }

  async function sendCode() {
    setError("");
    setNotice("");

    if (!form.email.trim()) {
      setError("Önce e-posta adresinizi yazın.");
      return;
    }

    setRunning(true);
    try {
      const resp = await auth.requestCode(form.email.trim());
      setCodeRequested(true);

      // devCode YALNIZ geliştirme modunda geliyor. Üretimde alan hiç
      // gelmediği için bu dal çalışmıyor ve kullanıcıya "postanıza bakın"
      // deniyor (ADR-0030).
      if (resp?.devCode) {
        setNotice(
          `Geliştirme modu: e-posta gönderilmedi. Doğrulama kodunu ` +
            `${resp.devCode} olarak girin.`,
        );
      } else {
        // SPAM KLASÖRÜ DE SÖYLENİYOR: yeni bir gönderen adresinden gelen
        // ilk postalar çoğu sağlayıcıda oraya düşüyor ve kullanıcı kodun
        // hiç gelmediğini sanıyor.
        setNotice(
          "Doğrulama kodu e-posta adresinize gönderildi. " +
            "Gelen kutunuzu — gelmezse spam klasörünü — kontrol edin.",
        );
      }
    } catch (ex) {
      setError(ex.message || "Doğrulama kodu gönderilemedi.");
    } finally {
      setRunning(false);
    }
  }

  async function signUp(e) {
    e.preventDefault();
    setError("");

    // Bu üç kontrol isteği HİÇ GÖNDERMİYOR: kullanıcı hatayı anında
    // görsün ve sunucuya boşuna gidilmesin.
    if (form.password !== form.passwordRepeat) {
      setError("Şifre ve şifre tekrarı eşleşmiyor.");
      return;
    }
    if (
      form.password.length < MIN_PASSWORD ||
      form.password.length > MAX_PASSWORD
    ) {
      setError(
        `Şifre en az ${MIN_PASSWORD}, en çok ${MAX_PASSWORD} karakter olmalı.`,
      );
      return;
    }
    if (!form.code.trim()) {
      setError("Doğrulama kodunu girin. Kod yoksa önce kod isteyin.");
      return;
    }

    setRunning(true);
    try {
      // ŞİFRE TEKRARI GÖNDERİLMİYOR: eşitlik bir istemci doğrulaması.
      await register({
        displayName: form.displayName.trim(),
        email: form.email.trim(),
        password: form.password,
        code: form.code.trim(),
      });
      // Kayıt oturumu AÇIK bırakıyor; yönlendirmeyi yukarıdaki Navigate
      // yapıyor.
    } catch (ex) {
      setError(ex.message || "Kayıt tamamlanamadı.");
    } finally {
      setRunning(false);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-paper p-6">
      <form
        onSubmit={signUp}
        className="w-full max-w-sm rounded-2xl border border-stone-200 bg-white/90 p-8 shadow-sm space-y-4"
      >
        <div>
          <h1 className="text-2xl font-medium tracking-tight">Kayıt ol</h1>
          <p className="text-sm text-stone-500 mt-1">
            Açıklamalı okuma defterinizi açın
          </p>
        </div>

        <label className="block space-y-1">
          <span className="text-sm text-stone-600">Kullanıcı ismi</span>
          <input
            className={field}
            name="displayName"
            autoComplete="nickname"
            value={form.displayName}
            onChange={change("displayName")}
          />
        </label>

        <label className="block space-y-1">
          <span className="text-sm text-stone-600">Mail</span>
          <input
            className={field}
            type="email"
            name="email"
            autoComplete="email"
            value={form.email}
            onChange={change("email")}
          />
        </label>

        {/* KURALLAR FORMUN BAŞINDA, hata mesajında değil: kullanıcı
            şifresini yazıp gönderip "en az 10 karakter" uyarısını
            görmeden önce bilsin. */}
        <div
          role="note"
          className="rounded-2xl bg-amber-50 px-3 py-2.5 text-xs leading-5 text-amber-900"
        >
          Şifre en az {MIN_PASSWORD}, en çok {MAX_PASSWORD} karakter olmalı ve
          iki alan birbiriyle aynı olmalı.
        </div>

        <PasswordField
          tag="Şifre"
          name="password"
          autoComplete="new-password"
          value={form.password}
          onChange={change("password")}
        />

        <PasswordField
          tag="Şifre tekrar"
          name="passwordRepeat"
          autoComplete="new-password"
          value={form.passwordRepeat}
          onChange={change("passwordRepeat")}
        />

        {/* Kod gönderme düğmesi ve yanında açılan kod kutusu. */}
        <div className="flex gap-2 items-end">
          <button
            type="button"
            className={btnSoft + (codeRequested ? "" : " flex-1")}
            onClick={sendCode}
            disabled={running}
          >
            Doğrulama kodu gönder
          </button>

          {codeRequested && (
            <label className="flex-1 space-y-1">
              <span className="text-sm text-stone-600">Kod</span>
              <input
                className={field}
                name="code"
                inputMode="numeric"
                autoComplete="one-time-code"
                aria-label="Doğrulama kodu"
                value={form.code}
                onChange={change("code")}
              />
            </label>
          )}
        </div>

        {notice && (
          <p
            role="status"
            className="rounded-2xl bg-mist px-3 py-2 text-sm text-stone-700"
          >
            {notice}
          </p>
        )}

        {err && (
          <p role="alert" className="text-sm text-red-700">
            {err}
          </p>
        )}

        <button type="submit" className={btn + " w-full"} disabled={running}>
          {running ? "Kaydediliyor…" : "Kaydol"}
        </button>

        <p className="text-center text-sm text-stone-500">
          Hesabın var mı?{" "}
          <Link to="/login" className="text-accent">
            Giriş yap
          </Link>
        </p>
      </form>
    </div>
  );
}
