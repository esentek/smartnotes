// Arama arayüzünün testleri.
//
// Sınanan şey DAVRANIŞ: hangi uç çağrılıyor, hangi çip seçili, kutuda
// ne yazıyor, hangi satır çiziliyor. Konum ve çizim jsdom'da
// ölçülemiyor (bak test/setup.js); o kontroller insanda.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { highlightParts } from "./highlight.js";
import { SearchBox } from "./SearchBox.jsx";
import { SearchPage } from "./SearchPage.jsx";
import { MODES, findMode, modeValid, DEFAULT_MODE } from "./searchModes.js";

const HIT = (extra = {}) => ({
  noteId: "6512a1b2c3d4e5f6a7b8c9d0",
  noteTitle: "Aggregate Tasarımı",
  topicName: "Mimari",
  snippet: "…bir aggregate tek transaction içinde…",
  ...extra,
});

// searchServer, arama ve etiket uçlarını taklit eder.
function searchServer(opts = {}) {
  const { hits = [], total = null, tags = [] } = opts;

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
      return ok({ tags: tags });
    }
    return ok({});
  });
}

function renderBox(props = {}) {
  return render(
    <SearchBox
      onGoToNote={props.onGoToNote || (() => {})}
      onTagPick={props.onTagPick || (() => {})}
      onSeeAll={props.onSeeAll || (() => {})}
    />,
  );
}

// --- 6.2 · çipler ------------------------------------------------------

