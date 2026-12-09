// İki rayın genişlik sınırları, saklanması ve tutamağın davranışı.

import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ResizeHandle } from "./ResizeHandle.jsx";
import {
  AGAC,
  ETIKET,
  clampWidth,
  readWidth,
  writeWidth,
} from "./sidebarWidth.js";

beforeEach(() => {
  window.localStorage.clear();
});

describe("sınırlar", () => {
  it("alt sınırın altına inmez", () => {
    // Sınır olmasaydı kullanıcı rayı sıfıra indirip içeriğini
    // kaybedebilirdi.
    expect(clampWidth(AGAC, 10)).toBe(AGAC.min);
  });

  it("üst sınırın üstüne çıkmaz", () => {
    expect(clampWidth(AGAC, 5000)).toBe(AGAC.max);
  });

  it("aradaki değeri olduğu gibi bırakır", () => {
    expect(clampWidth(AGAC, 300)).toBe(300);
  });

  it("sayı olmayan değer varsayılana düşer", () => {
    expect(clampWidth(AGAC, "abc")).toBe(AGAC.def);
  });

  it("iki rayın sınırları AYRI", () => {
    // Etiketler kısa kelimeler; ağacın 480 piksellik üst sınırı orada
    // boşa gidiyor.
    expect(ETIKET.max).toBeLessThan(AGAC.max);
    expect(clampWidth(ETIKET, 5000)).toBe(ETIKET.max);
    expect(clampWidth(AGAC, 5000)).toBe(AGAC.max);
    expect(ETIKET.max).not.toBe(AGAC.max);
  });
});

describe("saklama", () => {
  it("hiç kayıt yoksa varsayılan döner", () => {
    expect(readWidth(AGAC)).toBe(AGAC.def);
    expect(readWidth(ETIKET)).toBe(ETIKET.def);
  });

  it("yazılan genişlik okunur", () => {
    writeWidth(AGAC, 320);

    expect(readWidth(AGAC)).toBe(320);
  });

  it("iki ray BİRBİRİNİ EZMİYOR", () => {
    // Aynı anahtarı paylaşsalardı birini sürüklemek diğerini de
    // değiştirirdi.
    writeWidth(AGAC, 300);
    writeWidth(ETIKET, 200);

    expect(readWidth(AGAC)).toBe(300);
    expect(readWidth(ETIKET)).toBe(200);
    expect(AGAC.key).not.toBe(ETIKET.key);
  });

  it("sınır dışı kayıt sınıra çekilir", () => {
    writeWidth(AGAC, 9999);

    expect(readWidth(AGAC)).toBe(AGAC.max);
  });

  it("bozuk kayıt varsayılana düşer", () => {
    // Kullanıcı depoyu elle kurcalamış olabilir; uygulama bu yüzden
    // açılmamazlık etmemeli.
    window.localStorage.setItem(AGAC.key, "bozuk");

    expect(readWidth(AGAC)).toBe(AGAC.def);
  });
});

describe("tutamak", () => {
  function ciz(width = 240, ekstra = {}) {
    const onChange = vi.fn();
    const onCommit = vi.fn();
    render(
      <ResizeHandle
        ayar={AGAC}
        label="Konu ağacı genişliği"
        width={width}
        onChange={onChange}
        onCommit={onCommit}
        {...ekstra}
      />,
    );
    return { onChange, onCommit };
  }

  it("sürükleyince genişlik artar", () => {
    const { onChange } = ciz(240);

    const tutamak = screen.getByRole("separator");
    fireEvent.mouseDown(tutamak, { clientX: 240 });
    fireEvent.mouseMove(window, { clientX: 300 });

    expect(onChange).toHaveBeenCalledWith(300);
  });

  it("sola sürükleyince daralır", () => {
    const { onChange } = ciz(300);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 300 });
    fireEvent.mouseMove(window, { clientX: 260 });

    expect(onChange).toHaveBeenCalledWith(260);
  });

  it("TERS tutamakta sağa çekmek DARALTIR", () => {
    // Sağ ray ekranın öbür kenarında: sağa çekmek onu küçültüyor.
    // İşaret çevrilmezse tutamak imlecin tersine kaçıyor.
    const { onChange } = ciz(300, { ayar: ETIKET, ters: true });

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 300 });
    fireEvent.mouseMove(window, { clientX: 360 });

    expect(onChange).toHaveBeenCalledWith(240);
  });

  it("TERS tutamak kendi sınırlarını kullanır", () => {
    const { onChange } = ciz(300, { ayar: ETIKET, ters: true });

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 300 });
    fireEvent.mouseMove(window, { clientX: -2000 });

    expect(onChange).toHaveBeenCalledWith(ETIKET.max);
  });

  it("sürüklerken sınırı aşmaz", () => {
    const { onChange } = ciz(240);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 240 });
    fireEvent.mouseMove(window, { clientX: 2000 });

    expect(onChange).toHaveBeenCalledWith(AGAC.max);
  });

  it("bırakınca SON genişlikle kaydedilir", () => {
    // Kaydetme her piksel hareketinde değil, yalnız bırakınca.
    const { onCommit } = ciz(240);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 240 });
    fireEvent.mouseMove(window, { clientX: 320 });
    expect(onCommit).not.toHaveBeenCalled();

    fireEvent.mouseUp(window);
    expect(onCommit).toHaveBeenCalledWith(320);
  });

  it("bıraktıktan sonra hareket genişliği değiştirmez", () => {
    const { onChange } = ciz(240);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 240 });
    fireEvent.mouseUp(window);
    onChange.mockClear();

    fireEvent.mouseMove(window, { clientX: 400 });

    expect(onChange).not.toHaveBeenCalled();
  });

  it("klavyeyle de değiştirilebilir", async () => {
    // Yalnız sürüklemeyle çalışsaydı fare kullanamayan biri genişliği
    // hiç değiştiremezdi.
    const user = userEvent.setup();
    const { onChange, onCommit } = ciz(240);

    const tutamak = screen.getByRole("separator");
    tutamak.focus();
    await user.keyboard("{ArrowRight}");

    expect(onChange).toHaveBeenCalledWith(256);
    expect(onCommit).toHaveBeenCalledWith(256);
  });

  it("TERS tutamakta sağ ok DARALTIR", () => {
    const { onChange } = ciz(300, { ayar: ETIKET, ters: true });

    fireEvent.keyDown(screen.getByRole("separator"), { key: "ArrowRight" });

    expect(onChange).toHaveBeenCalledWith(284);
  });

  it("ilgisiz tuş genişliği değiştirmez", async () => {
    const user = userEvent.setup();
    const { onChange } = ciz(240);

    screen.getByRole("separator").focus();
    await user.keyboard("{Enter}");

    expect(onChange).not.toHaveBeenCalled();
  });

  it("etiketi prop olarak alıyor", () => {
    // İki tutamak aynı etiketi taşısaydı ekran okuyucuda ayırt
    // edilemezlerdi.
    ciz(240, { label: "Etiket rayı genişliği" });

    expect(screen.getByLabelText("Etiket rayı genişliği")).toBeTruthy();
  });
});
