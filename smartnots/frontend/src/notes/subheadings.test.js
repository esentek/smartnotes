// Ara başlıkların gövdeden türetilmesinin testleri (ADR-0036 madde 4).

import { describe, expect, it } from "vitest";

import { subheadings, headingNumber } from "./subheadings.js";

function text(s) {
  return { type: "text", text: s };
}

function title(level, s) {
  return { type: "heading", attrs: { level: level }, content: [text(s)] };
}

function paragraf(s) {
  return { type: "paragraph", content: s ? [text(s)] : [] };
}

function belge(...cocuklar) {
  return { type: "doc", content: cocuklar };
}

describe("ara başlıkların türetilmesi", () => {
  it("gövdedeki başlıklar sırayla çıkıyor", () => {
    const got = subheadings(
      belge(
        paragraf("giriş yazısı"),
        title(1, "Aggregate"),
        paragraf("..."),
        title(2, "Sınırlar"),
        title(1, "Kaynaklar"),
      ),
    );

    expect(got.map((h) => h.text)).toEqual([
      "Aggregate",
      "Sınırlar",
      "Kaynaklar",
    ]);
    // Sıra GÖVDEDEKİ sıra: liste gövdeyle aynı anda çiziliyor.
    expect(got.map((h) => h.order)).toEqual([0, 1, 2]);
    expect(got.map((h) => h.level)).toEqual([1, 2, 1]);
  });

  it("başlık yoksa liste boş, hata yok", () => {
    expect(subheadings(belge(paragraf("yalnız metin")))).toEqual([]);
  });

  it("boş belgede çökmüyor", () => {
    expect(subheadings(belge())).toEqual([]);
    expect(subheadings(null)).toEqual([]);
    expect(subheadings(undefined)).toEqual([]);
    expect(subheadings({})).toEqual([]);
  });

  it("boş başlık listeye GİRMİYOR", () => {
    // Kullanıcı başlık biçimi verip metni henüz yazmamış olabiliyor;
    // adsız bir satır tıklanabilir ama nereye gittiği okunamaz olurdu.
    const got = subheadings(
      belge(
        { type: "heading", attrs: { level: 1 }, content: [] },
        title(1, "Dolu"),
        { type: "heading", attrs: { level: 1 }, content: [text("   ")] },
      ),
    );

    expect(got.map((h) => h.text)).toEqual(["Dolu"]);
    // Sıra BOŞLUKSUZ: atlanan başlıklar numarada boşluk bırakmıyor.
    expect(got[0].order).toBe(0);
  });

  it("alıntının İÇİNDEKİ başlık da bulunuyor", () => {
    // Başlık yalnız kökte durmuyor. Yalnız kökün çocuklarına
    // bakılsaydı bu başlık listeye hiç girmezdi ve kullanıcı gövdede
    // gördüğünü listede bulamazdı.
    const got = subheadings(
      belge({
        type: "blockquote",
        content: [title(2, "Alıntının içindeki")],
      }),
    );

    expect(got.map((h) => h.text)).toEqual(["Alıntının içindeki"]);
  });

  it("başlığın içindeki biçimli parçalar birleşiyor", () => {
    // Kalınlaştırılmış bir kelime ayrı bir metin düğümü oluyor.
    const got = subheadings(
      belge({
        type: "heading",
        attrs: { level: 1 },
        content: [
          text("Aggregate "),
          { type: "text", text: "nedir", marks: [{ type: "bold" }] },
        ],
      }),
    );

    expect(got[0].text).toBe("Aggregate nedir");
  });

  it("seviye yoksa 1 sayılıyor", () => {
    // Sunucu da aynısını yapıyor (domain/document.go).
    const got = subheadings(
      belge({ type: "heading", content: [text("Seviyesiz")] }),
    );
    expect(got[0].level).toBe(1);
  });
});

describe("ara başlığın numarası", () => {
  it("sayfa numarası ile sıra birleşiyor", () => {
    expect(headingNumber(2, 0)).toBe("2.1");
    expect(headingNumber(2, 1)).toBe("2.2");
    expect(headingNumber(1, 0)).toBe("1.1");
  });

  it("seviye numaraya GİRMİYOR", () => {
    // İç içe seviyelerden ("2.1.1") numara üretmek kullanıcının başlık
    // seviyelerini tutarlı kullandığını varsaymayı gerektirir;
    // yapıştırılan bir makalede h1 ve h3 yan yana olabiliyor.
    //
    // Aynı sayfadaki iki başlık, seviyeleri farklı olsa da sırayla
    // numaralanıyor.
    expect(headingNumber(3, 0)).toBe("3.1");
    expect(headingNumber(3, 1)).toBe("3.2");
  });
});
