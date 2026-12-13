// Adres testleri: ekranın durumu adresten geliyor mu, geçersiz adres ne
// yapıyor.
//
// Çizilen şey `AppRoutes`, elle kurulmuş bir yol tablosu DEĞİL. Test
// kendi tablosunu kurarsa gerçek tablo bozulduğunda yine yeşil kalır —
// yani tam olarak sınaması gereken şeyi sınamaz.

import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import {
  AUTH_ANONYMOUS,
  AUTH_AUTHENTICATED,
  AuthContext,
} from "./auth/AuthProvider.jsx";
import { AppRoutes } from "./routes.jsx";
import { installFetch, ok } from "./test/fetchMock.js";

const TREE = [
  { id: "a", parentId: "", name: "Yazılım" },
  { id: "b", parentId: "a", name: "Mimari" },
];

const STATULER = [
  { value: "to-read", label: "Okunacaklar" },
  { value: "read", label: "Okunanlar" },
];

const NOTES = [{ id: "n1", title: "Aggregate nedir", sourceUrl: "" }];

const NOT = {
  id: "n1",
  topicId: "b",
  title: "Aggregate nedir",
  sourceUrl: "",
  status: "to-read",
  body: { type: "doc", content: [{ type: "paragraph", content: [] }] },
};

// sunucu, üç açılış ucunu ve not uçlarını karşılayan taklit.
//
// `ekstra` ile tek bir ucun cevabı değiştirilebiliyor: geçersiz adres
// testleri 404 döndürmek için onu kullanıyor.
function sunucu(ekstra) {
  return installFetch((path, init) => {
    const ozel = ekstra && ekstra(path, init);
    if (ozel) return ozel;

    if (path.includes("/tags/")) {
      return ok({
        tag: "aggregate",
        matches: [
          {
            noteId: "n1",
            noteTitle: "Aggregate nedir",
            annotation: {
              id: "a1",
              selectedText: "işaretli cümle",
              tags: ["aggregate"],
              turns: [],
            },
          },
        ],
      });
    }
    if (path.includes("/notes/search")) {
      return ok({
        mode: "body",
        query: "aggregate",
        hits: [
          {
            noteId: "n1",
            noteTitle: "Aggregate nedir",
            topicName: "Mimari",
            snippet: "…bir aggregate tek transaction…",
          },
        ],
        total: 1,
      });
    }
    if (path.endsWith("/tags")) return ok({ tags: [] });
    if (path.includes("/reading-statuses")) return ok({ statuses: STATULER });
    if (path.includes("/notes/counts")) return ok({ counts: [] });
    if (path.includes("/notes/n1")) return ok(NOT);
    if (path.includes("/notes?status=") || path.includes("/notes?"))
      return ok({ notes: NOTES });
    if (path.includes("/topics/") && path.includes("/notes"))
      return ok({ notes: NOTES });
    if (path.includes("/topics")) return ok({ topics: TREE });
    return ok({});
  });
}

function renderAt(path, { oturum = AUTH_AUTHENTICATED } = {}) {
  return render(
    <AuthContext.Provider
      value={{
        status: oturum,
        user:
          oturum === AUTH_AUTHENTICATED
            ? { id: "u1", email: "a@b.c", displayName: "A" }
            : null,
        logout: vi.fn(),
        login: vi.fn(),
        register: vi.fn(),
        expired: false,
        dismissExpired: vi.fn(),
      }}
    >
      <MemoryRouter initialEntries={[path]}>
        <AppRoutes />
      </MemoryRouter>
    </AuthContext.Provider>,
  );
}

beforeEach(() => {
  window.localStorage.clear();
  vi.restoreAllMocks();
});

