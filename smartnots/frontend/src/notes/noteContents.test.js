// Silme onayının saydığı dökümün testleri.

import { describe, expect, it } from "vitest";

import { noteContents } from "./noteContents.js";

// GOVDE, iki resimli bir belge. Resimler PARAGRAF İÇİNDE: 07
// düzeltmesinden beri satır içi duruyorlar.
const BODY = {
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
    const d = noteContents(NOT, BODY);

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
    expect(noteContents(NOT, BODY).tags).toEqual(["aggregate", "ddd"]);
  });

  it("gövde PARAMETREDEN okunuyor, kayıttan değil", () => {
    // Kullanıcı az önce resim yapıştırmış ve oto-kayıt henüz
    // gitmemiş olabilir; onay ekranda GÖRDÜĞÜ şeyi saymalı.
    const kayitli = { ...NOT, body: BODY };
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

// --- Bölümler (ADR-0036, görev 11.1 ve 11.2) ---

describe("bölümlerin sayımı", () => {
  const EMPTY_NOTE = { annotations: [], sources: [] };

  it("bölüm sayısı dökümde yer alıyor", () => {
    // Not silinince bölümleri de gidiyor; onay yalnız birinci sayfayı
    // sayarsa kullanıcı on bölümlük bir notu "boş" sanıp silebilir.
    const got = noteContents(EMPTY_NOTE, null, [
      { id: "b1", title: "Giriş" },
      { id: "b2", title: "Aggregate" },
    ]);

    expect(got.sections).toBe(2);
    expect(got.empty).toBe(false);
  });

  it("bölüm listesi GELMEZSE bölümsüz sayılıyor", () => {
    // Listeyi çekemeyen bir ekranda dökümün tamamen kaybolmasından
    // iyi: geri kalanı yine sayılıyor.
    expect(noteContents(EMPTY_NOTE, null).sections).toBe(0);
    expect(noteContents(EMPTY_NOTE, null, null).sections).toBe(0);
  });

  it("bölümlerin etiketleri de dökümde", () => {
    const got = noteContents(EMPTY_NOTE, null, [
      { id: "b1", title: "Giriş", tags: ["Aggregate", "CQRS"] },
      { id: "b2", title: "İki", tags: ["CQRS"] },
    ]);

    // TEKİLLEŞTİRİLİYOR: aynı ad iki bölümde birden olabilir ve
    // kullanıcıya "3 etiket" demek yanıltıcı olurdu.
    expect(got.tags).toEqual(["Aggregate", "CQRS"]);
  });

  it("bölümü olan not BOŞ sayılmıyor", () => {
    // `empty` dökümün hiç gösterilmemesini belirliyor. Bölüm varken
    // boş sayılsaydı on bölümlük bir not "kaybedilecek şey yok" diye
    // silinirdi.
    const got = noteContents(EMPTY_NOTE, null, [{ id: "b1", title: "Giriş" }]);
    expect(got.empty).toBe(false);
  });

  it("hiç bölümü, açıklaması, resmi ve kaynağı olmayan not BOŞ", () => {
    const got = noteContents(EMPTY_NOTE, null, []);
    expect(got.empty).toBe(true);
    expect(got.sections).toBe(0);
  });

  it("bölümlerin GÖVDESİ sayılmıyor ve bu bilinçli", () => {
    // Bölüm listesi gövdesiz geliyor (10 design → karar 4).
    // Gövdeleri de saymak her bölüm için bir istek demekti ve silme
    // onayı on istek atmazdı.
    const got = noteContents(EMPTY_NOTE, null, [
      { id: "b1", title: "Giriş" },
      { id: "b2", title: "İki" },
    ]);

    // Resim sayısı yalnız BİRİNCİ sayfanın gövdesinden geliyor.
    expect(got.images).toBe(0);
    expect(got.sections).toBe(2);
  });
});