describe("kapsam çipleri", () => {
  it("dördü birden görünüyor", () => {
    searchServer();
    renderBox();

    for (const m of MODES) {
      expect(screen.getByRole("button", { name: m.label })).toBeTruthy();
    }
  });

  it("açılışta GÖVDE seçili", () => {
    searchServer();
    renderBox();

    const selected = screen.getByRole("button", {
      name: findMode("body").label,
    });
    expect(selected.getAttribute("aria-pressed")).toBe("true");
    expect(DEFAULT_MODE).toBe("body");
  });

  it("çipe basınca seçim o çipe geçiyor", async () => {
    const user = userEvent.setup();
    searchServer();
    renderBox();

    await user.click(screen.getByRole("button", { name: "Etiket" }));

    expect(
      screen
        .getByRole("button", { name: "Etiket" })
        .getAttribute("aria-pressed"),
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
    searchServer();
    renderBox();

    expect(screen.getByPlaceholderText(findMode("body").hint)).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Not adı" }));
    expect(screen.getByPlaceholderText(findMode("title").hint)).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Açıklama" }));
    expect(
      screen.getByPlaceholderText(findMode("annotation").hint),
    ).toBeTruthy();
  });

  it("yalnız 'Ara' yazmıyor — kapsamı söylüyor", () => {
    for (const m of MODES) {
      expect(m.hint).not.toBe("Ara");
      expect(m.hint.length).toBeGreaterThan(8);
    }
  });
});

// --- 6.4 · arama açık bir hareketle başlıyor ---------------------------

describe("arama ne zaman çalışıyor", () => {
  it("yazmak TEK BAŞINA aramıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = searchServer({ hits: [HIT()] });
    renderBox();

    await user.type(screen.getByRole("textbox"), "aggregate");

    const searches = fetchMock.calls.filter((c) =>
      c.path.includes("/notes/search"),
    );
    expect(searches).toHaveLength(0);
  });

  it("Enter arıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = searchServer({ hits: [HIT()] });
    renderBox();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");

    await waitFor(() => {
      expect(
        fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
      ).toHaveLength(1);
    });
  });

  it("ara düğmesi arıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = searchServer({ hits: [HIT()] });
    renderBox();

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
    const fetchMock = searchServer();
    renderBox();

    await user.type(screen.getByRole("textbox"), "   {Enter}");

    expect(
      fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
    ).toHaveLength(0);
  });

  it("aranan söz ve kapsam uca gidiyor", async () => {
    const user = userEvent.setup();
    const fetchMock = searchServer({ hits: [HIT()] });
    renderBox();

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
    const fetchMock = searchServer({ hits: [HIT()] });
    renderBox();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(
        fetchMock.calls.filter((c) => c.path.includes("/notes/search")),
      ).toHaveLength(1);
    });

    await user.click(screen.getByRole("button", { name: "Not adı" }));

    await waitFor(() => {
      const searches = fetchMock.calls.filter((c) =>
        c.path.includes("/notes/search"),
      );
      expect(searches).toHaveLength(2);
      expect(searches[1].path).toContain("mode=title");
    });
  });

  it("kutu BOŞKEN çip değişince aramıyor", async () => {
    const user = userEvent.setup();
    const fetchMock = searchServer();
    renderBox();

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
    searchServer({ hits: [HIT(), HIT({ noteTitle: "Olay Kaynağı" })] });
    renderBox();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");

    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
      expect(screen.getByText("Olay Kaynağı")).toBeTruthy();
    });
  });

  it("satır notun adını, konu başlığını ve parçayı gösteriyor", async () => {
    const user = userEvent.setup();
    searchServer({ hits: [HIT()] });
    renderBox();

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
    let opened = null;
    searchServer({ hits: [HIT()] });
    renderBox({ onGoToNote: (id) => (opened = id) });

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });

    await user.click(screen.getByText("Aggregate Tasarımı"));

    expect(opened).toBe(HIT().noteId);
    expect(screen.queryByRole("listbox")).toBeNull();
  });

  it("sekizden fazla sonuçta 'tümünü gör' satırı çıkıyor", async () => {
    const user = userEvent.setup();
    const eight = Array.from({ length: 8 }, (_, i) =>
      HIT({ noteTitle: "Not " + i, noteId: "id" + i }),
    );
    searchServer({ hits: eight, total: 20 });
    renderBox();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");

    await waitFor(() => {
      expect(screen.getByText("20 sonucun tümünü gör")).toBeTruthy();
    });
  });

  it("sonuç sığıyorsa 'tümünü gör' YOK", async () => {
    const user = userEvent.setup();
    searchServer({ hits: [HIT()], total: 1 });
    renderBox();

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });

    expect(screen.queryByText(/tümünü gör/)).toBeNull();
  });

  it("'tümünü gör' kapsamı ve sözü yukarı bildiriyor", async () => {
    const user = userEvent.setup();
    let call = null;
    const eight = Array.from({ length: 8 }, (_, i) =>
      HIT({ noteId: "id" + i }),
    );
    searchServer({ hits: eight, total: 30 });
    renderBox({ onSeeAll: (mode, phrase) => (call = { mode, phrase }) });

    await user.type(screen.getByRole("textbox"), "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByText("30 sonucun tümünü gör")).toBeTruthy();
    });

    await user.click(screen.getByText("30 sonucun tümünü gör"));

    expect(call).toEqual({ mode: "body", phrase: "aggregate" });
  });
});

// --- 7.5 · boş sonuç ---------------------------------------------------

describe("sonuç yoksa", () => {
  it("bulunamadığını söylüyor", async () => {
    const user = userEvent.setup();
    searchServer({ hits: [] });
    renderBox();

    await user.type(screen.getByRole("textbox"), "bulunmaz{Enter}");

    await waitFor(() => {
      expect(screen.getByText(/bulunamadı/)).toBeTruthy();
    });
  });

  it("diğer kapsamlar tek hareketle denenebiliyor", async () => {
    const user = userEvent.setup();
    const fetchMock = searchServer({ hits: [] });
    renderBox();

    await user.type(screen.getByRole("textbox"), "bulunmaz{Enter}");
    await waitFor(() => {
      expect(screen.getByText(/bulunamadı/)).toBeTruthy();
    });

    // Boş sonuç bölümündeki öneri düğmeleri: seçili olmayan üç kapsam.
    const suggestions = screen.getAllByRole("button", { name: "Not adı" });
    await user.click(suggestions[suggestions.length - 1]);

    await waitFor(() => {
      const searches = fetchMock.calls.filter((c) =>
        c.path.includes("/notes/search"),
      );
      expect(searches[searches.length - 1].path).toContain("mode=title");
    });
  });
});

