// Bölüm kutusu ve bölüm sayfası akışlarının testleri. Sunucu taklit
// ediliyor; sınanan şey istemcinin ne gönderdiği ve ne çizdiği.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { withNumbers, pageCount } from "../api/sections.js";
import { installFetch, ok } from "../test/fetchMock.js";
import { NoteList } from "./NoteList.jsx";
import { SectionPage } from "./SectionPage.jsx";

function DOCUMENT(s) {
  return {
    type: "doc",
    content: [
      { type: "paragraph", content: s ? [{ type: "text", text: s }] : [] },
    ],
  };
}

const NOTE = {
  id: "n1",
  topicId: "a",
  title: "Deneme 1",
  sources: [],
  body: DOCUMENT("birinci sayfa"),
  status: "to-read",
};

const SECTIONS = [
  { id: "b1", noteId: "n1", order: 0, title: "Giriş" },
  { id: "b2", noteId: "n1", order: 1, title: "Aggregate" },
];

// sectionResp, tek bir bölümün gövdeli yanıtı.
function sectionResp(id, title, body, annotations) {
  return {
    id,
    noteId: "n1",
    order: 0,
    title,
    body: DOCUMENT(body),
    annotations: annotations || [],
  };
}

beforeEach(() => {
  vi.restoreAllMocks();
});

// --- api/sections.js → numarala ---

describe("numara hesabı", () => {
  it("numara SIRADAN hesaplanıyor ve İKİDEN başlıyor", () => {
    // ADR-0036 madde 6: numara saklanmıyor. Sunucu yanıtında `numara`
    // alanı YOK; burada üretiliyor.
    //
    // İKİDEN BAŞLIYOR çünkü NOT BİRİNCİ SAYFA (madde 2). Önce
    // bölümler kendi aralarında 1'den sayılıyordu ve sol ray onları
    // 2'den sayıyordu — aynı sayfanın iki numarası vardı.
    const got = withNumbers(SECTIONS);

    expect(got.map((s) => s.number)).toEqual([2, 3]);
    expect(SECTIONS[0].number).toBeUndefined();
  });

  it("sayfa sayısı bölüm sayısının BİR FAZLASI", () => {
    // Not birinci sayfa, yani iki bölümlü notun üç sayfası var.
    expect(pageCount(SECTIONS)).toBe(3);
    expect(pageCount([])).toBe(1);
    expect(pageCount(null)).toBe(1);
  });

  it("boş liste boş dönüyor, çökmüyor", () => {
    expect(withNumbers([])).toEqual([]);
    expect(withNumbers(null)).toEqual([]);
    expect(withNumbers(undefined)).toEqual([]);
  });
});

// --- Görev 7: not listesindeki bölüm kutusu ---

