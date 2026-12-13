// Kimlik uçlarının istemci tarafı.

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

  // requestPasswordReset, şifresini unutan kullanıcı için kod ister.
  //
  // Yanıt adresin kayıtlı olup olmadığını SÖYLEMİYOR ve istemci de bunu
  // yansıtmıyor: kayıtlı da olsa olmasa da "kod gönderildi" deniyor
  // (ADR-0027 kural 40).
  //
  // Akış yalnız gerçek gönderim kipinde açık; geliştirme kipinde sunucu
  // reddediyor ve sebebi mesajda geliyor (ADR-0030).
  requestPasswordReset: (email) =>
    request("/auth/password-reset-codes", {
      method: "POST",
      body: JSON.stringify({ email }),
    }),

  // changeDisplayName, hesabın görünen adını değiştirir.
  //
  // Yanıt GÜNCEL kullanıcıyı taşıyor: ekrana yazdığımız değil, sunucunun
  // döndüğü konuyor. Kendi yazdığımızı koysaydık kenar boşluklarının
  // atıldığı sayfayı yenileyene kadar görünmezdi.
  changeDisplayName: (displayName) =>
    request("/account/display-name", {
      method: "PATCH",
      body: JSON.stringify({ displayName }),
    }),

  // changePassword, oturumu açık kullanıcının şifresini değiştirir.
  //
  // MEVCUT ŞİFRE İSTENİYOR: oturum açık olması yetmiyor. Açık bırakılmış
  // bir bilgisayarın başına geçen biri şifreyi değiştirip hesabı tamamen
  // ele geçirebilirdi.
  //
  // ŞİFRE TEKRARI GÖNDERİLMİYOR: iki alanın eşitliği burada, istemcide
  // denetleniyor. Gönderilseydi şifre ağdan iki kez geçerdi.
  //
  // Yanıt yeni oturum çerezlerini TAŞIYOR: sunucu bütün oturumları
  // düşürüp bu tarayıcı için yenisini açıyor, dolayısıyla kullanıcı
  // kendi işleminden sonra dışarı düşmüyor.
  changePassword: ({ currentPassword, newPassword }) =>
    request("/account/password", {
      method: "POST",
      body: JSON.stringify({ currentPassword, newPassword }),
    }),

  // resetPassword, kodla yeni şifreyi belirler.
  //
  // Şifre tekrarı GÖNDERİLMİYOR — kayıt akışıyla aynı gerekçe.
  resetPassword: ({ email, code, password }) =>
    request("/auth/password-reset", {
      method: "POST",
      body: JSON.stringify({ email, code, password }),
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
