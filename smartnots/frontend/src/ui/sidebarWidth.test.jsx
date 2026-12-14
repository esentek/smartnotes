// İki rayın genişlik sınırları, saklanması ve tutamağın davranışı.

import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ResizeHandle } from "./ResizeHandle.jsx";
import {
  TREE,
  TAG,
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
    expect(clampWidth(TREE, 10)).toBe(TREE.min);
  });

  it("üst sınırın üstüne çıkmaz", () => {
    expect(clampWidth(TREE, 5000)).toBe(TREE.max);
  });

  it("aradaki değeri olduğu gibi bırakır", () => {
    expect(clampWidth(TREE, 300)).toBe(300);
  });

  it("sayı olmayan değer varsayılana düşer", () => {
    expect(clampWidth(TREE, "abc")).toBe(TREE.def);
  });

  it("iki rayın sınırları AYRI", () => {
    // Etiketler kısa kelimeler; ağacın 480 piksellik üst sınırı orada
    // boşa gidiyor.
    expect(TAG.max).toBeLessThan(TREE.max);
    expect(clampWidth(TAG, 5000)).toBe(TAG.max);
    expect(clampWidth(TREE, 5000)).toBe(TREE.max);
    expect(TAG.max).not.toBe(TREE.max);
  });
});

describe("saklama", () => {
  it("hiç kayıt yoksa varsayılan döner", () => {
    expect(readWidth(TREE)).toBe(TREE.def);
    expect(readWidth(TAG)).toBe(TAG.def);
  });

  it("yazılan genişlik okunur", () => {
    writeWidth(TREE, 320);

    expect(readWidth(TREE)).toBe(320);
  });

  it("iki ray BİRBİRİNİ EZMİYOR", () => {
    // Aynı anahtarı paylaşsalardı birini sürüklemek diğerini de
    // değiştirirdi.
    writeWidth(TREE, 300);
    writeWidth(TAG, 200);

    expect(readWidth(TREE)).toBe(300);
    expect(readWidth(TAG)).toBe(200);
    expect(TREE.key).not.toBe(TAG.key);
  });

  it("sınır dışı kayıt sınıra çekilir", () => {
    writeWidth(TREE, 9999);

    expect(readWidth(TREE)).toBe(TREE.max);
  });

  it("bozuk kayıt varsayılana düşer", () => {
    // Kullanıcı depoyu elle kurcalamış olabilir; uygulama bu yüzden
    // açılmamazlık etmemeli.
    window.localStorage.setItem(TREE.key, "bozuk");

    expect(readWidth(TREE)).toBe(TREE.def);
  });
});

describe("tutamak", () => {
  function renderAt(width = 240, overrides = {}) {
    const onChange = vi.fn();
    const onCommit = vi.fn();
    render(
      <ResizeHandle
        settings={TREE}
        label="Konu ağacı genişliği"
        width={width}
        onChange={onChange}
        onCommit={onCommit}
        {...overrides}
      />,
    );
    return { onChange, onCommit };
  }

  it("sürükleyince genişlik artar", () => {
    const { onChange } = renderAt(240);

    const handle = screen.getByRole("separator");
    fireEvent.mouseDown(handle, { clientX: 240 });
    fireEvent.mouseMove(window, { clientX: 300 });

    expect(onChange).toHaveBeenCalledWith(300);
  });

  it("sola sürükleyince daralır", () => {
    const { onChange } = renderAt(300);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 300 });
    fireEvent.mouseMove(window, { clientX: 260 });

    expect(onChange).toHaveBeenCalledWith(260);
  });

  it("TERS tutamakta sağa çekmek DARALTIR", () => {
    // Sağ ray ekranın öbür kenarında: sağa çekmek onu küçültüyor.
    // İşaret çevrilmezse tutamak imlecin tersine kaçıyor.
    const { onChange } = renderAt(300, { settings: TAG, reverse: true });

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 300 });
    fireEvent.mouseMove(window, { clientX: 360 });

    expect(onChange).toHaveBeenCalledWith(240);
  });

  it("TERS tutamak kendi sınırlarını kullanır", () => {
    const { onChange } = renderAt(300, { settings: TAG, reverse: true });

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 300 });
    fireEvent.mouseMove(window, { clientX: -2000 });

    expect(onChange).toHaveBeenCalledWith(TAG.max);
  });

  it("sürüklerken sınırı aşmaz", () => {
    const { onChange } = renderAt(240);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 240 });
    fireEvent.mouseMove(window, { clientX: 2000 });

    expect(onChange).toHaveBeenCalledWith(TREE.max);
  });

  it("bırakınca SON genişlikle kaydedilir", () => {
    // Kaydetme her piksel hareketinde değil, yalnız bırakınca.
    const { onCommit } = renderAt(240);

    fireEvent.mouseDown(screen.getByRole("separator"), { clientX: 240 });
    fireEvent.mouseMove(window, { clientX: 320 });
    expect(onCommit).not.toHaveBeenCalled();

    fireEvent.mouseUp(window);
    expect(onCommit).toHaveBeenCalledWith(320);
  });

  it("bıraktıktan sonra hareket genişliği değiştirmez", () => {
    const { onChange } = renderAt(240);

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
    const { onChange, onCommit } = renderAt(240);

    const handle = screen.getByRole("separator");
    handle.focus();
    await user.keyboard("{ArrowRight}");

    expect(onChange).toHaveBeenCalledWith(256);
    expect(onCommit).toHaveBeenCalledWith(256);
  });

  it("TERS tutamakta sağ ok DARALTIR", () => {
    const { onChange } = renderAt(300, { settings: TAG, reverse: true });

    fireEvent.keyDown(screen.getByRole("separator"), { key: "ArrowRight" });

    expect(onChange).toHaveBeenCalledWith(284);
  });

  it("ilgisiz tuş genişliği değiştirmez", async () => {
    const user = userEvent.setup();
    const { onChange } = renderAt(240);

    screen.getByRole("separator").focus();
    await user.keyboard("{Enter}");

    expect(onChange).not.toHaveBeenCalled();
  });

  it("etiketi prop olarak alıyor", () => {
    // İki tutamak aynı etiketi taşısaydı ekran okuyucuda ayırt
    // edilemezlerdi.
    renderAt(240, { label: "Etiket rayı genişliği" });

    expect(screen.getByLabelText("Etiket rayı genişliği")).toBeTruthy();
  });
});
