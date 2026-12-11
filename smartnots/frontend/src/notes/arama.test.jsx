// Arama arayüzünün testleri.
//
// Sınanan şey DAVRANIŞ: hangi uç çağrılıyor, hangi çip seçili, kutuda
// ne yazıyor, hangi satır çiziliyor. Konum ve çizim jsdom'da
// ölçülemiyor (bak test/setup.js); o kontroller insanda.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { vurgulamaParcalari } from "./highlight.js";
import { SearchBox } from "./SearchBox.jsx";
import { SearchPage } from "./SearchPage.jsx";
import { MODLAR, modBul, modGecerli, VARSAYILAN_MOD } from "./searchModes.js";

const HIT = (ek = {}) => ({
  noteId: "6512a1b2c3d4e5f6a7b8c9d0",
  noteTitle: "Aggregate Tasarımı",
  topicName: "Mimari",
  snippet: "…bir aggregate tek transaction içinde…",
  ...ek,
});

// aramaSunucu, arama ve etiket uçlarını taklit eder.
function aramaSunucu(opts = {}) {
  const { hits = [], total = null, etiketler = [] } = opts;

  return installFetch((path) => {
    if (path.includes("/notes/search")) {
      return ok({
        mode: "body",
        query: "x",
        hits,
        total: total === null ? hits.length : total,
      });
    }
    if (path.includes("/tags")) {
      return ok({ tags: etiketler });
    }
    return ok({});
  });
}

function kutuCiz(props = {}) {
  return render(
    <SearchBox
      onNotaGit={props.onNotaGit || (() => {})}
      onEtikete={props.onEtikete || (() => {})}
      onTumunuGor={props.onTumunuGor || (() => {})}
    />,
  );
}

// --- 6.2 · çipler ------------------------------------------------------

describe("kapsam çipleri", () => {
  it("dördü birden görünüyor", () => {
    aramaSunucu();
    kutuCiz();

    for (const m of MODLAR) {
      expect(
        screen.getByRole("button", { name: m.label }),
      ).toBeTruthy();
    }
  });

  it("açılışta GÖVDE seçili", () => {
    aramaSunucu();
    kutuCiz();

    const secili = screen.getByRole("button", { name: modBul("body").label });
    expect(secili.getAttribute("aria-pressed")).toBe("true");
    expect(VARSAYILAN_MOD).toBe("body");
  });

  it("çipe basınca seçim o çipe geçiyor", async () => {
    const user = userEvent.setup();
    aramaSunucu();
    kutuCiz();

    await user.click(screen.getByRole("button", { name: "Etiket" }));

    expect(
      screen.getByRole("button", { name: "Etiket" }).getAttribute("aria-pressed"),
    ).toBe("true");
    expect(
      screen.getByRole("button", { name: "Not" }).getAttribute("aria-pressed"),
    ).toBe("false");
  });
});

// --- 6.3 · kutudaki yazı ----------------------------------------------

describe("kutudaki yönlendirme yazısı", () => {
  it("seçili çipe göre değişiyor", async () => {
    const user = userEvent.setup();
    aramaSunucu();
    kutuCiz();

    expect(screen.getByPlaceholderText(modBul("body").ipucu)).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Not adı" }));
    expect(screen.getByPlaceholderText(modBul("title").ipucu)).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Açıklama" }));
    expect(
      screen.getByPlaceholderText(modBul("annotation").ipucu),
    ).toBeTruthy();
  });

  it("yalnız 'Ara' yazmıyor — kapsamı söylüyor", () => {
    for (const m of MODLAR) {
      expect(m.ipucu).not.toBe("Ara");
      expect(m.ipucu.length).toBeGreaterThan(8);
    }
  });
});

// --- 6.4 · arama açık bir hareketle başlıyor ---------------------------

