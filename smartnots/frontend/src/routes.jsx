// ROL:     DRIVING ADAPTER
//          Yönlendirme tablosu. Kayıt ve giriş AYRI adreslerde; ana sayfa
//          oturum istiyor (spec → "Kayıt ve giriş ayrı sayfalardır").
// KALIP:   -

import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";

import { AuthProvider } from "./auth/AuthProvider.jsx";
import { RequireAuth } from "./auth/RequireAuth.jsx";
import Desk from "./Desk.jsx";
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
      <Route
        path="/"
        element={
          <RequireAuth>
            <Desk />
          </RequireAuth>
        }
      />
      {/* Bilinmeyen adres ana sayfaya; oturum yoksa RequireAuth onu
          girişe yönlendiriyor. */}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
