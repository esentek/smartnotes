// Bölüm referansının testleri (ADR-0036, `section-references` spec'i).

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { AnnotationBubble } from "./AnnotationBubble.jsx";
import { noteGate, sectionGate } from "./annotationGate.js";
import { SECTION_REF, SectionRef } from "./editorSchema.js";
import { SectionRefPicker } from "./SectionRefPicker.jsx";

const SECTIONS = [
  { id: "b1", noteId: "n1", order: 0, title: "Giriş" },
  { id: "b2", noteId: "n1", order: 1, title: "Aggregate" },
];

// fakeEditor, `setMark` zincirini kaydeden en küçük editör taklidi.
//
// Gerçek TipTap örneği kurulmuyor: sınanan şey HANGİ işaretin HANGİ
// nitelikle konulduğu, editörün kendi davranışı değil.
function fakeEditor() {
  const calls = [];
  const chain = {
    focus: () => chain,
    setMark: (kind, attrs) => {
      calls.push({ is: "setMark", kind, attrs });
      return chain;
    },
    // `extendMarkRange` ZİNCİRDE: bağı kaldırmadan önce işaretin
    // TAMAMI seçiliyor, yani kullanıcının tam aralığı yakalaması
    // gerekmiyor. Taklitte yoksa zincir kopuyor ve `unsetMark` hiç
    // çağrılmıyor — testin ilk hâli tam bunu yakaladı.
    extendMarkRange: (kind) => {
      calls.push({ is: "extendMarkRange", kind });
      return chain;
    },
    unsetMark: (kind) => {
      calls.push({ is: "unsetMark", kind });
      return chain;
    },
    run: () => true,
  };

  // listeners, editörün olay dinleyicileri. Balon
  // `selectionUpdate` ile tetikleniyor; test onu ELLE çağırıyor.
  const listeners = {};

  return {
    calls,
    chain: () => chain,

    // referansli, seçimde bölüm referansı olup olmadığı. Test bunu
    // kurgulayarak düğmenin iki hâlini sınıyor.
    withRef: false,
    isActive(kind) {
      return kind === "sectionRef" ? this.withRef : false;
    },

    // Balonun ihtiyacı olan en az yüzey. `empty: false` ve dolu metin:
    // balon yalnız seçim varken çiziliyor.
    state: {
      selection: { empty: false, from: 1, to: 9 },
      doc: {
        textBetween: () => "bir önceki bölümde",
        // `kesisiyorMu` belgeyi geziyor; boş içerik kesişme yok
        // demek.
        descendants: () => {},
        nodesBetween: () => {},
      },
      schema: { marks: {} },
    },

    on: (name, fn) => {
      listeners[name] = fn;
    },
    off: () => {},
    trigger: () => {
      if (listeners.selectionUpdate) listeners.selectionUpdate();
    },

    view: {
      dom: document.createElement("div"),
      coordsAtPos: () => ({ top: 100, left: 50 }),
    },
  };
}

beforeEach(() => {
  vi.restoreAllMocks();
});

describe("işaretin şeması", () => {
  it("işaretin adı ve tek niteliği sabit", () => {
    // Ad sunucudaki `markSectionRef` ile aynı olmak zorunda; bunu
    // editorSchema.test.js karşılaştırıyor. Burada sınanan şey
    // niteliğin TEK olduğu: `href` ya da başka bir alan eklenirse iç
    // referans dışa açılan bir bağlantıya dönüşürdü.
    expect(SECTION_REF).toBe("sectionRef");
    expect(Object.keys(SectionRef.config.addAttributes())).toEqual([
      "sectionId",
    ]);
  });

  it("işaret `a` değil `span` çiziyor", () => {
    // Gerçek bir bağlantı olsaydı tarayıcı sağ tık menüsünde "adresi
    // kopyala" gösterirdi — kopyalanacak bir adres yok.
    const drawing = SectionRef.config.renderHTML({
      HTMLAttributes: { "data-section-ref": "b2" },
    });
    expect(drawing[0]).toBe("span");
  });

  it("işaretin sonuna yazılan harf işarete GİRMİYOR", () => {
    // `inclusive: false` — bağlantı ve açıklama işaretiyle aynı
    // sebeple: kullanıcı referanslı metnin bittiği yere devam
    // yazdığında yazdığı her şey referansın içine katılırdı.
    expect(SectionRef.config.inclusive).toBe(false);
  });
});

