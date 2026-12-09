// ROL:     -
//          domainOf testleri: hangi adresin nasıl kısaldığı ve bozuk
//          değerin neden hata atmadığı.
// KALIP:   -

import { describe, expect, it } from "vitest";

import { domainOf } from "./source.js";

describe("domainOf", () => {
  it("yolu ve sorgu dizesini atar", () => {
    expect(domainOf("https://medium.com/@biri/aggregate-7f3a9b")).toBe(
      "medium.com",
    );
    expect(domainOf("https://example.com/a?b=c#d")).toBe("example.com");
  });

  it("www önekini atar", () => {
    // Aynı site bazen www'lu bazen www'suz yapıştırılıyor; listede iki
    // ayrı kaynak varmış gibi görünmesin.
    expect(domainOf("https://www.martinfowler.com/bliki/x.html")).toBe(
      "martinfowler.com",
    );
  });

  it("portu yazmaz", () => {
    expect(domainOf("https://localhost:8080/x")).toBe("localhost");
  });

  it("büyük harfli adresi küçültür", () => {
    expect(domainOf("HTTPS://Example.COM/a")).toBe("example.com");
  });

  it("boş ve tanımsız değerde boş dize döner", () => {
    expect(domainOf("")).toBe("");
    expect(domainOf(undefined)).toBe("");
    expect(domainOf(null)).toBe("");
  });

  it("şeması olmayan adreste boş dize döner, hata atmaz", () => {
    // Çözülemeyen değer listeyi çizmeyi durdurmuyor.
    expect(domainOf("medium.com")).toBe("");
    expect(domainOf("şey")).toBe("");
  });

  it("alan adı olmayan şemada boş dize döner", () => {
    // `javascript:` adresi çözülüyor ama alan adı yok. Sunucu bunu
    // zaten reddediyor; yine de buraya gelirse kaynak satırı çizilmez.
    expect(domainOf("javascript:alert(1)")).toBe("");
    expect(domainOf("mailto:biri@example.com")).toBe("");
  });
});
