// ui/SifreKutusu.jsx testleri.

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { PasswordField } from "./PasswordField.jsx";

function renderAt(tag = "Şifre") {
  const onChange = vi.fn();
  render(<PasswordField tag={tag} value="gizlisifre123" onChange={onChange} />);
  return { onChange };
}

describe("şifre kutusu", () => {
  it("varsayılan olarak GİZLİ başlar", async () => {
    // Açık başlasaydı omuz üstünden bakan biri şifreyi kullanıcı fark
    // etmeden okurdu. Göstermek kullanıcının bilinçli bir hareketi.
    renderAt();

    expect(screen.getByLabelText("Şifre").type).toBe("password");
  });

  it("göz düğmesine basınca okunur hâle gelir", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(screen.getByLabelText("Şifre: göster"));

    expect(screen.getByLabelText("Şifre").type).toBe("text");
  });

  it("ikinci basışta yeniden gizlenir", async () => {
    const user = userEvent.setup();
    renderAt();

    await user.click(screen.getByLabelText("Şifre: göster"));
    await user.click(screen.getByLabelText("Şifre: gizle"));

    expect(screen.getByLabelText("Şifre").type).toBe("password");
  });

  it("düğmenin etiketi NE YAPACAĞINI söylüyor", async () => {
    // Ekran okuyucu kullanan biri için "göz" ikonu hiçbir şey
    // söylemiyor; düğmenin yapacağı iş yazıyla geçmeli.
    const user = userEvent.setup();
    renderAt("Yeni şifre");

    const button = screen.getByLabelText("Yeni şifre: göster");
    expect(button.getAttribute("aria-pressed")).toBe("false");

    await user.click(button);
    expect(
      screen.getByLabelText("Yeni şifre: gizle").getAttribute("aria-pressed"),
    ).toBe("true");
  });

  it("düğme Tab sırasına girmiyor", async () => {
    // Üç kutuluk bir formda araya göz düğmeleri girseydi Tab'a altı kez
    // basmak gerekirdi.
    renderAt();

    expect(screen.getByLabelText("Şifre: göster").tabIndex).toBe(-1);
  });

  it("gösterme açıkken yazılan metin kutuya gidiyor", async () => {
    const user = userEvent.setup();
    const { onChange } = renderAt();

    await user.click(screen.getByLabelText("Şifre: göster"));
    await user.type(screen.getByLabelText("Şifre"), "a");

    expect(onChange).toHaveBeenCalled();
  });
});
