// Açıklama arayüzünün testleri: seçim balonu ve silme kararı.
//
// Sınanan şey KONUM DEĞİL DAVRANIŞ. jsdom hiçbir şeyi ölçmüyor (bak
// test/setup.js), yani "balon seçimin üstünde mi duruyor" sorusu ancak
// tarayıcıda sınanabiliyor ve o kontroller insanda. Burada sorulan:
// hangi düğme pasif, sebebi yazılı mı, hangi işlem onay istiyor.

import { Editor } from "@tiptap/core";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { AnnotationBubble } from "./AnnotationBubble.jsx";
import { gidenAciklamalar, kesisiyorMu } from "./annotations.js";
import { ACIKLAMA_ISARETI, eklentiler } from "./editorSchema.js";
import { NotePage } from "./NotePage.jsx";
import { notKapisi } from "./aciklamaKapisi.js";

let editor = null;
let kutu = null;

afterEach(() => {
  if (editor) editor.destroy();
  editor = null;
  if (kutu) kutu.remove();
  kutu = null;
});

// kur, gerçek bir editör kurar.
//
// Kutu BELGEYE EKLENİYOR: balon imlecin koordinatını editörün
// görünümünden soruyor ve kopuk bir eleman üzerinde o soru
// cevaplanamıyor.
function kur(content) {
  kutu = document.createElement("div");
  document.body.appendChild(kutu);
  editor = new Editor({ element: kutu, extensions: eklentiler(), content });
  return editor;
}

// isaretle, verilen aralığa açıklama işareti koyar.
function isaretle(e, from, to, id) {
  e.chain()
    .setTextSelection({ from, to })
    .setMark(ACIKLAMA_ISARETI, { id })
    .run();
}

const A1 = "6512a1b2c3d4e5f6a7b8c9d0";
const A2 = "6512a1b2c3d4e5f6a7b8c9d1";
const A3 = "6512a1b2c3d4e5f6a7b8c9d2";