// --- 7.6 · kapatma -----------------------------------------------------

describe("listenin kapanması", () => {
  it("Esc kapatıyor ve KUTUDAKİ YAZI kalıyor", async () => {
    const user = userEvent.setup();
    searchServer({ hits: [HIT()] });
    renderBox();

    const input = screen.getByRole("textbox");
    await user.type(input, "aggregate{Enter}");
    await waitFor(() => {
      expect(screen.getByRole("listbox")).toBeTruthy();
    });

    await user.type(input, "{Escape}");

    expect(screen.queryByRole("listbox")).toBeNull();
    expect(input.value).toBe("aggregate");
  });

  it("dışına tıklamak kapatıyor", async () => {
    const user = userEvent.setup();
    searchServer({ hits: [HIT()] });
    renderBox();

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
    const fetchMock = searchServer({
      tags: [{ tag: "aggregate", count: 12 }],
    });
    renderBox();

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
    searchServer({ tags: [{ tag: "aggregate", count: 12 }] });
    renderBox();

    await user.click(screen.getByRole("button", { name: "Etiket" }));
    await user.type(screen.getByRole("textbox"), "agg{Enter}");

    await waitFor(() => {
      expect(screen.getByText("#aggregate")).toBeTruthy();
    });
    expect(screen.getByText("12")).toBeTruthy();
  });

  it("etikete tıklamak o etiketin görünümünü açıyor", async () => {
    const user = userEvent.setup();
    let opened = null;
    searchServer({ tags: [{ tag: "aggregate", count: 12 }] });
    renderBox({ onTagPick: (t) => (opened = t) });

    await user.click(screen.getByRole("button", { name: "Etiket" }));
    await user.type(screen.getByRole("textbox"), "agg{Enter}");
    await waitFor(() => {
      expect(screen.getByText("#aggregate")).toBeTruthy();
    });

    await user.click(screen.getByText("#aggregate"));

    expect(opened).toBe("aggregate");
  });

  it("etiket adı süzmesi BÜYÜK KÜÇÜK HARFE bakmıyor", async () => {
    const user = userEvent.setup();
    searchServer({
      tags: [
        { tag: "Aggregate", count: 3 },
        { tag: "aggregate", count: 9 },
        { tag: "olay", count: 1 },
      ],
    });
    renderBox();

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
    const p = highlightParts("bir aggregate tek", "aggregate");

    expect(p.map((x) => x.text).join("")).toBe("bir aggregate tek");
    expect(p.filter((x) => x.highlight).map((x) => x.text)).toEqual([
      "aggregate",
    ]);
  });

  it("büyük küçük harf farkına RAĞMEN vurguluyor", () => {
    const p = highlightParts("Aggregate bir sınırdır", "aggregate");

    expect(p.filter((x) => x.highlight).map((x) => x.text)).toEqual([
      "Aggregate",
    ]);
  });

  it("Türkçe harfleri doğru katlıyor", () => {
    const p = highlightParts("Işık hızı sabittir", "IŞIK");

    expect(p.filter((x) => x.highlight).map((x) => x.text)).toEqual(["Işık"]);
  });

  it("birden çok kelimeyi ayrı ayrı vurguluyor", () => {
    const p = highlightParts(
      "aggregate ve transaction birlikte",
      "aggregate transaction",
    );

    expect(p.filter((x) => x.highlight).map((x) => x.text)).toEqual([
      "aggregate",
      "transaction",
    ]);
  });

  it("dışlanan kelimeyi vurgulamıyor", () => {
    const p = highlightParts("aggregate ve olay", "aggregate -olay");

    expect(p.filter((x) => x.highlight).map((x) => x.text)).toEqual([
      "aggregate",
    ]);
  });

  it("metnin tamamını her zaman döndürüyor", () => {
    for (const query of ["", "yok", "aggregate", '"tek transaction"']) {
      const text = "bir aggregate tek transaction içinde";
      const p = highlightParts(text, query);
      expect(p.map((x) => x.text).join("")).toBe(text);
    }
  });

  it("boş metin boş dizi veriyor", () => {
    expect(highlightParts("", "x")).toEqual([]);
    expect(highlightParts(null, "x")).toEqual([]);
  });
});

