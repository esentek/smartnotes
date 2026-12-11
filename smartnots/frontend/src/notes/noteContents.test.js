// Silme onayının saydığı dökümün testleri.

import { describe, expect, it } from "vitest";

import { noteContents } from "./noteContents.js";

// GOVDE, iki resimli bir belge. Resimler PARAGRAF İÇİNDE: 07
// düzeltmesinden beri satır içi duruyorlar.
const GOVDE = {
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [
        { type: "text", text: "bir " },
        { type: "image", attrs: { src: "/api/v1/files/a" } },
      ],
    },
    {
      type: "paragraph",
      content: [{ type: "image", attrs: { src: "/api/v1/files/b" } }],
    },
  ],
};

const NOT = {
  annotations: [
    { id: "a1", turns: [{ id: "t1" }, { id: "t2" }], tags: ["ddd"] },
    { id: "a2", turns: [], tags: ["aggregate", "ddd"] },
  ],
  sources: [{ id: "s1" }, { id: "s2" }, { id: "s3" }],
};

describe("not dökümü", () => {
  it("açıklamayı, yazıyı, resmi ve kaynağı sayıyor", () => {
    const d = noteContents(NOT, GOVDE);

    expect(d.annotations).toBe(2);
    expect(d.turns).toBe(2);
    expect(d.sources).toBe(3);

    // PARAGRAF İÇİNDEKİ resimler de sayılıyor: yalnız en üst seviyeye
    // bakan bir sayım bugün sıfır derdi.
    expect(d.images).toBe(2);
  });

  it("aynı etiketi İKİ KERE saymıyor", () => {
    // `ddd` iki açıklamada birden takılı. "3 etiket" demek, gözüyle
    // iki ad gören kullanıcıyı yanıltırdı.
    expect(noteContents(NOT, GOVDE).tags).toEqual(["aggregate", "ddd"]);
  });

  it("gövde PARAMETREDEN okunuyor, kayıttan değil", () => {
    // Kullanıcı az önce resim yapıştırmış ve oto-kayıt henüz
    // gitmemiş olabilir; onay ekranda GÖRDÜĞÜ şeyi saymalı.
    const kayitli = { ...NOT, body: GOVDE };
    const ekrandaki = {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [{ type: "image", attrs: { src: "/api/v1/files/c" } }],
        },
      ],
    };

    expect(noteContents(kayitli, ekrandaki).images).toBe(1);
  });

  it("boş not BOŞ işaretleniyor", () => {
    const d = noteContents(
      { annotations: [], sources: [] },
      { type: "doc", content: [{ type: "paragraph" }] },
    );

    expect(d.empty).toBe(true);
  });

  it("tek bir kaynak bile notu DOLU yapıyor", () => {
    const d = noteContents({ sources: [{ id: "s1" }] }, null);

    expect(d.empty).toBe(false);
    expect(d.sources).toBe(1);
  });

  it("eksik alanlarla çökmüyor", () => {
    // Not henüz gelmemiş olabilir ya da eski kayıtta alan yok.
    const d = noteContents(null, null);

    expect(d.annotations).toBe(0);
    expect(d.tags).toEqual([]);
    expect(d.empty).toBe(true);
  });
});