describe("bölüm kutusu", () => {
  function renderAt(notes, onOpenSection) {
    return render(
      <NoteList
        flat={[{ id: "a", parentId: "", name: "Yazılım" }]}
        topicId="a"
        statusLabel="Okunacaklar"
        notes={notes}
        selectedId={null}
        onOpen={() => {}}
        onAdd={() => {}}
        onOpenSection={onOpenSection || (() => {})}
      />,
    );
  }

  it("her not satırının yanında kutu çiziliyor", () => {
    installFetch(() => ok({ sections: [] }));
    renderAt([NOTE, { ...NOTE, id: "n2", title: "Deneme 2" }]);

    expect(screen.getAllByText("Bölüm ekle")).toHaveLength(2);
    expect(screen.getAllByText("Bölümler")).toHaveLength(2);
  });

  it("açılışta bölüm listesi İSTENMİYOR", () => {
    // Yirmi notlu bir statüde her kutu kendi listesini önceden
    // çekseydi yirmi istek olurdu ve kullanıcı onların on dokuzuna
    // hiç bakmaz.
    const { calls } = installFetch(() => ok({ sections: SECTIONS }));
    renderAt([NOTE]);

    expect(calls.filter((c) => c.path.includes("/sections"))).toHaveLength(0);
  });

  it("not satırına tıklamak NOTA gidiyor, listeyi açmıyor", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    const opened = [];

    render(
      <NoteList
        flat={[{ id: "a", parentId: "", name: "Yazılım" }]}
        topicId="a"
        statusLabel="Okunacaklar"
        notes={[NOTE]}
        selectedId={null}
        onOpen={(id) => opened.push(id)}
        onAdd={() => {}}
        onOpenSection={() => {}}
      />,
    );

    await userEvent.click(screen.getByRole("button", { name: /Deneme 1/ }));

    expect(opened).toEqual(["n1"]);
    expect(screen.queryByText("Giriş")).toBeNull();
  });

  it("Bölümler'e tıklayınca liste aynı ekranda açılıyor", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    renderAt([NOTE]);

    await userEvent.click(screen.getByText("Bölümler"));

    expect(await screen.findByText("Giriş")).toBeTruthy();
    expect(screen.getByText("Aggregate")).toBeTruthy();
  });

  it("listedeki bölüme tıklamak O SAYFAYA gidiyor", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    const visited = [];
    renderAt([NOTE], (nId, sId) => visited.push([nId, sId]));

    await userEvent.click(screen.getByText("Bölümler"));
    await userEvent.click(await screen.findByText("Aggregate"));

    expect(visited).toEqual([["n1", "b2"]]);
  });

  it("bölümsüz notta boş olduğu yazıyor, hata dili yok", async () => {
    installFetch(() => ok({ sections: [] }));
    renderAt([NOTE]);

    await userEvent.click(screen.getByText("Bölümler"));

    expect(await screen.findByText("Bölüm yok.")).toBeTruthy();
  });

  it("listede numara çiziliyor", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    renderAt([NOTE]);

    await userEvent.click(screen.getByText("Bölümler"));
    await screen.findByText("Giriş");

    // Numara sıradan hesaplanıyor ve ikiden başlıyor: not birinci
    // sayfa.
    expect(screen.getByText("2.")).toBeTruthy();
    expect(screen.getByText("3.")).toBeTruthy();
  });

  it("açılan liste kapanıyor", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    renderAt([NOTE]);

    await userEvent.click(screen.getByText("Bölümler"));
    await screen.findByText("Giriş");

    await userEvent.click(screen.getByText("Bölümler"));
    expect(screen.queryByText("Giriş")).toBeNull();
  });
});

// --- Görev 7.5, 7.6: bölüm ekleme penceresi ---

