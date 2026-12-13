// Ana sayfanın yerleşim testleri: konu ağacı rayının açılıp kapanması.

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AuthContext } from "./auth/AuthProvider.jsx";
import Desk from "./Desk.jsx";
import { installFetch, ok } from "./test/fetchMock.js";
import { TREE, SERIT } from "./ui/sidebarWidth.js";

function renderAt() {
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
      {/* Desk ARTIK ADRESİ OKUYOR: hangi listenin, hangi notun açık
          olduğu `useParams`'tan geliyor (07 design → karar 2). Router'sız
          çizilemez. Buradaki testler yerleşime bakıyor, o yüzden kök
          adres yeterli; adres testleri routes.test.jsx'te. */}
      <MemoryRouter initialEntries={["/"]}>
        <Desk />
      </MemoryRouter>
    </AuthContext.Provider>,
  );
}

beforeEach(() => {
  window.localStorage.clear();
});

describe("Konu ağacı rayı", () => {
  it("açıkken ekleme düğmesi ve ızgara birlikte duruyor", async () => {
    renderAt();

    expect(await screen.findByText("Başlık / Not ekle")).toBeTruthy();
    expect(screen.getByLabelText("Konu ağacını gizle")).toBeTruthy();
  });

  it("ızgaraya basınca ağaç kapanıyor", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));

    expect(screen.queryByText("Başlık / Not ekle")).toBeNull();
  });

  it("şerit kendi yığın bağlamını yükseltiyor", () => {
    // NE ÖLÇÜYOR: yalnız sınıfın yerinde durduğunu. jsdom hiçbir şey
    // boyamıyor, yığın sırası ölçülemiyor.
    //
    // YİNE DE DURUYOR: arama kutusunun açılır listesi şeridin dışına
    // taşıyor ve bu sınıf silinince not yüzeyi listenin önüne geçiyor
    // — yazılar iç içe giriyor. Gözle görülene kadar fark edilmeyen,
    // hiçbir başka testin dokunmadığı bir kırılma.
    const { container } = renderAt();
    const serit = container.querySelector("header");

    expect(serit.className).toContain("z-30");
    expect(serit.className).toContain("relative");
  });

  it("kapalıyken ızgara DURUYOR ve geri açıyor", async () => {
    // Tamamen kaybolsaydı ağacı geri açmanın yolu başka bir yere
    // taşınırdı.
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));
    const geri = screen.getByLabelText("Konu ağacını göster");
    await user.click(geri);

    expect(screen.getByText("Başlık / Not ekle")).toBeTruthy();
  });

  it("kapalılık hatırlanıyor", async () => {
    const user = userEvent.setup();
    const { unmount } = renderAt();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));
    unmount();
    renderAt();

    expect(await screen.findByLabelText("Konu ağacını göster")).toBeTruthy();
  });

  it("kapalıyken genişlik tutamağı yok", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));

    expect(screen.queryByLabelText("Konu ağacı genişliği")).toBeNull();
  });

  it("katlama ağacın KENDİ anahtarını kullanıyor", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Konu ağacını gizle"));

    expect(window.localStorage.getItem(TREE.collapseKey)).toBe("1");
    expect(window.localStorage.getItem(TREE.key)).toBeNull();
  });
});

// --- üst şerit ---------------------------------------------------------

describe("üst şerit", () => {
  // aramaKutusu, şeridin ortasındaki arama girdisi. Ona bakmak şeridin
  // açık olup olmadığını söylüyor: kapalıyken bileşen hiç çizilmiyor.
  const searchBox = () => screen.queryByRole("button", { name: "Ara" });

  it("açıkken arama kutusu duruyor", async () => {
    renderAt();

    expect(await screen.findByText("SmartNots")).toBeTruthy();
    expect(searchBox()).toBeTruthy();
  });

  it("ada tıklayınca şerit yukarı kapanıyor", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Arama şeridini kapat"));

    expect(searchBox()).toBeNull();
  });

  it("KAPALIYKEN AD VE AYARLAR DURUYOR: geri açmanın yolu kaybolmuyor", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Arama şeridini kapat"));

    expect(screen.getByText("SmartNots")).toBeTruthy();
    expect(screen.getByLabelText("Ayarlar")).toBeTruthy();
    expect(screen.getByLabelText("Arama şeridini aç")).toBeTruthy();
  });

  it("tekrar tıklayınca geri açılıyor", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Arama şeridini kapat"));
    await user.click(screen.getByLabelText("Arama şeridini aç"));

    expect(searchBox()).toBeTruthy();
  });

  it("kapalılık hatırlanıyor", async () => {
    const user = userEvent.setup();
    const { unmount } = renderAt();

    await user.click(await screen.findByLabelText("Arama şeridini kapat"));
    unmount();
    renderAt();

    expect(await screen.findByLabelText("Arama şeridini aç")).toBeTruthy();
    expect(searchBox()).toBeNull();
  });

  it("şeridin KENDİ anahtarını kullanıyor, ağacınkini değil", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Arama şeridini kapat"));

    expect(window.localStorage.getItem(SERIT.collapseKey)).toBe("1");
    expect(window.localStorage.getItem(TREE.collapseKey)).toBeNull();
  });

  it("KAPALI ŞERİTTE Ctrl+K şeridi açıp kutuya odaklanıyor", async () => {
    // Kısayol SearchBox'ın içinde ve şerit kapalıyken o bileşen hiç
    // çizilmiyor — yani kısayol da yok oluyor. Aramanın klavye yolu
    // şeridi katlayan kullanıcıdan alınmamalı.
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Arama şeridini kapat"));
    expect(searchBox()).toBeNull();

    await user.keyboard("{Control>}k{/Control}");

    expect(searchBox()).toBeTruthy();
    expect(document.activeElement.tagName).toBe("INPUT");
  });

  it("ADLA AÇMAK ODAKLANMIYOR: oradaki niyet şeridi görmek", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(await screen.findByLabelText("Arama şeridini kapat"));
    await user.click(screen.getByLabelText("Arama şeridini aç"));

    expect(document.activeElement.tagName).not.toBe("INPUT");
  });
});