// --- 8 · tam sayfa sonuç ----------------------------------------------

describe("tam sayfa sonuç", () => {
  function renderPage2(props = {}) {
    return render(
      <SearchPage
        mode={props.mode || "body"}
        query={props.query || "aggregate"}
        onClose={props.onClose || (() => {})}
        onGoToNote={props.onGoToNote || (() => {})}
        onTagPick={props.onTagPick || (() => {})}
      />,
    );
  }

  it("adresten gelen sözü ve kapsamı arıyor", async () => {
    const fetchMock = searchServer({ hits: [HIT()] });
    renderPage2({ mode: "annotation", query: "aslında" });

    await waitFor(() => {
      const c = fetchMock.calls.find((x) => x.path.includes("/notes/search"));
      const p = new URLSearchParams(c.path.split("?")[1]);
      expect(p.get("mode")).toBe("annotation");
      expect(p.get("q")).toBe("aslında");
    });
  });

  it("başlıkta aranan söz, kapsam ve toplam sayı yazıyor", async () => {
    searchServer({ hits: [HIT()], total: 7 });
    renderPage2();

    await waitFor(() => {
      expect(screen.getByText(/7 sonuç/)).toBeTruthy();
    });
    expect(screen.getByText("“aggregate”")).toBeTruthy();
  });

  it("sınırı aşan eşleşmede kaç tanesinin gösterildiğini söylüyor", async () => {
    searchServer({ hits: [HIT()], total: 900 });
    renderPage2();

    await waitFor(() => {
      expect(screen.getByText(/ilk 1 gösteriliyor/)).toBeTruthy();
    });
  });

  it("satır biçimi açılır listeyle AYNI bileşenden geliyor", async () => {
    searchServer({ hits: [HIT()] });
    renderPage2();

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
    let wasClosed = false;
    searchServer({ hits: [HIT()] });
    renderPage2({ onClose: () => (wasClosed = true) });

    await user.keyboard("{Escape}");

    expect(wasClosed).toBe(true);
  });

  it("satıra tıklamak notu açıyor", async () => {
    const user = userEvent.setup();
    let opened = null;
    searchServer({ hits: [HIT()] });
    renderPage2({ onGoToNote: (id) => (opened = id) });

    await waitFor(() => {
      expect(screen.getByText("Aggregate Tasarımı")).toBeTruthy();
    });
    await user.click(screen.getByText("Aggregate Tasarımı"));

    expect(opened).toBe(HIT().noteId);
  });
});

// --- modlar ------------------------------------------------------------

describe("kapsam listesi", () => {
  it("dört kapsam sabit sırayla", () => {
    expect(MODES.map((m) => m.value)).toEqual([
      "title",
      "body",
      "annotation",
      "tag",
    ]);
  });

  it("saklanan değerler İngilizce, görünen adlar Türkçe", () => {
    for (const m of MODES) {
      expect(m.value).toMatch(/^[a-z]+$/);
    }
    expect(MODES.map((m) => m.label)).toEqual([
      "Not adı",
      "Not",
      "Açıklama",
      "Etiket",
    ]);
  });

  it("tanınmayan kapsam reddediliyor, varsayılana düşüyor", () => {
    expect(modeValid("body")).toBe(true);
    expect(modeValid("govde")).toBe(false);
    expect(modeValid("")).toBe(false);
    expect(findMode("uydurma").value).toBe(DEFAULT_MODE);
  });
});