describe("arama ne zaman çalışıyor", () => {
  it("yazmak TEK BAŞINA aramıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate");

    const aramalar = fetchMock.calls.filter((c) =>
      c.path.includes("/notes/search"),
    );
    expect(aramalar).toHaveLength(0);
  });

  it("Enter arıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");

    await waitFor(() => {
      expect(
        fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
      ).toHaveLength(1);
    });
  });

  it("ara düğmesi arıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate");
    await user.click(screen.getByRole("button", { name: "Ara" }));

    await waitFor(() => {
      expect(
        fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
      ).toHaveLength(1);
    });
  });

  it("boş sorgu aranmıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu();
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "   {Enter}");

    expect(
      fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
    ).toHaveLength(0);
  });

  it("aranan söz ve kapsam uca gidiyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    await user.click(screen.getByRole("button", { name: "Açıklama" }));
    await user.type(screen.getByRole("textbox"), "aslında tersi{Enter}");

    await waitFor(() => {
      const c = fetchMock.calls.find((x) => x.path.includes("/notes/search"));
      // Sorgu dizisi URLSearchParams ile kuruluyor: boşluk `+` oluyor.
      // Dizeyi elle çözmek yerine parametre olarak okunuyor.
      const p = new URLSearchParams(c.path.split("?")[1]);
      expect(p.get("mode")).toBe("annotation");
      expect(p.get("q")).toBe("aslında tersi");
    });
  });
});

// --- 6.5 · çip değişikliği aramayı yeniliyor ---------------------------

describe("kapsam değişikliği", () => {
  it("kutuda yazı varken çip değişince YENİDEN arıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(
        fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
      ).toHaveLength(1);
    });

    await user.click(screen.getByRole("button", { name: "Not adı" }));

    await waitFor(() => {
      const aramalar = fetchMock.calls.filter((c) =>
        c.path.includes("/notes/search"),
      );
      expect(aramalar).toHaveLength(2);
      expect(aramalar[1].path).toContain("mode=title");
    });
  });

  it("kutu BOŞKEN çip değişince aramıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu();
    kutuCiz();

    await user.click(screen.getByRole("button", { name: "Not adı" }));

    expect(
      fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
    ).toHaveLength(0);
  });
});

// --- 7.1 · açılır liste ------------------------------------------------

describe("açılır sonuç listesi", () => {
  it("sonuçlar kutunun altında çiziliyor", async () => {
    const user = userEvent.setup();
    aramaSunucu({ hits: [HIT(), HIT({ noteTitle: "Olay Kaynağı" })] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");

    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
      expect(screen.getByText("Olay Kaynağı")).toBeTruthy();
    });
  });

  it("satır notun adını, konu başlığını ve parçayı gösteriyor", async () => {
    const user = userEvent.setup();
    aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");

    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });
    expect(screen.getByText("Mimari")).toBeTruthy();
    // Parça vurgulu ve vurgusuz parçalara bölündüğü için tek parça
    // olarak aranamıyor; vurgulanan söz kendi düğümünde duruyor.
    expect(screen.getByText("aggregate")).toBeTruthy();
  });

  it("satıra tıklamak notu açıyor ve listeyi kapatıyor", async () => {
    const user = userEvent.setup();
    let acilan = null;
    aramaSunucu({ hits: [HIT()] });
    kutuCiz({ onNotaGit: (id) => (acilan = id) });

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });

    await user.click(screen.getByText("Aggregate Tasarımı"));

    expect(acilan).toBe(HIT().noteId);
    expect(screen.queryByRole("listbox")).toBeNull();
  });

  it("sekizden fazla sonuçta 'tümünü gör' satırı çıkıyor", async () => {
    const user = userEvent.setup();
    const sekiz = Array.from({ length: 8 }, (_, i) =>
      HIT({ noteTitle: "Not " + i, noteId: "id" + i }),
    );
    aramaSunucu({ hits: sekiz, total: 20 });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");

    await waitFor(() => {
      expect(screen.getByText("20 sonucun tümünü gör")).toBeTruthy();
    });
  });

  it("sonuç sığıyorsa 'tümünü gör' YOK", async () => {
    const user = userEvent.setup();
    aramaSunucu({ hits: [HIT()], total: 1 });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });

    expect(screen.queryByText(/tümünü gör/)).toBeNull();
  });

  it("'tümünü gör' kapsamı ve sözü yukarı bildiriyor", async () => {
    const user = userEvent.setup();
    let cagri = null;
    const sekiz = Array.from({ length: 8 }, (_, i) =>
      HIT({ noteId: "id" + i }),
    );
    aramaSunucu({ hits: sekiz, total: 30 });
    kutuCiz({ onTumunuGor: (mod, soz) => (cagri = { mod, soz }) });

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByText("30 sonucun tümünü gör")).toBeTruthy();
    });

    await user.click(screen.getByText("30 sonucun tümünü gör"));

    expect(cagri).toEqual({ mod: "body", soz: "aggregate" });
  });
});

