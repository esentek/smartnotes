// Şifremi unuttum sayfası. İki adımlı: önce adrese kod istenir, sonra
// kodla yeni şifre belirlenir (ADR-0030, ADR-0037).

import { useState } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";

import { auth } from "../api/auth.js";
import { AUTH_AUTHENTICATED } from "../auth/AuthProvider.jsx";
import { useAuth } from "../auth/useAuth.js";
import { PasswordField } from "../ui/PasswordField.jsx";
import { btn, btnSoft, field } from "../ui.js";

// Şifre sınırları sunucudakiyle aynı. İstemci doğrulaması BİR GÜVENLİK
// SINIRI DEĞİL — sunucu her şeyi yeniden doğruluyor. Amacı kullanıcıyı
// boşuna sunucuya gidip gelmekten kurtarmak.
const MIN_PASSWORD = 10;
const MAX_PASSWORD = 72;

// ForgotPasswordPage, oturumu olmayan kullanıcının şifresini sıfırlaması.
//
// GİRİŞ SAYFASINDAN ULAŞILIYOR; kendi adresi var çünkü akış iki adımlı
// ve üç alan taşıyor. Giriş formunun içine gömülseydi hangi düğmenin
// neyi gönderdiği okunmazdı.
export function ForgotPasswordPage() {
  const { status } = useAuth();
  const navigate = useNavigate();

  const [email, setEmail] = useState("");
  const [kod, setKod] = useState("");
  const [password, setSifre] = useState("");
  const [sifreTekrar, setSifreTekrar] = useState("");

  // kodIstendi, ikinci adımın açılıp açılmadığını tutar. Kod ve şifre
  // kutuları baştan görünmüyor: kullanıcı önce adresini yazıp kod
  // istiyor.
  const [kodIstendi, setKodIstendi] = useState(false);
  const [notice, setBildirim] = useState("");
  const [err, setHata] = useState("");
  const [calisiyor, setCalisiyor] = useState(false);

  if (status === AUTH_AUTHENTICATED) {
    return <Navigate to="/" replace />;
  }

  async function sendCode() {
    setHata("");
    setBildirim("");

    if (!email.trim()) {
      setHata("Önce e-posta adresinizi yazın.");
      return;
    }

    setCalisiyor(true);
    try {
      await auth.requestPasswordReset(email.trim());
      setKodIstendi(true);

      // ADRESİN KAYITLI OLUP OLMADIĞI SÖYLENMİYOR. Sunucu ayrım
      // yapmıyor, istemci de yansıtmıyor — yoksa bu sayfa bir adres
      // doğrulama aracına dönerdi.
      //
      // Kod YANITTA GELMİYOR, geliştirme modunda bile: bu uç dev
      // kipinde hiç çalışmıyor, hata dönüyor (ADR-0030). Kayıt
      // sayfasındaki "devCode" muhabbetinin burada karşılığı yok.
      setBildirim(
        "Adres kayıtlıysa bir kod gönderildi. Gelen kutunuzu — gelmezse " +
          "spam klasörünü — kontrol edin.",
      );
    } catch (ex) {
      setHata(ex.message || "Kod gönderilemedi.");
    } finally {
      setCalisiyor(false);
    }
  }

  async function gonder(e) {
    e.preventDefault();
    setHata("");

    if (!kod.trim()) {
      setHata("Doğrulama kodunu girin. Kod yoksa önce kod isteyin.");
      return;
    }
    if (password.length < MIN_PASSWORD || password.length > MAX_PASSWORD) {
      setHata(
        `Şifre en az ${MIN_PASSWORD}, en çok ${MAX_PASSWORD} karakter olmalı.`,
      );
      return;
    }

    // ŞİFRE TEKRARI SUNUCUYA GİTMİYOR: eşitlik bir istemci doğrulaması.
    // Gönderilseydi şifre ağdan iki kez geçerdi.
    if (password !== sifreTekrar) {
      setHata("Şifreler eşleşmiyor.");
      return;
    }

    setCalisiyor(true);
    try {
      await auth.resetPassword({
        email: email.trim(),
        code: kod.trim(),
        password: password,
      });

      // OTURUM AÇILMIYOR: sunucu da açmıyor. Kod posta kutusundan geldi
      // ve posta kutusu başka bir cihazda olabilir.
      navigate("/login", { replace: true });
    } catch (ex) {
      setHata(ex.message || "Şifre sıfırlanamadı.");
      setCalisiyor(false);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-paper p-6">
      <form
        onSubmit={gonder}
        className="w-full max-w-sm rounded-2xl border border-stone-200 bg-white/90 p-8 shadow-sm space-y-4"
      >
        <div>
          <h1 className="text-2xl font-medium tracking-tight">
            Şifremi unuttum
          </h1>
          <p className="text-sm text-stone-500 mt-1">
            Adresini yaz, posta kutuna bir kod gönderelim. O kodla yeni şifreni
            belirleyeceksin.
          </p>
        </div>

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

        <button
          type="button"
          className={btnSoft + " w-full"}
          onClick={sendCode}
          disabled={calisiyor}
        >
          {kodIstendi ? "Kodu yeniden gönder" : "Doğrulama kodu gönder"}
        </button>

        {kodIstendi && (
          <>
            <label className="block space-y-1">
              <span className="text-sm text-stone-600">Doğrulama kodu</span>
              <input
                className={field}
                inputMode="numeric"
                name="code"
                autoComplete="one-time-code"
                value={kod}
                onChange={(e) => setKod(e.target.value)}
              />
            </label>

            {/* KURALLAR FORMUN BAŞINDA, hata mesajında değil: kullanıcı
                şifresini yazıp gönderip "en az 10 karakter" uyarısını
                görmeden önce bilsin. */}
            <div
              role="note"
              className="rounded-2xl bg-amber-50 px-3 py-2.5 text-xs leading-5 text-amber-900"
            >
              Yeni şifre en az {MIN_PASSWORD}, en çok {MAX_PASSWORD} karakter
              olmalı ve iki alan birbiriyle aynı olmalı.
            </div>

            <PasswordField
              tag="Yeni şifre"
              name="password"
              autoComplete="new-password"
              value={password}
              onChange={(e) => setSifre(e.target.value)}
            />

            <PasswordField
              tag="Yeni şifre tekrar"
              name="passwordRepeat"
              autoComplete="new-password"
              value={sifreTekrar}
              onChange={(e) => setSifreTekrar(e.target.value)}
            />
          </>
        )}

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

        <button
          type="submit"
          className={btn + " w-full"}
          disabled={calisiyor || !kodIstendi}
        >
          {calisiyor ? "Kaydediliyor…" : "Şifremi değiştir"}
        </button>

        <p className="text-center text-sm text-stone-500">
          <Link to="/login" className="text-accent">
            Girişe dön
          </Link>
        </p>
      </form>
    </div>
  );
}
