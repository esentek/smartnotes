// pages/AccountPage.jsx testleri.

import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it } from "vitest";

import { resetForTests } from "../api/client.js";
import { AuthProvider } from "../auth/AuthProvider.jsx";
import { RequireAuth } from "../auth/RequireAuth.jsx";
import { installFetch, ok, unauthorized } from "../test/fetchMock.js";
import { AccountPage } from "./AccountPage.jsx";

const USER = {
  id: "u1",
  email: "omer@ornek.test",
  displayName: "Ömer Yıldız",
};

const SUMMARY = { notes: 12, topics: 4, annotations: 37, tags: 9 };

beforeEach(() => {
  resetForTests();
});

// setup, hesap sayfasını AÇIK OTURUMLA açar.
//
// /me 200 dönüyor: hesap sayfası oturum istiyor ve RequireAuth aynı
// yanıta bakıyor.
async function setup(handler = () => ok(null), { indented = true } = {}) {
  const mock = installFetch((path, init) => {
    if (path.endsWith("/me")) {
      return indented ? ok(USER) : unauthorized("auth.no_session");
    }
    return handler(path, init);
  });

  render(
    <MemoryRouter initialEntries={["/hesap"]}>
      <AuthProvider>
        <Routes>
          <Route
            path="/hesap"
            element={
              <RequireAuth>
                <AccountPage />
              </RequireAuth>
            }
          />
          <Route path="/login" element={<p>Giriş sayfası</p>} />
          <Route path="/" element={<p>Defter</p>} />
        </Routes>
      </AuthProvider>
    </MemoryRouter>,
  );

  await waitFor(() =>
    expect(mock.calls.some((c) => c.path.endsWith("/me"))).toBe(true),
  );
  return mock;
}

describe("sayfanın açılması", () => {
  it("adres doğrudan açıldığında hesap sayfası gelir", async () => {
    await setup();

    await screen.findByText("Hesap ayarları");
  });

  it("oturumsuz erişimde girişe yönlendirilir", async () => {
    await setup(() => ok(null), { indented: false });

    await waitFor(() => expect(screen.getByText("Giriş sayfası")).toBeTruthy());
    expect(screen.queryByText("Hesap ayarları")).toBeNull();
  });

  it("açılışta kullanıcı bilgileri görünümü gelir", async () => {
    // Özet bir istek atıyor; açılışta o gelseydi sayfa her açıldığında
    // bir bekleme yaşanırdı, oysa kimlik bilgisi zaten elimizde.
    const { calls } = await setup();

    await screen.findByText("Kullanıcı bilgileri", { selector: "h2" });
    expect(screen.queryByText("Defter özeti", { selector: "h2" })).toBeNull();
    expect(calls.filter((c) => c.path.endsWith("/notes/summary"))).toHaveLength(
      0,
    );
  });

  it("deftere dönüş yolu sayfanın içindedir", async () => {
    // Adresi doğrudan açan kullanıcının tarayıcıda geri gideceği bir yer
    // yok; dönüş yolu sayfada duruyor.
    const user = userEvent.setup();
    await setup();
    await screen.findByText("Hesap ayarları");

    await user.click(screen.getByText("← Deftere dön"));

    await waitFor(() => expect(screen.getByText("Defter")).toBeTruthy());
  });
});

describe("kullanıcı bilgileri görünümü", () => {
  it("ad ve e-posta adresi görünür", async () => {
    await setup();
    await screen.findByText("Hesap ayarları");

    expect(screen.getByText("Ömer Yıldız")).toBeTruthy();
    expect(screen.getByText("omer@ornek.test")).toBeTruthy();
  });

  it("e-posta adresini değiştiren bir yol sunulmaz", async () => {
    await setup();
    await screen.findByText("Hesap ayarları");

    // Adres yalnız OKUNUYOR: kutuya değil tanım listesine yazılmış.
    expect(screen.queryByDisplayValue("omer@ornek.test")).toBeNull();
    expect(screen.getByText(/E-posta adresi hesabın kimliği/)).toBeTruthy();
  });
});

describe("görünümler arası geçiş", () => {
  it("menüden defter özetine geçilir ve bilgiler yerini bırakır", async () => {
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith("/notes/summary") ? ok(SUMMARY) : ok(null),
    );
    await screen.findByText("Hesap ayarları");

    const menu = screen.getByLabelText("Hesap bölümleri");
    await user.click(within(menu).getByText("Defter özeti"));

    await screen.findByText("Defter özeti", { selector: "h2" });
    expect(
      screen.queryByText("Kullanıcı bilgileri", { selector: "h2" }),
    ).toBeNull();
  });
});

