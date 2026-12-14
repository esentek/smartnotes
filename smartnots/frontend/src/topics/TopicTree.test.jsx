// Ağaç görünümünün testleri.

import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { TopicTree } from "./TopicTree.jsx";

const TREE = [
  { id: "a", parentId: "", name: "Yazılım" },
  { id: "b", parentId: "a", name: "Mimari" },
  { id: "c", parentId: "b", name: "DDD" },
  { id: "d", parentId: "", name: "Spor" },
];

const STATUSES = [
  { value: "to-reread", label: "Tekrar Okunacaklar" },
  { value: "to-read", label: "Okunacaklar" },
  { value: "read", label: "Okunanlar" },
  { value: "wont-read", label: "Okunmayacaklar" },
];

function renderAt(props = {}) {
  const defaultValue = {
    flat: TREE,
    statuses: STATUSES,
    selectedId: null,
    onSelect: vi.fn(),
    counts: new Map(),
    noteSelection: null,
    onPickStatus: vi.fn(),
    onAddTopic: vi.fn(),
    onAddNote: vi.fn(),
    onRename: vi.fn(),
    onMove: vi.fn(),
    onDelete: vi.fn(),
  };
  const all = { ...defaultValue, ...props };
  render(<TopicTree {...all} />);
  return all;
}

// row, adı verilen satırın <li> kutusunu bulur.
//
// Artık her satırda açma oku var (Notlar düğümü yüzünden), bu yüzden
// "Aç" etiketiyle doğrudan arama yapılamıyor — hangi satırın oku olduğu
// söylenmeli.
function row(name) {
  return screen
    .getAllByRole("listitem")
    .find((li) => within(li).queryByText(name));
}

// pressArrow, o satırın açma/kapatma okuna basar.
async function pressArrow(user, name) {
  const li = row(name);
  const ok =
    within(li).queryByLabelText("Aç") || within(li).getByLabelText("Kapat");
  await user.click(ok);
}

describe("ağaç çizimi", () => {
  it("kökler başlangıçta açık gelir", () => {
    // Kullanıcı defterini açtığında boş bir liste değil kendi
    // konularını görmeli.
    renderAt();

    expect(screen.getByText("Yazılım")).toBeTruthy();
    expect(screen.getByText("Spor")).toBeTruthy();
    expect(screen.getByText("Mimari")).toBeTruthy();
  });

  it("kapalı başlığın çocuklarını göstermez", async () => {
    const user = userEvent.setup();
    renderAt();

    // Yazılım açık, Mimari kapalı -> DDD görünmüyor.
    expect(screen.queryByText("DDD")).toBeNull();

    await pressArrow(user, "Mimari");
    expect(screen.getByText("DDD")).toBeTruthy();
  });

  it("açık başlık kapatılabilir", async () => {
    const user = userEvent.setup();
    renderAt();

    expect(screen.getByText("Mimari")).toBeTruthy();

    await pressArrow(user, "Yazılım");

    expect(screen.queryByText("Mimari")).toBeNull();
  });

  it("alt başlığı olmayan başlıkta bile açma oku var", () => {
    // Her başlığın altında Notlar düğümü var, dolayısıyla her başlık
    // açılabilir — alt başlığı olmasa bile.
    renderAt({ flat: [{ id: "d", parentId: "", name: "Spor" }] });

    const li = row("Spor");
    expect(within(li).getByLabelText("Kapat")).toBeTruthy();
  });

  it("başlık adına tıklamak seçer VE açar", async () => {
    // Önce yalnız ok açıyordu; kullanıcı ada tıklayıp hiçbir şey
    // olmayınca takılıyordu (design → karar 16).
    const user = userEvent.setup();
    const props = renderAt();

    expect(screen.queryByText("DDD")).toBeNull();

    await user.click(screen.getByText("Mimari"));

    expect(props.onSelect).toHaveBeenCalledWith("b");
    expect(screen.getByText("DDD")).toBeTruthy();
  });

  it("açık başlığın adına tıklamak kapatır", async () => {
    const user = userEvent.setup();
    renderAt();

    expect(screen.getByText("Mimari")).toBeTruthy();

    await user.click(screen.getByText("Yazılım"));

    expect(screen.queryByText("Mimari")).toBeNull();
  });

  it("ok seçimi DEĞİŞTİRMEZ", async () => {
    // Kullanıcı bazen seçimi bozmadan bir dalı kapatmak ister.
    const user = userEvent.setup();
    const props = renderAt();

    await pressArrow(user, "Yazılım");

    expect(props.onSelect).not.toHaveBeenCalled();
  });

  it("işlem yaptıktan sonra açık dallar kapanmaz", async () => {
    // Açık/kapalı durumu ağacın kendisinde tutuluyor, satırlarda değil.
    // Satırda tutulsaydı her yeniden çizimde bütün dallar kapanır ve
    // kullanıcı her işlemden sonra ağacı baştan açmak zorunda kalırdı.
    const user = userEvent.setup();
    renderAt();

    await pressArrow(user, "Mimari");
    expect(screen.getByText("DDD")).toBeTruthy();

    // Başka bir satıra tıklamak yeniden çizim tetikliyor.
    await pressArrow(user, "Spor");

    expect(screen.getByText("DDD")).toBeTruthy();
  });
});

