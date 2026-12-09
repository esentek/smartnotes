// Ana sayfanın yerleşim testleri: konu ağacı rayının açılıp kapanması.

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AuthContext } from "./auth/AuthProvider.jsx";
import Desk from "./Desk.jsx";
import { installFetch, ok } from "./test/fetchMock.js";
import { AGAC } from "./ui/sidebarWidth.js";

function ciz() {
  installFetch((path) => {
    if (path.includes("/topics/statuses")) return ok({ statuses: [] });
    if (path.includes("/notes/counts")) return ok({ counts: [] });
    if (path.includes("/topics")) return ok({ topics: [] });
    return ok({});
  });

  return render(
    <AuthContext.Provider
      value={{
        user: { id: "u1", email: "a@b.c", displayName: "A" },
        logout: vi.fn(),
        status: "authenticated",
      }}
    >
      <Desk />
    </AuthContext.Provider>,
  );
}

beforeEach(() => {
  window.localStorage.clear();
});

describe("Konu ağacı rayı", () => {
  it("açıkken ekleme düğmesi ve ızgara birlikte duruyor", async () => {
    ciz();

    expect(await screen.findByText("Başlık / Not ekle")).toBeTruthy();
    expect(screen.getByLabelText("Konu ağacını gizle")).toBeTruthy();
  });

  it("ızgaraya basınca ağaç kapanıyor", async () => {
    const user = userEvent.setup();
    ciz();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));

    expect(screen.queryByText("Başlık / Not ekle")).toBeNull();
  });

  it("kapalıyken ızgara DURUYOR ve geri açıyor", async () => {
    // Tamamen kaybolsaydı ağacı geri açmanın yolu başka bir yere
    // taşınırdı.
    const user = userEvent.setup();
    ciz();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));
    const geri = screen.getByLabelText("Konu ağacını göster");
    await user.click(geri);

    expect(screen.getByText("Başlık / Not ekle")).toBeTruthy();
  });

  it("kapalılık hatırlanıyor", async () => {
    const user = userEvent.setup();
    const { unmount } = ciz();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));
    unmount();
    ciz();

    expect(await screen.findByLabelText("Konu ağacını göster")).toBeTruthy();
  });

  it("kapalıyken genişlik tutamağı yok", async () => {
    const user = userEvent.setup();
    ciz();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));

    expect(screen.queryByLabelText("Konu ağacı genişliği")).toBeNull();
  });

  it("katlama ağacın KENDİ anahtarını kullanıyor", async () => {
    const user = userEvent.setup();
    ciz();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));

    expect(window.localStorage.getItem(AGAC.collapseKey)).toBe("1");
    expect(window.localStorage.getItem(AGAC.key)).toBeNull();
  });
});
