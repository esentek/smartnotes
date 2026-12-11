// Açıklama silme onayının testleri.
//
// Burada sınanan şey SÜZGECİN KENDİSİ: işlem gerçekten reddediliyor mu,
// pencere çıkıyor mu, vazgeçince gövde yerinde kalıyor mu, onaylayınca
// aynı işlem koşuyor mu.
//
// NİÇİN AYRI DOSYA: bu testler `BodyEditor`'ı çiziyor, yani editörün
// eklentileri ve React durumu birlikte koşuyor. Diğer dosyada karar
// işlevi (`gidenAciklamalar`) tek başına sınanıyor — o testler
// süzgecin KURULU olduğunu kanıtlamıyordu ve deneyle görüldü: süzgeç
// hiç çağrılmıyorken bile yeşil kalıyorlardı.

import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { BodyEditor } from "./BodyEditor.jsx";
import { ACIKLAMA_ISARETI } from "./editorSchema.js";

const A1 = "6512a1b2c3d4e5f6a7b8c9d0";
const A2 = "6512a1b2c3d4e5f6a7b8c9d1";

// isaretliBelge, verilen parçaları tek paragrafta birleştirir.
// Her parça ya düz metin ya da [metin, kimlik].
function isaretliBelge(...parcalar) {
  return {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: parcalar.map((p) =>
          Array.isArray(p)
            ? {
                type: "text",
                marks: [{ type: ACIKLAMA_ISARETI, attrs: { id: p[1] } }],
                text: p[0],
              }
            : { type: "text", text: p },
        ),
      },
    ],
  };
}

// ciz, BodyEditor'ı çizer ve editör örneğini verir.
async function ciz(belge, kayitlar) {
  let editor = null;

  render(
    <BodyEditor
      belge={belge}
      onDegisti={() => {}}
      onEditor={(e) => {
        editor = e;
      }}
      noteId="n1"
      aciklamalar={kayitlar}
      onAciklamaDegisti={() => {}}
    />,
  );

  await waitFor(() => expect(editor).toBeTruthy());
  return editor;
}

const KAYIT = (id, metin) => ({ id, selectedText: metin, turns: [] });

describe("açıklama silme onayı", () => {
  it("TAM silme pencere açıyor ve işlemi DURDURUYOR", async () => {
    const e = await ciz(isaretliBelge(["isaretli", A1], " kalan"), [
      KAYIT(A1, "isaretli"),
    ]);

    act(() => e.view.dispatch(e.state.tr.delete(1, 9)));

    expect(await screen.findByText("Açıklama Silinecek")).toBeTruthy();

    // İŞLEM UYGULANMADI: metin yerinde.
    expect(e.getHTML()).toContain(A1);
    expect(e.getText()).toContain("isaretli");
  });

  it("VAZGEÇİNCE gövde olduğu gibi kalıyor", async () => {
    const user = userEvent.setup();
    const e = await ciz(isaretliBelge(["isaretli", A1], " kalan"), [
      KAYIT(A1, "isaretli"),
    ]);

    act(() => e.view.dispatch(e.state.tr.delete(1, 9)));
    await screen.findByText("Açıklama Silinecek");

    await user.click(screen.getByText("Vazgeç"));

    expect(e.getHTML()).toContain(A1);
    await waitFor(() =>
      expect(screen.queryByText("Açıklama Silinecek")).toBeNull(),
    );
  });

  it("ONAYLAYINCA aynı işlem koşuyor", async () => {
    // Silme kodu İKİNCİ KERE YAZILMIYOR: reddedilen işlemin kendisi
    // onay işaretiyle yeniden veriliyor. Yoksa "sil" düğmesi
    // kullanıcının yaptığından farklı bir şey yapabilirdi.
    const user = userEvent.setup();
    const e = await ciz(isaretliBelge(["isaretli", A1], " kalan"), [
      KAYIT(A1, "isaretli"),
    ]);

    act(() => e.view.dispatch(e.state.tr.delete(1, 9)));
    await screen.findByText("Açıklama Silinecek");

    await user.click(screen.getByText("Sil"));

    await waitFor(() => expect(e.getHTML()).not.toContain(A1));
    expect(e.getText()).toBe(" kalan");
  });

  it("KISMİ silme pencere AÇMIYOR", async () => {
    // İşaretin bir kısmı silindiğinde açıklama gövdede duruyor; her
    // harf silmede pencere açmak yazmayı imkânsız yapardı
    // (07 design → karar 8).
    const e = await ciz(isaretliBelge(["isaretli", A1], " kalan"), [
      KAYIT(A1, "isaretli"),
    ]);

    act(() => e.view.dispatch(e.state.tr.delete(1, 3)));

    expect(screen.queryByText("Açıklama Silinecek")).toBeNull();

    // İşlem UYGULANDI: iki harf gitti, işaret kaldı.
    expect(e.getHTML()).toContain(A1);
    expect(e.getText()).toBe("aretli kalan");
  });

  it("İKİ açıklamalı bölgede TEK pencere çıkıyor", async () => {
    // Pencere açıklama başına değil İŞLEM başına: iki açıklamalı bir
    // paragrafı silen kullanıcı iki pencereyle karşılaşmıyor.
    const e = await ciz(
      isaretliBelge(["bir", A1], " ara ", ["iki", A2]),
      [KAYIT(A1, "bir"), KAYIT(A2, "iki")],
    );

    const son = e.state.doc.content.size;
    act(() => e.view.dispatch(e.state.tr.delete(1, son - 1)));

    const pencereler = await screen.findAllByText("Açıklama Silinecek");
    expect(pencereler.length).toBe(1);
    expect(screen.getByText("2 açıklama")).toBeTruthy();
  });

  it("açıklamasız silme hiç durdurulmuyor", async () => {
    const e = await ciz(isaretliBelge("duz metin"), []);

    act(() => e.view.dispatch(e.state.tr.delete(1, 4)));

    expect(screen.queryByText("Açıklama Silinecek")).toBeNull();
    expect(e.getText()).toBe(" metin");
  });
});

