// Etiket arayüzünün testleri.
//
// Sınanan şey DAVRANIŞ: hangi uç çağrılıyor, ikon ne gösteriyor, adres
// ne taşıyor. Konum ve çizim jsdom'da ölçülemiyor (bak test/setup.js);
// o kontroller insanda.

import { Editor } from "@tiptap/core";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { markType } from "./annotations.js";
import { ANNOTATION_MARK, eklentiler } from "./editorSchema.js";
import { AnnotationBubble } from "./AnnotationBubble.jsx";
import { TagBox } from "./TagBox.jsx";
import { TagResult } from "./TagResult.jsx";
import { ThreadView } from "./ThreadView.jsx";
import { notKapisi } from "./annotationGate.js";

const A1 = "6512a1b2c3d4e5f6a7b8c9d0";

let editor = null;
let box = null;

afterEach(() => {
  if (editor) editor.destroy();
  editor = null;
  if (box) box.remove();
  box = null;
});

function kur(content) {
  box = document.createElement("div");
  document.body.appendChild(box);
  editor = new Editor({ element: box, extensions: eklentiler(), content });
  return editor;
}

const ENTRY = (ek = {}) => ({
  id: A1,
  selectedText: "Aggregate bir sınırdır",
  turns: [],
  tags: [],
  ...ek,
});

describe("seçim balonu", () => {
  it("İKİ düğme var: açıklama ve etiket", async () => {
    const e = kur("<p>bir iki uc</p>");
    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );

    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));

    expect(await screen.findByText("Açıklama ekle")).toBeTruthy();
    expect(screen.getByText("Etiket ekle")).toBeTruthy();
  });

  it("İKİSİ DE AYNI kaydı açıyor", async () => {
    // Etiketli cümle ayrı bir kayıt değil: açıklaması olmayan bir
    // açıklama (08 design → karar 1).
    const user = userEvent.setup();
    const e = kur("<p>bir iki uc</p>");

    const { calls } = installFetch((path) => {
      if (path.endsWith("/annotations")) {
        return ok({ id: "n1", annotations: [ENTRY()] });
      }
      return ok({});
    });

    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );
    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));

    await user.click(await screen.findByText("Etiket ekle"));

    const req = calls.find((c) => c.path.endsWith("/annotations"));
    expect(req.init.method).toBe("POST");

    // Gövdeye de AYNI işaret konuyor.
    await waitFor(() => {
      expect(e.getHTML()).toContain('data-annotation-id="' + A1 + '"');
    });
  });

  it("hangi düğmeye basıldığı YUKARI bildiriliyor", async () => {
    // Balon ipliği kendi açmıyor; hangi işin istendiğini söylüyor ve
    // BodyEditor ipliği o işe hazır açıyor (08 design → karar 4).
    const user = userEvent.setup();
    const e = kur("<p>bir iki uc</p>");
    const onEklendi = vi.fn();

    installFetch(() => ok({ id: "n1", annotations: [ENTRY()] }));

    render(
      <AnnotationBubble
        editor={e}
        kapi={notKapisi("n1")}
        annotations={[]}
        onEklendi={onEklendi}
      />,
    );
    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));

    await user.click(await screen.findByText("Etiket ekle"));

    await waitFor(() => expect(onEklendi).toHaveBeenCalled());
    expect(onEklendi.mock.calls[0][2]).toEqual({ tag: true });
  });

  it("açıklama düğmesi etiket İSTEMİYOR", async () => {
    const user = userEvent.setup();
    const e = kur("<p>bir iki uc</p>");
    const onEklendi = vi.fn();

    installFetch(() => ok({ id: "n1", annotations: [ENTRY()] }));

    render(
      <AnnotationBubble
        editor={e}
        kapi={notKapisi("n1")}
        annotations={[]}
        onEklendi={onEklendi}
      />,
    );
    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));

    await user.click(await screen.findByText("Açıklama ekle"));

    await waitFor(() => expect(onEklendi).toHaveBeenCalled());
    expect(onEklendi.mock.calls[0][2]).toEqual({ tag: false });
  });
});

