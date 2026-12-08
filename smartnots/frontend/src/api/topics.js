// ROL:     DRIVING ADAPTER
//          Konu başlığı uçlarının istemci tarafı. Her çağrı api/client.js
//          üzerinden geçiyor; oturum yenileme ve 401 davranışı orada
//          (ADR-0022).
// KALIP:   -

import { request } from "./client.js";

// topics, konu başlığı uçları.
//
// Yeniden adlandırma ve taşıma AYRI uçlar: sunucuda da ayrı, çünkü iki
// farklı kural kümesine bakıyorlar (ad tekilliği · döngü + derinlik).
export const topics = {
  // list, kullanıcının bütün konu başlıklarını düz liste olarak getirir.
  //
  // Ağaç istemcide kuruluyor (topics/tree.js). Sunucu iç içe JSON
  // döndürmüyor: aynı veri iki biçimde dolaşırdı ve iç içe biçim yalnız
  // istemciye hizmet ederdi.
  list: () => request("/topics"),

  // subtree, bir konu başlığını ve bütün torunlarını getirir.
  //
  // Sonuç konu başlığının KENDİSİNİ de içeriyor. Etiket toplama kapsamı bu
  // listeden geliyor.
  subtree: (id) => request(`/topics/${encodeURIComponent(id)}/subtree`),

  // statuses, dört okuma statüsünü getirir.
  //
  // Dört ad istemcide SABİT YAZILMIYOR: sunucuda da yazılı olduğu için
  // iki doğruluk kaynağı olurdu ve biri değişince diğeri sessizce
  // bozulurdu.
  statuses: () => request("/reading-statuses"),

  // create, konu başlığı açar. parentId boşsa konu başlığı kök olur.
  create: (name, parentId) =>
    request("/topics", {
      method: "POST",
      body: JSON.stringify({ name, parentId: parentId || "" }),
    }),

  // rename, konu başlığının adını değiştirir.
  rename: (id, name) =>
    request(`/topics/${encodeURIComponent(id)}/name`, {
      method: "PATCH",
      body: JSON.stringify({ name }),
    }),

  // move, konu başlığını başka bir üst başlığın altına taşır. parentId boşsa köke
  // taşınır. Alt ağaç onunla birlikte gider.
  move: (id, parentId) =>
    request(`/topics/${encodeURIComponent(id)}/parent`, {
      method: "PATCH",
      body: JSON.stringify({ parentId: parentId || "" }),
    }),

  // remove, konu başlığını siler. Yalnız içi boşken başarılı olur; dolu konu başlığı
  // için sunucu `topic.not_empty` döner.
  //
  // Adı `delete` değil çünkü `delete` JavaScript'te ayrılmış bir kelime
  // ve nesne alanı olarak kullanılması bazı araçları şaşırtıyor.
  remove: (id) =>
    request(`/topics/${encodeURIComponent(id)}`, { method: "DELETE" }),
};