describe("defter özeti", () => {
  async function openSummary(handler) {
    const user = userEvent.setup();
    const mock = await setup(handler);
    await screen.findByText("Hesap ayarları");

    const menu = screen.getByLabelText("Hesap bölümleri");
    await user.click(within(menu).getByText("Defter özeti"));
    return mock;
  }

  it("dört sayı sunucudan gelip çizilir", async () => {
    // Sayılar SUNUCUDAN: istemci elindeki listeden saymıyor, çünkü
    // ekranda o an yalnız açık konu başlığının notları duruyor.
    const { calls } = await openSummary((path) =>
      path.endsWith("/notes/summary") ? ok(SUMMARY) : ok(null),
    );

    await screen.findByText("12");
    expect(screen.getByText("4")).toBeTruthy();
    expect(screen.getByText("37")).toBeTruthy();
    expect(screen.getByText("9")).toBeTruthy();

    expect(calls.filter((c) => c.path.endsWith("/notes/summary"))).toHaveLength(
      1,
    );
  });

  it("boş defterde sıfır görünür", async () => {
    await openSummary((path) =>
      path.endsWith("/notes/summary")
        ? ok({ notes: 0, topics: 0, annotations: 0, tags: 0 })
        : ok(null),
    );

    await waitFor(() => expect(screen.getAllByText("0")).toHaveLength(4));
  });

  it("sunucu hatasında sıfır DEĞİL hata gösterilir", async () => {
    // Sıfır göstermek kullanıcıya defterinin boşaldığını söylerdi.
    await openSummary((path) =>
      path.endsWith("/notes/summary")
        ? { status: 500, body: { code: "unknown", message: "özet alınamadı" } }
        : ok(null),
    );

    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toContain("alınamadı"),
    );
    expect(screen.queryByText("0")).toBeNull();
  });
});

