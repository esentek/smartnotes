// pages/ForgotPasswordPage.jsx testleri.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it } from "vitest";

import { resetForTests } from "../api/client.js";
import { AuthProvider } from "../auth/AuthProvider.jsx";
import { installFetch, ok, unauthorized } from "../test/fetchMock.js";
import { ForgotPasswordPage } from "./ForgotPasswordPage.jsx";

beforeEach(() => {
  resetForTests();
});

// kur, sayfayı açar. Açılıştaki /me çağrısı 401 dönüyor: şifresini
// unutan kişinin oturumu zaten yok.
async function kur(handler) {
  const mock = installFetch((path, init) => {
    if (path.endsWith("/me")) return unauthorized("auth.no_session");
    return handler(path, init);
  });

  render(
    <MemoryRouter initialEntries={["/forgot-password"]}>
      <AuthProvider>
        <Routes>
          <Route path="/forgot-password" element={<ForgotPasswordPage />} />
          <Route path="/login" element={<p>Giriş sayfası</p>} />
        </Routes>
      </AuthProvider>
    </MemoryRouter>,
  );

  await screen.findByText("Şifremi değiştir");
  await waitFor(() =>
    expect(mock.calls.some((c) => c.path.endsWith("/me"))).toBe(true),
  );
  return mock;
}

// kodAl, birinci adımı tamamlar: adresi yazar ve kodu ister.
async function getCode(user, address = "omer@example.com") {
  await user.type(screen.getByLabelText("E-posta"), address);
  await user.click(screen.getByText("Doğrulama kodu gönder"));
  await waitFor(() => screen.getByLabelText("Doğrulama kodu"));
}

const CODE_PATH = "/auth/password-reset-codes";
const SIFIRLAMA_YOLU = "/auth/password-reset";

describe("form yapısı", () => {
  it("baştan yalnız adres kutusu görünür", async () => {
    // Kod ve şifre kutuları İKİNCİ adımda açılıyor; kullanıcı önce
    // adresini yazıp kod istiyor.
    await kur(() => ok(null));

    expect(screen.getByLabelText("E-posta")).toBeTruthy();
    expect(screen.queryByLabelText("Doğrulama kodu")).toBeNull();
    expect(screen.queryByLabelText("Yeni şifre")).toBeNull();
    expect(screen.queryByLabelText("Yeni şifre tekrar")).toBeNull();
  });

  it("kod istenmeden gönder düğmesi basılamaz", async () => {
    await kur(() => ok(null));

    expect(screen.getByText("Şifremi değiştir").disabled).toBe(true);
  });

  it("kod gelince üç kutu birden açılır", async () => {
    const user = userEvent.setup();
    await kur(() => ok({}));

    await getCode(user);

    expect(screen.getByLabelText("Doğrulama kodu")).toBeTruthy();
    expect(screen.getByLabelText("Yeni şifre")).toBeTruthy();
    expect(screen.getByLabelText("Yeni şifre tekrar")).toBeTruthy();
    expect(screen.getByText("Kodu yeniden gönder")).toBeTruthy();
  });
});

describe("kod isteme", () => {
  it("adres yazılmadan istek GÖNDERİLMEZ", async () => {
    const user = userEvent.setup();
    const { calls } = await kur(() => ok(null));

    await user.click(screen.getByText("Doğrulama kodu gönder"));

    expect(screen.getByRole("alert").textContent).toContain("e-posta");
    expect(calls.filter((c) => c.path.endsWith(CODE_PATH))).toHaveLength(0);
  });

  it("adres yalnız e-posta alanıyla gönderilir", async () => {
    const user = userEvent.setup();
    const { calls } = await kur(() => ok({}));

    await getCode(user);

    const req = calls.find((c) => c.path.endsWith(CODE_PATH));
    expect(JSON.parse(req.init.body)).toEqual({ email: "omer@example.com" });
  });

  it("adresin kayıtlı olup olmadığı SÖYLENMEZ", async () => {
    // Sunucu kayıtlı ve kayıtsız adres için aynı yanıtı veriyor; ekran
    // da ayrım yapmıyor. Yapsaydı bu sayfa bir adres doğrulama aracına
    // dönerdi (ADR-0027 kural 40).
    const user = userEvent.setup();
    await kur(() => ok({}));

    await getCode(user);

    const notice = screen.getByRole("status").textContent;
    expect(notice).toContain("Adres kayıtlıysa");
    expect(notice).not.toContain("bulunamadı");
    expect(notice).not.toContain("kayıtlı değil");
  });

  it("dev kipinde sunucunun reddi kullanıcıya gösterilir", async () => {
    // Bu uç dev kipinde hiç çalışmıyor: gerçek posta gönderimi yoksa
    // kodu kullanıcıya ulaştıracak bir yol da yok (ADR-0030).
    const user = userEvent.setup();
    await kur((path) =>
      path.endsWith(CODE_PATH)
        ? {
            status: 503,
            body: {
              code: "auth.password_reset_unavailable",
              message: "şifre sıfırlama bu kurulumda kapalı",
            },
          }
        : ok(null),
    );

    await user.type(screen.getByLabelText("E-posta"), "omer@example.com");
    await user.click(screen.getByText("Doğrulama kodu gönder"));

    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toContain("kapalı"),
    );
    // Reddedilen istekten sonra ikinci adım AÇILMIYOR: girilecek kod yok.
    expect(screen.queryByLabelText("Doğrulama kodu")).toBeNull();
  });
});

