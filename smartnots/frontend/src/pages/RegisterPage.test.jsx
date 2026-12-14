// pages/RegisterPage.jsx testleri.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it } from "vitest";

import { resetForTests } from "../api/client.js";
import { AuthProvider } from "../auth/AuthProvider.jsx";
import { installFetch, ok, unauthorized } from "../test/fetchMock.js";
import { RegisterPage } from "./RegisterPage.jsx";

beforeEach(() => {
  resetForTests();
});

// setup, kayıt sayfasını açar. Açılıştaki /me çağrısı 401 dönüyor:
// kayıt olmaya gelen kişinin oturumu yok.
//
// Açılış sorgusunun OTURMASI bekleniyor: beklenmezse sorgu testin
// senkron kısmından sonra çözülüyor ve React "act() dışında durum
// değişti" uyarısı veriyor. Uyarı testi düşürmüyor ama çıktıyı
// kirletiyor ve gerçek bir uyarıyı gizleyebilir.
async function setup(handler) {
  const mock = installFetch((path, init) => {
    if (path.endsWith("/me")) return unauthorized("auth.no_session");
    return handler(path, init);
  });

  render(
    <MemoryRouter initialEntries={["/register"]}>
      <AuthProvider>
        <Routes>
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/" element={<p>Ana sayfa</p>} />
        </Routes>
      </AuthProvider>
    </MemoryRouter>,
  );
  // Sayfa çizildi; açılış sorgusu çözülene kadar bekleniyor.
  await screen.findByText("Kaydol");
  await waitFor(() =>
    expect(mock.calls.some((c) => c.path.endsWith("/me"))).toBe(true),
  );
  return mock;
}

async function fillForm(user, { password = "gizlisifre123", again } = {}) {
  await user.type(screen.getByLabelText("Kullanıcı ismi"), "Ömer");
  await user.type(screen.getByLabelText("Mail"), "omer@example.com");
  await user.type(screen.getByLabelText("Şifre"), password);
  await user.type(screen.getByLabelText("Şifre tekrar"), again ?? password);
}

describe("form yapısı", () => {
  it("dört alan, kod gönderme düğmesi ve kaydol düğmesi taşır", async () => {
    await setup(() => ok(null));

    expect(screen.getByLabelText("Kullanıcı ismi")).toBeTruthy();
    expect(screen.getByLabelText("Mail")).toBeTruthy();
    expect(screen.getByLabelText("Şifre")).toBeTruthy();
    expect(screen.getByLabelText("Şifre tekrar")).toBeTruthy();
    expect(screen.getByText("Doğrulama kodu gönder")).toBeTruthy();
    expect(screen.getByText("Kaydol")).toBeTruthy();
  });

  it("kod kutusu baştan görünmez", async () => {
    // Kutu, kod istendikten SONRA açılıyor (spec → "Kod gönderilince
    // kutu açılır").
    await setup(() => ok(null));

    expect(screen.queryByLabelText("Doğrulama kodu")).toBeNull();
  });
});

describe("kod gönderme", () => {
  it("düğmeye basınca kod kutusu açılır ve kullanıcıya kod bildirilir", async () => {
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith("/auth/verification-codes")
        ? ok({ devCode: "11111" })
        : ok(null),
    );

    await user.type(screen.getByLabelText("Mail"), "omer@example.com");
    await user.click(screen.getByText("Doğrulama kodu gönder"));

    await waitFor(() =>
      expect(screen.getByLabelText("Doğrulama kodu")).toBeTruthy(),
    );

    // Geliştirme modunda e-posta GİTMİYOR; kullanıcıya hangi kodu
    // gireceği söyleniyor (ADR-0030).
    const notice = screen.getByRole("status").textContent;
    expect(notice).toContain("11111");
    expect(notice).toContain("gönderilmedi");
  });

  it("üretimde kod yanıtta gelmediği için uyarı çıkmaz", async () => {
    // devCode alanı üretimde HİÇ gelmiyor (`omitempty`), dolayısıyla
    // kullanıcıya "şu kodu gir" denmiyor; posta kutusuna yönlendiriliyor.
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith("/auth/verification-codes") ? ok({}) : ok(null),
    );

    await user.type(screen.getByLabelText("Mail"), "omer@example.com");
    await user.click(screen.getByText("Doğrulama kodu gönder"));

    await waitFor(() =>
      expect(screen.getByLabelText("Doğrulama kodu")).toBeTruthy(),
    );

    const notice = screen.getByRole("status").textContent;
    expect(notice).toContain("e-posta adresinize gönderildi");
    expect(notice).not.toContain("Geliştirme modu");
  });

  it("adres yazılmadan kod istenmez", async () => {
    const user = userEvent.setup();
    const { calls } = await setup(() => ok(null));

    await user.click(screen.getByText("Doğrulama kodu gönder"));

    expect(screen.getByRole("alert").textContent).toContain("e-posta");
    const codeRequests = calls.filter((c) =>
      c.path.endsWith("/auth/verification-codes"),
    );
    expect(codeRequests).toHaveLength(0);
  });
});

