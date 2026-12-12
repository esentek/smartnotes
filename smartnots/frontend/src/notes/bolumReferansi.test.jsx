// Bölüm referansının testleri (ADR-0036, `section-references` spec'i).

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { AnnotationBubble } from "./AnnotationBubble.jsx";
import { notKapisi, bolumKapisi } from "./aciklamaKapisi.js";
import { BOLUM_REFERANSI, BolumReferansi } from "./editorSchema.js";
import { SectionRefPicker } from "./SectionRefPicker.jsx";

const BOLUMLER = [
  { id: "b1", noteId: "n1", order: 0, title: "Giriş" },
  { id: "b2", noteId: "n1", order: 1, title: "Aggregate" },
];

// sahteEditor, `setMark` zincirini kaydeden en küçük editör taklidi.
//
// Gerçek TipTap örneği kurulmuyor: sınanan şey HANGİ işaretin HANGİ
// nitelikle konulduğu, editörün kendi davranışı değil.
function sahteEditor() {
  const cagrilar = [];
  const zincir = {
    focus: () => zincir,
    setMark: (tip, attrs) => {
      cagrilar.push({ is: "setMark", tip, attrs });
      return zincir;
    },
    // `extendMarkRange` ZİNCİRDE: bağı kaldırmadan önce işaretin
    // TAMAMI seçiliyor, yani kullanıcının tam aralığı yakalaması
    // gerekmiyor. Taklitte yoksa zincir kopuyor ve `unsetMark` hiç
    // çağrılmıyor — testin ilk hâli tam bunu yakaladı.
    extendMarkRange: (tip) => {
      cagrilar.push({ is: "extendMarkRange", tip });
      return zincir;
    },
    unsetMark: (tip) => {
      cagrilar.push({ is: "unsetMark", tip });
      return zincir;
    },
    run: () => true,
  };

  // dinleyiciler, editörün olay dinleyicileri. Balon
  // `selectionUpdate` ile tetikleniyor; test onu ELLE çağırıyor.
  const dinleyiciler = {};

  return {
    cagrilar,
    chain: () => zincir,

    // referansli, seçimde bölüm referansı olup olmadığı. Test bunu
    // kurgulayarak düğmenin iki hâlini sınıyor.
    referansli: false,
    isActive(tip) {
      return tip === "sectionRef" ? this.referansli : false;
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

    on: (ad, fn) => {
      dinleyiciler[ad] = fn;
    },
    off: () => {},
    tetikle: () => {
      if (dinleyiciler.selectionUpdate) dinleyiciler.selectionUpdate();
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
    expect(BOLUM_REFERANSI).toBe("sectionRef");
    expect(Object.keys(BolumReferansi.config.addAttributes())).toEqual([
      "sectionId",
    ]);
  });

  it("işaret `a` değil `span` çiziyor", () => {
    // Gerçek bir bağlantı olsaydı tarayıcı sağ tık menüsünde "adresi
    // kopyala" gösterirdi — kopyalanacak bir adres yok.
    const cizim = BolumReferansi.config.renderHTML({
      HTMLAttributes: { "data-section-ref": "b2" },
    });
    expect(cizim[0]).toBe("span");
  });

  it("işaretin sonuna yazılan harf işarete GİRMİYOR", () => {
    // `inclusive: false` — bağlantı ve açıklama işaretiyle aynı
    // sebeple: kullanıcı referanslı metnin bittiği yere devam
    // yazdığında yazdığı her şey referansın içine katılırdı.
    expect(BolumReferansi.config.inclusive).toBe(false);
  });
});

