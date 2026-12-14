// Tema seçimi: saklama kuralları ve hesap menüsünün davranışı.

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AccountMenu, initials } from "./AccountMenu.jsx";
import {
  THEMES,
  DEFAULT_THEME,
  applyTheme,
  saveTheme,
  readTheme,
} from "./theme.js";

const USER = {
  id: "u1",
  email: "omer@ornek.test",
  displayName: "Ömer Yıldız",
};

function renderAt(overrides) {
  const onLogout = vi.fn();
  render(<AccountMenu user={USER} onLogout={onLogout} {...overrides} />);
  return { onLogout };
}

// openThemeList, menüyü ve içindeki tema listesini açar.
async function openThemeList() {
  const user = userEvent.setup();
  await user.click(screen.getByLabelText("Ayarlar"));
  await user.click(screen.getByText("Tema ayarları"));
  return user;
}

// themeOnScreen, sayfaya o an çizilmiş tema.
const themeOnScreen = () => document.documentElement.dataset.tema;

beforeEach(() => {
  window.localStorage.clear();
  delete document.documentElement.dataset.tema;
});

// --- liste ve saklama --------------------------------------------------

describe("tema listesi", () => {
  it("üç tema sabit sırayla", () => {
    expect(THEMES.map((t) => t.value)).toEqual(["deniz", "kagit", "indigo"]);
  });

  it("saklanan değerler İngilizce harfle, görünen adlar Türkçe", () => {
    for (const t of THEMES) {
      // Değer CSS'teki `data-tema` ile aynı sözcük; Türkçe harf
      // taşısaydı seçici yazarken karışırdı.
      expect(t.value).toMatch(/^[a-z]+$/);
      expect(t.name.length).toBeGreaterThan(0);
    }
  });

  it("varsayılan, defterin bugünkü görüntüsü", () => {
    expect(DEFAULT_THEME).toBe("deniz");
    expect(readTheme()).toBe("deniz");
  });
});

describe("çizmek ve saklamak AYRI", () => {
  it("temaCiz sayfaya yazıyor ama SAKLAMIYOR", () => {
    applyTheme("kagit");

    expect(themeOnScreen()).toBe("kagit");
    expect(readTheme()).toBe(DEFAULT_THEME);
  });

  it("temaKaydet hem yazıyor hem saklıyor", () => {
    saveTheme("indigo");

    expect(themeOnScreen()).toBe("indigo");
    expect(readTheme()).toBe("indigo");
  });

  it("DEPODAKİ UYDURMA DEĞER reddediliyor, varsayılana düşüyor", () => {
    // Depoya elle bir şey yazılmış olabilir; tanınmayan değer sayfayı
    // renksiz bırakırdı.
    window.localStorage.setItem("smartnots.tema", "mor");

    expect(readTheme()).toBe(DEFAULT_THEME);
    expect(saveTheme("mor")).toBe(DEFAULT_THEME);
    expect(themeOnScreen()).toBe(DEFAULT_THEME);
  });

  it("DEPO ERİŞİLEMEZSE tema yine de uygulanıyor", () => {
    // Gizli sekmede `localStorage` yazmak hata atıyor. Tema bir
    // tercih; uygulamanın açılmasına engel olmamalı.
    const main = window.localStorage.setItem;
    window.localStorage.setItem = () => {
      throw new Error("depo kapalı");
    };

    expect(() => saveTheme("kagit")).not.toThrow();
    expect(themeOnScreen()).toBe("kagit");

    window.localStorage.setItem = main;
  });
});

// --- profil dairesi ----------------------------------------------------

describe("profil dairesi", () => {
  it("adın baş harflerini gösteriyor", () => {
    expect(initials("Ömer Yıldız", "x@y.z")).toBe("ÖY");
  });

  it("tek adda tek harf", () => {
    expect(initials("Ömer", "x@y.z")).toBe("Ö");
  });

  it("AD YOKSA e-postanın ilk harfi — daire hiç boş kalmıyor", () => {
    expect(initials("", "omer@ornek.test")).toBe("O");
    expect(initials(null, null)).toBe("?");
  });

  it("büyütme Türkçe kurala göre: i -> İ", () => {
    expect(initials("ilker", "x@y.z")).toBe("İ");
  });
});

// --- menü --------------------------------------------------------------

describe("hesap menüsü", () => {
  it("şeritte ad görünüyor, e-posta GÖRÜNMÜYOR", () => {
    renderAt();
    expect(screen.getByText("Ömer Yıldız")).toBeTruthy();
    expect(screen.queryByText("omer@ornek.test")).toBeNull();
  });

  it("menü kapalıyken çıkış da tema da yok", () => {
    renderAt();
    expect(screen.queryByText("Çıkış")).toBeNull();
    expect(screen.queryByText("Tema ayarları")).toBeNull();
  });

  it("ayarlara basınca e-posta, tema ayarları ve çıkış çıkıyor", async () => {
    renderAt();
    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));

    expect(screen.getByText("omer@ornek.test")).toBeTruthy();
    expect(screen.getByText("Tema ayarları")).toBeTruthy();
    expect(screen.getByText("Çıkış")).toBeTruthy();
  });

  it("TEMA LİSTESİ KAPALI BAŞLIYOR, tıklayınca açılıyor", async () => {
    renderAt();
    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));

    expect(screen.queryByText("Kâğıt")).toBeNull();

    await user.click(screen.getByText("Tema ayarları"));

    for (const t of THEMES) expect(screen.getByText(t.name)).toBeTruthy();
  });

  it("menü yeniden açıldığında tema listesi yine kapalı", async () => {
    renderAt();
    const user = await openThemeList();
    expect(screen.getByText("Kâğıt")).toBeTruthy();

    await user.keyboard("{Escape}");
    await user.click(screen.getByLabelText("Ayarlar"));

    expect(screen.queryByText("Kâğıt")).toBeNull();
  });
});