describe("açıklamayı kaldırma", () => {
  // AÇIKLAMA KAYDINI SİLEN BİR UÇ YOK (07 design → karar 13).
  // İşaret gövdeden kalkıyor, gövde kaydı da karşılığı olmayan ipliği
  // düşürüyor. Burada sınanan şey o ilk adım: işaret gerçekten
  // sökülüyor mu, metin yerinde kalıyor mu.

  // ac, işarete tıklayıp ipliği açar.
  async function ac(user, e) {
    const isaret = e.view.dom.querySelector("[data-annotation-id]");
    expect(isaret).toBeTruthy();
    await user.click(isaret);
  }

  it("Kaldır ONAY İSTİYOR, hemen kaldırmıyor", async () => {
    const user = userEvent.setup();
    const e = await ciz(isaretliBelge(["isaretli", A1], " kalan"), [
      { id: A1, selectedText: "isaretli", turns: [{ id: "t1", seq: 1 }] },
    ]);

    await ac(user, e);
    await user.click(await screen.findByText("Kaldır"));

    expect(await screen.findByText("Evet, kaldır")).toBeTruthy();

    // Henüz hiçbir şey olmadı.
    expect(e.getHTML()).toContain(A1);
  });

  it("HAYIR her şeyi yerinde bırakıyor", async () => {
    const user = userEvent.setup();
    const e = await ciz(isaretliBelge(["isaretli", A1], " kalan"), [
      { id: A1, selectedText: "isaretli", turns: [] },
    ]);

    await ac(user, e);
    await user.click(await screen.findByText("Kaldır"));
    await user.click(await screen.findByText("Hayır"));

    expect(e.getHTML()).toContain(A1);
    expect(screen.queryByText("Evet, kaldır")).toBeNull();
  });

  it("EVET işareti söküyor, METNİ bırakıyor", async () => {
    const user = userEvent.setup();
    const e = await ciz(isaretliBelge(["isaretli", A1], " kalan"), [
      { id: A1, selectedText: "isaretli", turns: [] },
    ]);

    await ac(user, e);
    await user.click(await screen.findByText("Kaldır"));
    await user.click(await screen.findByText("Evet, kaldır"));

    await waitFor(() => expect(e.getHTML()).not.toContain(A1));

    // CÜMLE YERİNDE: giden şey işaret, metin değil.
    expect(e.getText()).toBe("isaretli kalan");

    // Silme onayı penceresi ÇIKMADI: kullanıcı zaten onayladı.
    expect(screen.queryByText("Açıklama Silinecek")).toBeNull();
  });
});