// --- 7.5 · boş sonuç ---------------------------------------------------

describe("sonuç yoksa", () => {
  it("bulunamadığını söylüyor", async () => {
    const user = userEvent.setup();
    aramaSunucu({ hits: [] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "bulunmaz{Enter}");

    await waitFor(() => {
      expect(screen.getByText(/bulunamadı/)).toBeTruthy();
    });
  });

  it("diğer kapsamlar tek hareketle denenebiliyor", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu({ hits: [] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "bulunmaz{Enter}");
    await waitFor(() => {
      expect(screen.getByText(/bulunamadı/)).toBeTruthy();
    });

    // Boş sonuç bölümündeki öneri düğmeleri: seçili olmayan üç kapsam.
    const oneriler = screen.getAllByRole("button", { name: "Not adı" });
    await user.click(oneriler[oneriler.length - 1]);

    await waitFor(() => {
      const aramalar = fetchMock.calls.filter((c) =>
        c.path.includes("/notes/search"),
      );
      expect(aramalar[aramalar.length - 1].path).toContain("mode=title");
    });
  });
});

// --- 7.6 · kapatma -----------------------------------------------------

describe("listenin kapanması", () => {
  it("Esc kapatıyor ve KUTUDAKİ YAZI kalıyor", async () => {
    const user = userEvent.setup();
    aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    const girdi = screen.getByRole("textbox");
    await user.type(girdi, "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByRole("listbox")).toBeTruthy();
    });

    await user.type(girdi, "{Escape}");

    expect(screen.queryByRole("listbox")).toBeNull();
    expect(girdi.value).toBe("aggregate");
  });

  it("dışına tıklamak kapatıyor", async () => {
    const user = userEvent.setup();
    aramaSunucu({ hits: [HIT()] });
    kutuCiz();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByRole("listbox")).toBeTruthy();
    });

    await user.click(document.body);

    await waitFor(() => {
      expect(screen.queryByRole("listbox")).toBeNull();
    });
  });
});

// --- 7.7 · etiket modu -------------------------------------------------

