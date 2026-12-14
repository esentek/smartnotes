// Açıklama işaretinin şema davranışının testleri.
//
// Burada sınanan şey ARAYÜZ DEĞİL, işaretin kendisi: nasıl çiziliyor,
// neyle birlikte durabiliyor, neyle duramıyor, yapıştırmada ne oluyor.

import { Editor } from "@tiptap/core";
import { Fragment, Slice } from "@tiptap/pm/model";
import { afterEach, describe, expect, it } from "vitest";

import { ANNOTATION_MARK, extensions } from "./editorSchema.js";
import { normalizedFormats } from "./pasteNormalize.js";

let editor = null;
let box = null;

afterEach(() => {
  if (editor) editor.destroy();
  editor = null;
  if (box) box.remove();
  box = null;
});

// setup, sinanacak editoru kurar.
//
// Kutu belgeye EKLENMIYOR: bu testler cizimi degil SEMAYI siniyor ve
// belgeye eklenen bir editor, paralel kosan baska test dosyalarinin
// jsdom temizligine karisip sahipsiz hata uretiyordu.
function setup(content) {
  box = document.createElement("div");
  editor = new Editor({ element: box, extensions: extensions(), content });
  return editor;
}

const IDENTITY = "6512a1b2c3d4e5f6a7b8c9d0";

describe("açıklama işareti", () => {
  it("metnin altına noktalı çizgi koyuyor, ZEMİN koymuyor", () => {
    // Zemin VURGU işaretinin; açıklama da zemin kullansaydı ikisi aynı
    // cümlede ayırt edilemezdi (07 design → karar 5).
    const e = setup("<p>bir iki</p>");
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ANNOTATION_MARK, { id: IDENTITY })
      .run();

    const html = e.getHTML();
    expect(html).toContain('data-annotation-id="' + IDENTITY + '"');
    expect(html).toContain('class="aciklama"');

    // Biçim CSS sınıfında; satır içi `style` ile zemin verilmiyor.
    expect(html).not.toContain("background");
    expect(html).not.toContain("style=");
  });

  it("vurguyla AYNI metinde birlikte durabiliyor", () => {
    // İkisi ayrı şeyler: vurgu "burası önemli", açıklama "burada
    // söyleyeceğim bir şey var". Biri diğerini söküyor olsaydı
    // kullanıcı ikisini birden kullanamazdı.
    const e = setup("<p>bir iki</p>");
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setHighlight({ color: "#fef08a" })
      .setMark(ANNOTATION_MARK, { id: IDENTITY })
      .run();

    const html = e.getHTML();
    expect(html).toContain("data-annotation-id");
    expect(html).toContain("#fef08a");
  });

  it("işaretin sonuna yazılan harf işarete GİRMİYOR", () => {
    // `inclusive: false` bunun için. Varsayılan davranışta kullanıcı
    // açıklamalı cümlenin bittiği yere devam yazdığında yazdığı her şey
    // açıklamanın içine katılırdı.
    const e = setup("<p>bir iki</p>");
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ANNOTATION_MARK, { id: IDENTITY })
      .run();

    // İmleç işaretin BİTTİĞİ yere konuyor ve yazılıyor.
    e.chain().setTextSelection({ from: 4, to: 4 }).insertContent("X").run();

    const body = e.getJSON().content[0].content;
    const marked = body
      .filter((p) => (p.marks || []).some((m) => m.type === ANNOTATION_MARK))
      .map((p) => p.text)
      .join("");

    expect(marked).toBe("bir");
    expect(e.getText()).toBe("birX iki");
  });

  it("aynı metin İKİ açıklamaya ait olamıyor", () => {
    // ProseMirror'ın varsayılanı: bir işaret yalnız kendi türüyle
    // çakışıyor. Yani kesişme şema seviyesinde imkânsız — ikinci
    // açıklama birincinin YERİNE geçiyor.
    //
    // Bu yüzden arayüzde kesişen seçimde düğme pasif kalıyor: sessiz
    // silme, reddetmekten kötü (07 design → karar 7).
    const e = setup("<p>bir iki</p>");
    const second = "6512a1b2c3d4e5f6a7b8c9d1";

    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ANNOTATION_MARK, { id: IDENTITY })
      .run();
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ANNOTATION_MARK, { id: second })
      .run();

    const html = e.getHTML();
    expect(html).toContain(second);
    expect(html).not.toContain(IDENTITY);
  });
});

describe("yapıştırmada açıklama", () => {
  // slice, yapıştırılan parçayı taklit eder.
  function slice(e, json) {
    return new Slice(Fragment.fromJSON(e.schema, json), 0, 0);
  }

  it("işaret DÜŞÜYOR, metin GELİYOR", () => {
    // İşaret bir açıklama KAYDINA bağlı ve kayıt yapıştırılan metinle
    // gelmiyor: başka notta o kimlik yok, aynı notta ise aynı kimlik
    // iki aralığa düşüyor ve sunucu kaydı reddediyor
    // (07 design → karar 9).
    const e = setup("<p>bos</p>");
    const incoming = slice(e, [
      {
        type: "paragraph",
        content: [
          {
            type: "text",
            marks: [{ type: ANNOTATION_MARK, attrs: { id: IDENTITY } }],
            text: "açıklamalı cümle",
          },
        ],
      },
    ]);

    const outgoing = normalizedFormats(incoming, e.schema);
    const json = outgoing.content.toJSON();

    expect(JSON.stringify(json)).not.toContain(ANNOTATION_MARK);
    expect(JSON.stringify(json)).not.toContain(IDENTITY);
    expect(json[0].content[0].text).toBe("açıklamalı cümle");
  });

  it("işaretin yanındaki BİÇİMLER duruyor", () => {
    // Yalnız açıklama düşüyor. Vurgu, kalın, renk yapıştırmada
    // korunuyor — onları da düşürmek bilgi kaybı olurdu.
    const e = setup("<p>bos</p>");
    const incoming = slice(e, [
      {
        type: "paragraph",
        content: [
          {
            type: "text",
            marks: [
              { type: ANNOTATION_MARK, attrs: { id: IDENTITY } },
              { type: "bold" },
              { type: "highlight", attrs: { color: "#fef08a" } },
            ],
            text: "cümle",
          },
        ],
      },
    ]);

    const text = JSON.stringify(
      normalizedFormats(incoming, e.schema).content.toJSON(),
    );

    expect(text).not.toContain(ANNOTATION_MARK);
    expect(text).toContain("bold");
    expect(text).toContain("#fef08a");
  });
});
