// Tema seçimi: saklama kuralları ve hesap menüsünün davranışı.

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { AccountMenu, basHarfler } from "./AccountMenu.jsx";
import {
  TEMALAR,
  VARSAYILAN_TEMA,
  temaCiz,
  temaKaydet,
  temaOku,
} from "./tema.js";

const KULLANICI = { id: "u1", email: "omer@ornek.test", displayName: "Ömer Yıldız" };

function ciz(ekstra) {
  const onLogout = vi.fn();
  render(<AccountMenu user={KULLANICI} onLogout={onLogout} {...ekstra} />);
  return { onLogout };
}

// temaListesiniAc, menüyü ve içindeki tema listesini açar.
async function temaListesiniAc() {
  const user = userEvent.setup();
  await user.click(screen.getByLabelText("Ayarlar"));
  await user.click(screen.getByText("Tema ayarları"));
  return user;
}

// ekrandakiTema, sayfaya o an çizilmiş tema.
const ekrandakiTema = () => document.documentElement.dataset.tema;

beforeEach(() => {
  window.localStorage.clear();
  delete document.documentElement.dataset.tema;
});

// --- liste ve saklama --------------------------------------------------

describe("tema listesi", () => {
  it("üç tema sabit sırayla", () => {
    expect(TEMALAR.map((t) => t.deger)).toEqual(["deniz", "kagit", "indigo"]);
  });

  it("saklanan değerler İngilizce harfle, görünen adlar Türkçe", () => {
    for (const t of TEMALAR) {
      // Değer CSS'teki `data-tema` ile aynı sözcük; Türkçe harf
      // taşısaydı seçici yazarken karışırdı.
      expect(t.deger).toMatch(/^[a-z]+$/);
      expect(t.ad.length).toBeGreaterThan(0);
    }
  });

  it("varsayılan, defterin bugünkü görüntüsü", () => {
    expect(VARSAYILAN_TEMA).toBe("deniz");
    expect(temaOku()).toBe("deniz");
  });
});

describe("çizmek ve saklamak AYRI", () => {
  it("temaCiz sayfaya yazıyor ama SAKLAMIYOR", () => {
    temaCiz("kagit");

    expect(ekrandakiTema()).toBe("kagit");
    expect(temaOku()).toBe(VARSAYILAN_TEMA);
  });

  it("temaKaydet hem yazıyor hem saklıyor", () => {
    temaKaydet("indigo");

    expect(ekrandakiTema()).toBe("indigo");
    expect(temaOku()).toBe("indigo");
  });

  it("DEPODAKİ UYDURMA DEĞER reddediliyor, varsayılana düşüyor", () => {
    // Depoya elle bir şey yazılmış olabilir; tanınmayan değer sayfayı
    // renksiz bırakırdı.
    window.localStorage.setItem("smartnots.tema", "mor");

    expect(temaOku()).toBe(VARSAYILAN_TEMA);
    expect(temaKaydet("mor")).toBe(VARSAYILAN_TEMA);
    expect(ekrandakiTema()).toBe(VARSAYILAN_TEMA);
  });

  it("DEPO ERİŞİLEMEZSE tema yine de uygulanıyor", () => {
    // Gizli sekmede `localStorage` yazmak hata atıyor. Tema bir
    // tercih; uygulamanın açılmasına engel olmamalı.
    const asil = window.localStorage.setItem;
    window.localStorage.setItem = () => {
      throw new Error("depo kapalı");
    };

    expect(() => temaKaydet("kagit")).not.toThrow();
    expect(ekrandakiTema()).toBe("kagit");

    window.localStorage.setItem = asil;
  });
});

// --- profil dairesi ----------------------------------------------------

describe("profil dairesi", () => {
  it("adın baş harflerini gösteriyor", () => {
    expect(basHarfler("Ömer Yıldız", "x@y.z")).toBe("ÖY");
  });

  it("tek adda tek harf", () => {
    expect(basHarfler("Ömer", "x@y.z")).toBe("Ö");
  });

  it("AD YOKSA e-postanın ilk harfi — daire hiç boş kalmıyor", () => {
    expect(basHarfler("", "omer@ornek.test")).toBe("O");
    expect(basHarfler(null, null)).toBe("?");
  });

  it("büyütme Türkçe kurala göre: i -> İ", () => {
    expect(basHarfler("ilker", "x@y.z")).toBe("İ");
  });
});

// --- menü --------------------------------------------------------------