describe("Notlar düğümü", () => {
  it("açık başlığın altında ilk satırdır", () => {
    // Önce başlığın kendi içeriği, sonra alt konular.
    renderAt();

    const rows = screen.getAllByRole("listitem").map((li) => li.textContent);
    const software = rows.findIndex((t) => t.includes("Yazılım"));
    const notes = rows.findIndex(
      (t, i) => i > software && t.includes("Notlar"),
    );
    const architecture = rows.findIndex((t) => t.includes("Mimari"));

    expect(notes).toBe(software + 1);
    expect(architecture).toBeGreaterThan(notes);
  });

  it("her açık başlıkta bir tane var", () => {
    renderAt();

    // İki kök açık (Yazılım, Spor) -> iki Notlar düğümü.
    expect(screen.getAllByText("Notlar")).toHaveLength(2);
  });

  it("işlem ve ekleme düğmesi YOK", async () => {
    // Sanal bir düğüm: veritabanında karşılığı yok, dolayısıyla
    // yeniden adlandırılamaz, taşınamaz, silinemez (design → karar 17).
    renderAt();

    const li = row("Notlar");

    expect(within(li).queryByLabelText(/altına ekle/)).toBeNull();
    expect(within(li).queryByLabelText(/işlemleri/)).toBeNull();
  });

  it("ne olduğunu açıklayan ipucu taşır", () => {
    renderAt();

    const li = row("Notlar");
    expect(within(li).getByLabelText("Bu başlığa ait notlar")).toBeTruthy();
  });

  it("tıklanınca SEÇİLMEZ, yalnız açılır", async () => {
    const user = userEvent.setup();
    const props = renderAt();

    await user.click(screen.getAllByText("Notlar")[0]);

    expect(props.onSelect).not.toHaveBeenCalled();
    expect(screen.getByText("Okunacaklar")).toBeTruthy();
  });
});

describe("dört statü", () => {
  it("Notlar düğümü açılınca görünür", async () => {
    const user = userEvent.setup();
    renderAt();

    // Kapalıyken yok.
    expect(screen.queryByText("Okunacaklar")).toBeNull();

    await user.click(screen.getAllByText("Notlar")[0]);

    for (const st of STATUSES) {
      expect(screen.getByText(st.label)).toBeTruthy();
    }
  });

  it("seçime bağlı değil", async () => {
    // Önceden yalnız SEÇİLİ başlığın altında görünüyorlardı. Artık
    // sıradan bir dal: görünürlük açık/kapalı durumundan geliyor.
    const user = userEvent.setup();
    const props = renderAt({ selectedId: null });

    await user.click(screen.getAllByText("Notlar")[0]);

    expect(screen.getByText("Okunacaklar")).toBeTruthy();
    expect(props.onSelect).not.toHaveBeenCalled();
  });

  it("başlığın KENDİ altında görünmez", () => {
    // Statüler ve alt başlıklar aynı seviyede durunca hangisinin konu
    // hangisinin içerik olduğu okunmuyordu.
    renderAt({ selectedId: "a" });

    expect(screen.queryByText("Okunacaklar")).toBeNull();
  });

  it("hiç statü gelmezse bölüm hiç çizilmez", async () => {
    // Statü ucu düşerse ağaç yine çalışmalı; boş etiketli satırlar
    // göstermek yerine bölüm hiç çizilmiyor.
    const user = userEvent.setup();
    renderAt({ statuses: [] });

    await user.click(screen.getAllByText("Notlar")[0]);

    expect(screen.queryByText("Okunacaklar")).toBeNull();
    expect(screen.getByText("Yazılım")).toBeTruthy();
  });

  it("statü adları sunucudan gelen metni kullanır", async () => {
    // İstemcide sabit yazılmadığının kanıtı: sunucu farklı bir metin
    // gönderirse ekranda o görünüyor.
    const user = userEvent.setup();
    renderAt({ statuses: [{ value: "to-read", label: "SUNUCUDAN GELEN" }] });

    await user.click(screen.getAllByText("Notlar")[0]);

    expect(screen.getByText("SUNUCUDAN GELEN")).toBeTruthy();
  });
});

