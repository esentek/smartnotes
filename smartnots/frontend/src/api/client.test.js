// api/client.js testleri.

import { beforeEach, describe, expect, it } from "vitest";

import { installFetch, ok, unauthorized } from "../test/fetchMock.js";
import { request, resetForTests, setSessionLostHandler } from "./client.js";

beforeEach(() => {
  resetForTests();
});

describe("istek gönderme", () => {
  it("her isteğe credentials: include koyar", async () => {
    // Bu tek satır olmazsa tarayıcı oturum çerezini göndermez ve her
    // istek 401 alır.
    const { calls } = installFetch(() => ok({ id: "1" }));

    await request("/me");

    expect(calls).toHaveLength(1);
    expect(calls[0].init.credentials).toBe("include");
  });

  it("jetona hiç dokunmaz", async () => {
    // Jeton HttpOnly çerezde; JavaScript onu okuyamıyor. İstemci kodunda
    // jetonun adı bile geçmemeli (ADR-0027 kural 30).
    const { calls } = installFetch(() => ok(null));

    await request("/me");

    const baslıklar = JSON.stringify(calls[0].init.headers || {});
    expect(baslıklar).not.toContain("Authorization");
    expect(baslıklar).not.toContain("Bearer");
  });

  it("hata gövdesindeki kodu ve mesajı taşır", async () => {
    installFetch(() => ({
      status: 409,
      body: { code: "auth.email_taken", message: "bu adres zaten kayıtlı" },
    }));

    await expect(
      request("/auth/register", { method: "POST" }),
    ).rejects.toMatchObject({
      status: 409,
      code: "auth.email_taken",
      message: "bu adres zaten kayıtlı",
    });
  });
});

describe("oturum sönmesi", () => {
  it("session_expired görünce bir kez yeniler ve isteği tekrarlar", async () => {
    let meCagrisi = 0;

    const { calls } = installFetch((path) => {
      if (path.endsWith("/auth/refresh")) return ok(null);
      meCagrisi++;
      // İlk çağrı sönmüş, ikincisi başarılı.
      return meCagrisi === 1
        ? unauthorized("auth.session_expired")
        : ok({ email: "omer@example.com" });
    });

    const sonuc = await request("/me");

    expect(sonuc).toEqual({ email: "omer@example.com" });
    expect(calls.map((c) => c.path)).toEqual([
      "/api/v1/me",
      "/api/v1/auth/refresh",
      "/api/v1/me",
    ]);
  });

  it("yenileme isteğinin kendisi 401 alırsa tekrar denemez", async () => {
    // SONSUZ DÖNGÜ ENGELİ: denenseydi sönmüş bir oturum sunucuya sonsuz
    // yenileme isteği gönderirdi.
    const { calls } = installFetch(() => unauthorized("auth.refresh_invalid"));

    await expect(
      request("/auth/refresh", { method: "POST" }),
    ).rejects.toThrow();

    expect(calls).toHaveLength(1);
  });

  it("yenileme başarısız olursa oturumu kapatır", async () => {
    let kapandi = false;
    setSessionLostHandler(() => {
      kapandi = true;
    });

    installFetch((path) =>
      path.endsWith("/auth/refresh")
        ? unauthorized("auth.refresh_invalid")
        : unauthorized("auth.session_expired"),
    );

    await expect(request("/me")).rejects.toThrow();

    expect(kapandi).toBe(true);
  });

  it("no_session görünce DE yenileme dener", async () => {
    // Erişim çerezi jetonla AYNI anda sönüyor ve söndüğü an tarayıcı onu
    // hiç göndermiyor; sunucu o zaman auth.no_session diyor. Yenileme
    // yalnız auth.session_expired'a bağlansaydı tarayıcıda sessiz
    // yenileme HİÇ çalışmaz, kullanıcı on beş dakikada bir giriş ekranına
    // düşerdi.
    let meSayisi = 0;

    const { calls } = installFetch((path) => {
      if (path.endsWith("/auth/refresh")) return ok(null);
      meSayisi++;
      return meSayisi === 1
        ? unauthorized("auth.no_session")
        : ok({ email: "omer@example.com" });
    });

    const sonuc = await request("/me");

    expect(sonuc).toEqual({ email: "omer@example.com" });
    expect(calls.map((c) => c.path)).toEqual([
      "/api/v1/me",
      "/api/v1/auth/refresh",
      "/api/v1/me",
    ]);
  });
});

describe("tek uçuşlu yenileme", () => {
  it("eşzamanlı beş 401 tek yenileme isteği üretir", async () => {
    // BU TESTİN NÖBETÇİLİK ETTİĞİ ŞEY: yenileme jetonu her kullanımda
    // dönüyor ve kullanılan kayıt "kullanıldı" diye işaretleniyor.
    // İşaretli bir jeton ikinci kez gelirse sunucu bunu HIRSIZLIK sayıp
    // hesabın BÜTÜN oturumlarını düşürüyor.
    //
    // Yani tek uçuş olmazsa NORMAL KULLANIM kullanıcıyı attırıyor
    // (design → karar 12).
    const sonmus = new Set([
      "/api/v1/a",
      "/api/v1/b",
      "/api/v1/c",
      "/api/v1/d",
      "/api/v1/e",
    ]);
    let yenilemeSayisi = 0;

    const { calls } = installFetch(async (path) => {
      if (path.endsWith("/auth/refresh")) {
        yenilemeSayisi++;
        // Gerçek sunucu gibi biraz gecikiyor: eşzamanlılık böyle
        // sınanabiliyor.
        await new Promise((r) => setTimeout(r, 10));
        // Yenileme bitince bütün yollar tekrar geçerli.
        sonmus.clear();
        return ok(null);
      }
      return sonmus.has(path)
        ? unauthorized("auth.session_expired")
        : ok({ yol: path });
    });

    await Promise.all(["/a", "/b", "/c", "/d", "/e"].map((p) => request(p)));

    expect(yenilemeSayisi).toBe(1);

    const yenilemeler = calls.filter((c) => c.path.endsWith("/auth/refresh"));
    expect(yenilemeler).toHaveLength(1);
  });

  it("biten yenilemeden sonra yeniden denenebilir", async () => {
    // Uçuştaki söz temizlenmezse ikinci bir sönme hiç yenilenemezdi.
    let yenileme = 0;
    let sonmus = true;

    installFetch(async (path) => {
      if (path.endsWith("/auth/refresh")) {
        yenileme++;
        sonmus = false;
        return ok(null);
      }
      return sonmus ? unauthorized("auth.session_expired") : ok({ ok: true });
    });

    await request("/me");
    expect(yenileme).toBe(1);

    sonmus = true;
    await request("/me");
    expect(yenileme).toBe(2);
  });
});