describe("şifre değiştirme", () => {
  const PATH = "/account/password";

  async function fillForm(user, { current, next, again }) {
    if (current !== undefined) {
      await user.type(screen.getByLabelText("Mevcut şifre"), current);
    }
    if (next !== undefined) {
      await user.type(screen.getByLabelText("Yeni şifre"), next);
    }
    if (again !== undefined) {
      await user.type(screen.getByLabelText("Yeni şifre tekrar"), again);
    }
  }

  it("form mevcut şifreyi ve yeni şifreyi ister", async () => {
    await setup();
    await screen.findByText("Hesap ayarları");

    expect(screen.getByLabelText("Mevcut şifre")).toBeTruthy();
    expect(screen.getByLabelText("Yeni şifre")).toBeTruthy();
    expect(screen.getByLabelText("Yeni şifre tekrar")).toBeTruthy();
  });

  it("şifre tekrarı eşleşmezse istek GÖNDERİLMEZ", async () => {
    const user = userEvent.setup();
    const { calls } = await setup();
    await screen.findByText("Hesap ayarları");

    await fillForm(user, {
      current: "eskisifre123",
      next: "yenisifre456",
      again: "baskasifre789",
    });
    await user.click(screen.getByText("Şifremi değiştir"));

    expect(screen.getByRole("alert").textContent).toContain("eşleşmiyor");
    expect(calls.filter((c) => c.path.endsWith(PATH))).toHaveLength(0);
  });

  it("kısa yeni şifre sunucuya gönderilmez", async () => {
    const user = userEvent.setup();
    const { calls } = await setup();
    await screen.findByText("Hesap ayarları");

    await fillForm(user, {
      current: "eskisifre123",
      next: "kisa",
      again: "kisa",
    });
    await user.click(screen.getByText("Şifremi değiştir"));

    expect(screen.getByRole("alert").textContent).toContain("en az 10");
    expect(calls.filter((c) => c.path.endsWith(PATH))).toHaveLength(0);
  });

  it("mevcut şifre boşken istek gönderilmez", async () => {
    const user = userEvent.setup();
    const { calls } = await setup();
    await screen.findByText("Hesap ayarları");

    await fillForm(user, { next: "yenisifre456", again: "yenisifre456" });
    await user.click(screen.getByText("Şifremi değiştir"));

    expect(screen.getByRole("alert").textContent).toContain("Mevcut şifre");
    expect(calls.filter((c) => c.path.endsWith(PATH))).toHaveLength(0);
  });

  it("gövde yalnız iki şifre alanı taşır", async () => {
    // Tekrar alanı GÖNDERİLMİYOR: gönderilseydi şifre ağdan iki kez
    // geçerdi.
    const user = userEvent.setup();
    const { calls } = await setup((path) =>
      path.endsWith(PATH) ? ok({ user: USER }) : ok(null),
    );
    await screen.findByText("Hesap ayarları");

    await fillForm(user, {
      current: "eskisifre123",
      next: "yenisifre456",
      again: "yenisifre456",
    });
    await user.click(screen.getByText("Şifremi değiştir"));

    await waitFor(() =>
      expect(calls.filter((c) => c.path.endsWith(PATH))).toHaveLength(1),
    );
    const body = JSON.parse(calls.find((c) => c.path.endsWith(PATH)).init.body);
    expect(Object.keys(body).sort()).toEqual([
      "currentPassword",
      "newPassword",
    ]);
  });

  it("başarılı değişiklik kullanıcıya bildirilir ve form temizlenir", async () => {
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith(PATH) ? ok({ user: USER }) : ok(null),
    );
    await screen.findByText("Hesap ayarları");

    await fillForm(user, {
      current: "eskisifre123",
      next: "yenisifre456",
      again: "yenisifre456",
    });
    await user.click(screen.getByText("Şifremi değiştir"));

    await waitFor(() =>
      expect(screen.getByRole("status").textContent).toContain("değişti"),
    );
    expect(screen.getByLabelText("Mevcut şifre").value).toBe("");
    expect(screen.getByLabelText("Yeni şifre").value).toBe("");
    expect(screen.getByLabelText("Yeni şifre tekrar").value).toBe("");
  });

  it("yanlış mevcut şifre sebebiyle bildirilir ve form açık kalır", async () => {
    // Sunucu 400 dönüyor, 401 DEĞİL. İstemci her 401'i "oturum söndü"
    // sayıyor ve kullanıcıyı giriş ekranına atıyor (api/client.js); bu
    // hata ise oturumla ilgili değil. İlk yazımda 401'di ve bu test onu
    // yakaladı: kullanıcı şifresini bir kez yanlış yazınca uygulamadan
    // düşüyordu.
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith(PATH)
        ? {
            status: 400,
            body: {
              code: "auth.current_password_invalid",
              message: "mevcut şifreniz hatalı",
            },
          }
        : ok(null),
    );
    await screen.findByText("Hesap ayarları");

    await fillForm(user, {
      current: "yanlissifre1",
      next: "yenisifre456",
      again: "yenisifre456",
    });
    await user.click(screen.getByText("Şifremi değiştir"));

    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toContain("hatalı"),
    );
    // Form AÇIK: kullanıcı yanlış alanı düzeltip tekrar denemeli.
    expect(screen.getByLabelText("Mevcut şifre")).toBeTruthy();
    expect(screen.getByText("Şifremi değiştir").disabled).toBe(false);
  });
});