describe("etiket kapsamı", () => {
  it("var olan /tags ucunu kullanıyor, /notes/search'e GİTMİYOR", async () => {
    const user = userEvent.setup();
    const fetchMock = aramaSunucu({
      etiketler: [{ tag: "aggregate", count: 12 }],
    });
    kutuCiz();

    await user.click(screen.getByRole("button", { name: "Etiket" }));
    await user.type(screen.getByRole("textbox"), "agg{Enter}");

    await waitFor(() => {
      expect(screen.getByText("#aggregate")).toBeTruthy();
    });

    expect(
      fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
    ).toHaveLength(0);
    expect(
      fetchMock.calls.filter((c) => c.path.includes("/tags")),
    ).not.toHaveLength(0);
  });

  it("etiket adı ve eşleşme sayısı görünüyor", async () => {
    const user = userEvent.setup();
    aramaSunucu({ etiketler: [{ tag: "aggregate", count: 12 }] });
    kutuCiz();

    await user.click(screen.getByRole("button", { name: "Etiket" }));
    await user.type(screen.getByRole("textbox"), "agg{Enter}");

    await waitFor(() => {
      expect(screen.getByText("#aggregate")).toBeTruthy();
    });
    expect(screen.getByText("12")).toBeTruthy();
  });

  it("etikete tıklamak o etiketin görünümünü açıyor", async () => {
    const user = userEvent.setup();
    let acilan = null;
    aramaSunucu({ etiketler: [{ tag: "aggregate", count: 12 }] });
    kutuCiz({ onEtikete: (t) => (acilan = t) });

    await user.click(screen.getByRole("button", { name: "Etiket" }));
    await user.type(screen.getByRole("textbox"), "agg{Enter}");
    await waitFor(() => {
      expect(screen.getByText("#aggregate")).toBeTruthy();
    });

    await user.click(screen.getByText("#aggregate"));

    expect(acilan).toBe("aggregate");
  });

  it("etiket adı süzmesi BÜYÜK KÜÇÜK HARFE bakmıyor", async () => {
    const user = userEvent.setup();
    aramaSunucu({
      etiketler: [
        { tag: "Aggregate", count: 3 },
        { tag: "aggregate", count: 9 },
        { tag: "olay", count: 1 },
      ],
    });
    kutuCiz();

    await user.click(screen.getByRole("button", { name: "Etiket" }));
    await user.type(screen.getByRole("textbox"), "AGG{Enter}");

    // İKİSİ DE görünüyor: etiketin kimliği değişmiyor, yalnız arama
    // ikisini de buluyor (ADR-0035).
    await waitFor(() => {
      expect(screen.getByText("#Aggregate")).toBeTruthy();
    });
    expect(screen.getByText("#aggregate")).toBeTruthy();
    expect(screen.queryByText("#olay")).toBeNull();
  });
});

// --- 7.3 · vurgulama ---------------------------------------------------

describe("eşleşen sözün vurgulanması", () => {
  it("metni vurgulu ve vurgusuz parçalara bölüyor", () => {
    const p = vurgulamaParcalari("bir aggregate tek", "aggregate");

    expect(p.map((x) => x.text).join("")).toBe("bir aggregate tek");
    expect(p.filter((x) => x.vurgu).map((x) => x.text)).toEqual([
      "aggregate",
    ]);
  });

  it("büyük küçük harf farkına RAĞMEN vurguluyor", () => {
    const p = vurgulamaParcalari("Aggregate bir sınırdır", "aggregate");

    expect(p.filter((x) => x.vurgu).map((x) => x.text)).toEqual([
      "Aggregate",
    ]);
  });

  it("Türkçe harfleri doğru katlıyor", () => {
    const p = vurgulamaParcalari("Işık hızı sabittir", "IŞIK");

    expect(p.filter((x) => x.vurgu).map((x) => x.text)).toEqual(["Işık"]);
  });

  it("birden çok kelimeyi ayrı ayrı vurguluyor", () => {
    const p = vurgulamaParcalari(
      "aggregate ve transaction birlikte",
      "aggregate transaction",
    );

    expect(p.filter((x) => x.vurgu).map((x) => x.text)).toEqual([
      "aggregate",
      "transaction",
    ]);
  });

  it("dışlanan kelimeyi vurgulamıyor", () => {
    const p = vurgulamaParcalari("aggregate ve olay", "aggregate -olay");

    expect(p.filter((x) => x.vurgu).map((x) => x.text)).toEqual([
      "aggregate",
    ]);
  });

  it("metnin tamamını her zaman döndürüyor", () => {
    for (const sorgu of ["", "yok", "aggregate", '"tek transaction"']) {
      const metin = "bir aggregate tek transaction içinde";
      const p = vurgulamaParcalari(metin, sorgu);
      expect(p.map((x) => x.text).join("")).toBe(metin);
    }
  });

  it("boş metin boş dizi veriyor", () => {
    expect(vurgulamaParcalari("", "x")).toEqual([]);
    expect(vurgulamaParcalari(null, "x")).toEqual([]);
  });
});