describe("bölüm ekleme penceresi", () => {
  // KUTU TEK BAŞINA ÇİZİLMİYOR, not listesi üzerinden çiziliyor.
  //
  // Liste artık kartın ALTINDA ve açık/kapalı durumu `NoteRow`'da;
  // kutuyu tek başına çizmek gerçek birleşimi sınamazdı.
  function renderAt(handler) {
    const entry = installFetch(handler || (() => ok({ sections: [] })));
    render(
      <NoteList
        flat={[{ id: "a", parentId: "", name: "Yazılım" }]}
        topicId="a"
        statusLabel="Okunacaklar"
        notes={[NOTE]}
        selectedId={null}
        onOpen={() => {}}
        onAdd={() => {}}
        onOpenSection={() => {}}
      />,
    );
    return entry;
  }

  it("pencere adı ve SIRAYI soruyor, üst bölüm sormuyor", async () => {
    // SIRA ARTIK SORULUYOR: önce hiç sorulmuyordu ve kullanıcı araya
    // bölüm koymak için önce ekleyip sonra taşımak zorundaydı.
    //
    // ÜST BÖLÜM HÂLÂ SORULMUYOR: bölümler düz, iç içe geçmiyor
    // (ADR-0036 madde 3). Derinlik ara başlıkla sağlanıyor.
    renderAt();
    await userEvent.click(screen.getByText("Bölüm ekle"));

    expect(await screen.findByLabelText("Bölüm adı")).toBeTruthy();
    expect(screen.getByLabelText("Sıra")).toBeTruthy();
    expect(screen.queryByLabelText("Üst bölüm")).toBeNull();
  });

  it("varsayılan SONA ekliyor ve taşıma yapmıyor", async () => {
    // Sıra seçilmezse davranış eskisiyle aynı: sunucu sona ekliyor ve
    // taşıma hiç çağrılmıyor — gereksiz bir tur olurdu.
    const { calls } = renderAt((path, init) =>
      init?.method === "POST"
        ? ok(sectionResp("b9", "Giriş", ""))
        : ok({ sections: SECTIONS }),
    );

    await userEvent.click(screen.getByText("Bölüm ekle"));
    await userEvent.type(await screen.findByLabelText("Bölüm adı"), "Giriş");
    await userEvent.click(screen.getByRole("button", { name: "Ekle" }));

    await waitFor(() => {
      expect(calls.some((c) => c.init?.method === "POST")).toBe(true);
    });
    expect(calls.filter((c) => c.path.endsWith("/order"))).toHaveLength(0);
  });

  it("araya eklerken ekledikten SONRA taşıyor", async () => {
    const { calls } = renderAt((path, init) => {
      if (init?.method === "POST") return ok(sectionResp("b9", "Giriş", ""));
      if (path.endsWith("/order")) return ok({ sections: SECTIONS });
      return ok({ sections: SECTIONS });
    });

    await userEvent.click(screen.getByText("Bölümler"));
    await screen.findByText("Giriş");

    await userEvent.click(screen.getByText("Bölüm ekle"));
    await userEvent.type(await screen.findByLabelText("Bölüm adı"), "Yeni");

    // İlk seçenek: ikinci sayfa, yani 0 tabanlı bölüm sırası 0.
    await userEvent.selectOptions(screen.getByLabelText("Sıra"), "0");
    await userEvent.click(screen.getByRole("button", { name: "Ekle" }));

    await waitFor(() => {
      const drag = calls.find((c) => c.path.endsWith("/order"));
      expect(drag).toBeTruthy();
      expect(JSON.parse(drag.init.body)).toEqual({ order: 0 });
    });
  });

  it("boş ad sunucuya GİTMİYOR", async () => {
    const { calls } = renderAt();
    await userEvent.click(screen.getByText("Bölüm ekle"));
    await userEvent.click(await screen.findByRole("button", { name: "Ekle" }));

    expect(await screen.findByText("Bölüm adı yaz")).toBeTruthy();
    expect(calls.filter((c) => c.init?.method === "POST")).toHaveLength(0);
  });

  it("ad kırpılarak gönderiliyor", async () => {
    const { calls } = renderAt((path, init) => {
      if (init?.method === "POST") {
        return ok(sectionResp("b9", "Giriş", ""));
      }
      return ok({ sections: [] });
    });

    await userEvent.click(screen.getByText("Bölüm ekle"));
    await userEvent.type(
      await screen.findByLabelText("Bölüm adı"),
      "  Giriş  ",
    );
    await userEvent.click(screen.getByRole("button", { name: "Ekle" }));

    await waitFor(() => {
      const post = calls.find((c) => c.init?.method === "POST");
      expect(post).toBeTruthy();
      expect(JSON.parse(post.init.body)).toEqual({ title: "Giriş" });
    });
  });

  it("gövde ve sıra GÖNDERİLMİYOR", async () => {
    const { calls } = renderAt((path, init) =>
      init?.method === "POST"
        ? ok(sectionResp("b9", "Giriş", ""))
        : ok({ sections: [] }),
    );

    await userEvent.click(screen.getByText("Bölüm ekle"));
    await userEvent.type(await screen.findByLabelText("Bölüm adı"), "Giriş");
    await userEvent.click(screen.getByRole("button", { name: "Ekle" }));

    await waitFor(() => {
      const post = calls.find((c) => c.init?.method === "POST");
      expect(post).toBeTruthy();
      const body = JSON.parse(post.init.body);
      expect(body.body).toBeUndefined();
      expect(body.order).toBeUndefined();
    });
  });

  it("sınır reddi pencerede yazıyor ve pencere KAPANMIYOR", async () => {
    renderAt((path, init) =>
      init?.method === "POST"
        ? {
            status: 409,
            body: {
              code: "section.too_many",
              message: "Bir notta en fazla 100 bölüm olabilir.",
            },
          }
        : ok({ sections: [] }),
    );

    await userEvent.click(screen.getByText("Bölüm ekle"));
    await userEvent.type(await screen.findByLabelText("Bölüm adı"), "fazla");
    await userEvent.click(screen.getByRole("button", { name: "Ekle" }));

    expect(await screen.findByText(/en fazla 100 bölüm/)).toBeTruthy();
    // Pencere duruyor: kapanırsa kullanıcı yazdığını kaybeder.
    expect(screen.getByLabelText("Bölüm adı")).toBeTruthy();
  });

  it("ekledikten sonra liste AÇILIYOR", async () => {
    let added = false;
    renderAt((path, init) => {
      if (init?.method === "POST") {
        added = true;
        return ok(sectionResp("b1", "Giriş", ""));
      }
      return ok({ sections: added ? SECTIONS : [] });
    });

    await userEvent.click(screen.getByText("Bölüm ekle"));
    await userEvent.type(await screen.findByLabelText("Bölüm adı"), "Giriş");
    await userEvent.click(screen.getByRole("button", { name: "Ekle" }));

    // Kullanıcı eklediği şeyi görmeden kapalı bir kutuya bakıyor
    // olmamalı.
    expect(await screen.findByText("Giriş")).toBeTruthy();
  });
});