describe("iplikte etiket", () => {
  const renderAt = (annotation) =>
    render(
      <ThreadView
        annotation={annotation}
        kapi={notKapisi("n1")}
        onClose={vi.fn()}
        onKaldir={vi.fn()}
        onChanged={vi.fn()}
      />,
    );

  it("etiketler #'li gösteriliyor", () => {
    renderAt(ENTRY({ tags: ["aggregate", "ddd"] }));

    expect(screen.getByText("#aggregate")).toBeTruthy();
    expect(screen.getByText("#ddd")).toBeTruthy();
  });

  it("etiket ekleme kutusu açılıyor ve uca GİDİYOR", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch((path) => {
      if (path.endsWith("/tags")) return ok({ tags: [] });
      return ok({ id: "n1", annotations: [ENTRY({ tags: ["yeni"] })] });
    });

    renderAt(ENTRY());

    await user.click(screen.getByText("Etiket ekle"));
    await user.type(await screen.findByLabelText("Etiket adı"), "yeni");
    await user.click(screen.getByText("Ekle"));

    const req = calls.find(
      (c) => c.init?.method === "POST" && c.path.includes("/tags"),
    );
    expect(JSON.parse(req.init.body)).toEqual({ tag: "yeni" });
  });

  it("etiket kaldırma uca GİDİYOR", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() =>
      ok({ id: "n1", annotations: [ENTRY()] }),
    );

    renderAt(ENTRY({ tags: ["aggregate"] }));

    await user.click(screen.getByLabelText("aggregate etiketini kaldır"));

    const req = calls.find((c) => c.init?.method === "DELETE");
    expect(req.path).toContain("/tags/aggregate");
  });
});

describe("etiket kutusu", () => {
  it("var olan etiketleri ÖNERİYOR", async () => {
    // Büyük/küçük harf bu projede AYRIM sayılıyor; öneri listesi
    // yazım hatasını doğduğu anda engelliyor (08 design → karar 9).
    installFetch(() =>
      ok({
        tags: [
          { tag: "aggregate", count: 3 },
          { tag: "ddd", count: 1 },
        ],
      }),
    );

    render(<TagBox current={[]} onEkle={vi.fn()} onClose={vi.fn()} />);

    expect(await screen.findByText("#aggregate")).toBeTruthy();
  });

  it("yazdıkça SÜZÜYOR", async () => {
    const user = userEvent.setup();
    installFetch(() =>
      ok({
        tags: [
          { tag: "aggregate", count: 3 },
          { tag: "ddd", count: 1 },
        ],
      }),
    );

    render(<TagBox current={[]} onEkle={vi.fn()} onClose={vi.fn()} />);
    await screen.findByText("#aggregate");

    await user.type(screen.getByLabelText("Etiket adı"), "agg");

    expect(screen.queryByText("#ddd")).toBeNull();
    expect(screen.getByText("#aggregate")).toBeTruthy();
  });

  it("ZATEN TAKILI olan önerilmiyor", async () => {
    // Tıklandığında hiçbir şey olmayacak bir öneri, kullanıcıyı boş
    // yere uğraştırır.
    //
    // ÖNCE VERİNİN GELMESİ BEKLENİYOR, sonra yokluk ölçülüyor. İlk
    // hâli doğrudan yokluğu arıyordu ve daha liste gelmeden geçiyordu:
    // süzgeç tamamen kaldırıldığında bile test yeşil kalıyordu.
    installFetch(() =>
      ok({
        tags: [
          { tag: "aggregate", count: 3 },
          { tag: "baska", count: 1 },
        ],
      }),
    );

    render(
      <TagBox current={["aggregate"]} onEkle={vi.fn()} onClose={vi.fn()} />,
    );

    expect(await screen.findByText("#baska")).toBeTruthy();
    expect(screen.queryByText("#aggregate")).toBeNull();
  });

  it("öneriye tıklamak o adı ekliyor", async () => {
    const user = userEvent.setup();
    const onEkle = vi.fn();
    installFetch(() => ok({ tags: [{ tag: "aggregate", count: 3 }] }));

    render(<TagBox current={[]} onEkle={onEkle} onClose={vi.fn()} />);

    await user.click(await screen.findByText("#aggregate"));

    expect(onEkle).toHaveBeenCalledWith("aggregate");
  });

  it("öneri gelmese de yazmaya ENGEL olmuyor", async () => {
    const user = userEvent.setup();
    const onEkle = vi.fn();
    installFetch(() => ({ status: 500, body: null }));

    render(<TagBox current={[]} onEkle={onEkle} onClose={vi.fn()} />);

    await user.type(screen.getByLabelText("Etiket adı"), "yepyeni");
    await user.click(screen.getByText("Ekle"));

    expect(onEkle).toHaveBeenCalledWith("yepyeni");
  });
});