describe("boş durum", () => {
  it("hiç konu başlığı yoksa yönlendirme gösterilir", () => {
    renderAt({ flat: [] });

    expect(screen.getByText("Henüz konu başlığı yok.")).toBeTruthy();
    expect(screen.getByText("İlk konu başlığını ekle")).toBeTruthy();
  });

  it("boş durumdaki düğme kök konu başlığı eklemeyi açar", async () => {
    const user = userEvent.setup();
    const props = renderAt({ flat: [] });

    await user.click(screen.getByText("İlk konu başlığını ekle"));

    // Boş dizge: yeni konu başlığı kök olacak, pencere üst başlık soracak.
    expect(props.onAddTopic).toHaveBeenCalledWith("");
  });

  it("liste hiç gelmezse çökmez", () => {
    renderAt({ flat: undefined });

    expect(screen.getByText("Henüz konu başlığı yok.")).toBeTruthy();
  });
});

describe("ekleme menüsü", () => {
  it("ekleme düğmesi iki seçenek sunar", async () => {
    // Kullanıcı bir konu başlığının içine not da ekleyebilmeli; düğme doğrudan
    // konu başlığı penceresi açarsa not yolu hiç görünmez.
    const user = userEvent.setup();
    renderAt();

    await user.click(screen.getByLabelText("Mimari altına ekle"));

    expect(screen.getByText("Konu Başlığı Ekle")).toBeTruthy();
    expect(screen.getByText("Not Ekle")).toBeTruthy();
  });

  it("Konu başlığı Ekle o satırı üst başlık olarak geçirir", async () => {
    const user = userEvent.setup();
    const props = renderAt();

    await user.click(screen.getByLabelText("Mimari altına ekle"));
    await user.click(screen.getByText("Konu Başlığı Ekle"));

    expect(props.onAddTopic).toHaveBeenCalledWith("b");
  });

  it("Not Ekle o satırı üst başlık olarak geçirir", async () => {
    const user = userEvent.setup();
    const props = renderAt();

    await user.click(screen.getByLabelText("Spor altına ekle"));
    await user.click(screen.getByText("Not Ekle"));

    expect(props.onAddNote).toHaveBeenCalledWith("d");
  });

  it("seçimden sonra menü kapanır", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(screen.getByLabelText("Mimari altına ekle"));
    await user.click(screen.getByText("Konu Başlığı Ekle"));

    expect(screen.queryByText("Not Ekle")).toBeNull();
  });

  it("ekleme ve işlem menüleri aynı anda açık olmaz", async () => {
    // İkisi tek durumda tutuluyor. Ayrı tutulsaydı iki kutu üst üste
    // açılabilirdi.
    const user = userEvent.setup();
    renderAt();

    await user.click(screen.getByLabelText("Mimari altına ekle"));
    expect(screen.getByText("Konu Başlığı Ekle")).toBeTruthy();

    await user.click(screen.getByLabelText("Mimari işlemleri"));

    expect(screen.queryByText("Konu Başlığı Ekle")).toBeNull();
    expect(screen.getByText("Taşı")).toBeTruthy();
  });
});

describe("satır işlemleri", () => {
  it("menü yeniden adlandırma, taşıma ve silmeyi sunar", async () => {
    const user = userEvent.setup();
    const props = renderAt();

    await user.click(screen.getByLabelText("Mimari işlemleri"));

    await user.click(screen.getByText("Yeniden adlandır"));
    expect(props.onRename).toHaveBeenCalledWith("b", "Mimari");

    await user.click(screen.getByLabelText("Mimari işlemleri"));
    await user.click(screen.getByText("Taşı"));
    expect(props.onMove).toHaveBeenCalledWith("b", "Mimari");

    await user.click(screen.getByLabelText("Mimari işlemleri"));
    await user.click(screen.getByText("Sil"));
    expect(props.onDelete).toHaveBeenCalledWith("b", "Mimari");
  });

  it("menü seçim yapıldıktan sonra kapanır", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(screen.getByLabelText("Mimari işlemleri"));
    expect(screen.getByText("Taşı")).toBeTruthy();

    await user.click(screen.getByText("Taşı"));
    expect(screen.queryByText("Taşı")).toBeNull();
  });

  it("her konu başlığının kendi menüsü var", async () => {
    const user = userEvent.setup();
    const props = renderAt();

    await user.click(screen.getByLabelText("Spor işlemleri"));
    await user.click(screen.getByText("Sil"));

    expect(props.onDelete).toHaveBeenCalledWith("d", "Spor");
  });
});

