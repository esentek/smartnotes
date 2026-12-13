// Yapıştırma ve düz metne çevirme davranışının testleri.

import { Editor } from "@tiptap/core";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";

import { eklentiler } from "./editorSchema.js";
import { LinkBubble } from "./LinkBubble.jsx";

let editor = null;

afterEach(() => {
  if (editor) editor.destroy();
  editor = null;
});

function kur(content) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  editor = new Editor({ element: el, extensions: eklentiler(), content });
  return editor;
}

// duzeCevir, BodyEditor'daki aynı dönüşüm.
//
// Bileşenin kendisi jsdom'da sürülemiyor (contenteditable düzenleme
// uygulanmıyor), o yüzden dönüşüm editör üzerinde doğrudan sınanıyor.
function duzeCevir(e, head, last, duz) {
  const paragraflar = duz.split(/\r?\n/).map((row) => ({
    type: "paragraph",
    content: row ? [{ type: "text", text: row }] : [],
  }));
  e.chain()
    .focus()
    .insertContentAt({ from: head, to: last }, paragraflar)
    .run();
}

describe("düz metne çevirme", () => {
  it("paragraf yapısını KORUYOR", () => {
    // Düz metin DİZE olarak eklendiğinde ProseMirror onu tek bir metin
    // parçası sayıyordu: satır sonları gidiyor ve bütün paragraflar
    // tek bloğa çöküyordu.
    const e = kur("<p>bas</p>");
    e.commands.insertContentAt(4, "<p>bir</p><p>iki</p><p>uc</p>");

    duzeCevir(e, 4, e.state.selection.from, "bir\niki\nuc");

    expect(e.getHTML()).toBe("<p>bas</p><p>bir</p><p>iki</p><p>uc</p>");
  });

  it("sonrasında alıntı YALNIZ bulunulan bloğu sarmalıyor", () => {
    // Belge tek bloğa çöktüğünde alıntıya basmak o dev bloğu
    // sarmalıyordu; ekranda "bütün sayfa etkilendi" diye görünen şey
    // buydu.
    const e = kur("<p>bas</p>");
    e.commands.insertContentAt(4, "<p>bir</p><p>iki</p><p>uc</p>");
    duzeCevir(e, 4, e.state.selection.from, "bir\niki\nuc");

    e.chain().focus().toggleBlockquote().run();

    const html = e.getHTML();
    expect((html.match(/<blockquote>/g) || []).length).toBe(1);
    expect(html.startsWith("<blockquote>")).toBe(false);
  });

  it("boş satır boş paragraf oluyor", () => {
    const e = kur("<p>x</p>");

    duzeCevir(e, 1, 2, "bir\n\nuc");

    expect(e.getHTML()).toContain("<p></p>");
  });
});

describe("satır içi kod", () => {
  it("seçili parçayı koda çeviriyor", () => {
    const e = kur("<p>birinci ikinci</p>");
    e.commands.setTextSelection({ from: 1, to: 8 });

    e.chain().focus().toggleCode().run();

    expect(e.getHTML()).toBe("<p><code>birinci</code> ikinci</p>");
  });

  it("diğer işaretleri DIŞLIYOR", () => {
    // ProseMirror'da `code` işareti diğerlerini dışlıyor. Standart
    // davranış ama şaşırtıcı: kalın bir metni koda çevirince kalınlık
    // gidiyor. Test bunu kayda geçiriyor ki kazara değişmesin.
    const e = kur("<p><strong>kalin metin</strong></p>");
    e.commands.setTextSelection({ from: 1, to: 6 });

    e.chain().focus().toggleCode().run();

    expect(e.getHTML()).toBe(
      "<p><code>kalin</code><strong> metin</strong></p>",
    );
  });

  it("seçim yokken görünür bir şey yapmıyor", () => {
    // Kullanıcı düğmeye basıp "çalışmıyor" sanıyordu. Çalışıyor ama
    // işaret SAKLI duruyor ve ancak yazmaya başlayınca görünüyor.
    const e = kur("<p>abc</p>");
    e.commands.setTextSelection({ from: 2, to: 2 });

    e.chain().focus().toggleCode().run();

    expect(e.isActive("code")).toBe(true);
    expect(e.getHTML()).toBe("<p>abc</p>");
  });
});

