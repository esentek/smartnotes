// ROL:     DRIVING ADAPTER
//          Kimlik uçlarının istemci tarafı.
// KALIP:   -

import { request } from "./client.js";

export const auth = {
  // requestCode, adres için doğrulama kodu ister.
  //
  // Yanıt adresin kayıtlı olup olmadığını SÖYLEMİYOR; istemci de bunu
  // kullanıcıya yansıtmıyor (ADR-0027 kural 40).
  //
  // Geliştirme modunda yanıt devCode taşıyor ve kullanıcıya hangi kodu
  // gireceği bildiriliyor. Üretimde alan hiç gelmiyor, dolayısıyla uyarı
  // da çıkmıyor (ADR-0030).
  requestCode: (email) =>
    request("/auth/verification-codes", {
      method: "POST",
      body: JSON.stringify({ email }),
    }),

  // register, kodla birlikte hesabı açar.
  //
  // ŞİFRE TEKRARI GÖNDERİLMİYOR: iki alanın eşitliği bir istemci
  // doğrulamasıdır. Gönderilseydi şifre ağdan iki kez geçerdi.
  register: ({ displayName, email, password, code }) =>
    request("/auth/register", {
      method: "POST",
      body: JSON.stringify({ displayName, email, password, code }),
    }),

  login: (email, password) =>
    request("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  // logout, SUNUCUYA gidiyor. Yalnız tarayıcı durumunu temizlemek çıkış
  // değildir: sunucudaki yenileme kaydı durdukça jeton çalınmışsa hâlâ
  // çalışır (ADR-0027 kural 11).
  logout: () => request("/auth/logout", { method: "POST" }, false),

  // me, oturum sahibini sorar. İstemci açılışta kim olduğunu buradan
  // öğreniyor; tarayıcıda saklanmış bir kopyadan DEĞİL — orada tutulan
  // kopya yalan söyleyebiliyor.
  me: () => request("/me"),
};