describe("etiket sonucu", () => {
  const ESLESME = {
    noteId: "n9",
    noteTitle: "DDD nedir",
    annotation: {
      id: A1,
      selectedText: "Aggregate bir sınırdır",
      tags: ["aggregate"],
      turns: [
        {
          id: "t1",
          payload: {
            type: "doc",
            content: [
              {
                type: "paragraph",
                content: [{ type: "text", text: "yazdığım" }],
              },
            ],
          },
        },
      ],
    },
  };

  it("eşleşmenin ÜÇ şeyi birlikte görünüyor", async () => {
    installFetch(() => ok({ tag: "aggregate", matches: [ESLESME] }));

    render(<TagResult tag="aggregate" onClose={vi.fn()} onNotaGit={vi.fn()} />);

    expect(await screen.findByText(/Aggregate bir sınırdır/)).toBeTruthy();
    expect(screen.getByText(/yazdığım/)).toBeTruthy();
    expect(screen.getByText(/DDD nedir/)).toBeTruthy();
  });

  it("kaynak nota gitmek yukarı bildiriliyor", async () => {
    const user = userEvent.setup();
    const onNotaGit = vi.fn();
    installFetch(() => ok({ tag: "aggregate", matches: [ESLESME] }));

    render(
      <TagResult tag="aggregate" onClose={vi.fn()} onNotaGit={onNotaGit} />,
    );

    await user.click(await screen.findByText(/DDD nedir/));

    expect(onNotaGit).toHaveBeenCalledWith("n9");
  });

  it("YALNIZ ETİKETLİ eşleşme de görünüyor", async () => {
    installFetch(() =>
      ok({
        tag: "aggregate",
        matches: [
          { ...ESLESME, annotation: { ...ESLESME.annotation, turns: [] } },
        ],
      }),
    );

    render(<TagResult tag="aggregate" onClose={vi.fn()} onNotaGit={vi.fn()} />);

    expect(await screen.findByText(/yalnız etiketlenmiş/)).toBeTruthy();
  });

  it("boş sonuç HATA DİLİ kullanmıyor", async () => {
    // Etiket ayrı bir kayıt değil, bir ad: "yok" diyebilmek için var
    // olan adların listesini tutmak gerekirdi.
    installFetch(() => ok({ tag: "yok", matches: [] }));

    const { container } = render(
      <TagResult tag="yok" onClose={vi.fn()} onNotaGit={vi.fn()} />,
    );

    expect(await screen.findByText(/bağlı bir şey kalmamış/)).toBeTruthy();
    expect(container.querySelector(".text-red-700")).toBeNull();
  });

  it("ESC kapatıyor", async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    installFetch(() => ok({ tag: "aggregate", matches: [] }));

    render(<TagResult tag="aggregate" onClose={onClose} onNotaGit={vi.fn()} />);
    await screen.findByText(/bağlı bir şey kalmamış/);

    await user.keyboard("{Escape}");

    expect(onClose).toHaveBeenCalled();
  });
});

describe("işaret ikonu", () => {
  it("yazısı olan AÇIKLAMA ile yalnız ETİKETLİ cümle ayırt ediliyor", () => {
    // 08 design → karar 2. İkon ne taşıdığına bakıyor.
    //
    // GERÇEK işlev çağrılıyor. İlk hâlinde kural testin içinde
    // yeniden yazılmıştı; öyle bir test kodu değil kendini sınar ve
    // kod bozulduğunda yeşil kalır.
    expect(markType({ turns: [{ id: "t1" }], tags: [] })).toBe("yazi");
    expect(markType({ turns: [], tags: ["aggregate"] })).toBe("etiket");

    // İKİSİ BİRDEN varsa yazı kazanıyor: etiket zaten kutunun içinde
    // görünüyor, yazı ise ancak açılınca.
    expect(markType({ turns: [{ id: "t1" }], tags: ["aggregate"] })).toBe(
      "yazi",
    );

    // Kaydı HENÜZ GELMEMİŞ işaret: açıklama yeni açılmış olabilir.
    expect(markType(undefined)).toBe("yazi");
  });
});

