// Konu ağacındaki açık not alt ağacının testleri (ADR-0036,
// `section-navigation` spec'i).

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { OpenNoteRows } from "./OpenNoteRows.jsx";
import { TopicsPanel } from "./TopicsPanel.jsx";
import { TopicTree } from "./TopicTree.jsx";

// NUMARA LİSTEDE GELİYOR: `api/sections.js` → `numarala` onu
// veriyor ve İKİDEN başlıyor (not birinci sayfa, ADR-0036 madde 2).
// Bileşen numarayı hesaplamıyor, okuyor.
const BOLUMLER = [
  { id: "b1", noteId: "n1", order: 0, title: "Giriş", numara: 2 },
  { id: "b2", noteId: "n1", order: 1, title: "Aggregate", numara: 3 },
];

const BASLIKLAR = [
  { sira: 0, level: 1, text: "Birinci ara başlık" },
  { sira: 1, level: 2, text: "İkinci ara başlık" },
];

const NOT = { id: "n1", title: "Deneme 1", topicId: "a", status: "to-read" };

function ciz(ozel) {
  const props = {
    depth: 0,
    acikNot: NOT,
    bolumler: BOLUMLER,
    acikBolumId: null,
    araBasliklar: [],
    onNot: () => {},
    onBolum: () => {},
    onAraBaslik: () => {},
    ...ozel,
  };
  return render(<OpenNoteRows {...props} />);
}

describe("açık notun sayfaları", () => {
  it("notun adı birinci sayfa olarak çiziliyor", () => {
    ciz();

    // ADR-0036 madde 2: notun kendisi birinci sayfa. Ayrı bir
    // "birinci sayfa" satırı YOK.
    expect(screen.getByRole("button", { name: /Deneme 1/ })).toBeTruthy();
    expect(screen.getByText("1.")).toBeTruthy();
    expect(screen.queryByText("Birinci sayfa")).toBeNull();
  });

  it("bölümler ikinci sayfadan başlayarak numaralanıyor", () => {
    ciz();

    expect(screen.getByText("2.")).toBeTruthy();
    expect(screen.getByText("3.")).toBeTruthy();
    expect(screen.getByRole("button", { name: /Giriş/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: /Aggregate/ })).toBeTruthy();
  });

  it("notun adına tıklamak birinci sayfaya gidiyor", async () => {
    const gidilen = [];
    ciz({ onNot: (id) => gidilen.push(id) });

    await userEvent.click(screen.getByRole("button", { name: /Deneme 1/ }));
    expect(gidilen).toEqual(["n1"]);
  });

  it("bölüme tıklamak SAYFA DEĞİŞTİRİYOR", async () => {
    const gidilen = [];
    ciz({ onBolum: (id) => gidilen.push(id) });

    await userEvent.click(screen.getByRole("button", { name: /Aggregate/ }));
    expect(gidilen).toEqual(["b2"]);
  });

  it("ara başlıklar AÇIK SAYFANIN altında duruyor", () => {
    // Birinci sayfadayız: ara başlıklar notun adının altında.
    ciz({ araBasliklar: BASLIKLAR });

    expect(screen.getByText("Birinci ara başlık")).toBeTruthy();
    expect(screen.getByText("1.1")).toBeTruthy();
    expect(screen.getByText("1.2")).toBeTruthy();
  });

  it("bölüm sayfasındayken ara başlıklar O BÖLÜMÜN altında", () => {
    ciz({ acikBolumId: "b2", araBasliklar: BASLIKLAR });

    // Açık sayfa ikinci bölüm, yani üçüncü sayfa.
    expect(screen.getByText("3.1")).toBeTruthy();
    expect(screen.getByText("3.2")).toBeTruthy();
    // Birinci sayfanın numarasıyla çizilmiyor.
    expect(screen.queryByText("1.1")).toBeNull();
  });

  it("kapalı sayfaların ara başlıkları listelenmiyor", () => {
    // Bütün bölümlerin ara başlıkları listelenseydi hepsinin
    // gövdesini çekmek gerekirdi (10 design → karar 4).
    ciz({ acikBolumId: "b1", araBasliklar: BASLIKLAR });

    // Yalnız BİR sayfanın ara başlıkları var: iki başlık, iki satır.
    expect(screen.getAllByText(/ara başlık/)).toHaveLength(2);
  });

  it("ara başlığa tıklamak SIRASINI bildiriyor", async () => {
    const kaydirilan = [];
    ciz({ araBasliklar: BASLIKLAR, onAraBaslik: (s) => kaydirilan.push(s) });

    await userEvent.click(screen.getByText("İkinci ara başlık"));
    // Sıra gövdedeki sıra; kimlik yok çünkü ara başlık saklanmıyor.
    expect(kaydirilan).toEqual([1]);
  });

  it("başlık yoksa HİÇBİR ŞEY çizilmiyor", () => {
    ciz({ araBasliklar: [] });

    // "Başlık yok" da yazılmıyor: ağaç bir gezinme aracı ve her
    // sayfanın altına boş satır koymak onu okunmaz yapardı.
    expect(screen.queryByText(/başlık yok/i)).toBeNull();
  });

  it("açık sayfa işaretli", () => {
    ciz({ acikBolumId: "b2" });

    const acik = screen.getByRole("button", { name: /Aggregate/ });
    expect(acik.getAttribute("aria-current")).toBe("true");

    const kapali = screen.getByRole("button", { name: /Giriş/ });
    expect(kapali.getAttribute("aria-current")).toBeNull();
  });

  it("açık not yoksa hiçbir şey çizilmiyor", () => {
    const { container } = ciz({ acikNot: null });
    expect(container.textContent).toBe("");
  });

  it("bölüm satırında konu başlığı işlemleri YOK", () => {
    // `section-navigation` spec'i: bölüm satırı konu başlığı değildir.
    ciz();

    expect(screen.queryByLabelText(/Alt başlık ekle/)).toBeNull();
    expect(screen.queryByLabelText(/Taşı/)).toBeNull();
    expect(screen.queryByLabelText(/İşlemler/)).toBeNull();
  });
});

