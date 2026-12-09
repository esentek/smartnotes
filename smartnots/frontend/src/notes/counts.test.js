// ROL:     -
//          Sayı haritasının testleri. Saf fonksiyon.
// KALIP:   -

import { describe, expect, it } from "vitest";

import { countIndex, countOf } from "./counts.js";

describe("countIndex", () => {
  it("başlık ve statüye göre sayıyı bulur", () => {
    const index = countIndex([
      { topicId: "a", status: "to-read", count: 3 },
      { topicId: "a", status: "read", count: 1 },
      { topicId: "b", status: "to-read", count: 7 },
    ]);

    expect(countOf(index, "a", "to-read")).toBe(3);
    expect(countOf(index, "a", "read")).toBe(1);
    expect(countOf(index, "b", "to-read")).toBe(7);
  });

  it("gelmeyen çift SIFIR sayılır", () => {
    // Sunucu yalnız sıfır olmayan çiftleri gönderiyor; eksik çifti
    // burada sıfır saymak, boş statüleri sunucuda üretmekten ucuz.
    const index = countIndex([{ topicId: "a", status: "to-read", count: 3 }]);

    expect(countOf(index, "a", "read")).toBe(0);
    expect(countOf(index, "yok", "to-read")).toBe(0);
  });

  it("liste hiç gelmezse çökmez", () => {
    expect(countOf(countIndex(undefined), "a", "to-read")).toBe(0);
    expect(countOf(countIndex([]), "a", "to-read")).toBe(0);
  });

  it("bozuk satırları atlar", () => {
    const index = countIndex([
      null,
      { topicId: "", status: "to-read", count: 5 },
      { topicId: "a", count: 9 },
      { topicId: "a", status: "to-read", count: 2 },
    ]);

    expect(countOf(index, "a", "to-read")).toBe(2);
  });

  it("index yoksa sıfır döner", () => {
    expect(countOf(null, "a", "to-read")).toBe(0);
  });
});
