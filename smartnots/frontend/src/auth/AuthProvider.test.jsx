// auth/AuthProvider.jsx ve auth/RequireAuth.jsx testleri.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it } from "vitest";

import { resetForTests } from "../api/client.js";
import { installFetch, ok, unauthorized } from "../test/fetchMock.js";
import { AuthProvider } from "./AuthProvider.jsx";
import { RequireAuth } from "./RequireAuth.jsx";
import { useAuth } from "./useAuth.js";

beforeEach(() => {
  resetForTests();
  window.localStorage.clear();
  window.sessionStorage.clear();
});

// Status, oturum durumunu ekrana yazan küçük bir tanık bileşen.
function Status() {
  const { status, user, expired } = useAuth();
  return (
    <div>
      <span data-testid="durum">{status}</span>
      <span data-testid="kullanici">{user?.email || "-"}</span>
      <span data-testid="sonmus">{expired ? "evet" : "hayir"}</span>
    </div>
  );
}

function setup(ui = <Status />, { route = "/" } = {}) {
  return render(
    <MemoryRouter initialEntries={[route]}>
      <AuthProvider>{ui}</AuthProvider>
    </MemoryRouter>,
  );
}

describe("üç değerli durum makinesi", () => {
  it("açılışta checking durumunda başlar", async () => {
    // "Henüz bilmiyorum" AYRI bir durum. İki değerli bir bayrak,
    // sunucudan yanıt gelmeden "girişsiz" kararı verirdi.
    installFetch(
      () => new Promise(() => {}), // hiç cevap vermeyen sunucu
    );

    setup();

    expect(screen.getByTestId("durum").textContent).toBe("checking");
  });

  it("/me 200 dönerse authenticated olur", async () => {
    installFetch(() =>
      ok({ id: "1", email: "omer@example.com", displayName: "Ömer" }),
    );

    setup();

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("authenticated"),
    );
    expect(screen.getByTestId("kullanici").textContent).toBe(
      "omer@example.com",
    );
  });

  it("/me 401 dönerse anonymous olur ve sönme uyarısı ÇIKMAZ", async () => {
    // Açılışta oturum yoksa bu bir "sönme" değil; kullanıcıya "oturumunuz
    // doldu" demek yanlış olurdu — hiç oturum açmamıştı.
    installFetch(() => unauthorized("auth.no_session"));

    setup();

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("anonymous"),
    );
    expect(screen.getByTestId("sonmus").textContent).toBe("hayir");
  });
});

describe("tarayıcı deposu", () => {
  it("jeton ve kullanıcı bilgisi tarayıcıda saklanmaz", async () => {
    // Tarayıcıda tutulan kopya YALAN SÖYLEYEBİLİYOR: oturum sunucuda
    // silinmişse orada hâlâ "girişli" yazıyor olur. Her açılışta sunucuya
    // soruluyor.
    installFetch(() =>
      ok({ id: "1", email: "omer@example.com", displayName: "Ömer" }),
    );

    setup();

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("authenticated"),
    );

    expect(window.localStorage.length).toBe(0);
    expect(window.sessionStorage.length).toBe(0);
  });
});

describe("RequireAuth", () => {
  function setupRedirect() {
    return render(
      <MemoryRouter initialEntries={["/"]}>
        <AuthProvider>
          <Routes>
            <Route
              path="/"
              element={
                <RequireAuth>
                  <p>Defter içeriği</p>
                </RequireAuth>
              }
            />
            <Route path="/login" element={<p>Giriş sayfası</p>} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>,
    );
  }

  it("sorgularken giriş ekranını GÖSTERMEZ", async () => {
    // Gösterseydi, açık oturumu olan kullanıcı her sayfa yenilemesinde
    // giriş ekranını bir an görürdü (spec → "Açılışta giriş ekranı
    // titremez").
    installFetch(() => new Promise(() => {}));

    setupRedirect();

    expect(screen.queryByText("Giriş sayfası")).toBeNull();
    expect(screen.queryByText("Defter içeriği")).toBeNull();
    expect(screen.getByText("Yükleniyor…")).toBeTruthy();
  });

  it("girişsiz ziyaretçi defter içeriğini hiç görmez", async () => {
    installFetch(() => unauthorized("auth.no_session"));

    setupRedirect();

    await waitFor(() => expect(screen.getByText("Giriş sayfası")).toBeTruthy());
    expect(screen.queryByText("Defter içeriği")).toBeNull();
  });

  it("girişli kullanıcı doğrudan içeriği görür", async () => {
    installFetch(() => ok({ id: "1", email: "omer@example.com" }));

    setupRedirect();

    await waitFor(() =>
      expect(screen.getByText("Defter içeriği")).toBeTruthy(),
    );
    expect(screen.queryByText("Giriş sayfası")).toBeNull();
  });
});