describe("hesap menüsü", () => {
  it("şeritte ad görünüyor, e-posta GÖRÜNMÜYOR", () => {
    ciz();
    expect(screen.getByText("Ömer Yıldız")).toBeTruthy();
    expect(screen.queryByText("omer@ornek.test")).toBeNull();
  });

  it("menü kapalıyken çıkış da tema da yok", () => {
    ciz();
    expect(screen.queryByText("Çıkış")).toBeNull();
    expect(screen.queryByText("Tema ayarları")).toBeNull();
  });

  it("ayarlara basınca e-posta, tema ayarları ve çıkış çıkıyor", async () => {
    ciz();
    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));

    expect(screen.getByText("omer@ornek.test")).toBeTruthy();
    expect(screen.getByText("Tema ayarları")).toBeTruthy();
    expect(screen.getByText("Çıkış")).toBeTruthy();
  });

  it("TEMA LİSTESİ KAPALI BAŞLIYOR, tıklayınca açılıyor", async () => {
    ciz();
    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));

    expect(screen.queryByText("Kâğıt")).toBeNull();

    await user.click(screen.getByText("Tema ayarları"));

    for (const t of TEMALAR) expect(screen.getByText(t.ad)).toBeTruthy();
  });

  it("menü yeniden açıldığında tema listesi yine kapalı", async () => {
    ciz();
    const user = await temaListesiniAc();
    expect(screen.getByText("Kâğıt")).toBeTruthy();

    await user.keyboard("{Escape}");
    await user.click(screen.getByLabelText("Ayarlar"));

    expect(screen.queryByText("Kâğıt")).toBeNull();
  });
});

// --- denemek ve uygulamak ----------------------------------------------

describe("tema denemek", () => {
  it("bir temaya tıklamak ekranı ANINDA değiştiriyor", async () => {
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("Kâğıt"));

    expect(ekrandakiTema()).toBe("kagit");
  });

  it("DENEME SAKLANMIYOR: uygulanana kadar depo eski temada", async () => {
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("Kâğıt"));

    expect(temaOku()).toBe("deniz");
  });

  it("MENÜ AÇIK KALIYOR: üçü arka arkaya denenebiliyor", async () => {
    ciz();
    const user = await temaListesiniAc();

    await user.click(screen.getByText("Kâğıt"));
    expect(ekrandakiTema()).toBe("kagit");

    await user.click(screen.getByText("İndigo"));
    expect(ekrandakiTema()).toBe("indigo");
  });

  it("denenen tema işaretli duruyor", async () => {
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("İndigo"));

    const isaretli = screen.getByRole("menuitemradio", { checked: true });
    expect(isaretli.textContent).toContain("İndigo");
  });

  it("kayıtlı tema '(şu anki)' diye ayrıca işaretli", async () => {
    temaKaydet("indigo");
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("Kâğıt"));

    // Denenen Kâğıt, kayıtlı olan hâlâ İndigo.
    const simdiki = screen.getByText("(şu anki)").closest("button");
    expect(simdiki.textContent).toContain("İndigo");
  });
});

describe("tema uygulamak", () => {
  it("UYGULA seçimi kalıcı yapıyor ve menüyü kapatıyor", async () => {
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("Kâğıt"));
    await user.click(screen.getByText("Uygula"));

    expect(temaOku()).toBe("kagit");
    expect(ekrandakiTema()).toBe("kagit");
    expect(screen.queryByText("Tema ayarları")).toBeNull();
  });

  it("uygulanacak bir şey yokken UYGULA KAPALI", async () => {
    ciz();
    await temaListesiniAc();

    // Hiçbir temaya tıklanmadı: denenen ile kayıtlı aynı.
    expect(screen.getByText("Uygula").disabled).toBe(true);
  });

  it("bir tema denenince UYGULA açılıyor", async () => {
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("Kâğıt"));

    expect(screen.getByText("Uygula").disabled).toBe(false);
  });

  it("ESC DENEMEYİ GERİ ALIYOR: uygulanmamış tema ekranda kalmıyor", async () => {
    temaKaydet("deniz");
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("İndigo"));
    expect(ekrandakiTema()).toBe("indigo");

    await user.keyboard("{Escape}");

    expect(ekrandakiTema()).toBe("deniz");
    expect(temaOku()).toBe("deniz");
  });

  it("dışarı tıklamak da denemeyi geri alıyor", async () => {
    temaKaydet("deniz");
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("Kâğıt"));

    await user.click(document.body);

    expect(ekrandakiTema()).toBe("deniz");
  });

  it("uygulanan tema bir dahaki açılışta hatırlanıyor", async () => {
    ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("İndigo"));
    await user.click(screen.getByText("Uygula"));

    // Yeni bir açılış: depodan okunup çiziliyor (main.jsx'in yaptığı).
    delete document.documentElement.dataset.tema;
    temaCiz(temaOku());

    expect(ekrandakiTema()).toBe("indigo");
  });
});

describe("çıkış", () => {
  it("hem menüyü kapatıyor hem çıkışı çağırıyor", async () => {
    const { onLogout } = ciz();
    const user = userEvent.setup();
    await user.click(screen.getByLabelText("Ayarlar"));
    await user.click(screen.getByText("Çıkış"));

    expect(onLogout).toHaveBeenCalledTimes(1);
    expect(screen.queryByText("Tema ayarları")).toBeNull();
  });

  it("uygulanmamış denemeyi de geri alıyor", async () => {
    temaKaydet("deniz");
    const { onLogout } = ciz();
    const user = await temaListesiniAc();
    await user.click(screen.getByText("Kâğıt"));
    await user.click(screen.getByText("Çıkış"));

    expect(onLogout).toHaveBeenCalledTimes(1);
    expect(ekrandakiTema()).toBe("deniz");
  });
});
