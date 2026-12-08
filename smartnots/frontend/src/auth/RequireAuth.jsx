// ROL:     DRIVING ADAPTER
//          Girişsiz ziyaretçiyi giriş sayfasına yönlendiren kapı.
// KALIP:   Guard

import { Navigate, useLocation } from "react-router-dom";

import { AUTH_ANONYMOUS, AUTH_CHECKING } from "./AuthProvider.jsx";
import { useAuth } from "./useAuth.js";

export function RequireAuth({ children }) {
  const { status } = useAuth();
  const location = useLocation();

  // SORGULARKEN hiçbir şey göstermiyoruz — ne defter ne giriş ekranı.
  // Giriş ekranı gösterilseydi, açık oturumu olan kullanıcı her sayfa
  // yenilemesinde onu bir an görürdü (spec → "Açılışta giriş ekranı
  // titremez").
  if (status === AUTH_CHECKING) {
    return <Bekleme />;
  }

  if (status === AUTH_ANONYMOUS) {
    // Nereye gitmek istediğini taşıyoruz: giriş yaptıktan sonra oraya
    // dönebilsin.
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }

  return children;
}

function Bekleme() {
  return (
    <div className="min-h-screen flex items-center justify-center">
      <p className="text-sm text-stone-500">Yükleniyor…</p>
    </div>
  );
}