describe("seçim balonu", () => {
  it("seçim yokken ÇIKMIYOR", () => {
    // Boş seçimde düğme göstermek, basıldığında "önce metin seç" demek
    // zorunda kalmak demekti (07 design → karar 6).
    const e = kur("<p>bir iki uc</p>");
    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );

    expect(screen.queryByText("Açıklama ekle")).toBeNull();
  });

  it("temiz seçimde düğme ETKİN", async () => {
    const e = kur("<p>bir iki uc</p>");
    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );

    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));

    const d = await screen.findByText("Açıklama ekle");
    expect(d.disabled).toBe(false);
  });

  it("kesişen seçimde düğme PASİF ve sebebi YAZILI", async () => {
    // Aynı metin iki açıklamaya ait olamıyor; üstüne yazmak eskisini
    // SESSİZCE silerdi. Sessiz silme reddetmekten kötü, o yüzden düğme
    // pasif ve sebebi ekranda (07 design → karar 7).
    //
    // Düğme GİZLENMİYOR: gizlenen düğme "neden olmuyor" sorusunun
    // cevabını ekranda bırakmıyor.
    const e = kur("<p>bir iki uc</p>");
    isaretle(e, 1, 4, A1);

    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );

    // Seçim işaretli bölgeyi İÇİNE ALIYOR.
    act(() => e.commands.setTextSelection({ from: 2, to: 8 }));

    const d = await screen.findByText("Açıklama ekle");
    expect(d.disabled).toBe(true);
    expect(screen.getByText(/Açıklamalar üst üste binemiyor/)).toBeTruthy();
  });

  it("açıklamanın YANINDAKİ temiz cümle işaretlenebiliyor", async () => {
    // Kesişme hassas ölçülüyor: açıklamalı kısmı seçimin DIŞINDA kalan
    // metin düğümünü kesişme saymak, açıklamanın yanındaki cümleyi de
    // işaretlenemez yapardı.
    const e = kur("<p>bir iki uc</p>");
    isaretle(e, 1, 4, A1);

    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );

    // "iki uc" — işaretin dışı.
    act(() => e.commands.setTextSelection({ from: 5, to: 11 }));

    const d = await screen.findByText("Açıklama ekle");
    expect(d.disabled).toBe(false);
  });

  it("düğmeye basınca uca GİDİYOR ve işaret konuyor", async () => {
    const user = userEvent.setup();
    const e = kur("<p>bir iki uc</p>");

    const { calls } = installFetch((path) => {
      if (/\/annotations$/.test(path)) {
        return ok({
          id: "n1",
          annotations: [{ id: A1, selectedText: "bir", turns: [] }],
        });
      }
      return ok({});
    });

    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );
    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));

    await user.click(await screen.findByText("Açıklama ekle"));

    // İstek gitti ve işaretli metin gövdeyi değil SEÇİMİ taşıyor.
    const istek = calls.find((c) => /\/annotations$/.test(c.path));
    expect(istek).toBeTruthy();
    expect(JSON.parse(istek.init.body)).toEqual({ selectedText: "bir" });

    // Kimlik SUNUCUDAN gelen kimlik; istemci kimlik üretmiyor.
    await waitFor(() => {
      expect(e.getHTML()).toContain('data-annotation-id="' + A1 + '"');
    });
  });
  it("ekledikten SONRA kesişme uyarısı ÇIKMIYOR", async () => {
    // Seçim eklendikten sonra olduğu gibi kalsaydı balon hemen
    // yeniden çizilir, bu sefer "seçimde açıklamalı metin var"
    // derdi — kullanıcı kendi yaptığı işin reddedildiğini sanıyordu.
    const user = userEvent.setup();
    const e = kur("<p>bir iki uc</p>");

    installFetch((path) => {
      if (path.endsWith("/annotations")) {
        return ok({
          id: "n1",
          annotations: [{ id: A1, selectedText: "bir", turns: [] }],
        });
      }
      return ok({});
    });

    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );
    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));
    await user.click(await screen.findByText("Açıklama ekle"));

    await waitFor(() => {
      expect(e.getHTML()).toContain(A1);
    });

    // Balon kapandı ve uyarı hiç çıkmadı.
    await waitFor(() => {
      expect(screen.queryByText(/üst üste binemiyor/)).toBeNull();
    });
    expect(e.state.selection.empty).toBe(true);
  });

  it("SONRADAN üstüne gelen seçim uyarıyı YİNE alıyor", async () => {
    // Kural değişmedi; değişen şey eklemenin kendisinin o uyarıyı
    // tetiklememesi.
    const e = kur("<p>bir iki uc</p>");
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ACIKLAMA_ISARETI, { id: A1 })
      .run();

    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );
    act(() => e.commands.setTextSelection({ from: 2, to: 8 }));

    const d = await screen.findByText("Açıklama ekle");
    expect(d.disabled).toBe(true);
  });

  it("çarpı balonu kapatıyor, seçim DURUYOR", async () => {
    const user = userEvent.setup();
    const e = kur("<p>bir iki uc</p>");

    render(
      <AnnotationBubble editor={e} kapi={notKapisi("n1")} annotations={[]} />,
    );
    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));
    await screen.findByText("Açıklama ekle");

    await user.click(screen.getByLabelText("Kapat"));

    expect(screen.queryByText("Açıklama ekle")).toBeNull();

    // Seçim bozulmadı: kullanıcı kutuyu kaldırdı, seçimini değil.
    expect(e.state.selection.from).toBe(1);
    expect(e.state.selection.to).toBe(4);
  });

  it("yeni kimlik DİZİNİN SIRASINDAN değil, farktan okunuyor", async () => {
    // Sunucu notun TAMAMINI döndürüyor ve hangi kaydın yeni olduğunu
    // söylemiyor. Dizinin sonunu almak kısa olurdu ama sıraya güvenmek
    // demekti: sunucu sırayı bir gün değiştirirse istemci sessizce
    // YANLIŞ açıklamayı işaretlerdi.
    //
    // Burada yanıt yeniyi BAŞA koyuyor: sıraya güvenen kod yanlış
    // kimliği işaretler.
    const user = userEvent.setup();
    const e = kur("<p>bir iki uc</p>");

    installFetch((path) => {
      if (path.endsWith("/annotations")) {
        return ok({
          id: "n1",
          annotations: [
            { id: A1, selectedText: "bir", turns: [] },
            { id: A2, selectedText: "eski", turns: [] },
          ],
        });
      }
      return ok({});
    });

    render(
      <AnnotationBubble
        editor={e}
        kapi={notKapisi("n1")}
        annotations={[{ id: A2, selectedText: "eski", turns: [] }]}
      />,
    );
    act(() => e.commands.setTextSelection({ from: 1, to: 4 }));

    await user.click(await screen.findByText("Açıklama ekle"));

    await waitFor(() => {
      expect(e.getHTML()).toContain('data-annotation-id="' + A1 + '"');
    });
    expect(e.getHTML()).not.toContain(A2);
  });
});