describe("ad değiştirme", () => {
  const PATH = "/account/display-name";

  it("ad okuma hâlinde görünür, kutu açık DEĞİLDİR", async () => {
    // Kutu hep açık dursaydı sayfa bir forma dönerdi ve kullanıcı "bir
    // şey değiştirmem mi gerekiyor" diye düşünürdü.
    await setup();
    await screen.findByText("Hesap ayarları");

    expect(screen.getByText("Ömer Yıldız")).toBeTruthy();
    expect(screen.queryByDisplayValue("Ömer Yıldız")).toBeNull();
    expect(screen.getByText("Değiştir")).toBeTruthy();
  });

  it("Değiştir'e basınca kutu MEVCUT adla açılır", async () => {
    // Boş açılsaydı kullanıcı küçük bir düzeltme için adını baştan
    // yazmak zorunda kalırdı.
    const user = userEvent.setup();
    await setup();
    await screen.findByText("Hesap ayarları");

    await user.click(screen.getByText("Değiştir"));

    expect(screen.getByDisplayValue("Ömer Yıldız")).toBeTruthy();
  });

  it("vazgeçince okuma hâline dönülür ve istek gitmez", async () => {
    const user = userEvent.setup();
    const { calls } = await setup();
    await screen.findByText("Hesap ayarları");

    await user.click(screen.getByText("Değiştir"));
    await user.click(screen.getByText("Vazgeç"));

    expect(screen.queryByDisplayValue("Ömer Yıldız")).toBeNull();
    expect(calls.filter((c) => c.path.endsWith(PATH))).toHaveLength(0);
  });

  it("kısa ad sunucuya GÖNDERİLMEZ", async () => {
    const user = userEvent.setup();
    const { calls } = await setup();
    await screen.findByText("Hesap ayarları");

    await user.click(screen.getByText("Değiştir"));
    const box = screen.getByDisplayValue("Ömer Yıldız");
    await user.clear(box);
    await user.type(box, "A");
    await user.click(screen.getByText("Kaydet"));

    expect(screen.getByRole("alert").textContent).toContain("en az 2");
    expect(calls.filter((c) => c.path.endsWith(PATH))).toHaveLength(0);
  });

  it("yeni ad PATCH ile gönderilir ve ekranda SUNUCUNUN dönerdiği durur", async () => {
    // Kendi yazdığımızı koysaydık normalizasyon (kenar boşluklarının
    // atılması) ekranda görünmezdi.
    const user = userEvent.setup();
    const { calls } = await setup((path) =>
      path.endsWith(PATH)
        ? ok({ ...USER, displayName: "Ömer Faruk" })
        : ok(null),
    );
    await screen.findByText("Hesap ayarları");

    await user.click(screen.getByText("Değiştir"));
    const box = screen.getByDisplayValue("Ömer Yıldız");
    await user.clear(box);
    await user.type(box, "  Ömer Faruk  ");
    await user.click(screen.getByText("Kaydet"));

    await waitFor(() => expect(screen.getByText("Ömer Faruk")).toBeTruthy());

    const req = calls.find((c) => c.path.endsWith(PATH));
    expect(req.init.method).toBe("PATCH");
    expect(JSON.parse(req.init.body)).toEqual({ displayName: "Ömer Faruk" });
  });

  it("sunucu reddederse kutu AÇIK kalır", async () => {
    const user = userEvent.setup();
    await setup((path) =>
      path.endsWith(PATH)
        ? {
            status: 400,
            body: {
              code: "user.invalid_display_name",
              message: "kullanıcı ismi en az 2, en çok 50 karakter olmalı",
            },
          }
        : ok(null),
    );
    await screen.findByText("Hesap ayarları");

    await user.click(screen.getByText("Değiştir"));
    const box = screen.getByDisplayValue("Ömer Yıldız");
    await user.clear(box);
    await user.type(box, "Yeni Ad");
    await user.click(screen.getByText("Kaydet"));

    await waitFor(() =>
      expect(screen.getByRole("alert").textContent).toContain("karakter"),
    );
    expect(screen.getByDisplayValue("Yeni Ad")).toBeTruthy();
  });

  it("e-posta için böyle bir yol YOK", async () => {
    // Adres hesabın kimliği; değiştirilebilseydi doğrulama ve şifre
    // sıfırlama akışlarının baştan düşünülmesi gerekirdi.
    const user = userEvent.setup();
    await setup();
    await screen.findByText("Hesap ayarları");

    await user.click(screen.getByText("Değiştir"));

    expect(screen.queryByDisplayValue("omer@ornek.test")).toBeNull();
  });
});

describe("şifre formunun kuralları baştan söylemesi", () => {
  it("kurallar form açılır açılmaz görünür", async () => {
    // Önce yalnız reddedildikten sonra söyleniyordu: kullanıcı şifresini
    // yazıyor, gönderiyor, "en az 10 karakter" uyarısını görüyor ve
    // baştan yazıyordu.
    await setup();
    await screen.findByText("Hesap ayarları");

    const box = screen.getByRole("note");
    expect(box.textContent).toContain("10");
    expect(box.textContent).toContain("72");
  });

  it("üç şifre kutusunun da göz düğmesi var", async () => {
    await setup();
    await screen.findByText("Hesap ayarları");

    expect(screen.getByLabelText("Mevcut şifre: göster")).toBeTruthy();
    expect(screen.getByLabelText("Yeni şifre: göster")).toBeTruthy();
    expect(screen.getByLabelText("Yeni şifre tekrar: göster")).toBeTruthy();
  });

  it("göz düğmesi kutuyu okunur yapıyor", async () => {
    const user = userEvent.setup();
    await setup();
    await screen.findByText("Hesap ayarları");

    await user.type(screen.getByLabelText("Mevcut şifre"), "eskisifre123");
    await user.click(screen.getByLabelText("Mevcut şifre: göster"));

    expect(screen.getByLabelText("Mevcut şifre").type).toBe("text");
    expect(screen.getByDisplayValue("eskisifre123")).toBeTruthy();
  });
});