describe("referans seçicisi", () => {
  function ciz(ozel) {
    const kayit = installFetch(() => ok({ sections: BOLUMLER }));
    const ed = sahteEditor();

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onKapat={() => {}}
        {...ozel}
      />,
    );
    return { ...kayit, ed };
  }

  it("bu notun bölümleri numaralarıyla listeleniyor", async () => {
    ciz();

    expect(await screen.findByText("Giriş")).toBeTruthy();
    expect(screen.getByText("Aggregate")).toBeTruthy();
    // Numara SAYFA numarası ve ikiden başlıyor: not birinci sayfa
    // (ADR-0036 madde 2). Seçici de aynı numarayı gösteriyor, yoksa
    // kullanıcı sol raydakiyle farklı bir sayı görürdü.
    expect(screen.getByText("2.")).toBeTruthy();
    expect(screen.getByText("3.")).toBeTruthy();
  });

  it("liste YALNIZ bu notun ucundan isteniyor", async () => {
    const { calls } = ciz();
    await screen.findByText("Giriş");

    // Başka notun bölümü hiç gelmiyor, çünkü istek notun kendi
    // ucuna gidiyor (`section-references` spec'i).
    expect(calls[0].path).toContain("/notes/n1/sections");
  });

  it("bulunulan sayfa seçenek olarak ÇIKMIYOR", async () => {
    // Kendine referans vermek anlamsız: tıklayınca aynı sayfada
    // kalınırdı.
    const ed = sahteEditor();
    installFetch(() => ok({ sections: BOLUMLER }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId="b1"
        onKapat={() => {}}
      />,
    );

    expect(await screen.findByText("Aggregate")).toBeTruthy();
    expect(screen.queryByText("Giriş")).toBeNull();
  });

  it("bölümsüz notta boş olduğu yazıyor ve referans eklenmiyor", async () => {
    const ed = sahteEditor();
    installFetch(() => ok({ sections: [] }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onKapat={() => {}}
      />,
    );

    expect(await screen.findByText(/başka bölümü yok/)).toBeTruthy();
    expect(ed.cagrilar).toHaveLength(0);
  });

  it("bölüme tıklamak İŞARETİ koyuyor ve seçiciyi kapatıyor", async () => {
    let kapandi = false;
    const ed = sahteEditor();
    installFetch(() => ok({ sections: BOLUMLER }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onKapat={() => {
          kapandi = true;
        }}
      />,
    );

    await userEvent.click(await screen.findByText("Aggregate"));

    expect(ed.cagrilar).toEqual([
      { is: "setMark", tip: "sectionRef", attrs: { sectionId: "b2" } },
    ]);
    expect(kapandi).toBe(true);
  });

  it("liste okunamazsa sebebi yazıyor", async () => {
    const ed = sahteEditor();
    installFetch(() => ({
      status: 500,
      body: { code: "x", message: "sunucu düştü" },
    }));

    render(
      <SectionRefPicker
        editor={ed}
        noteId="n1"
        sectionId={null}
        onKapat={() => {}}
      />,
    );

    expect(await screen.findByText(/sunucu düştü/)).toBeTruthy();
  });
});

describe("seçim balonundaki üçüncü düğme", () => {
  it("üç düğme var ve üçüncüsü seçiciyi açıp kapatıyor", async () => {
    installFetch(() => ok({ sections: BOLUMLER }));
    const ed = sahteEditor();

    render(
      <AnnotationBubble editor={ed} kapi={notKapisi("n1")} annotations={[]} />,
    );

    // Balon yalnız seçim varken çiziliyor; olayı elle tetikliyoruz.
    ed.tetikle();

    expect(await screen.findByText("Açıklama ekle")).toBeTruthy();
    expect(screen.getByText("Etiket ekle")).toBeTruthy();

    const dugme = screen.getByText("Bölüme bağla");
    expect(dugme.getAttribute("aria-expanded")).toBe("false");

    await userEvent.click(dugme);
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
    installFetch(() => ok({ sections: BOLUMLER }));
    const ed = sahteEditor();

    render(
      <AnnotationBubble editor={ed} kapi={notKapisi("n1")} annotations={[]} />,
    );
    ed.tetikle();

    const dugme = await screen.findByText("Bölüme bağla");
    expect(dugme.disabled).toBe(false);
  });

  it("bölüm sayfasındayken seçici O sayfayı seçenek vermiyor", async () => {
    installFetch(() => ok({ sections: BOLUMLER }));
    const ed = sahteEditor();

    render(
      <AnnotationBubble
        editor={ed}
        kapi={bolumKapisi("n1", "b1")}
        annotations={[]}
      />,
    );
    ed.tetikle();

    await userEvent.click(await screen.findByText("Bölüme bağla"));

    expect(await screen.findByText("Aggregate")).toBeTruthy();
    expect(screen.queryByText("Giriş")).toBeNull();
  });

  it("seçimde referans varsa düğme KALDIRIYOR", async () => {
    installFetch(() => ok({ sections: BOLUMLER }));
    const ed = sahteEditor();
    ed.referansli = true;

    render(
      <AnnotationBubble editor={ed} kapi={notKapisi("n1")} annotations={[]} />,
    );
    ed.tetikle();

    // İki düğme yan yana DURMUYOR: aynı yerde tek düğme iki işi
    // yapıyor.
    expect(await screen.findByText("Bağı kaldır")).toBeTruthy();
    expect(screen.queryByText("Bölüme bağla")).toBeNull();

    await userEvent.click(screen.getByText("Bağı kaldır"));

    // SIRA ÖNEMLİ: önce aralık genişliyor, sonra işaret sökülüyor.
    // Ters sırada yalnız seçili parça sökülür ve aradaki boşluk
    // işaretli kalırdı.
    expect(ed.cagrilar).toEqual([
      { is: "extendMarkRange", tip: "sectionRef" },
      { is: "unsetMark", tip: "sectionRef" },
    ]);
  });

  it("yeni seçimde seçici KAPANIYOR", async () => {
    // Önce kapanmıyordu: kullanıcı listeyi açıyor, sonra başka bir
    // cümle seçiyor ve liste O seçimin balonunda açık geliyordu.
    installFetch(() => ok({ sections: BOLUMLER }));
    const ed = sahteEditor();

    render(
      <AnnotationBubble editor={ed} kapi={notKapisi("n1")} annotations={[]} />,
    );
    ed.tetikle();

    await userEvent.click(await screen.findByText("Bölüme bağla"));
    expect(await screen.findByText("Aggregate")).toBeTruthy();

    // Kullanıcı başka bir cümle seçiyor: balon yeniden hesaplanıyor.
    ed.tetikle();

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
    expect(notKapisi("n1").sectionId).toBeNull();
    expect(bolumKapisi("n1", "b2").sectionId).toBe("b2");
    expect(bolumKapisi("n1", "b2").noteId).toBe("n1");
  });
});
