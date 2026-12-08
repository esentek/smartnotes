// ROL:     DRIVING ADAPTER
//          AuthProvider'ın taşıdığı durumu okuma yolu.
// KALIP:   -

import { useContext } from "react";

import { AuthContext } from "./AuthProvider.jsx";

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    // Sağlayıcı dışında çağrılırsa SESSİZCE boş dönmek yerine patlıyoruz:
    // boş dönseydi bileşen "girişsiz" sanıp giriş ekranı gösterirdi ve
    // hata ancak kullanıcıda ortaya çıkardı.
    throw new Error("useAuth, AuthProvider içinde çağrılmalı");
  }
  return ctx;
}