describe("ağaç içinde yerleşim", () => {
  const AGAC = [{ id: "a", parentId: "", name: "Yazılım" }];
  const STATULER = [
    { value: "to-read", label: "Okunacaklar" },
    { value: "read", label: "Okunanlar" },
  ];

  function agacCiz(acikSayfa) {
    return render(
      <TopicTree
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={() => {}}
        counts={new Map()}
        noteSelection={null}
        onPickStatus={() => {}}
        onAddTopic={() => {}}
        onAddNote={() => {}}
        onRename={() => {}}
        onMove={() => {}}
        onDelete={() => {}}
        acikSayfa={acikSayfa}
        onNot={() => {}}
        onBolum={() => {}}
        onAraBaslik={() => {}}
      />,
    );
  }

  it("açık notun sayfaları KENDİ statüsünün altında", async () => {
    agacCiz({ ...NOT, bolumler: BOLUMLER, araBasliklar: [], sectionId: null });

    // "Notlar" düğümünü açmak gerekiyor; statüler onun altında.
    await userEvent.click(screen.getByText("Notlar"));

    expect(
      await screen.findByRole("button", { name: /Deneme 1/ }),
    ).toBeTruthy();
  });

  it("başka statüde açık notun sayfaları GÖRÜNMÜYOR", async () => {
    // Not "to-read" statüsünde; satır yalnız o statünün altında
    // çizilmeli. "Okunanlar"ın altında görünmesi notun yerini yanlış
    // gösterirdi.
    agacCiz({
      ...NOT,
      status: "read",
      bolumler: BOLUMLER,
      araBasliklar: [],
      sectionId: null,
    });

    await userEvent.click(screen.getByText("Notlar"));

    // Yalnız BİR kez çiziliyor, iki statünün altında değil.
    expect(screen.getAllByRole("button", { name: /Deneme 1/ })).toHaveLength(1);
  });

  it("açık sayfa yoksa ağaç eskisi gibi", async () => {
    agacCiz(null);
    await userEvent.click(screen.getByText("Notlar"));

    expect(screen.queryByRole("button", { name: /Deneme 1/ })).toBeNull();
    expect(screen.getByText("Okunacaklar")).toBeTruthy();
  });

  it("başka konu başlığının altında görünmüyor", async () => {
    agacCiz({
      ...NOT,
      topicId: "yok-boyle-bir-baslik",
      bolumler: BOLUMLER,
      araBasliklar: [],
      sectionId: null,
    });

    await userEvent.click(screen.getByText("Notlar"));
    expect(screen.queryByRole("button", { name: /Deneme 1/ })).toBeNull();
  });
});

// --- Prop zinciri (Desk → Sidebar → TopicsPanel → TopicTree) ---

