// Açıklama işaretinin şema davranışının testleri.
//
// Burada sınanan şey ARAYÜZ DEĞİL, işaretin kendisi: nasıl çiziliyor,
// neyle birlikte durabiliyor, neyle duramıyor, yapıştırmada ne oluyor.

import { Editor } from "@tiptap/core";
import { Fragment, Slice } from "@tiptap/pm/model";
import { afterEach, describe, expect, it } from "vitest";

import { ACIKLAMA_ISARETI, eklentiler } from "./editorSchema.js";
import { normalleBicimler } from "./pasteNormalize.js";

let editor = null;
let kutu = null;

afterEach(() => {
  if (editor) editor.destroy();
  editor = null;
  if (kutu) kutu.remove();
  kutu = null;
});

// kur, sinanacak editoru kurar.
//
// Kutu belgeye EKLENMIYOR: bu testler cizimi degil SEMAYI siniyor ve
// belgeye eklenen bir editor, paralel kosan baska test dosyalarinin
// jsdom temizligine karisip sahipsiz hata uretiyordu.
function kur(content) {
  kutu = document.createElement("div");
  editor = new Editor({ element: kutu, extensions: eklentiler(), content });
  return editor;
}

const KIMLIK = "6512a1b2c3d4e5f6a7b8c9d0";

describe("açıklama işareti", () => {
  it("metnin altına noktalı çizgi koyuyor, ZEMİN koymuyor", () => {
    // Zemin VURGU işaretinin; açıklama da zemin kullansaydı ikisi aynı
    // cümlede ayırt edilemezdi (07 design → karar 5).
    const e = kur("<p>bir iki</p>");
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ACIKLAMA_ISARETI, { id: KIMLIK })
      .run();

    const html = e.getHTML();
    expect(html).toContain('data-annotation-id="' + KIMLIK + '"');
    expect(html).toContain('class="aciklama"');

    // Biçim CSS sınıfında; satır içi `style` ile zemin verilmiyor.
    expect(html).not.toContain("background");
    expect(html).not.toContain("style=");
  });

  it("vurguyla AYNI metinde birlikte durabiliyor", () => {
    // İkisi ayrı şeyler: vurgu "burası önemli", açıklama "burada
    // söyleyeceğim bir şey var". Biri diğerini söküyor olsaydı
    // kullanıcı ikisini birden kullanamazdı.
    const e = kur("<p>bir iki</p>");
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setHighlight({ color: "#fef08a" })
      .setMark(ACIKLAMA_ISARETI, { id: KIMLIK })
      .run();

    const html = e.getHTML();
    expect(html).toContain("data-annotation-id");
    expect(html).toContain("#fef08a");
  });

  it("işaretin sonuna yazılan harf işarete GİRMİYOR", () => {
    // `inclusive: false` bunun için. Varsayılan davranışta kullanıcı
    // açıklamalı cümlenin bittiği yere devam yazdığında yazdığı her şey
    // açıklamanın içine katılırdı.
    const e = kur("<p>bir iki</p>");
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ACIKLAMA_ISARETI, { id: KIMLIK })
      .run();

    // İmleç işaretin BİTTİĞİ yere konuyor ve yazılıyor.
    e.chain().setTextSelection({ from: 4, to: 4 }).insertContent("X").run();

    const govde = e.getJSON().content[0].content;
    const isaretli = govde
      .filter((p) => (p.marks || []).some((m) => m.type === ACIKLAMA_ISARETI))
      .map((p) => p.text)
      .join("");

    expect(isaretli).toBe("bir");
    expect(e.getText()).toBe("birX iki");
  });

  it("aynı metin İKİ açıklamaya ait olamıyor", () => {
    // ProseMirror'ın varsayılanı: bir işaret yalnız kendi türüyle
    // çakışıyor. Yani kesişme şema seviyesinde imkânsız — ikinci
    // açıklama birincinin YERİNE geçiyor.
    //
    // Bu yüzden arayüzde kesişen seçimde düğme pasif kalıyor: sessiz
    // silme, reddetmekten kötü (07 design → karar 7).
    const e = kur("<p>bir iki</p>");
    const ikinci = "6512a1b2c3d4e5f6a7b8c9d1";

    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ACIKLAMA_ISARETI, { id: KIMLIK })
      .run();
    e.chain()
      .setTextSelection({ from: 1, to: 4 })
      .setMark(ACIKLAMA_ISARETI, { id: ikinci })
      .run();

    const html = e.getHTML();
    expect(html).toContain(ikinci);
    expect(html).not.toContain(KIMLIK);
  });
});

describe("yapıştırmada açıklama", () => {
  // dilim, yapıştırılan parçayı taklit eder.
  function dilim(e, json) {
    return new Slice(Fragment.fromJSON(e.schema, json), 0, 0);
  }

  it("işaret DÜŞÜYOR, metin GELİYOR", () => {
    // İşaret bir açıklama KAYDINA bağlı ve kayıt yapıştırılan metinle
    // gelmiyor: başka notta o kimlik yok, aynı notta ise aynı kimlik
    // iki aralığa düşüyor ve sunucu kaydı reddediyor
    // (07 design → karar 9).
    const e = kur("<p>bos</p>");
    const gelen = dilim(e, [
      {
        type: "paragraph",
        content: [
          {
            type: "text",
            marks: [{ type: ACIKLAMA_ISARETI, attrs: { id: KIMLIK } }],
            text: "açıklamalı cümle",
          },
        ],
      },
    ]);

    const cikan = normalleBicimler(gelen, e.schema);
    const json = cikan.content.toJSON();

    expect(JSON.stringify(json)).not.toContain(ACIKLAMA_ISARETI);
    expect(JSON.stringify(json)).not.toContain(KIMLIK);
    expect(json[0].content[0].text).toBe("açıklamalı cümle");
  });

  it("işaretin yanındaki BİÇİMLER duruyor", () => {
    // Yalnız açıklama düşüyor. Vurgu, kalın, renk yapıştırmada
    // korunuyor — onları da düşürmek bilgi kaybı olurdu.
    const e = kur("<p>bos</p>");
    const gelen = dilim(e, [
      {
        type: "paragraph",
        content: [
          {
            type: "text",
            marks: [
              { type: ACIKLAMA_ISARETI, attrs: { id: KIMLIK } },
              { type: "bold" },
              { type: "highlight", attrs: { color: "#fef08a" } },
            ],
            text: "cümle",
          },
        ],
      },
    ]);

    const metin = JSON.stringify(normalleBicimler(gelen, e.schema).content.toJSON());

    expect(metin).not.toContain(ACIKLAMA_ISARETI);
    expect(metin).toContain("bold");
    expect(metin).toContain("#fef08a");
  });
});