describe("istemci doğrulaması isteği engeller", () => {
  it("kod kutusu boşken kayıt isteği GÖNDERİLMEZ", async () => {
    const user = userEvent.setup();
    const { calls } = await setup((path) =>
      path.endsWith("/auth/verification-codes")
        ? ok({ devCode: "11111" })
        : ok(null),
    );

    await fillForm(user);
    await user.click(screen.getByText("Doğrulama kodu gönder"));
    await waitFor(() => screen.getByLabelText("Doğrulama kodu"));

    await user.click(screen.getByText("Kaydol"));

    expect(screen.getByRole("alert").textContent).toContain(
      "Doğrulama kodunu girin",
    );
    expect(calls.filter((c) => c.path.endsWith("/auth/register"))).toHaveLength(
      0,
    );
  });

  it("şifre tekrarı eşleşmezse kayıt isteği GÖNDERİLMEZ", async () => {
    const user = userEvent.setup();
    const { calls } = await setup((path) =>
      path.endsWith("/auth/verification-codes")
        ? ok({ devCode: "11111" })
        : ok(null),
    );

    await fillForm(user, {
      password: "gizlisifre123",
      again: "baskasifre999",
    });
    await user.click(screen.getByText("Doğrulama kodu gönder"));
    await waitFor(() => screen.getByLabelText("Doğrulama kodu"));
    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");

    await user.click(screen.getByText("Kaydol"));

    expect(screen.getByRole("alert").textContent).toContain("eşleşmiyor");
    expect(calls.filter((c) => c.path.endsWith("/auth/register"))).toHaveLength(
      0,
    );
  });

  it("kısa şifre sunucuya gönderilmez", async () => {
    const user = userEvent.setup();
    const { calls } = await setup((path) =>
      path.endsWith("/auth/verification-codes")
        ? ok({ devCode: "11111" })
        : ok(null),
    );

    await fillForm(user, { password: "kisa" });
    await user.click(screen.getByText("Doğrulama kodu gönder"));
    await waitFor(() => screen.getByLabelText("Doğrulama kodu"));
    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");

    await user.click(screen.getByText("Kaydol"));

    expect(screen.getByRole("alert").textContent).toContain("en az 10");
    expect(calls.filter((c) => c.path.endsWith("/auth/register"))).toHaveLength(
      0,
    );
  });
});

describe("kayıt tamamlanması", () => {
  it("şifre tekrarı sunucuya GÖNDERİLMEZ", async () => {
    // İki alanın eşitliği bir istemci doğrulaması. Gönderilseydi şifre
    // ağdan iki kez geçerdi.
    const user = userEvent.setup();
    const { calls } = await setup((path) => {
      if (path.endsWith("/auth/verification-codes"))
        return ok({ devCode: "11111" });
      if (path.endsWith("/auth/register")) {
        return ok({
          user: { id: "1", email: "omer@example.com", displayName: "Ömer" },
        });
      }
      return ok(null);
    });

    await fillForm(user);
    await user.click(screen.getByText("Doğrulama kodu gönder"));
    await waitFor(() => screen.getByLabelText("Doğrulama kodu"));
    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");
    await user.click(screen.getByText("Kaydol"));

    await waitFor(() => expect(screen.getByText("Ana sayfa")).toBeTruthy());

    const entry = calls.find((c) => c.path.endsWith("/auth/register"));
    const body = JSON.parse(entry.init.body);
    expect(body.passwordRepeat).toBeUndefined();
    expect(Object.keys(body).sort()).toEqual([
      "code",
      "displayName",
      "email",
      "password",
    ]);
  });

  it("kayıt tamamlanınca ana sayfaya girilir, yeniden giriş istenmez", async () => {
    const user = userEvent.setup();
    await setup((path) => {
      if (path.endsWith("/auth/verification-codes"))
        return ok({ devCode: "11111" });
      if (path.endsWith("/auth/register")) {
        return ok({
          user: { id: "1", email: "omer@example.com", displayName: "Ömer" },
        });
      }
      return ok(null);
    });

    await fillForm(user);
    await user.click(screen.getByText("Doğrulama kodu gönder"));
    await waitFor(() => screen.getByLabelText("Doğrulama kodu"));
    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");
    await user.click(screen.getByText("Kaydol"));

    await waitFor(() => expect(screen.getByText("Ana sayfa")).toBeTruthy());
    expect(screen.queryByText("Kaydol")).toBeNull();
  });

  it("sunucu hatası kullanıcıya gösterilir", async () => {
    const user = userEvent.setup();
    await setup((path) => {
      if (path.endsWith("/auth/verification-codes"))
        return ok({ devCode: "11111" });
      if (path.endsWith("/auth/register")) {
        return {
          status: 409,
          body: {
            code: "auth.email_taken",
            message: "bu e-posta adresi zaten kayıtlı",
          },
        };
      }
      return ok(null);
    });

    await fillForm(user);
    await user.click(screen.getByText("Doğrulama kodu gönder"));
    await waitFor(() => screen.getByLabelText("Doğrulama kodu"));
    await user.type(screen.getByLabelText("Doğrulama kodu"), "11111");
    await user.click(screen.getByText("Kaydol"));

    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toContain("zaten kayıtlı"),
    );
  });
});
