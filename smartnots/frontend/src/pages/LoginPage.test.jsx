// pages/LoginPage.jsx testleri.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it } from "vitest";

import { resetForTests } from "../api/client.js";
import { AuthProvider } from "../auth/AuthProvider.jsx";
import { RequireAuth } from "../auth/RequireAuth.jsx";
import { installFetch, ok, unauthorized } from "../test/fetchMock.js";
import { LoginPage } from "./LoginPage.jsx";
import { RegisterPage } from "./RegisterPage.jsx";

beforeEach(() => {
  resetForTests();
});

async function setup(handler) {
  const mock = installFetch((path, init) => {
    if (path.endsWith("/me")) return unauthorized("auth.no_session");
    return handler(path, init);
  });

  render(
    <MemoryRouter initialEntries={["/login"]}>
      <AuthProvider>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/" element={<p>Ana sayfa</p>} />
        </Routes>
      </AuthProvider>
    </MemoryRouter>,
  );

  await screen.findByText("Giriş yap");
  await waitFor(() =>
    expect(mock.calls.some((c) => c.path.endsWith("/me"))).toBe(true),
  );
  return mock;
}

describe("giriş sayfası", () => {
  it("yalnız e-posta ve şifre ister", async () => {
    await setup(() => ok(null));

    expect(screen.getByLabelText("E-posta")).toBeTruthy();
    expect(screen.getByLabelText("Şifre")).toBeTruthy();
    // Kayıt alanları BURADA YOK: iki ekran ayrı (spec → "Kayıt ve giriş
    // ayrı sayfalardır").
    expect(screen.queryByLabelText("Şifre tekrar")).toBeNull();
    expect(screen.queryByText("Doğrulama kodu gönder")).toBeNull();
  });

  it("doğru bilgilerle ana sayfaya girilir", async () => {
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith("/auth/login")
        ? ok({
            user: { id: "1", email: "omer@example.com", displayName: "Ömer" },
          })
        : ok(null),
    );

    await user.type(screen.getByLabelText("E-posta"), "omer@example.com");
    await user.type(screen.getByLabelText("Şifre"), "gizlisifre123");
    await user.click(screen.getByText("Giriş yap"));

    await waitFor(() => expect(screen.getByText("Ana sayfa")).toBeTruthy());
  });

  it("hatalı girişte tek ve ayrım yapmayan mesaj gösterilir", async () => {
    // Sunucu "e-posta yok" ile "şifre yanlış" arasında AYRIM YAPMIYOR;
    // istemci de yapmıyor. Ayrım saldırgana hangi adreslerin kayıtlı
    // olduğunu söylerdi (ADR-0027 kural 12).
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith("/auth/login")
        ? {
            status: 401,
            body: {
              code: "auth.invalid_credentials",
              message: "e-posta ya da şifre hatalı",
            },
          }
        : ok(null),
    );

    await user.type(screen.getByLabelText("E-posta"), "omer@example.com");
    await user.type(screen.getByLabelText("Şifre"), "yanlis-sifre-123");
    await user.click(screen.getByText("Giriş yap"));

    const message = (await screen.findByRole("alert")).textContent;
    expect(message).toContain("e-posta ya da şifre");
    // Hangi alanın yanlış olduğu SÖYLENMİYOR.
    expect(message).not.toMatch(/adres bulunamadı|kayıtlı değil|şifre yanlış/i);
  });

  it("şifre alanı metin olarak görünmez", async () => {
    await setup(() => ok(null));

    expect(screen.getByLabelText("Şifre").getAttribute("type")).toBe(
      "password",
    );
  });

  it("kayıt sayfasına bağlantı taşır", async () => {
    const user = userEvent.setup();
    await setup(() => ok(null));

    await user.click(screen.getByText("Kayıt ol"));

    await waitFor(() => expect(screen.getByLabelText("Mail")).toBeTruthy());
  });

  it("oturum sönmüşse kullanıcıya bildirilir", async () => {
    // Oturum çalışırken düştüğünde kullanıcı bunu GÖRMELİ; istek
    // sessizce düşmemeli (spec → "Yenileme de başarısız").
    const user = userEvent.setup();

    let meCount = 0;
    installFetch((path) => {
      if (path.endsWith("/auth/refresh"))
        return unauthorized("auth.refresh_invalid");
      if (path.endsWith("/me")) {
        meCount++;
        return meCount === 1
          ? ok({ id: "1", email: "omer@example.com" })
          : unauthorized("auth.session_expired");
      }
      return ok(null);
    });

    function Trigger() {
      return (
        <button
          onClick={() =>
            import("../api/auth.js").then(({ auth }) =>
              auth.me().catch(() => {}),
            )
          }
        >
          İşlem yap
        </button>
      );
    }

    render(
      <MemoryRouter initialEntries={["/"]}>
        <AuthProvider>
          <Routes>
            <Route
              path="/"
              element={
                <RequireAuth>
                  <Trigger />
                </RequireAuth>
              }
            />
            <Route path="/login" element={<LoginPage />} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>,
    );

    await screen.findByText("İşlem yap");
    await user.click(screen.getByText("İşlem yap"));

    // Oturum düşünce kullanıcı giriş sayfasına geliyor ve ona neden
    // geldiği söyleniyor.
    await waitFor(() => expect(screen.getByText("Giriş yap")).toBeTruthy());
    expect(screen.getByRole("status").textContent).toContain("süresi doldu");
  });
});