// --- 8 · tam sayfa sonuç ----------------------------------------------

describe("tam sayfa sonuç", () => {
  function sayfaCiz(props = {}) {
    return render(
      <SearchPage
        mod={props.mod || "body"}
        sorgu={props.sorgu || "aggregate"}
        onKapat={props.onKapat || (() => {})}
        onNotaGit={props.onNotaGit || (() => {})}
        onEtikete={props.onEtikete || (() => {})}
      />,
    );
  }

  it("adresten gelen sözü ve kapsamı arıyor", async () => {
    const fetchMock = aramaSunucu({ hits: [HIT()] });
    sayfaCiz({ mod: "annotation", sorgu: "aslında" });

    await waitFor(() => {
      const c = fetchMock.calls.find((x) => x.path.includes("/notes/search"));
      const p = new URLSearchParams(c.path.split("?")[1]);
      expect(p.get("mode")).toBe("annotation");
      expect(p.get("q")).toBe("aslında");
    });
  });

  it("başlıkta aranan söz, kapsam ve toplam sayı yazıyor", async () => {
    aramaSunucu({ hits: [HIT()], total: 7 });
    sayfaCiz();

    await waitFor(() => {
      expect(screen.getByText(/7 sonuç/)).toBeTruthy();
    });
    expect(screen.getByText("“aggregate”")).toBeTruthy();
  });

  it("sınırı aşan eşleşmede kaç tanesinin gösterildiğini söylüyor", async () => {
    aramaSunucu({ hits: [HIT()], total: 900 });
    sayfaCiz();

    await waitFor(() => {
      expect(screen.getByText(/ilk 1 gösteriliyor/)).toBeTruthy();
    });
  });

  it("satır biçimi açılır listeyle AYNI bileşenden geliyor", async () => {
    aramaSunucu({ hits: [HIT()] });
    sayfaCiz();

    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });
    // Konu başlığı ve vurgulu parça da geliyor — satırın üç parçası
    // tek yerde tanımlı.
    expect(screen.getByText("Mimari")).toBeTruthy();
    expect(screen.getByText("aggregate")).toBeTruthy();
  });

  it("Esc kapatıyor", async () => {
    const user = userEvent.setup();
    let kapandi = false;
    aramaSunucu({ hits: [HIT()] });
    sayfaCiz({ onKapat: () => (kapandi = true) });

    await user.keyboard("{Escape}");

    expect(kapandi).toBe(true);
  });

  it("satıra tıklamak notu açıyor", async () => {
    const user = userEvent.setup();
    let acilan = null;
    aramaSunucu({ hits: [HIT()] });
    sayfaCiz({ onNotaGit: (id) => (acilan = id) });

    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });
    await user.click(screen.getByText("Aggregate Tasarımı"));

    expect(acilan).toBe(HIT().noteId);
  });
});

// --- modlar ------------------------------------------------------------

describe("kapsam listesi", () => {
  it("dört kapsam sabit sırayla", () => {
    expect(MODLAR.map((m) => m.value)).toEqual([
      "title",
      "body",
      "annotation",
      "tag",
    ]);
  });

  it("saklanan değerler İngilizce, görünen adlar Türkçe", () => {
    for (const m of MODLAR) {
      expect(m.value).toMatch(/^[a-z]+$/);
    }
    expect(MODLAR.map((m) => m.label)).toEqual([
      "Not adı",
      "Not",
      "Açıklama",
      "Etiket",
    ]);
  });

  it("tanınmayan kapsam reddediliyor, varsayılana düşüyor", () => {
    expect(modGecerli("body")).toBe(true);
    expect(modGecerli("govde")).toBe(false);
    expect(modGecerli("")).toBe(false);
    expect(modBul("uydurma").value).toBe(VARSAYILAN_MOD);
  });
});
