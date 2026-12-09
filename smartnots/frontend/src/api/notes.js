// ROL:     DRIVING ADAPTER
//          Not uçlarının istemci tarafı. Her çağrı api/client.js üzerinden
//          geçiyor; oturum yenileme ve 401 davranışı orada (ADR-0022).
// KALIP:   -

import { request } from "./client.js";

// notes, not uçları.
//
// Ad, gövde, statü ve konu başlığı AYRI uçlar: sunucuda da ayrı, çünkü
// dördü farklı kurallara bakıyor ve tek bir "güncelle" ucu her istekte
// hangi alanın değiştiğini çözmek zorunda kalırdı (ADR-0022).
//
// Bu dosya ilk sürümde VAR OLMAYAN uçları tarif ediyordu — not fazından
// önce yazılmıştı. Artık uçların hepsi gerçek.
export const notes = {
  // list, bir konu başlığının belirli statüdeki notlarını getirir.
  //
  // Sıra sunucudan geliyor: en son dokunulan başta. İstemci yeniden
  // sıralamıyor, yoksa iki sıralama kuralı olurdu.
  list: (topicId, status) =>
    request(
      `/topics/${encodeURIComponent(topicId)}/notes` +
        `?status=${encodeURIComponent(status)}`,
    ),

  // counts, bütün not sayılarını TEK istekte getirir.
  //
  // Ağaçtaki her statü satırı yanında sayı gösteriyor. Satır başına istek
  // yapılsaydı yirmi başlıklı bir ağaçta seksen istek olurdu.
  counts: () => request("/notes/counts"),

  // get, tek bir notu getirir.
  get: (id) => request(`/notes/${encodeURIComponent(id)}`),

  // create, yeni not açar.
  //
  // Gövde GÖNDERİLMİYOR: not boş gövdeyle açılıyor ve gövde not
  // sayfasında dolduruluyor. Statü de gönderilmiyor; sunucu
  // Okunacaklar'a düşürüyor.
  create: (topicId, title, sourceUrl) =>
    request("/notes", {
      method: "POST",
      body: JSON.stringify({ topicId, title, sourceUrl }),
    }),

  rename: (id, title) =>
    request(`/notes/${encodeURIComponent(id)}/title`, {
      method: "PATCH",
      body: JSON.stringify({ title }),
    }),

  updateBody: (id, body) =>
    request(`/notes/${encodeURIComponent(id)}/body`, {
      method: "PATCH",
      body: JSON.stringify({ body }),
    }),

  // updateSource, kaynak linkini değiştirir.
  //
  // Boş dize geçerli: kaynağı tamamen kaldırmak. Not açılırken de link
  // zorunlu değildi.
  updateSource: (id, sourceUrl) =>
    request(`/notes/${encodeURIComponent(id)}/source`, {
      method: "PATCH",
      body: JSON.stringify({ sourceUrl }),
    }),

  setStatus: (id, status) =>
    request(`/notes/${encodeURIComponent(id)}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    }),

  move: (id, topicId) =>
    request(`/notes/${encodeURIComponent(id)}/topic`, {
      method: "PATCH",
      body: JSON.stringify({ topicId }),
    }),

  remove: (id) =>
    request(`/notes/${encodeURIComponent(id)}`, { method: "DELETE" }),
};

// PAYLAŞIM UÇLARI BU DOSYADA DEĞİL. İlk sürümde buradaydılar ama arka uç
// karşılıkları yok; not-sharing ayrı bir yetenek ve ayrı bir faz. Var
// olmayan uçları şimdiden tarif etmek, o faz geldiğinde yanlış yolları
// düzeltmek demek olurdu — bu dosyanın başına gelen tam olarak buydu.
