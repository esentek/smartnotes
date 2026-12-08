// ROL:     COMPOSITION
//          Testlerin sunucuyu taklit etme yolu.
// KALIP:   Test Double (Meszaros)

// ELLE yazılıyor, bir sahte sunucu kütüphanesiyle değil (ADR-0019).
// Sebebi: bu testlerin sorduğu şey "kaç istek gitti ve hangi sırayla" —
// o soruyu en doğrudan cevaplayan şey çağrıları biriktiren küçük bir
// kayıt defteri.

import { vi } from "vitest";

// installFetch, global fetch'i verilen yönlendiriciyle değiştirir.
//
// handler(path, init) bir { status, body } dönmeli. Dönen her çağrı
// calls dizisine yazılıyor; testler sıraya ve sayıya oradan bakıyor.
export function installFetch(handler) {
  const calls = [];

  const fake = vi.fn(async (url, init = {}) => {
    const path = String(url);
    calls.push({ path, init });

    const sonuc = (await handler(path, init)) || { status: 200, body: null };
    const text = sonuc.body == null ? "" : JSON.stringify(sonuc.body);

    return makeResponse(sonuc.status ?? 200, text);
  });

  globalThis.fetch = fake;
  return { calls, fetch: fake };
}

// makeResponse, fetch'in döndürdüğü Response nesnesinin ihtiyacımız olan
// kadarını taklit eder.
//
// clone() gerekiyor: client.js 401 gövdesini hata kodunu okumak için bir
// kez, hatayı kurmak için bir kez okuyor ve bir gövde iki kez okunamaz.
function makeResponse(status, text) {
  const res = {
    status,
    ok: status >= 200 && status < 300,
    async text() {
      return text;
    },
    async json() {
      return text ? JSON.parse(text) : null;
    },
    clone() {
      return makeResponse(status, text);
    },
  };
  return res;
}

// unauthorized, oturum hatası gövdesi üretir.
export const unauthorized = (code) => ({
  status: 401,
  body: { code, message: "oturum yok" },
});

export const ok = (body) => ({ status: 200, body });