describe("Yollar", () => {
  // Üç yol da AYNI ekranı çiziyor. Ayrı bileşenler olsaydı ağaç her
  // geçişte sıfırdan kurulur, açık dallar kapanırdı.
  it.each([
    "/",
    "/t/b/to-read",
    "/n/n1",
    "/ara/body/aggregate",
    "/n/n1/ara/body/aggregate",
  ])("%s adresi defteri açıyor", async (path) => {
    sunucu();
    renderAt(path);

    expect(await screen.findByText("SmartNots")).toBeTruthy();
  });

  // ARAMA SONUCUNUN ADRESİ (09 design → karar 10). Sayfa yenilendiğinde
  // aynı görünümün gelmesi demek: adres doğrudan açıldığında arama
  // çalışıyor.
  it("arama adresi doğrudan açılınca aramayı çalıştırıyor", async () => {
    const fetchMock = sunucu();
    renderAt("/ara/annotation/aslında");

    await waitFor(() => {
      const c = fetchMock.calls.find((x) => x.path.includes("/notes/search"));
      expect(c).toBeTruthy();
      const p = new URLSearchParams(c.path.split("?")[1]);
      expect(p.get("mode")).toBe("annotation");
      expect(p.get("q")).toBe("aslında");
    });
  });

  it("arama adresi sonucu çiziyor", async () => {
    sunucu();
    renderAt("/ara/body/aggregate");

    expect(await screen.findByText("Aggregate nedir")).toBeTruthy();
    expect(await screen.findByText(/1 sonuç/)).toBeTruthy();
  });

  it("bir notun altındaki arama adresi o notu ARKADA tutuyor", async () => {
    sunucu();
    renderAt("/n/n1/ara/body/aggregate");

    // Katman açık ve arkasında not duruyor: ikisi birden çiziliyor.
    expect(await screen.findByText(/1 sonuç/)).toBeTruthy();
    expect(screen.getAllByText("Aggregate nedir").length).toBeGreaterThan(1);
  });

  it("uydurma kapsamlı arama adresi katman açmıyor", async () => {
    sunucu();
    renderAt("/ara/uydurma/aggregate");

    // Mod doğrulanıyor: tanınmayan kapsam katman açmıyor, defter
    // normal hâlinde kalıyor.
    expect(await screen.findByText("SmartNots")).toBeTruthy();
    expect(screen.queryByText(/sonuç/)).toBeNull();
  });

  it("tanınmayan adres kök adrese düşüyor", async () => {
    sunucu();
    renderAt("/boyle-bir-sey-yok");

    expect(await screen.findByText("SmartNots")).toBeTruthy();
    expect(await screen.findByText(/Soldan bir statü seç/)).toBeTruthy();
  });

  // Oturum kuralı adres eklenirken DEĞİŞMEDİ. Yeni bir yol `RequireAuth`
  // dışında kalsaydı, not adresi girişsiz ziyaretçiye açılırdı.
  it.each(["/", "/t/b/to-read", "/n/n1"])(
    "%s adresi oturumsuz ziyaretçiyi girişe gönderiyor",
    async (path) => {
      sunucu();
      renderAt(path, { oturum: AUTH_ANONYMOUS });

      expect(await screen.findByText("Giriş yap")).toBeTruthy();

      // "SmartNots" ARANMIYOR: giriş sayfasının da başlığı o. Aranan
      // şey defterin kendisine ait bir parça.
      expect(screen.queryByText("Başlık / Not ekle")).toBeNull();
    },
  );
});

describe("Durum adresten okunuyor", () => {
  it("liste adresi o listeyi çekiyor", async () => {
    const { calls } = sunucu();
    renderAt("/t/b/to-read");

    // Statü adresteki ADIYLA dolaşıyor; etiketi ağaçtan gelen statü
    // listesinden okunuyor, adresten değil.
    expect(await screen.findByText("Okunacaklar")).toBeTruthy();
    expect(await screen.findByText("Aggregate nedir")).toBeTruthy();

    await waitFor(() =>
      expect(
        calls.some(
          (c) =>
            c.path.includes("/topics/b/notes") && c.path.includes("to-read"),
        ),
      ).toBe(true),
    );
  });

  it("not adresi o notu çekiyor", async () => {
    const { calls } = sunucu();
    renderAt("/n/n1");

    expect(
      await screen.findByRole("heading", { name: "Aggregate nedir" }),
    ).toBeTruthy();

    await waitFor(() =>
      expect(calls.some((c) => c.path.includes("/notes/n1"))).toBe(true),
    );
  });

  // Ağaçta seçili başlık NOT YOLUNDA ADRESTE YOK: notun kendisinden
  // okunuyor. Adres `/t/<b>/<s>/n/<id>` olsaydı aynı not iki ayrı
  // adresle açılabilirdi (design → karar 1, karar 4).
  it("not yolunda ağaçtaki başlık notun kendisinden işaretleniyor", async () => {
    const user = userEvent.setup();
    sunucu();
    renderAt("/n/n1");

    // Dal ELLE AÇILIYOR: ağaç ilk çizimde `flat` boş olduğu için
    // kökleri açamıyor ve "Mimari" gizli kalıyor. Bu testin konusu o
    // değil, o yüzden dal açılıp asıl soruya geçiliyor.
    await user.click(
      (await screen.findAllByLabelText("Aç")).find((b) =>
        b.parentElement.textContent.includes("Yazılım"),
      ),
    );

    // "Mimari" notun `topicId`'si — adreste YOK. Ağaç onu seçili
    // çizebilmek için notun gelmesini beklemek zorunda.
    const row = await screen.findByText("Mimari");

    // İşaret CLASS'ta: seçili satır `bg-mist`, seçili olmayan
    // `hover:bg-mist`. Kalıp boşlukla sınırlı, yoksa ikisi de eşleşirdi.
    await waitFor(() =>
      expect(/(^|\s)bg-mist(\s|$)/.test(row.closest("div").className)).toBe(
        true,
      ),
    );
  });
});