// --- denemek ve uygulamak ----------------------------------------------

describe("tema denemek", () => {
  it("bir temaya tıklamak ekranı ANINDA değiştiriyor", async () => {
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("Kâğıt"));

    expect(themeOnScreen()).toBe("kagit");
  });

  it("DENEME SAKLANMIYOR: uygulanana kadar depo eski temada", async () => {
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("Kâğıt"));

    expect(readTheme()).toBe("deniz");
  });

  it("MENÜ AÇIK KALIYOR: üçü arka arkaya denenebiliyor", async () => {
    renderAt();
    const user = await openThemeList();

    await user.click(screen.getByText("Kâğıt"));
    expect(themeOnScreen()).toBe("kagit");

    await user.click(screen.getByText("İndigo"));
    expect(themeOnScreen()).toBe("indigo");
  });

  it("denenen tema işaretli duruyor", async () => {
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("İndigo"));

    const marked = screen.getByRole("menuitemradio", { checked: true });
    expect(marked.textContent).toContain("İndigo");
  });

  it("kayıtlı tema '(şu anki)' diye ayrıca işaretli", async () => {
    saveTheme("indigo");
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("Kâğıt"));

    // Denenen Kâğıt, kayıtlı olan hâlâ İndigo.
    const current = screen.getByText("(şu anki)").closest("button");
    expect(current.textContent).toContain("İndigo");
  });
});

describe("tema uygulamak", () => {
  it("UYGULA seçimi kalıcı yapıyor ve menüyü kapatıyor", async () => {
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("Kâğıt"));
    await user.click(screen.getByText("Uygula"));

    expect(readTheme()).toBe("kagit");
    expect(themeOnScreen()).toBe("kagit");
    expect(screen.queryByText("Tema ayarları")).toBeNull();
  });

  it("uygulanacak bir şey yokken UYGULA KAPALI", async () => {
    renderAt();
    await openThemeList();

    // Hiçbir temaya tıklanmadı: denenen ile kayıtlı aynı.
    expect(screen.getByText("Uygula").disabled).toBe(true);
  });

  it("bir tema denenince UYGULA açılıyor", async () => {
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("Kâğıt"));

    expect(screen.getByText("Uygula").disabled).toBe(false);
  });

  it("ESC DENEMEYİ GERİ ALIYOR: uygulanmamış tema ekranda kalmıyor", async () => {
    saveTheme("deniz");
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("İndigo"));
    expect(themeOnScreen()).toBe("indigo");

    await user.keyboard("{Escape}");

    expect(themeOnScreen()).toBe("deniz");
    expect(readTheme()).toBe("deniz");
  });

  it("dışarı tıklamak da denemeyi geri alıyor", async () => {
    saveTheme("deniz");
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("Kâğıt"));

    await user.click(document.body);

    expect(themeOnScreen()).toBe("deniz");
  });

  it("uygulanan tema bir dahaki açılışta hatırlanıyor", async () => {
    renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("İndigo"));
    await user.click(screen.getByText("Uygula"));

    // Yeni bir açılış: depodan okunup çiziliyor (main.jsx'in yaptığı).
    delete document.documentElement.dataset.tema;
    applyTheme(readTheme());

    expect(themeOnScreen()).toBe("indigo");
  });
});

describe("çıkış", () => {
  it("hem menüyü kapatıyor hem çıkışı çağırıyor", async () => {
    const { onLogout } = renderAt();
    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));
    await user.click(screen.getByText("Çıkış"));

    expect(onLogout).toHaveBeenCalledTimes(1);
    expect(screen.queryByText("Tema ayarları")).toBeNull();
  });

  it("uygulanmamış denemeyi de geri alıyor", async () => {
    saveTheme("deniz");
    const { onLogout } = renderAt();
    const user = await openThemeList();
    await user.click(screen.getByText("Kâğıt"));
    await user.click(screen.getByText("Çıkış"));

    expect(onLogout).toHaveBeenCalledTimes(1);
    expect(themeOnScreen()).toBe("deniz");
  });
});

// --- menü girişleri ----------------------------------------------------

describe("menü girişleri", () => {
  it("hesap ayarlarına götüren bir giriş taşır", async () => {
    const onAccountSettings = vi.fn();
    renderAt({ onAccountSettings });

    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));
    await user.click(screen.getByText("Hesap ayarları"));

    expect(onAccountSettings).toHaveBeenCalledTimes(1);
    // Menü KAPANIYOR: sayfa değişirken arkada açık bir menü kalmamalı.
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("çıkış diğer girişlerle aynı zemini paylaşmaz", async () => {
    // Öteki girişler hesabın içinde bir yere götürüyor; çıkış
    // uygulamadan ÇIKARIYOR ve geri dönmek yeniden giriş gerektiriyor.
    // Aynı beyaz zeminde dursaydı yanlışlıkla tıklanan bir satır olurdu.
    renderAt();

    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));

    const signOut = screen.getByText("Çıkış");
    const account = screen.getByText("Hesap ayarları");

    expect(signOut.className).not.toBe(account.className);
    expect(signOut.className).toContain("bg-red-50");
    expect(account.className).not.toContain("bg-red-50");
  });

  it("çıkış hâlâ çalışıyor", async () => {
    const { onLogout } = renderAt();

    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));
    await user.click(screen.getByText("Çıkış"));

    expect(onLogout).toHaveBeenCalledTimes(1);
  });
});