describe("bağlantı", () => {
  it("seçili kelimeye bağlantı takıyor", () => {
    const e = kur("<p>bir iki</p>");
    e.commands.setTextSelection({ from: 1, to: 4 });

    e.chain().focus().setLink({ href: "https://example.com/a" }).run();

    expect(e.getHTML()).toContain('href="https://example.com/a"');
    expect(e.getHTML()).toContain("<a ");
  });

  it("hover ipucu taşıyor", () => {
    // `contenteditable` içinde imleç metin imleci kalıyor; kullanıcı
    // bağlantının bozuk olduğunu sanıyordu. `title` ne yapması
    // gerektiğini söylüyor.
    const e = kur("<p>bir</p>");
    e.commands.setTextSelection({ from: 1, to: 4 });

    e.chain().focus().setLink({ href: "https://example.com" }).run();

    expect(e.getHTML()).toContain('title="Ctrl + tık ile aç"');
  });

  it("yasak şemayı bağlantı olarak KABUL ETMİYOR", () => {
    const e = kur("<p>bir</p>");
    e.commands.setTextSelection({ from: 1, to: 4 });

    e.chain().focus().setLink({ href: "javascript:alert(1)" }).run();

    expect(e.getHTML()).not.toContain("javascript:");
  });

  it("ayrı kelimelere ayrı bağlantı takılabiliyor", () => {
    // Kullanıcı sordu: farklı kelimelere ayrı ayrı bağlantı oluyor mu.
    const e = kur("<p>bir iki uc</p>");

    e.commands.setTextSelection({ from: 1, to: 4 });
    e.chain().focus().setLink({ href: "https://bir.example" }).run();

    e.commands.setTextSelection({ from: 9, to: 11 });
    e.chain().focus().setLink({ href: "https://uc.example" }).run();

    const html = e.getHTML();
    expect(html).toContain('href="https://bir.example"');
    expect(html).toContain('href="https://uc.example"');
    expect((html.match(/<a /g) || []).length).toBe(2);
  });
});

describe("bağlantı kutusu", () => {
  function renderAt(content) {
    const el = document.createElement("div");
    document.body.appendChild(el);
    editor = new Editor({ element: el, extensions: eklentiler(), content });
    render(<LinkBubble editor={editor} />);
    return editor;
  }

  it("imleç bağlantıdayken adresi OKUNUR biçimde gösteriyor", async () => {
    // `title` ipucu küçük ve geç çıkıyordu; adres normal boyutta,
    // gerçek bir bağlantı olarak duruyor.
    const e = renderAt('<p><a href="https://example.com/a">bir</a></p>');
    e.commands.setTextSelection({ from: 2, to: 2 });

    const link = await screen.findByText("https://example.com/a");
    expect(link.getAttribute("href")).toBe("https://example.com/a");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toContain("noopener");
  });

  it("bağlantı dışındayken görünmüyor", async () => {
    const e = renderAt("<p>bir iki</p>");
    e.commands.setTextSelection({ from: 2, to: 2 });

    await waitFor(() => {
      expect(screen.queryByText("Kaldır")).toBeNull();
    });
  });

  it("Kaldır bağlantıyı söküyor", async () => {
    const user = userEvent.setup();
    const e = renderAt('<p><a href="https://example.com/a">bir</a></p>');
    e.commands.setTextSelection({ from: 2, to: 2 });

    await user.click(await screen.findByText("Kaldır"));

    expect(e.getHTML()).not.toContain("<a ");
    expect(e.getHTML()).toContain("bir");
  });
});