describe("açık sayfa bilgisi ağaca ULAŞIYOR", () => {
  // BU TESTLER BİR HATADAN DOĞDU.
  //
  // `acikSayfa`, `onNot`, `onBolum` ve `onAraBaslik` Desk'ten
  // veriliyordu ama `Sidebar` ve `TopicsPanel` sabit bir prop listesi
  // yazıyor — yazılmayan her prop SESSİZCE DÜŞÜYOR. Bölüm satırları
  // ağaçta hiç çizilmiyordu ve hiçbir test kırmızıya düşmüyordu,
  // çünkü testler TopicTree'yi DOĞRUDAN çiziyordu, zinciri değil.
  //
  // Bu testler zinciri uçtan uca çiziyor.
  const AGAC = [{ id: "a", parentId: "", name: "Yazılım" }];
  const STATULER = [
    { value: "to-read", label: "Okunacaklar" },
    { value: "read", label: "Okunanlar" },
  ];

  const ACIK = {
    id: "n1",
    title: "Deneme 1",
    topicId: "a",
    status: "to-read",
    sectionId: null,
    bolumler: BOLUMLER,
    araBasliklar: BASLIKLAR,
  };

  it("TopicsPanel propları TopicTree'ye geçiriyor", async () => {
    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={() => {}}
        counts={new Map()}
        noteSelection={null}
        onPickStatus={() => {}}
        onNeedTopic={() => {}}
        onReload={async () => {}}
        acikSayfa={ACIK}
        onNot={() => {}}
        onBolum={() => {}}
        onAraBaslik={() => {}}
      />,
    );

    await userEvent.click(screen.getByText("Notlar"));

    expect(
      await screen.findByRole("button", { name: /Deneme 1/ }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: /Aggregate/ })).toBeTruthy();
  });

  it("ara başlık tıklaması zincirin SONUNA kadar gidiyor", async () => {
    const kaydirilan = [];

    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={() => {}}
        counts={new Map()}
        noteSelection={null}
        onPickStatus={() => {}}
        onNeedTopic={() => {}}
        onReload={async () => {}}
        acikSayfa={ACIK}
        onNot={() => {}}
        onBolum={() => {}}
        onAraBaslik={(s) => kaydirilan.push(s)}
      />,
    );

    await userEvent.click(screen.getByText("Notlar"));
    await userEvent.click(await screen.findByText("İkinci ara başlık"));

    expect(kaydirilan).toEqual([1]);
  });

  it("bölüm tıklaması zincirin SONUNA kadar gidiyor", async () => {
    const gidilen = [];

    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={() => {}}
        counts={new Map()}
        noteSelection={null}
        onPickStatus={() => {}}
        onNeedTopic={() => {}}
        onReload={async () => {}}
        acikSayfa={ACIK}
        onNot={() => {}}
        onBolum={(id) => gidilen.push(id)}
        onAraBaslik={() => {}}
      />,
    );

    await userEvent.click(screen.getByText("Notlar"));
    await userEvent.click(
      await screen.findByRole("button", { name: /Aggregate/ }),
    );

    expect(gidilen).toEqual(["b2"]);
  });
});

// --- Not ekleme penceresi her yerden statü soruyor ---

describe("ağaçtan not eklerken statü", () => {
  // BU TEST BİR HATADAN DOĞDU.
  //
  // Not ekleme penceresi ÜÇ yerden açılıyor: "Başlık / Not ekle"
  // menüsünden, boş bir statü listesinden ve ağaçtaki satırın artı
  // düğmesinden. İlk yazımda yalnız ilk ikisine `statuses`
  // geçirilmişti ve ağaçtan açan kullanıcı seçiciyi hiç görmüyordu.
  //
  // Hiçbir şey bağırmadı: pencere `statuses` gelmediğinde seçiciyi
  // SESSİZCE çizmiyor. Bu test o sessizliği kapatıyor.
  const AGAC = [{ id: "a", parentId: "", name: "Yazılım" }];
  const STATULER = [
    { value: "to-reread", label: "Tekrar Okunacaklar" },
    { value: "to-read", label: "Okunacaklar" },
    { value: "read", label: "Okunanlar" },
    { value: "wont-read", label: "Okunmayacaklar" },
  ];

  it("ağaçtaki satırdan açılan pencere statü soruyor", async () => {
    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={() => {}}
        counts={new Map()}
        noteSelection={null}
        onPickStatus={() => {}}
        onNeedTopic={() => {}}
        onReload={async () => {}}
        acikSayfa={null}
        onNot={() => {}}
        onBolum={() => {}}
        onAraBaslik={() => {}}
      />,
    );

    // Satırın ekleme menüsünü aç, oradan "Not Ekle".
    await userEvent.click(screen.getByLabelText(/Yazılım.*ekle/i));
    await userEvent.click(await screen.findByText("Not Ekle"));

    const secici = await screen.findByLabelText("Okuma statüsü");
    expect(secici.value).toBe("to-read");

    for (const s of STATULER) {
      expect(secici.textContent).toContain(s.label);
    }
  });
});