// --- Görev 8: bölüm sayfası ---

describe("bölüm sayfası", () => {
  function renderAt(handler) {
    const entry = installFetch(handler);
    render(
      <SectionPage
        noteId="n1"
        sectionId="b1"
        onChanged={async () => {}}
        onTag={() => {}}
      />,
    );
    return entry;
  }

  const defaultValue = (path) => {
    if (path.includes("/sections/b1")) {
      return ok(sectionResp("b1", "Giriş", "bölümün metni"));
    }
    if (path.includes("/sections")) return ok({ sections: SECTIONS });
    if (path.includes("/tags")) return ok({ tags: [] });
    if (path.endsWith("/notes/n1")) return ok(NOTE);
    return ok(null);
  };

  it("bölümün adı ve gövdesi çiziliyor", async () => {
    renderAt(defaultValue);

    expect(await screen.findByRole("heading", { name: /Giriş/ })).toBeTruthy();
    expect(await screen.findByText(/bölümün metni/)).toBeTruthy();
  });

  it("ÜÇ istek atılıyor: sayfanın gövdesi, bölüm listesi, notun künyesi", async () => {
    // Liste gövdesiz olduğu için ucuz; notun künyesi ağacın bölüm
    // satırını doğru yere koyması için gerekiyor.
    const { calls } = renderAt(defaultValue);
    await screen.findByRole("heading", { name: /Giriş/ });

    const single = calls.filter((c) => c.path.endsWith("/sections/b1"));
    const list = calls.filter((c) => c.path.endsWith("/sections"));
    const meta = calls.filter((c) => c.path.endsWith("/notes/n1"));
    expect(single).toHaveLength(1);
    expect(list).toHaveLength(1);
    expect(meta).toHaveLength(1);
  });

  it("kaçıncı sayfa olduğu ve hangi not olduğu yazıyor", async () => {
    // Künye iki şeyi birden söylüyor: hangi notun içindeyiz ve
    // kaçıncı sayfasındayız. Bölüm sayfası tek başına okunduğunda
    // bağlamı kaybetmemeli.
    renderAt(defaultValue);

    expect(await screen.findByText(/2\. page \/ 3/)).toBeTruthy();
    expect(screen.getByText(/Deneme 1/)).toBeTruthy();
  });

  it("tek bölümlü notta da sayfa sayısı yazıyor", async () => {
    renderAt((path) => {
      if (path.includes("/sections/b1")) {
        return ok(sectionResp("b1", "Giriş", "metin"));
      }
      if (path.includes("/sections")) {
        return ok({ sections: [SECTIONS[0]] });
      }
      if (path.endsWith("/notes/n1")) return ok(NOTE);
      return ok({ tags: [] });
    });

    await screen.findByRole("heading", { name: /Giriş/ });

    // Tek bölümlü notun İKİ sayfası var: notun kendisi ve o bölüm.
    // "2. sayfa / 2" bilgi taşıyor — önceki "1 / 1 bölüm" taşımıyordu.
    expect(await screen.findByText(/2\. page \/ 2/)).toBeTruthy();
  });

  it("404 BOŞ EKRANA düşüyor, hata yazmıyor", async () => {
    // Sunucu "yok" ile "senin değil" ayrımını yapmıyor; istemci de
    // yapmamalı (ADR-0012).
    renderAt((path) => {
      if (path.includes("/sections/b1")) {
        return { status: 404, body: { code: "section.not_found" } };
      }
      return ok({ sections: [] });
    });

    await waitFor(() => {
      expect(screen.queryByRole("heading", { name: /Giriş/ })).toBeNull();
    });
    expect(screen.queryByText(/section.not_found/)).toBeNull();
  });

  it("işlemler menüsünde üç iş var, statü ve taşıma YOK", async () => {
    renderAt(defaultValue);
    await screen.findByRole("heading", { name: /Giriş/ });

    await userEvent.click(
      screen.getByRole("button", { name: "Bölüm işlemleri" }),
    );

    expect(
      screen.getByRole("menuitem", { name: "Adını değiştir" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("menuitem", { name: "Sırasını değiştir" }),
    ).toBeTruthy();
    expect(screen.getByRole("menuitem", { name: "Bölümü sil" })).toBeTruthy();

    // Statü ve konu başlığına taşıma NOTA ait, bölüme değil.
    expect(screen.queryByRole("menuitem", { name: /Okunacaklar/ })).toBeNull();
    expect(screen.queryByRole("menuitem", { name: /Taşı/ })).toBeNull();
  });

  it("silme onayı ne gideceğini SAYIYOR", async () => {
    renderAt((path) => {
      if (path.includes("/sections/b1")) {
        return ok(
          sectionResp("b1", "Giriş", "on karakter", [
            { id: "a1", selectedText: "x", tags: [] },
          ]),
        );
      }
      if (path.includes("/sections")) return ok({ sections: SECTIONS });
      if (path.endsWith("/notes/n1")) return ok(NOTE);
      return ok({ tags: [] });
    });

    await screen.findByRole("heading", { name: /Giriş/ });
    await userEvent.click(
      screen.getByRole("button", { name: "Bölüm işlemleri" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "Bölümü sil" }));

    expect(await screen.findByText("Gidecekler")).toBeTruthy();
    expect(screen.getByText(/1 açıklama/)).toBeTruthy();
    // Desen DAR: gövde sınırı uyarısı da "karakter" kelimesini
    // taşıyor ve geniş desen ikisine birden uyuyordu.
    expect(screen.getByText(/11 karakter/)).toBeTruthy();
  });

  it("boş bölümde döküm YOK ama geri alınamazlık yazıyor", async () => {
    renderAt((path) => {
      if (path.includes("/sections/b1")) {
        return ok(sectionResp("b1", "Giriş", ""));
      }
      if (path.includes("/sections")) return ok({ sections: SECTIONS });
      if (path.endsWith("/notes/n1")) return ok(NOTE);
      return ok({ tags: [] });
    });

    await screen.findByRole("heading", { name: /Giriş/ });
    await userEvent.click(
      screen.getByRole("button", { name: "Bölüm işlemleri" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "Bölümü sil" }));

    expect(await screen.findByText(/geri alınamaz/)).toBeTruthy();
    expect(screen.queryByText("Gidecekler")).toBeNull();
  });

  it("sıra değiştirme SIFIR TABANLI hedef gönderiyor", async () => {
    const { calls } = renderAt(defaultValue);
    await screen.findByRole("heading", { name: /Giriş/ });

    await userEvent.click(
      screen.getByRole("button", { name: "Bölüm işlemleri" }),
    );
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Sırasını değiştir" }),
    );

    await userEvent.selectOptions(
      await screen.findByLabelText("Yeni sıra"),
      "1",
    );
    await userEvent.click(screen.getByRole("button", { name: "Taşı" }));

    await waitFor(() => {
      const patch = calls.find((c) => c.path.endsWith("/order"));
      expect(patch).toBeTruthy();
      // Görünen numara 2 ama gönderilen 1: numara sıradan
      // hesaplanıyor (ADR-0036 madde 6).
      expect(JSON.parse(patch.init.body)).toEqual({ order: 1 });
    });
  });

  it("ad değiştirme kırpılmış ad gönderiyor", async () => {
    const { calls } = renderAt(defaultValue);
    await screen.findByRole("heading", { name: /Giriş/ });

    await userEvent.click(
      screen.getByRole("button", { name: "Bölüm işlemleri" }),
    );
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Adını değiştir" }),
    );

    const box = await screen.findByLabelText("Bölüm adı");
    await userEvent.clear(box);
    await userEvent.type(box, "  Yeni ad  ");
    await userEvent.click(screen.getByRole("button", { name: "Kaydet" }));

    await waitFor(() => {
      const patch = calls.find((c) => c.path.endsWith("/title"));
      expect(patch).toBeTruthy();
      expect(JSON.parse(patch.init.body)).toEqual({ title: "Yeni ad" });
    });
  });
});

