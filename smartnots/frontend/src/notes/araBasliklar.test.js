// Ara başlıkların gövdeden türetilmesinin testleri (ADR-0036 madde 4).

import { describe, expect, it } from "vitest";

import { araBasliklar, baslikNumarasi } from "./araBasliklar.js";

function metin(s) {
  return { type: "text", text: s };
}

function baslik(seviye, s) {
  return { type: "heading", attrs: { level: seviye }, content: [metin(s)] };
}

function paragraf(s) {
  return { type: "paragraph", content: s ? [metin(s)] : [] };
}

function belge(...cocuklar) {
  return { type: "doc", content: cocuklar };
}

describe("ara başlıkların türetilmesi", () => {
  it("gövdedeki başlıklar sırayla çıkıyor", () => {
    const got = araBasliklar(
      belge(
        paragraf("giriş yazısı"),
        baslik(1, "Aggregate"),
        paragraf("..."),
        baslik(2, "Sınırlar"),
        baslik(1, "Kaynaklar"),
      ),
    );

    expect(got.map((h) => h.text)).toEqual([
      "Aggregate",
      "Sınırlar",
      "Kaynaklar",
    ]);
    // Sıra GÖVDEDEKİ sıra: liste gövdeyle aynı anda çiziliyor.
    expect(got.map((h) => h.sira)).toEqual([0, 1, 2]);
    expect(got.map((h) => h.level)).toEqual([1, 2, 1]);
  });

  it("başlık yoksa liste boş, hata yok", () => {
    expect(araBasliklar(belge(paragraf("yalnız metin")))).toEqual([]);
  });

  it("boş belgede çökmüyor", () => {
    expect(araBasliklar(belge())).toEqual([]);
    expect(araBasliklar(null)).toEqual([]);
    expect(araBasliklar(undefined)).toEqual([]);
    expect(araBasliklar({})).toEqual([]);
  });

  it("boş başlık listeye GİRMİYOR", () => {
    // Kullanıcı başlık biçimi verip metni henüz yazmamış olabiliyor;
    // adsız bir satır tıklanabilir ama nereye gittiği okunamaz olurdu.
    const got = araBasliklar(
      belge(
        { type: "heading", attrs: { level: 1 }, content: [] },
        baslik(1, "Dolu"),
        { type: "heading", attrs: { level: 1 }, content: [metin("   ")] },
      ),
    );

    expect(got.map((h) => h.text)).toEqual(["Dolu"]);
    // Sıra BOŞLUKSUZ: atlanan başlıklar numarada boşluk bırakmıyor.
    expect(got[0].sira).toBe(0);
  });

  it("alıntının İÇİNDEKİ başlık da bulunuyor", () => {
    // Başlık yalnız kökte durmuyor. Yalnız kökün çocuklarına
    // bakılsaydı bu başlık listeye hiç girmezdi ve kullanıcı gövdede
    // gördüğünü listede bulamazdı.
    const got = araBasliklar(
      belge({
        type: "blockquote",
        content: [baslik(2, "Alıntının içindeki")],
      }),
    );

    expect(got.map((h) => h.text)).toEqual(["Alıntının içindeki"]);
  });

  it("başlığın içindeki biçimli parçalar birleşiyor", () => {
    // Kalınlaştırılmış bir kelime ayrı bir metin düğümü oluyor.
    const got = araBasliklar(
      belge({
        type: "heading",
        attrs: { level: 1 },
        content: [
          metin("Aggregate "),
          { type: "text", text: "nedir", marks: [{ type: "bold" }] },
        ],
      }),
    );

    expect(got[0].text).toBe("Aggregate nedir");
  });

  it("seviye yoksa 1 sayılıyor", () => {
    // Sunucu da aynısını yapıyor (domain/document.go).
    const got = araBasliklar(
      belge({ type: "heading", content: [metin("Seviyesiz")] }),
    );
    expect(got[0].level).toBe(1);
  });
});

describe("ara başlığın numarası", () => {
  it("sayfa numarası ile sıra birleşiyor", () => {
    expect(baslikNumarasi(2, 0)).toBe("2.1");
    expect(baslikNumarasi(2, 1)).toBe("2.2");
    expect(baslikNumarasi(1, 0)).toBe("1.1");
  });

  it("seviye numaraya GİRMİYOR", () => {
    // İç içe seviyelerden ("2.1.1") numara üretmek kullanıcının başlık
    // seviyelerini tutarlı kullandığını varsaymayı gerektirir;
    // yapıştırılan bir makalede h1 ve h3 yan yana olabiliyor.
    //
    // Aynı sayfadaki iki başlık, seviyeleri farklı olsa da sırayla
    // numaralanıyor.
    expect(baslikNumarasi(3, 0)).toBe("3.1");
    expect(baslikNumarasi(3, 1)).toBe("3.2");
  });
});