describe("oturum sönmesi bildirilir", () => {
  it("çalışırken düşen oturum kullanıcıya bildirilir", async () => {
    // İstek SESSİZCE DÜŞMEMELİ: kullanıcı yazdığının kaybolduğunu
    // anlamalı (spec → "Yenileme de başarısız").
    let meCount = 0;

    installFetch((path) => {
      if (path.endsWith("/auth/refresh")) {
        return unauthorized("auth.refresh_invalid");
      }
      meCount++;
      return meCount === 1
        ? ok({ id: "1", email: "omer@example.com" })
        : unauthorized("auth.session_expired");
    });

    function Trigger() {
      const { status, expired } = useAuth();
      return (
        <div>
          <span data-testid="durum">{status}</span>
          <span data-testid="sonmus">{expired ? "evet" : "hayir"}</span>
          <button
            onClick={() => {
              import("../api/auth.js").then(({ auth }) =>
                auth.me().catch(() => {}),
              );
            }}
          >
            İşlem yap
          </button>
        </div>
      );
    }

    setup(<Trigger />);

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("authenticated"),
    );

    await userEvent.click(screen.getByText("İşlem yap"));

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("anonymous"),
    );
    expect(screen.getByTestId("sonmus").textContent).toBe("evet");
  });
});

describe("çıkış", () => {
  it("çıkış sunucuya gider, yalnız tarayıcı durumunu temizlemez", async () => {
    // Yalnız yerel durumu temizlemek çıkış DEĞİLDİR: sunucudaki yenileme
    // kaydı durdukça jeton çalınmışsa hâlâ çalışır
    // (ADR-0027 kural 11).
    const { calls } = installFetch((path) => {
      if (path.endsWith("/auth/logout")) return ok(null);
      return ok({ id: "1", email: "omer@example.com" });
    });

    function LogoutButton() {
      const { status, logout } = useAuth();
      return (
        <div>
          <span data-testid="durum">{status}</span>
          <button onClick={logout}>Çıkış</button>
        </div>
      );
    }

    setup(<LogoutButton />);

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("authenticated"),
    );

    await userEvent.click(screen.getByText("Çıkış"));

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("anonymous"),
    );

    const signOut = calls.filter((c) => c.path.endsWith("/auth/logout"));
    expect(signOut).toHaveLength(1);
    expect(signOut[0].init.method).toBe("POST");
  });
});

describe("sayfa yenilemesinde oturum kurtarma", () => {
  it("erişim çerezi sönmüşse yenileyip oturumu açık tutar", async () => {
    // GERÇEK SENARYO: kullanıcı sekmeyi on beş dakikadan uzun açık
    // bıraktı ya da sayfayı yeniledi. Erişim çerezi söndü, yenileme
    // çerezi (on beş gün) duruyor. Giriş ekranı GÖRÜNMEMELİ.
    let meCount = 0;

    installFetch((path) => {
      if (path.endsWith("/auth/refresh")) return ok(null);
      meCount++;
      return meCount === 1
        ? unauthorized("auth.no_session")
        : ok({ id: "1", email: "omer@example.com", displayName: "Ömer" });
    });

    setup();

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("authenticated"),
    );
    expect(screen.getByTestId("kullanici").textContent).toBe(
      "omer@example.com",
    );
    // Kurtarma sessiz olmalı: kullanıcıya "süreniz doldu" denmemeli.
    expect(screen.getByTestId("sonmus").textContent).toBe("hayir");
  });

  it("hiç girmemiş ziyaretçiye süre doldu denmez", async () => {
    // Açılış sorgusu 401 alıyor, yenileme de 401 alıyor. Bu bir SÖNME
    // DEĞİL: kişi hiç giriş yapmamıştı. "Oturumunuzun süresi doldu"
    // demek yanlış olurdu.
    installFetch(() => unauthorized("auth.no_session"));

    setup();

    await waitFor(() =>
      expect(screen.getByTestId("durum").textContent).toBe("anonymous"),
    );
    expect(screen.getByTestId("sonmus").textContent).toBe("hayir");
  });
});