describe("Geçersiz adres", () => {
  // ÜÇÜ DE AYNI EKRAN. "Bulunamadı" ile "yetkiniz yok" ayrımı yapılmıyor:
  // sunucu da yapmıyor (ADR-0012). Ayrım ekrana taşınsa, kullanıcı
  // başkasının kimliğini adrese yazıp aradaki farktan o kaydın var
  // olduğunu öğrenirdi.
  //
  // Sınanan şey ekranın BOŞ olması değil yalnız; ekranda kaydın
  // varlığını ele veren bir ifadenin OLMAMASI.
  const SIZDIRAN = [
    /bulunamadı/i,
    /yetki/i,
    /erişim/i,
    /izin/i,
    /yok/i,
    /err/i,
  ];

  async function isEmpty(container) {
    // ÖNCE VERİNİN GELMESİ BEKLENİYOR, sonra ekran okunuyor.
    //
    // Bu sıra zorunlu. Açılışta `flat` ve `statuses` boş, o yüzden ekran
    // bir an ZATEN boş. O anı okuyan bir test, adres doğrulaması tamamen
    // kaldırılsa bile yeşil kalıyor — denendi, kaldı. Ağaçtaki bir satır
    // göründüğünde ikisi de gelmiş oluyor: üçü tek `Promise.all` içinde.
    expect(await screen.findByText("Yazılım")).toBeTruthy();

    // Orta kolon sınanıyor, bütün sayfa değil: ağaçta ve başlıkta
    // adresle ilgisi olmayan ifadeler var.
    const orta = container.querySelector("main");

    // `waitFor`: not yolunda 404'ün dönmesi ağaçtan sonraya düşebiliyor.
    await waitFor(() =>
      expect(/Soldan bir statü seç/.test(orta.textContent)).toBe(true),
    );

    for (const kalip of SIZDIRAN) {
      expect(kalip.test(orta.textContent)).toBe(false);
    }
  }

  it("var olmayan not kimliği boş ekran veriyor", async () => {
    sunucu((path) =>
      path.includes("/notes/yok-boyle-bir-not")
        ? {
            status: 404,
            body: { code: "note.not_found", message: "Not bulunamadı." },
          }
        : null,
    );
    const { container } = renderAt("/n/yok-boyle-bir-not");

    await isEmpty(container);
  });

  it("var olmayan başlık kimliği boş ekran veriyor", async () => {
    sunucu();
    const { container } = renderAt("/t/yok-boyle-bir-baslik/to-read");

    await isEmpty(container);
  });

  it("tanınmayan statü adı boş ekran veriyor", async () => {
    sunucu();
    const { container } = renderAt("/t/b/uydurma-statu");

    await isEmpty(container);
  });
});

describe("Etiket sonucunun adresi", () => {
  // 08 design → karar 8. Katman bir DURUM taşıyor: adreste olmasaydı
  // sayfa yenilenince kaybolur ve paylaşılamazdı.

  it("/e/<etiket> adresi sonucu açıyor", async () => {
    sunucu();
    renderAt("/e/aggregate");

    expect(await screen.findByRole("dialog")).toBeTruthy();
    expect(screen.getByText("#aggregate")).toBeTruthy();
  });

  it("not adresinin ALTINDA açılınca not da yükleniyor", async () => {
    // Katmanın arkasında o not duruyor; kapatınca kullanıcı okuduğu
    // yere dönüyor.
    sunucu();
    renderAt("/n/n1/e/aggregate");

    expect(await screen.findByRole("dialog")).toBeTruthy();
    expect(
      await screen.findByRole("heading", { name: "Aggregate nedir" }),
    ).toBeTruthy();
  });

  it("boşluklu ve Türkçe harfli ad adreste taşınıyor", async () => {
    const { calls } = sunucu();
    renderAt("/e/" + encodeURIComponent("tasarım notu"));

    await screen.findByRole("dialog");

    const req = calls.find((c) => c.path.includes("/tags/"));
    expect(decodeURIComponent(req.path)).toContain("tasarım notu");
  });

  it("etiketsiz adreste katman YOK", async () => {
    sunucu();
    renderAt("/n/n1");

    expect(
      await screen.findByRole("heading", { name: "Aggregate nedir" }),
    ).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