// --- Silme onayı bağları söylüyor (ADR-0036) ---

describe("silme onayında bağlar", () => {
  function renderPage(handler) {
    const entry = installFetch(handler);
    render(
      <SectionPage
        noteId="n1"
        sectionId="b1"
        onChanged={async () => {}}
        onTag={() => {}}
      />,
    );
    return entry;
  }

  // base, bölüm sayfasının ihtiyacı olan yanıtlar.
  const base = (path, referrers) => {
    if (path.endsWith("/referrers")) return ok({ referrers: referrers });
    if (path.includes("/sections/b1")) {
      return ok(sectionResp("b1", "Giriş", "metin"));
    }
    if (path.includes("/sections")) return ok({ sections: SECTIONS });
    if (path.endsWith("/notes/n1")) return ok(NOTE);
    return ok({ tags: [] });
  };

  async function openConfirm() {
    await screen.findByRole("heading", { name: /Giriş/ });
    await userEvent.click(
      screen.getByRole("button", { name: "Bölüm işlemleri" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "Bölümü sil" }));
  }

  it("bağlanan sayfalar ADIYLA listeleniyor", async () => {
    // BU TEST BİR HATADAN DOĞDU. Bölüm silinince ona bağlanan
    // metinler altı çizili kalıyor ve tıklanınca hiçbir şey
    // olmuyordu; kullanıcıya önceden hiçbir şey söylenmiyordu.
    renderPage((path) =>
      base(path, [
        { sectionId: "b2", title: "Aggregate", count: 1 },
        { sectionId: "", title: "Deneme 1", count: 2 },
      ]),
    );

    await openConfirm();

    const title = await screen.findByText("Bu bölüme bağlanan yerler");

    // ARAMA KUTUNUN İÇİNDE: "Deneme 1" künyede de geçiyor ve
    // ekranın tamamında aranınca iki eleman bulunuyordu.
    const box = title.closest("div");
    const list = box.querySelector("ul");

    expect(list.textContent).toContain("Aggregate");
    expect(list.textContent).toContain("Deneme 1");

    // BİRİNCİ SAYFA ayrıca işaretleniyor: adı notun adı ve kullanıcı
    // onun bir bölüm olmadığını bilmeli.
    expect(list.textContent).toContain("notun ilk sayfası");

    // BİRDEN ÇOK BAĞ varsa sayısı yazılıyor.
    expect(list.textContent).toContain("2 yerde");
  });

  it("yazıların yerinde kalacağı AÇIKÇA yazıyor", async () => {
    renderPage((path) =>
      base(path, [{ sectionId: "b2", title: "Aggregate", count: 1 }]),
    );
    await openConfirm();

    // Kullanıcı "bağ kalkacak" ile "yazı silinecek" arasındaki farkı
    // okumalı — sökülen şey yalnız işaret.
    expect(await screen.findByText(/yazılar yerinde kalacak/)).toBeTruthy();
  });

  it("bağ yoksa kutu HİÇ çizilmiyor", async () => {
    renderPage((path) => base(path, []));
    await openConfirm();

    expect(await screen.findByText(/geri alınamaz/)).toBeTruthy();
    expect(screen.queryByText("Bu bölüme bağlanan yerler")).toBeNull();
  });

  it("bağ listesi okunamazsa silme YİNE yapılabiliyor", async () => {
    // Onayın asıl işi "geri alınamaz" demek; bağ listesi onun üstüne
    // eklenen bilgi. Okunamazsa silme engellenmemeli.
    renderPage((path) => {
      if (path.endsWith("/referrers")) {
        return { status: 500, body: { code: "x", message: "düştü" } };
      }
      return base(path, []);
    });

    await openConfirm();

    expect(await screen.findByText(/geri alınamaz/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Sil" })).toBeTruthy();
    expect(screen.queryByText("Bu bölüme bağlanan yerler")).toBeNull();
  });

  it("bağ listesi YALNIZ silme onayında isteniyor", async () => {
    // Sunucu bütün sayfaların gövdelerini tarıyor ve bu pahalı.
    // Sayfa açılışında çağrılsaydı her açılışta o tarama koşardı.
    const { calls } = renderPage((path) => base(path, []));

    await screen.findByRole("heading", { name: /Giriş/ });
    expect(calls.filter((c) => c.path.endsWith("/referrers"))).toHaveLength(0);

    await openConfirm();

    await waitFor(() => {
      expect(calls.filter((c) => c.path.endsWith("/referrers"))).toHaveLength(
        1,
      );
    });
  });
});
