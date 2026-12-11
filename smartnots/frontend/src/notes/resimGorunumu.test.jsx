// Resmin çiziminin testleri: büyüteç ve tam ekran.
//
// Boyutlandırma TUTAMAĞI burada sınanmıyor: jsdom hiçbir şeyi ölçmüyor,
// yani sürükleme mesafesinden yüzde hesaplamak anlamsız bir sayı verir.
// O kontrol insanda (tasks → 8.5).

import { EditorContent, useEditor } from "@tiptap/react";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { RESIM_ONEKI, eklentiler } from "./editorSchema.js";

const BIZIM = RESIM_ONEKI + "6512a1b2c3d4e5f6a7b8c9d0";

// Yuzey, gerçek editörü çizen küçük kabuk.
//
// Resmin çizimi bir REACT GÖRÜNÜMÜ (node view) ve ancak editör React
// ile çizilince kuruluyor; düz `new Editor()` ile sınanamıyor.
function Yuzey({ content }) {
  const editor = useEditor({
    extensions: eklentiler(),
    content,

    // Sınıf adı GERÇEĞİN AYNISI (BodyEditor da bunu veriyor). Deneyle
    // görüldü: sınıf olmadan, katmanı gövdenin içine çizen bir kırık
    // kod bile testi geçiyordu — o kod gövdeyi bulamayıp belgenin
    // köküne düşüyor ve test farkı göremiyordu.
    editorProps: { attributes: { class: "prose-govde" } },
  });
  return <EditorContent editor={editor} />;
}

describe("resmin çizimi", () => {
  it("büyüteç düğmesi var", async () => {
    render(<Yuzey content={'<p><img src="' + BIZIM + '" alt="şema"></p>'} />);

    expect(await screen.findByLabelText("Resmi büyüt")).toBeTruthy();
  });

  it("büyüteç TAM EKRAN açıyor", async () => {
    const user = userEvent.setup();
    render(<Yuzey content={'<p><img src="' + BIZIM + '" alt="şema"></p>'} />);

    await user.click(await screen.findByLabelText("Resmi büyüt"));

    const katman = await screen.findByRole("dialog");
    expect(katman).toBeTruthy();

    // Büyük resim AYNI dosyayı gösteriyor.
    const resimler = katman.querySelectorAll("img");
    expect(resimler.length).toBe(1);
    expect(resimler[0].getAttribute("src")).toBe(BIZIM);
  });

  it("ESC kapatıyor", async () => {
    // Tam ekran bir resim sayfanın tamamını örtüyor; kapatma düğmesini
    // aramak zorunda kalmak en sık yapılacak işi yavaşlatırdı.
    const user = userEvent.setup();
    render(<Yuzey content={'<p><img src="' + BIZIM + '"></p>'} />);

    await user.click(await screen.findByLabelText("Resmi büyüt"));
    await screen.findByRole("dialog");

    await user.keyboard("{Escape}");

    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
  });

  it("kapatma düğmesi kapatıyor", async () => {
    const user = userEvent.setup();
    render(<Yuzey content={'<p><img src="' + BIZIM + '"></p>'} />);

    await user.click(await screen.findByLabelText("Resmi büyüt"));
    await screen.findByRole("dialog");

    await user.click(screen.getByLabelText("Kapat"));

    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
  });

  it("tam ekran GÖVDENİN DIŞINDA çiziliyor", async () => {
    // İçeride kalsaydı editörün kendi yığılma bağlamına girer ve
    // sayfanın tamamını örtemezdi; dahası basılan tuşlar ProseMirror'a
    // ulaşır, Esc gövdeye yazılırdı.
    const user = userEvent.setup();
    const { container } = render(
      <Yuzey content={'<p><img src="' + BIZIM + '"></p>'} />,
    );

    await user.click(await screen.findByLabelText("Resmi büyüt"));

    const katman = await screen.findByRole("dialog");
    expect(container.contains(katman)).toBe(false);
    expect(document.body.contains(katman)).toBe(true);
  });
});
