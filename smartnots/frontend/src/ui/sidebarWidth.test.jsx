// ROL:     DRIVING ADAPTER
//          Kenar çubuğu genişliğinin sınırları, saklanması ve
//          tutamağın davranışı.
// KALIP:   -

import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ResizeHandle } from "./ResizeHandle.jsx";
import {
  DEFAULT_WIDTH,
  MAX_WIDTH,
  MIN_WIDTH,
  clampWidth,
  readWidth,
  writeWidth,
} from "./sidebarWidth.js";

beforeEach(() => {
  window.localStorage.clear();
});

describe("sınırlar", () => {
  it("alt sınırın altına inmez", () => {
    // Sınır olmasaydı kullanıcı kenar çubuğunu sıfıra indirip ağacı
    // kaybedebilirdi.
    expect(clampWidth(10)).toBe(MIN_WIDTH);
  });

  it("üst sınırın üstüne çıkmaz", () => {
    expect(clampWidth(5000)).toBe(MAX_WIDTH);
  });

  it("aradaki değeri olduğu gibi bırakır", () => {
    expect(clampWidth(300)).toBe(300);
  });

  it("sayı olmayan değer varsayılana düşer", () => {
    expect(clampWidth("abc")).toBe(DEFAULT_WIDTH);
  });
});

describe("saklama", () => {
  it("hiç kayıt yoksa varsayılan döner", () => {
    expect(readWidth()).toBe(DEFAULT_WIDTH);
  });

  it("yazılan genişlik okunur", () => {
    writeWidth(320);

    expect(readWidth()).toBe(320);
  });

  it("sınır dışı kayıt sınıra çekilir", () => {
    writeWidth(9999);

    expect(readWidth()).toBe(MAX_WIDTH);
  });

  it("bozuk kayıt varsayılana düşer", () => {
    // Kullanıcı localStorage'ı elle kurcalamış olabilir; uygulama
    // bu yüzden açılmamazlık etmemeli.
    window.localStorage.setItem("smartnots.sidebarWidth", "bozuk");

    expect(readWidth()).toBe(DEFAULT_WIDTH);
  });
});

describe("tutamak", () => {
  function ciz(width = 240) {
    const onChange = vi.fn();
    const onCommit = vi.fn();
    render(
      <ResizeHandle width={width} onChange={onChange} onCommit={onCommit} />,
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

  it("sürüklerken sınırı aşmaz", () => {
    const { onChange } = ciz(240);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 240 });
    fireEvent.mouseMove(window, { clientX: 2000 });

    expect(onChange).toHaveBeenCalledWith(MAX_WIDTH);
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

  it("ilgisiz tuş genişliği değiştirmez", async () => {
    const user = userEvent.setup();
    const { onChange } = ciz(240);

    screen.getByRole("separator").focus();
    await user.keyboard("{Enter}");

    expect(onChange).not.toHaveBeenCalled();
  });
});