describe("istemci doğrulaması isteği engeller", () => {
  async function denemeyeHazirla() {
    const user = userEvent.setup();
    const mock = await kur((path) =>
      path.endsWith(CODE_PATH) ? ok({}) : ok(null),
    );
    await getCode(user);
    return { user, calls: mock.calls };
  }

  it("kod kutusu boşken sıfırlama GÖNDERİLMEZ", async () => {
    const { user, calls } = await denemeyeHazirla();

    await user.type(screen.getByLabelText("Yeni şifre"), "yenisifre123");
    await user.type(screen.getByLabelText("Yeni şifre tekrar"), "yenisifre123");
    await user.click(screen.getByText("Şifremi değiştir"));

    expect(screen.getByRole("alert").textContent).toContain(
      "Doğrulama kodunu girin",
    );
    expect(calls.filter((c) => c.path.endsWith(SIFIRLAMA_YOLU))).toHaveLength(
      0,
    );
  });

  it("kısa şifre sunucuya GÖNDERİLMEZ", async () => {
    const { user, calls } = await denemeyeHazirla();

    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");
    await user.type(screen.getByLabelText("Yeni şifre"), "kisa");
    await user.type(screen.getByLabelText("Yeni şifre tekrar"), "kisa");
    await user.click(screen.getByText("Şifremi değiştir"));

    expect(screen.getByRole("alert").textContent).toContain("en az 10");
    expect(calls.filter((c) => c.path.endsWith(SIFIRLAMA_YOLU))).toHaveLength(
      0,
    );
  });

  it("şifre tekrarı eşleşmezse sıfırlama GÖNDERİLMEZ", async () => {
    const { user, calls } = await denemeyeHazirla();

    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");
    await user.type(screen.getByLabelText("Yeni şifre"), "yenisifre123");
    await user.type(screen.getByLabelText("Yeni şifre tekrar"), "baskasifre99");
    await user.click(screen.getByText("Şifremi değiştir"));

    expect(screen.getByRole("alert").textContent).toContain("eşleşmiyor");
    expect(calls.filter((c) => c.path.endsWith(SIFIRLAMA_YOLU))).toHaveLength(
      0,
    );
  });
});

describe("sıfırlamanın tamamlanması", () => {
  async function sifirla(handler) {
    const user = userEvent.setup();
    const mock = await kur(handler);
    await getCode(user);
    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");
    await user.type(screen.getByLabelText("Yeni şifre"), "yenisifre123");
    await user.type(screen.getByLabelText("Yeni şifre tekrar"), "yenisifre123");
    await user.click(screen.getByText("Şifremi değiştir"));
    return mock;
  }

  it("şifre tekrarı sunucuya GÖNDERİLMEZ", async () => {
    // İki kutunun eşitliği bir istemci doğrulaması. Gönderilseydi şifre
    // ağdan iki kez geçerdi.
    const { calls } = await sifirla((path) =>
      path.endsWith(CODE_PATH) || path.endsWith(SIFIRLAMA_YOLU)
        ? ok({ ok: true })
        : ok(null),
    );

    await waitFor(() => screen.getByText("Giriş sayfası"));

    const req = calls.find((c) => c.path.endsWith(SIFIRLAMA_YOLU));
    const body = JSON.parse(req.init.body);
    expect(body.passwordRepeat).toBeUndefined();
    expect(Object.keys(body).sort()).toEqual(["code", "email", "password"]);
  });

  it("şifre değişince OTURUM AÇILMAZ, girişe dönülür", async () => {
    // Sunucu da oturum açmıyor: kod posta kutusundan geldi ve posta
    // kutusu başka bir cihazda olabilir.
    await sifirla((path) =>
      path.endsWith(CODE_PATH) || path.endsWith(SIFIRLAMA_YOLU)
        ? ok({ ok: true })
        : ok(null),
    );

    await waitFor(() => expect(screen.getByText("Giriş sayfası")).toBeTruthy());
  });

  it("yanlış kod kullanıcıya gösterilir ve formda kalınır", async () => {
    await sifirla((path) => {
      if (path.endsWith(CODE_PATH)) return ok({});
      if (path.endsWith(SIFIRLAMA_YOLU)) {
        return {
          status: 400,
          body: {
            code: "auth.code_invalid",
            message: "doğrulama kodu hatalı",
          },
        };
      }
      return ok(null);
    });

    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toContain("hatalı"),
    );
    expect(screen.queryByText("Giriş sayfası")).toBeNull();
    // Düğme yeniden basılabilir durumda: kullanıcı kodu düzeltip
    // tekrar deneyebilmeli.
    expect(screen.getByText("Şifremi değiştir").disabled).toBe(false);
  });
});
