// Yönlendirme tablosu. Kayıt ve giriş AYRI adreslerde; ana sayfa oturum
// istiyor (spec → "Kayıt ve giriş ayrı sayfalardır").

import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";

import { AuthProvider } from "./auth/AuthProvider.jsx";
import { RequireAuth } from "./auth/RequireAuth.jsx";
import Desk from "./Desk.jsx";
import { AccountPage } from "./pages/AccountPage.jsx";
import { ForgotPasswordPage } from "./pages/ForgotPasswordPage.jsx";
import { LoginPage } from "./pages/LoginPage.jsx";
import { RegisterPage } from "./pages/RegisterPage.jsx";

export function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <AppRoutes />
      </AuthProvider>
    </BrowserRouter>
  );
}

// AppRoutes, AuthProvider'ın İÇİNDE: yollar oturum durumunu okuyor ve
// sağlayıcı dışında okunamaz.
export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      {/* ŞİFRE SIFIRLAMA AYRI ADRESTE: akış iki adımlı ve giriş
          formunun içine gömülseydi hangi düğmenin neyi gönderdiği
          okunmazdı. Oturum İSTEMİYOR — şifresini unutan kullanıcının
          zaten oturumu yok. */}
      <Route path="/forgot-password" element={<ForgotPasswordPage />} />
      {/* NOT YÜZEYİNİN DURUMU ADRESTE.
          Önce hepsi tek yoldaydı ve hangi başlığın, statünün, notun açık
          olduğu yalnız React durumunda duruyordu: sayfa yenilenince ana
          ekrana dönülüyor, geri düğmesi uygulamadan çıkarıyor ve bir
          notun adresi paylaşılamıyordu.

          Not yolu başlık ve statü TAŞIMIYOR: notun kimliği tek başına
          yeterli. `/t/<b>/<s>/n/<id>` biçimi aynı notu iki farklı
          adresle açılabilir yapardı ve paylaşılan adres notun o anki
          yerini de taşırdı (07 design → karar 1). */}
      <Route
        path="/"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      <Route
        path="/t/:topicId/:status"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      <Route
        path="/n/:noteId"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      {/* BÖLÜM SAYFASININ ADRESİ VAR (ADR-0036).

          Bölüm bir SAYFA ve her sayfanın kendi adresi olmak zorunda
          (`section-navigation` spec'i): adres doğrudan açıldığında o
          sayfa çizilmeli ve geri düğmesi sayfalar arasında çalışmalı.

          Adres NOTUN ALTINDA: `/b/<id>` tek başına olsaydı sahiplik
          her sorguda notu ayrıca aramayı gerektirirdi ve bölüm kimliği
          tek başına yeterli görünürdü — ADR-0012'nin en sık ihlal
          edildiği yer tam bu.

          ÜÇ YOL var, not yoluyla aynı sebeple: etiket ve arama
          katmanları bölüm sayfasının da ÜSTÜNDE açılabiliyor ve
          kapatınca kullanıcı okuduğu sayfaya dönüyor. Tek yol olsaydı
          kapatma bölümden notun birinci sayfasına atardı. */}
      <Route
        path="/n/:noteId/b/:sectionId"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      <Route
        path="/n/:noteId/b/:sectionId/e/:tag"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      <Route
        path="/n/:noteId/b/:sectionId/ara/:mode/:query"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      {/* ETİKET SONUCUNUN ADRESİ VAR (08 design → karar 8).

          Katman ekranın ortasında açılıyor ama bir DURUM taşıyor:
          adreste olmasaydı sayfa yenilenince kaybolur ve
          paylaşılamazdı — 07'nin ilk grubu tam bunu öğretti.

          İKİ YOL var çünkü katmanın ARKASI önemli: bir nottan
          açıldığında o not arkada duruyor, kapatınca kullanıcı
          okuduğu yere dönüyor. Tek yol olsaydı kapatma her seferinde
          boş ekrana düşerdi. */}
      <Route
        path="/e/:tag"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      <Route
        path="/n/:noteId/e/:tag"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      {/* ARAMA SONUCUNUN ADRESİ VAR (09 design → karar 10).

          Açılır liste GEÇİCİ ve adresi yok: Esc kapatıyor, dışına
          tıklamak kapatıyor, sayfa yenilenince gitmesi beklenen
          davranış. Her geçici katman için adres üretmek adres uzayını
          şişirirdi.

          Tam sayfa sonuç ise kalıcı bir GÖRÜNÜM — 07 ve 08'de öğrenilen
          ders tam buydu: adreste olmayan görünüm yenilenince kayboluyor
          ve paylaşılamıyor.

          İKİ YOL var, etiket sonucuyla aynı sebeple: bir nottan
          arandığında o not arkada duruyor ve kapatınca kullanıcı
          okuduğu yere dönüyor. */}
      <Route
        path="/ara/:mode/:query"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      <Route
        path="/n/:noteId/ara/:mode/:query"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      {/* HESAP SAYFASININ KENDİ ADRESİ VAR.

          Defterin üstünde açılan bir katman DEĞİL: kapsamı defter değil
          hesap, yani arkasında duran notun bir anlamı olmazdı. Adres
          doğrudan açıldığında sayfa geliyor ve yenilemede kullanıcı
          aynı yerde kalıyor.

          GÖRÜNÜM ADRESTE TAŞINMIYOR. İki görünüm (bilgiler ve özet)
          aynı sayfanın iki sekmesi; paylaşılacak bir durum değiller ve
          `/hesap/ozet` gibi bir adres hesap sayfasının adresini
          ikiye bölerdi.

          RequireAuth İÇİNDE: oturumsuz erişim girişe yönleniyor. */}
      <Route
        path="/hesap"
        element={
          <RequireAuth>
            <AccountPage />
          </RequireAuth>
        }
      />

      {/* Bilinmeyen adres ana sayfaya; oturum yoksa RequireAuth onu
          girişe yönlendiriyor. */}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