describe("satır düğmelerinin erişilebilirliği", () => {
  it("düğmeler her satırda ve her durumda DOM'da", async () => {
    // Görünürlüğü CSS yapıyor (imleç, klavye odağı, seçili satır,
    // dokunmatik). Düğmeler koşullu ÇİZİLSEYDİ klavyeyle gezen
    // kullanıcı onlara hiç ulaşamazdı — jsdom Tailwind sınıflarını
    // hesaplamadığı için görünme davranışı tarayıcıda doğrulanıyor,
    // DOM'da olmaları burada (design → karar 13).
    renderAt({ selectedId: null });

    for (const name of ["Yazılım", "Mimari", "Spor"]) {
      expect(screen.getByLabelText(name + " altına ekle")).toBeTruthy();
      expect(screen.getByLabelText(name + " işlemleri")).toBeTruthy();
    }
  });

  it("düğmeler klavyeyle odaklanabilir", async () => {
    const user = userEvent.setup();
    renderAt();

    const add = screen.getByLabelText("Spor altına ekle");
    await user.tab();
    add.focus();

    expect(document.activeElement).toBe(add);
  });

  it("düğmeler satırın yatay yerinden pay almaz", () => {
    // Akışta dursalardı her satırdan ~48px yerlerdi ve derin
    // konu başlıklarının adı okunamaz hâle gelirdi. Akıştan çıkmaları
    // `absolute` ile; adın kutusu satırın tamamını alıyor.
    renderAt();

    const add = screen.getByLabelText("Spor altına ekle");

    expect(add.parentElement.className).toContain("absolute");
  });
});

describe("girinti", () => {
  it("derinliğe göre artar", () => {
    renderAt();

    const rows = screen.getAllByRole("listitem");
    const software = rows.find((li) => within(li).queryByText("Yazılım"));
    const architecture = rows.find((li) => within(li).queryByText("Mimari"));

    const softwareIndent = software.querySelector("div").style.paddingLeft;
    const architectureIndent =
      architecture.querySelector("div").style.paddingLeft;

    expect(softwareIndent).toBe("0px");
    expect(architectureIndent).toBe("10px");
  });
});

describe("statü satırları", () => {
  it("not sayısını gösterir", async () => {
    const user = userEvent.setup();
    renderAt({
      counts: new Map([
        ["a/to-read", 3],
        ["a/read", 12],
      ]),
    });

    await user.click(screen.getAllByText("Notlar")[1]);

    const toRead = screen.getByText("Okunacaklar").closest("button");
    const readCount = screen.getByText("Okunanlar").closest("button");

    expect(toRead.textContent).toContain("3");
    expect(readCount.textContent).toContain("12");
  });

  it("notu olmayan statü SIFIR gösterir ve yine tıklanabilir", async () => {
    const user = userEvent.setup();
    const props = renderAt({ counts: new Map() });

    await user.click(screen.getAllByText("Notlar")[1]);

    const row = screen.getByText("Okunmayacaklar").closest("button");
    expect(row.textContent).toContain("0");

    await user.click(row);
    expect(props.onPickStatus).toHaveBeenCalledWith(
      "a",
      "wont-read",
      "Okunmayacaklar",
    );
  });

  it("tıklayınca hangi başlık ve statü olduğunu geçirir", async () => {
    const user = userEvent.setup();
    const props = renderAt();

    await user.click(screen.getAllByText("Notlar")[1]);
    await user.click(screen.getByText("Okunacaklar"));

    expect(props.onPickStatus).toHaveBeenCalledWith(
      "a",
      "to-read",
      "Okunacaklar",
    );
  });

  it("ağaçta not satırı BELİRMEZ", async () => {
    // Notlar orta kolonda listeleniyor. Ağaçta listelenseydi yirmi notlu
    // bir statü ağacı okunamaz hâle getirirdi.
    const user = userEvent.setup();
    renderAt({ counts: new Map([["a/to-read", 3]]) });

    await user.click(screen.getAllByText("Notlar")[1]);

    // Yalnız dört statü satırı eklendi; not adı taşıyan satır yok.
    const rows = screen.getAllByRole("listitem").map((li) => li.textContent);
    expect(rows.some((t) => t.includes("Aggregate"))).toBe(false);
  });

  it("seçili statü işaretli görünür", async () => {
    const user = userEvent.setup();
    renderAt({ noteSelection: { topicId: "a", status: "to-read" } });

    await user.click(screen.getAllByText("Notlar")[1]);

    const selected = screen.getByText("Okunacaklar").closest("button");
    expect(selected.className).toContain("bg-mist");
  });
});
