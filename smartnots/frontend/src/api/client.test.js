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
    let meCall = 0;

    const { calls } = installFetch((path) => {
      if (path.endsWith("/auth/refresh")) return ok(null);
      meCall++;
      // İlk çağrı sönmüş, ikincisi başarılı.
      return meCall === 1
        ? unauthorized("auth.session_expired")
        : ok({ email: "omer@example.com" });
    });

    const result = await request("/me");

    expect(result).toEqual({ email: "omer@example.com" });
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
    let wasClosed = false;
    setSessionLostHandler(() => {
      wasClosed = true;
    });

    installFetch((path) =>
      path.endsWith("/auth/refresh")
        ? unauthorized("auth.refresh_invalid")
        : unauthorized("auth.session_expired"),
    );

    await expect(request("/me")).rejects.toThrow();

    expect(wasClosed).toBe(true);
  });

  it("no_session görünce DE yenileme dener", async () => {
    // Erişim çerezi jetonla AYNI anda sönüyor ve söndüğü an tarayıcı onu
    // hiç göndermiyor; sunucu o zaman auth.no_session diyor. Yenileme
    // yalnız auth.session_expired'a bağlansaydı tarayıcıda sessiz
    // yenileme HİÇ çalışmaz, kullanıcı on beş dakikada bir giriş ekranına
    // düşerdi.
    let meCount = 0;

    const { calls } = installFetch((path) => {
      if (path.endsWith("/auth/refresh")) return ok(null);
      meCount++;
      return meCount === 1
        ? unauthorized("auth.no_session")
        : ok({ email: "omer@example.com" });
    });

    const result = await request("/me");

    expect(result).toEqual({ email: "omer@example.com" });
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
    const expired = new Set([
      "/api/v1/a",
      "/api/v1/b",
      "/api/v1/c",
      "/api/v1/d",
      "/api/v1/e",
    ]);
    let refreshCount = 0;

    const { calls } = installFetch(async (path) => {
      if (path.endsWith("/auth/refresh")) {
        refreshCount++;
        // Gerçek sunucu gibi biraz gecikiyor: eşzamanlılık böyle
        // sınanabiliyor.
        await new Promise((r) => setTimeout(r, 10));
        // Yenileme bitince bütün yollar tekrar geçerli.
        expired.clear();
        return ok(null);
      }
      return expired.has(path)
        ? unauthorized("auth.session_expired")
        : ok({ path: path });
    });

    await Promise.all(["/a", "/b", "/c", "/d", "/e"].map((p) => request(p)));

    expect(refreshCount).toBe(1);

    const refreshes = calls.filter((c) => c.path.endsWith("/auth/refresh"));
    expect(refreshes).toHaveLength(1);
  });

  it("biten yenilemeden sonra yeniden denenebilir", async () => {
    // Uçuştaki söz temizlenmezse ikinci bir sönme hiç yenilenemezdi.
    let refreshing = 0;
    let expired = true;

    installFetch(async (path) => {
      if (path.endsWith("/auth/refresh")) {
        refreshing++;
        expired = false;
        return ok(null);
      }
      return expired ? unauthorized("auth.session_expired") : ok({ ok: true });
    });

    await request("/me");
    expect(refreshing).toBe(1);

    expired = true;
    await request("/me");
    expect(refreshing).toBe(2);
  });
});

describe("kimlik uçlarında 401 oturum sönmesi DEĞİLDİR", () => {
  it("giriş 401 alınca yenileme denemez ve oturumu kapatmaz", async () => {
    // Giriş ucunda 401, "yazdığın şifre yanlış" demek — "oturumun öldü"
    // değil. Zaten oturum açmak için çağrılıyor.
    //
    // Yenileme denenseydi: yenileme jetonu TEK KULLANIMLIK ve dönüyor;
    // işaretli bir jeton ikinci kez gelirse sunucu bunu hırsızlık sayıp o
    // hesabın BÜTÜN oturumlarını düşürüyor (ADR-0029). Yani başka bir
    // sekmede oturumu açıkken şifresini yanlış yazan kullanıcı, çalışan
    // oturumunu da kaybedebilirdi.
    let wasClosed = false;
    setSessionLostHandler(() => {
      wasClosed = true;
    });

    const { calls } = installFetch(() => ({
      status: 401,
      body: {
        code: "auth.invalid_credentials",
        message: "e-posta ya da şifre hatalı",
      },
    }));

    await expect(
      request("/auth/login", { method: "POST" }),
    ).rejects.toMatchObject({
      status: 401,
      code: "auth.invalid_credentials",
      message: "e-posta ya da şifre hatalı",
    });

    expect(calls.filter((c) => c.path.endsWith("/auth/refresh"))).toHaveLength(
      0,
    );
    expect(wasClosed).toBe(false);
    expect(calls).toHaveLength(1);
  });

  it("kayıt ucu için de aynı", async () => {
    let wasClosed = false;
    setSessionLostHandler(() => {
      wasClosed = true;
    });

    const { calls } = installFetch(() => unauthorized("auth.code_invalid"));

    await expect(
      request("/auth/register", { method: "POST" }),
    ).rejects.toThrow();

    expect(calls.filter((c) => c.path.endsWith("/auth/refresh"))).toHaveLength(
      0,
    );
    expect(wasClosed).toBe(false);
  });

  it("korunan uçta 401 HÂLÂ yenileme deniyor", async () => {
    // Ayrım yalnız kimlik uçlarında; sessiz yenileme onlar dışında aynen
    // çalışmaya devam etmeli.
    const { calls } = installFetch(() => unauthorized("auth.no_session"));

    await expect(request("/notes/summary")).rejects.toThrow();

    expect(calls.filter((c) => c.path.endsWith("/auth/refresh"))).toHaveLength(
      1,
    );
  });
});

describe("sunucu bizim hata gövdemizi döndüremezse", () => {
  it("502'de 'istek başarısız' değil, anlaşılır bir yazı gösterilir", async () => {
    // Uygulama yeniden başlarken vekil sunucu 502 veriyor ve gövdesi bizim
    // JSON'umuz değil — kendi HTML sayfası. Kullanıcı "istek başarısız"
    // görüyordu ve şifresini mi yanlış yazdığını yoksa sunucunun mu kapalı
    // olduğunu anlayamıyordu.
    installFetch(() => ({ status: 502, body: null }));

    const err = await request("/auth/login", { method: "POST" }).catch(
      (e) => e,
    );

    expect(err.status).toBe(502);
    expect(err.message).not.toBe("istek başarısız");
    expect(err.message).toContain("Sunucu");
  });

  it("ağa hiç çıkılamazsa Türkçe bir mesaj veriliyor", async () => {
    // fetch bu durumda FIRLATIYOR, yanıt dönmüyor. Yakalanmasaydı
    // kullanıcıya tarayıcının İngilizce "Failed to fetch" yazısı görünürdü.
    globalThis.fetch = () => Promise.reject(new TypeError("Failed to fetch"));

    const err = await request("/me").catch((e) => e);

    expect(err.name).toBe("ApiError");
    expect(err.status).toBe(0);
    expect(err.message).toContain("ulaşılamadı");
  });
});