describe("referans seçicisi", () => {
  function renderAt(custom) {
    const entry = installFetch(() => ok({ sections: SECTIONS }));
    const ed = fakeEditor();

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onClose={() => {}}
        {...custom}
      />,
    );
    return { ...entry, ed };
  }

  it("bu notun bölümleri numaralarıyla listeleniyor", async () => {
    renderAt();

    expect(await screen.findByText("Giriş")).toBeTruthy();
    expect(screen.getByText("Aggregate")).toBeTruthy();
    // Numara SAYFA numarası ve ikiden başlıyor: not birinci sayfa
    // (ADR-0036 madde 2). Seçici de aynı numarayı gösteriyor, yoksa
    // kullanıcı sol raydakiyle farklı bir sayı görürdü.
    expect(screen.getByText("2.")).toBeTruthy();
    expect(screen.getByText("3.")).toBeTruthy();
  });

  it("liste YALNIZ bu notun ucundan isteniyor", async () => {
    const { calls } = renderAt();
    await screen.findByText("Giriş");

    // Başka notun bölümü hiç gelmiyor, çünkü istek notun kendi
    // ucuna gidiyor (`section-references` spec'i).
    expect(calls[0].path).toContain("/notes/n1/sections");
  });

  it("bulunulan sayfa seçenek olarak ÇIKMIYOR", async () => {
    // Kendine referans vermek anlamsız: tıklayınca aynı sayfada
    // kalınırdı.
    const ed = fakeEditor();
    installFetch(() => ok({ sections: SECTIONS }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId="b1"
        onClose={() => {}}
      />,
    );

    expect(await screen.findByText("Aggregate")).toBeTruthy();
    expect(screen.queryByText("Giriş")).toBeNull();
  });

  it("bölümsüz notta boş olduğu yazıyor ve referans eklenmiyor", async () => {
    const ed = fakeEditor();
    installFetch(() => ok({ sections: [] }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onClose={() => {}}
      />,
    );

    expect(await screen.findByText(/başka bölümü yok/)).toBeTruthy();
    expect(ed.calls).toHaveLength(0);
  });

  it("bölüme tıklamak İŞARETİ koyuyor ve seçiciyi kapatıyor", async () => {
    let wasClosed = false;
    const ed = fakeEditor();
    installFetch(() => ok({ sections: SECTIONS }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onClose={() => {
          wasClosed = true;
        }}
      />,
    );

    await userEvent.click(await screen.findByText("Aggregate"));

    expect(ed.calls).toEqual([
      { is: "setMark", kind: "sectionRef", attrs: { sectionId: "b2" } },
    ]);
    expect(wasClosed).toBe(true);
  });

  it("liste okunamazsa sebebi yazıyor", async () => {
    const ed = fakeEditor();
    installFetch(() => ({
      status: 500,
      body: { code: "x", message: "sunucu düştü" },
    }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onClose={() => {}}
      />,
    );

    expect(await screen.findByText(/sunucu düştü/)).toBeTruthy();
  });
});

describe("seçim balonundaki üçüncü düğme", () => {
  it("üç düğme var ve üçüncüsü seçiciyi açıp kapatıyor", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    const ed = fakeEditor();

    render(
      <AnnotationBubble editor={ed} gate={noteGate("n1")} annotations={[]} />,
    );

    // Balon yalnız seçim varken çiziliyor; olayı elle tetikliyoruz.
    ed.trigger();

    expect(await screen.findByText("Açıklama ekle")).toBeTruthy();
    expect(screen.getByText("Etiket ekle")).toBeTruthy();

    const button = screen.getByText("Bölüme bağla");
    expect(button.getAttribute("aria-expanded")).toBe("false");

    await userEvent.click(button);
    expect(await screen.findByText("Aggregate")).toBeTruthy();
    expect(screen.getByText("Bölüme bağla").getAttribute("aria-expanded")).toBe(
      "true",
    );

    await userEvent.click(screen.getByText("Bölüme bağla"));
    expect(screen.queryByText("Aggregate")).toBeNull();
  });

  it("bölüme bağla düğmesi KESİŞME yüzünden pasifleşmiyor", async () => {
    // Kesişme kontrolü iki AÇIKLAMANIN aynı metni paylaşmasını
    // önlüyor; referans bir açıklama değil ve işareti açıklama
    // işaretiyle üst üste durabiliyor.
    installFetch(() => ok({ sections: SECTIONS }));
    const ed = fakeEditor();

    render(
      <AnnotationBubble editor={ed} gate={noteGate("n1")} annotations={[]} />,
    );
    ed.trigger();

    const button = await screen.findByText("Bölüme bağla");
    expect(button.disabled).toBe(false);
  });

  it("bölüm sayfasındayken seçici O sayfayı seçenek vermiyor", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    const ed = fakeEditor();

    render(
      <AnnotationBubble
        editor={ed}
        gate={sectionGate("n1", "b1")}
        annotations={[]}
      />,
    );
    ed.trigger();

    await userEvent.click(await screen.findByText("Bölüme bağla"));

    expect(await screen.findByText("Aggregate")).toBeTruthy();
    expect(screen.queryByText("Giriş")).toBeNull();
  });

  it("seçimde referans varsa düğme KALDIRIYOR", async () => {
    installFetch(() => ok({ sections: SECTIONS }));
    const ed = fakeEditor();
    ed.withRef = true;

    render(
      <AnnotationBubble editor={ed} gate={noteGate("n1")} annotations={[]} />,
    );
    ed.trigger();

    // İki düğme yan yana DURMUYOR: aynı yerde tek düğme iki işi
    // yapıyor.
    expect(await screen.findByText("Bağı kaldır")).toBeTruthy();
    expect(screen.queryByText("Bölüme bağla")).toBeNull();

    await userEvent.click(screen.getByText("Bağı kaldır"));

    // SIRA ÖNEMLİ: önce aralık genişliyor, sonra işaret sökülüyor.
    // Ters sırada yalnız seçili parça sökülür ve aradaki boşluk
    // işaretli kalırdı.
    expect(ed.calls).toEqual([
      { is: "extendMarkRange", kind: "sectionRef" },
      { is: "unsetMark", kind: "sectionRef" },
    ]);
  });

  it("yeni seçimde seçici KAPANIYOR", async () => {
    // Önce kapanmıyordu: kullanıcı listeyi açıyor, sonra başka bir
    // cümle seçiyor ve liste O seçimin balonunda açık geliyordu.
    installFetch(() => ok({ sections: SECTIONS }));
    const ed = fakeEditor();

    render(
      <AnnotationBubble editor={ed} gate={noteGate("n1")} annotations={[]} />,
    );
    ed.trigger();

    await userEvent.click(await screen.findByText("Bölüme bağla"));
    expect(await screen.findByText("Aggregate")).toBeTruthy();

    // Kullanıcı başka bir cümle seçiyor: balon yeniden hesaplanıyor.
    ed.trigger();

    await waitFor(() => {
      expect(screen.queryByText("Aggregate")).toBeNull();
    });
    expect(screen.getByText("Bölüme bağla").getAttribute("aria-expanded")).toBe(
      "false",
    );
  });

  it("kapı notun mu bölümün mü olduğunu TAŞIYOR", () => {
    // Seçici hangi sayfada olduğumuzu kapıdan okuyor: bulunulan
    // sayfayı seçenekten düşürmek için gerekiyor.
    expect(noteGate("n1").sectionId).toBeNull();
    expect(sectionGate("n1", "b2").sectionId).toBe("b2");
    expect(sectionGate("n1", "b2").noteId).toBe("n1");
  });
});