describe("silme kararı", () => {
  // gidenAciklamalar, filtrenin sorduğu sorunun kendisi: bu işlem
  // uygulanırsa hangi açıklamalar gövdeden TAMAMEN kalkar.

  it("TAM silme açıklamayı götürüyor", () => {
    const e = kur("<p>bir iki uc</p>");
    isaretle(e, 1, 4, A1);

    const tr = e.state.tr.delete(1, 4);

    expect(gidenAciklamalar(e.state.doc, tr.doc)).toEqual([A1]);
  });

  it("KISMİ silme götürmüyor — onay istenmiyor", () => {
    // İşaretin bir harfi silindiğinde açıklama gövdede duruyor.
    // Her harf silmede pencere açmak yazmayı imkânsız yapardı
    // (07 design → karar 8).
    const e = kur("<p>bir iki uc</p>");
    isaretle(e, 1, 8, A1);

    const tr = e.state.tr.delete(1, 3);

    expect(gidenAciklamalar(e.state.doc, tr.doc)).toEqual([]);
  });

  it("ÜÇ açıklamalı bölgede TEK karar, üç kimlik", () => {
    // Pencere açıklama başına değil İŞLEM başına çıkıyor: üç
    // açıklamalı bir paragrafı silen kullanıcı üç pencereyle
    // karşılaşmıyor.
    const e = kur("<p>bir iki uc dort</p>");
    isaretle(e, 1, 4, A1);
    isaretle(e, 5, 8, A2);
    isaretle(e, 9, 11, A3);

    const son = e.state.doc.content.size;
    const tr = e.state.tr.delete(1, son - 1);

    const giden = gidenAciklamalar(e.state.doc, tr.doc);
    expect(giden.sort()).toEqual([A1, A2, A3].sort());
  });

  it("dokunulmayan açıklama kararda GEÇMİYOR", () => {
    const e = kur("<p>bir iki</p><p>uc dort</p>");
    isaretle(e, 1, 4, A1);

    // İkinci paragraftaki metin işaretleniyor.
    const ikinci = e.state.doc.child(0).nodeSize + 1;
    isaretle(e, ikinci, ikinci + 2, A2);

    // Yalnız BİRİNCİ paragraf siliniyor.
    const tr = e.state.tr.delete(1, 4);

    expect(gidenAciklamalar(e.state.doc, tr.doc)).toEqual([A1]);
  });
});

describe("kesişme ölçümü", () => {
  it("işaretin TAM ÜSTÜ kesişiyor", () => {
    const e = kur("<p>bir iki uc</p>");
    isaretle(e, 1, 4, A1);
    expect(kesisiyorMu(e.state.doc, 1, 4)).toBe(true);
  });

  it("işarete DOKUNAN ama örtüşmeyen seçim kesişmiyor", () => {
    // `nodesBetween` bu düğümü de veriyor; örtüşme ölçülmezse yanlış
    // kesişme çıkardı.
    const e = kur("<p>bir iki uc</p>");
    isaretle(e, 1, 4, A1);
    expect(kesisiyorMu(e.state.doc, 4, 8)).toBe(false);
  });
});

describe("not değişimi", () => {
  // NOTA GEÇMEK ONAY İSTEMİYOR.
  //
  // SINADIĞI ŞEY davranışın kendisi: kullanıcı açıklamalı bir nottan
  // başka nota geçerken pencere görmüyor.
  //
  // SINAMADIĞI ŞEY bunu neyin sağladığı. Deneyle bulundu: not
  // değişince `note` bir an `null` oluyor, sayfa "Yükleniyor"
  // yazıyor ve editör SÖKÜLÜYOR — yani eski belgeden yeni belgeye
  // geçen bir işlem hiç olmuyor. `setContent`'in taşıdığı onay
  // işareti kaldırıldığında bu test yeşil kaldı.
  //
  // O yüzden bu test bir ileriye dönük bekçi: sayfa bir gün editörü
  // sökmeden not değiştirirse kırmızıya düşüyor.
  it("açıklamalı nottan başka nota geçmek onay İSTEMİYOR", async () => {
    const ISARETLI = {
      id: "n1",
      title: "Birinci",
      topicId: "a",
      status: "to-read",
      body: {
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [
              {
                type: "text",
                marks: [{ type: ACIKLAMA_ISARETI, attrs: { id: A1 } }],
                text: "işaretli cümle",
              },
            ],
          },
        ],
      },
      annotations: [{ id: A1, selectedText: "işaretli cümle", turns: [] }],
    };

    const TEMIZ = {
      id: "n2",
      title: "İkinci",
      topicId: "a",
      status: "to-read",
      body: {
        type: "doc",
        content: [
          { type: "paragraph", content: [{ type: "text", text: "düz" }] },
        ],
      },
      annotations: [],
    };

    installFetch((path) => {
      if (path.endsWith("/notes/n2")) return ok(TEMIZ);
      if (path.endsWith("/notes/n1")) return ok(ISARETLI);
      return ok({});
    });

    const { rerender } = render(
      <NotePage
        noteId="n1"
        flat={[]}
        statuses={[]}
        onChanged={async () => {}}
      />,
    );
    expect(
      await screen.findByRole("heading", { name: "Birinci" }),
    ).toBeTruthy();

    rerender(
      <NotePage
        noteId="n2"
        flat={[]}
        statuses={[]}
        onChanged={async () => {}}
      />,
    );
    expect(await screen.findByRole("heading", { name: "İkinci" })).toBeTruthy();

    // Pencere çıkmadı.
    expect(screen.queryByText("Açıklama Silinecek")).toBeNull();
  });
});