describe("iplik hangi işe hazır açılıyor", () => {
  // `baslangic`, balondaki düğmenin söylediği niyet. Kutu kapalı
  // açılıp aynı kararı ikinci kere sorduruyordu (08 düzeltme).
  const renderAt = (start, ek = {}) =>
    render(
      <ThreadView
        annotation={ENTRY(ek)}
        kapi={notKapisi("n1")}
        start={start}
        onClose={vi.fn()}
        onKaldir={vi.fn()}
        onChanged={vi.fn()}
      />,
    );

  it("açıklama için açılınca YAZI KUTUSU hazır geliyor", async () => {
    renderAt("aciklama");

    // Yeni halkanın kendi aria etiketi var; "Vazgeç" de yalnız yeni
    // halkada duruyor.
    expect(await screen.findByLabelText("Açıklama 1")).toBeTruthy();
    expect(screen.getByText("Vazgeç")).toBeTruthy();
  });

  it("etiket için açılınca ETİKET KUTUSU hazır geliyor", async () => {
    installFetch(() => ok({ tags: [] }));

    renderAt("etiket");

    expect(await screen.findByLabelText("Etiket adı")).toBeTruthy();
  });

  it("işarete tıklanarak açılınca HİÇBİRİ açılmıyor", () => {
    renderAt(null);

    expect(screen.queryByLabelText("Etiket adı")).toBeNull();
    expect(screen.queryByText("Vazgeç")).toBeNull();
  });
});

describe("iplikte sıra", () => {
  it("ETİKETLER açıklamaların ÜSTÜNDE duruyor", () => {
    // Etiket cümleye ait, tek tek yazılara değil. En altta duruyordu
    // ve son açıklamanın eki gibi okunuyordu (08 düzeltme).
    render(
      <ThreadView
        annotation={ENTRY({
          tags: ["aggregate"],
          turns: [{ id: "t1", payload: null }],
        })}
        kapi={notKapisi("n1")}
        onClose={vi.fn()}
        onKaldir={vi.fn()}
        onChanged={vi.fn()}
      />,
    );

    // PARÇA BAŞLIKLARI KARŞILAŞTIRILIYOR, halkanın kendisi değil.
    //
    // İplik artık üç parçadan oluşuyor ve Açıklamalar parçası KAPALI
    // geliyor (11 design → karar 9), yani "Açıklama 1" kutusu daha
    // çizilmemiş oluyor. Sınanan şey değişmedi: etiketler üstte mi.
    const tagTitle = screen.getByText("Etiketler");
    const textTitle = screen.getByText("Açıklamalar");

    // DOCUMENT_POSITION_FOLLOWING: ikincisi birincisinden SONRA.
    expect(
      tagTitle.compareDocumentPosition(textTitle) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });
});

describe("kaldırma uyarısı", () => {
  const renderAt = async (ek) => {
    const user = userEvent.setup();
    render(
      <ThreadView
        annotation={ENTRY(ek)}
        kapi={notKapisi("n1")}
        onClose={vi.fn()}
        onKaldir={vi.fn()}
        onChanged={vi.fn()}
      />,
    );
    await user.click(screen.getByText("Kaldır"));
  };

  it("YALNIZ ETİKET varsa etiketlerin gideceğini söylüyor", async () => {
    // Eski metin "bu açıklama kaldırılacak" diyordu: giden şey
    // etiketlerdi ve kullanıcı bunu onaydan sonra öğreniyordu.
    await renderAt({ tags: ["aggregate", "ddd"] });

    expect(screen.getByText(/2 etiket var/)).toBeTruthy();
    expect(screen.getByText(/etiketler de gidecek/)).toBeTruthy();
  });

  it("İKİSİ BİRDEN varsa ikisini de sayıyor", async () => {
    await renderAt({
      tags: ["aggregate"],
      turns: [{ id: "t1", payload: null }],
    });

    expect(screen.getByText(/1 açıklama ve 1 etiket var/)).toBeTruthy();
  });

  it("YALNIZ YAZI varsa etiketten söz etmiyor", async () => {
    await renderAt({ turns: [{ id: "t1", payload: null }] });

    expect(screen.getByText(/1 açıklama var/)).toBeTruthy();
    expect(screen.queryByText(/tag/)).toBeNull();
  });

  it("etiketin BAŞKA NOTLARDA kalacağı yazıyor", async () => {
    // Kullanıcının asıl korkusu buydu: "etiketler gidecek" cümlesi
    // tek başına "o etiket defterden siliniyor" gibi okunuyor.
    await renderAt({ tags: ["aggregate"] });

    expect(screen.getByText(/başka notlardaki/)).toBeTruthy();
  });
});
