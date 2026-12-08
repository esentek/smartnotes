// ROL:     DRIVING ADAPTER
//          Not, açıklama, etiket ve paylaşım uçlarının istemci tarafı.
// KALIP:   -

// DİKKAT — bu uçların arka uç karşılığı HENÜZ YOK. notes modülünün bu
// kısmı sonraki fazda yazılacak. Yollar şimdiden /api/v1 altında
// yazıldı ki o faz geldiğinde bu dosya değişmesin (ADR-0022).
//
// O zamana kadar not ekranı boş geliyor: çağrılar 404 alıyor, Desk
// onları yakalayıp boş listeyle çiziyor. Çöküyor değil, boş görünüyor.
//
// KONU BAŞLIĞI UÇLARI BU DOSYADA DEĞİL: api/topics.js içinde ve arka uç
// karşılıkları yazıldı (03-topic-tree). Burada da tutulsalardı iki
// doğruluk kaynağı olurdu ve buradaki yollar artık yanlış.

import { request } from "./client.js";

export const api = {
  shared: () => request("/shared"),

  createNote: (body) =>
    request("/notes", { method: "POST", body: JSON.stringify(body) }),
  getNote: (id) => request("/notes/" + id),
  patchNote: (id, body) =>
    request("/notes/" + id, { method: "PATCH", body: JSON.stringify(body) }),
  deleteNote: (id) => request("/notes/" + id, { method: "DELETE" }),

  annotations: (noteId) => request("/notes/" + noteId + "/annotations"),
  addAnn: (noteId, body) =>
    request("/notes/" + noteId + "/annotations", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  addTurn: (id, paste, replaceTurnId) =>
    request("/annotations/" + id + "/turns", {
      method: "POST",
      body: JSON.stringify({ paste, replaceTurnId: replaceTurnId || "" }),
    }),
  delTurn: (id, turnId) =>
    request("/annotations/" + id + "/turns/" + turnId, { method: "DELETE" }),
  delAnn: (id) =>
    request("/annotations/" + id + "?confirm=true", { method: "DELETE" }),
  addTag: (id, name) =>
    request("/annotations/" + id + "/tags", {
      method: "POST",
      body: JSON.stringify({ name }),
    }),

  topicTags: (id) => request("/topics/" + id + "/tags"),
  tagResults: (id, name) =>
    request("/topics/" + id + "/tags/" + encodeURIComponent(name) + "/results"),

  share: (noteId, email) =>
    request("/notes/" + noteId + "/shares", {
      method: "POST",
      body: JSON.stringify({ email }),
    }),
  shares: (noteId) => request("/notes/" + noteId + "/shares"),
  unshare: (id) => request("/shares/" + id, { method: "DELETE" }),
  setShareStatus: (id, status) =>
    request("/shares/" + id, { method: "PATCH", body: JSON.stringify({ status }) }),
};

// fetchTitle, ilk sürümde vardı ve KALDIRILDI: kullanıcının verdiği adrese
// sunucunun gitmesi bir SSRF açığıydı. Arka uç internete çıkmıyor
// (ADR-0020, ADR-0027 kural 13).
