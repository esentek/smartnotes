// ROL:     DRIVING ADAPTER
//          Not ekleme, liste ve not sayfası akışlarının testleri. Sunucu
//          taklit ediliyor; sınanan şey istemcinin ne gönderdiği ve reddi
//          nasıl gösterdiği.
// KALIP:   -

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { kolon, olcu } from "../ui.js";
import { MAX_BODY } from "./limits.js";
import { installFetch, ok } from "../test/fetchMock.js";
import { AddNoteDialog } from "./AddNoteDialog.jsx";
import { NoteList } from "./NoteList.jsx";
import { NotePage } from "./NotePage.jsx";

const AGAC = [
  { id: "a", parentId: "", name: "Yazılım" },
  { id: "b", parentId: "a", name: "Mimari" },
  { id: "d", parentId: "", name: "Spor" },
];

const STATULER = [
  { value: "to-reread", label: "Tekrar Okunacaklar" },
  { value: "to-read", label: "Okunacaklar" },
  { value: "read", label: "Okunanlar" },
  { value: "wont-read", label: "Okunmayacaklar" },
];

const NOT = {
  id: "n1",
  topicId: "b",
  title: "Aggregate nedir",
  sourceUrl: "https://example.com/a",
  body: "ilk gövde",
  status: "to-read",
};

const hata = (status, code, message) => ({ status, body: { code, message } });

beforeEach(() => {
  vi.restoreAllMocks();
});

describe("Not Ekle penceresi", () => {
  it("ad, kaynak linki ve konu başlığı sorar", () => {
    installFetch(() => ok({}));
    render(<AddNoteDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.getByLabelText("Not adı")).toBeTruthy();
    expect(screen.getByLabelText("Kaynak linki")).toBeTruthy();
    expect(screen.getByText("Konu başlığı")).toBeTruthy();
  });

  it("GÖVDE SORMAZ", () => {
    // Not boş gövdeyle açılıyor; gövde not sayfasında doldurulur. Pencere
    // ne kadar az şey sorarsa kullanıcı o kadar çabuk not açıyor.
    installFetch(() => ok({}));
    render(<AddNoteDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.queryByLabelText(/gövde/i)).toBeNull();
  });

  it("köke not eklenemez — seçicide kök seçeneği yok", () => {
    // Not bir başlığın altında yaşıyor.
    installFetch(() => ok({}));
    render(<AddNoteDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.queryByText("En üst (kök başlık)")).toBeNull();
  });

  it("bağlam VARSA konu başlığı sorulmaz, hedef yol yazılır", () => {
    installFetch(() => ok({}));
    render(
      <AddNoteDialog
        flat={AGAC}
        fixedTopicId="b"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.getByText("Yazılım / Mimari")).toBeTruthy();
    expect(screen.getByText(/altına eklenecek/)).toBeTruthy();
    expect(screen.queryByText("Konu başlığı")).toBeNull();
  });

  it("hiç başlık yoksa başlık eklemeye yönlendirir", () => {
    // Not bir başlığın altında yaşıyor; başlık yoksa not açılamaz.
    installFetch(() => ok({}));
    render(<AddNoteDialog flat={[]} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.getByText(/Henüz hiç başlığın yok/)).toBeTruthy();
    expect(screen.getByText("Konu Başlığı Ekle")).toBeTruthy();
    expect(screen.queryByLabelText("Not adı")).toBeNull();
  });

  it("boş ad sunucuya GÖNDERİLMEZ", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n9" }));

    render(
      <AddNoteDialog
        flat={AGAC}
        fixedTopicId="b"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    await user.type(screen.getByLabelText("Not adı"), "   ");
    await user.click(screen.getByText("Kaydet"));

    expect(screen.getByText("Not adı yaz")).toBeTruthy();
    expect(calls.filter((c) => c.init?.method === "POST")).toHaveLength(0);
  });

  it("kaydedince notu doğru başlıkla gönderir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n9" }));
    const onDone = vi.fn();

    render(
      <AddNoteDialog
        flat={AGAC}
        fixedTopicId="b"
        onClose={vi.fn()}
        onDone={onDone}
      />,
    );

    await user.type(screen.getByLabelText("Not adı"), "  Aggregate nedir  ");
    await user.type(
      screen.getByLabelText("Kaynak linki"),
      "https://example.com/a",
    );
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.init?.method === "POST");
    expect(istek.path).toContain("/notes");
    expect(JSON.parse(istek.init.body)).toEqual({
      topicId: "b",
      title: "Aggregate nedir",
      sourceUrl: "https://example.com/a",
    });
    expect(onDone).toHaveBeenCalledWith("n9");
  });

  it("zararlı link reddini gösterir ve pencereyi KAPATMAZ", async () => {
    const user = userEvent.setup();
    installFetch(() =>
      hata(
        400,
        "note.source_url_invalid",
        "Kaynak linki http:// ya da https:// ile başlamalı.",
      ),
    );
    const onDone = vi.fn();

    render(
      <AddNoteDialog
        flat={AGAC}
        fixedTopicId="b"
        onClose={vi.fn()}
        onDone={onDone}
      />,
    );

    await user.type(screen.getByLabelText("Not adı"), "Zararlı");
    await user.type(
      screen.getByLabelText("Kaynak linki"),
      "javascript:alert(1)",
    );
    await user.click(screen.getByText("Kaydet"));

    expect(await screen.findByText(/https:\/\/ ile başlamalı/)).toBeTruthy();
    expect(screen.getByLabelText("Not adı").value).toBe("Zararlı");
    expect(onDone).not.toHaveBeenCalled();
  });
});

describe("Not listesi", () => {
  it("başlık yolunu ve statüyü yazar", () => {
    render(
      <NoteList
        flat={AGAC}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={[]}
        onOpen={vi.fn()}
        onAdd={vi.fn()}
      />,
    );

    expect(screen.getByText("Okunacaklar")).toBeTruthy();
    expect(screen.getByText("Yazılım / Mimari")).toBeTruthy();
  });

  it("boş listede not eklemeye yönlendirir", async () => {
    const user = userEvent.setup();
    const onAdd = vi.fn();

    render(
      <NoteList
        flat={AGAC}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={[]}
        onOpen={vi.fn()}
        onAdd={onAdd}
      />,
    );

    expect(screen.getByText("Bu statüde not yok.")).toBeTruthy();
    await user.click(screen.getByText("Bu Başlığa Not Ekle"));
    expect(onAdd).toHaveBeenCalled();
  });

  it("notları SUNUCUNUN verdiği sırayla çizer", () => {
    // İstemci yeniden sıralamıyor: iki sıralama kuralı olurdu ve biri
    // sessizce diğerini ezerdi.
    render(
      <NoteList
        flat={AGAC}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={[
          { id: "n2", title: "İkinci" },
          { id: "n1", title: "Birinci" },
        ]}
        onOpen={vi.fn()}
        onAdd={vi.fn()}
      />,
    );

    const satirlar = screen
      .getAllByRole("listitem")
      .map((li) => li.textContent);
    expect(satirlar[0]).toContain("İkinci");
    expect(satirlar[1]).toContain("Birinci");
  });

  it("nota tıklayınca açar", async () => {
    const user = userEvent.setup();
    const onOpen = vi.fn();

    render(
      <NoteList
        flat={AGAC}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={[{ id: "n1", title: "Aggregate nedir" }]}
        onOpen={onOpen}
        onAdd={vi.fn()}
      />,
    );

    await user.click(screen.getByText("Aggregate nedir"));
    expect(onOpen).toHaveBeenCalledWith("n1");
  });
});

describe("Not sayfası", () => {
  function ciz(not = NOT, onChanged = vi.fn()) {
    render(
      <NotePage
        noteId={not.id}
        flat={AGAC}
        statuses={STATULER}
        onChanged={onChanged}
      />,
    );
    return onChanged;
  }

  // menuyuAc, işlemler menüsünü açar. Beş işlem artık künyede yan yana
  // durmuyor; hepsi üç noktanın altında.
  async function menuyuAc(user) {
    await user.click(await screen.findByLabelText("İşlemler"));
  }

  it("adı, linki ve gövdeyi gösterir", async () => {
    installFetch(() => ok(NOT));
    ciz();

    expect(await screen.findByText("Aggregate nedir")).toBeTruthy();
    expect(screen.getByLabelText("Gövde").value).toBe("ilk gövde");
  });

  it("kaynak linki yeni sekmede ve noopener ile açılır", async () => {
    // noopener olmadan açılan sayfa window.opener üzerinden bizi başka
    // bir adrese yönlendirebilir.
    installFetch(() => ok(NOT));
    ciz();

    const link = await screen.findByText("https://example.com/a");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toContain("noopener");
    expect(link.getAttribute("rel")).toContain("noreferrer");
  });

  it("GÖVDE DOĞRUDAN YAZILABİLİR, düzenleme düğmesi yok", async () => {
    // Sayfanın kendisi yazı yüzeyi. "Metni düzenle" adımı kalktı:
    // kullanıcı tıklayıp yazıyor, Word'de olduğu gibi.
    installFetch(() => ok(NOT));
    ciz();

    expect(await screen.findByLabelText("Gövde")).toBeTruthy();
    expect(screen.queryByText("Metni Düzenle")).toBeNull();
    expect(screen.queryByText("Metni düzenle")).toBeNull();
    expect(screen.queryByText("Kaydet")).toBeNull();
  });

  it("boş gövdede yapıştırmaya çağıran bir yer tutucu var", async () => {
    // Eskiden kesikli çerçeveli bir kutu ve "Gövde henüz boş" yazısı
    // vardı; boş gövde bir hata değil, akışın normal adımı.
    installFetch(() => ok({ ...NOT, body: "" }));
    ciz();

    const alan = await screen.findByLabelText("Gövde");
    expect(alan.getAttribute("placeholder")).toMatch(/yapıştır/);
    expect(screen.queryByText(/Gövde henüz boş/)).toBeNull();
  });

  it("yazmak HEMEN istek göndermiyor", async () => {
    // Her tuşta kaydetmek yüz istek/dakika demek olurdu.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOT));
    ciz();

    const alan = await screen.findByLabelText("Gövde");
    await user.clear(alan);
    await user.type(alan, "abc");

    expect(calls.filter((c) => c.init?.method === "PATCH")).toHaveLength(0);
  });

  it("odak gövdeden çıkınca yazılan kaydedilir", async () => {
    // Listeden başka bir nota tıklamak önce odağı düşürüyor; son cümle
    // bu yolla kurtuluyor.
    const user = userEvent.setup();
    // Sahte sunucu OKUMA ile YAZMAYI ayırıyor. İkisi aynı gövdeyi
    // döndürseydi not zaten "taze gövde" ile açılırdı, kullanıcının
    // yazdığı metin mevcut gövdeyle aynı olurdu ve kayıt haklı olarak
    // atlanırdı — test de olmayan bir yolu sınamış olurdu.
    const { calls } = installFetch((path, init) =>
      init?.method === "PATCH" ? ok({ ...NOT, body: "taze gövde" }) : ok(NOT),
    );
    const onChanged = ciz();

    const alan = await screen.findByLabelText("Gövde");
    await user.clear(alan);
    await user.type(alan, "taze gövde");
    await user.tab();

    // Kayıt isteği odak düşünce başlıyor ama ağ çağrısı bir sonraki
    // mikro görevde gidiyor; gösterge beklenmezse istek henüz
    // kaydedilmemiş oluyor.
    await screen.findByText("Kaydedildi");

    const istek = calls.find((c) => c.init?.method === "PATCH");
    expect(istek.path).toContain("/notes/n1/body");
    expect(JSON.parse(istek.init.body)).toEqual({ body: "taze gövde" });
    expect(onChanged).toHaveBeenCalled();
  });

  it("aynı gövde iki kere gönderilmiyor", async () => {
    // Odak girip çıkınca metin değişmemişse istek atmanın anlamı yok.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOT));
    ciz();

    const alan = await screen.findByLabelText("Gövde");
    await user.click(alan);
    await user.tab();

    expect(calls.filter((c) => c.init?.method === "PATCH")).toHaveLength(0);
    // Gösterge de yanmıyor: kaydedilen bir şey yok.
    expect(screen.queryByText("Kaydedildi")).toBeNull();
  });

  it("karakter sayacı YOK, aşımda uyarı var", async () => {
    // Sayaç gövdenin altında bir çizgiyle duruyordu ve okuma yüzeyini
    // forma çeviriyordu. Sınır 06'da zengin metinle yeniden
    // tanımlanacak; şimdiki sayıyı göstermek yanıltıcı olurdu.
    //
    // Aşım uyarısı kalıyor: sessizce kaydedilmeyen yazı en kötüsü.
    installFetch(() => ok(NOT));
    ciz();

    await screen.findByLabelText("Gövde");
    expect(screen.queryByText(/karakter/)).toBeNull();
  });

  it("sınır aşılınca kaydedilmediği yazılı", async () => {
    installFetch(() => ok({ ...NOT, body: "a".repeat(MAX_BODY + 1) }));
    ciz();

    await screen.findByLabelText("Gövde");
    expect(screen.getByText(/Kaydedilmiyor/)).toBeTruthy();
  });

  it("statü işlemler menüsünden değişir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ ...NOT, status: "read" }));
    const onChanged = ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Okunanlar"));

    const istek = calls.find((c) => c.init?.method === "PATCH");
    expect(istek.path).toContain("/notes/n1/status");
    expect(JSON.parse(istek.init.body)).toEqual({ status: "read" });
    expect(onChanged).toHaveBeenCalled();
  });

  it("menüde içinde bulunulan statü işaretli", async () => {
    const user = userEvent.setup();
    installFetch(() => ok(NOT));
    ciz();

    await menuyuAc(user);

    const simdiki = screen.getByRole("menuitemradio", { checked: true });
    expect(simdiki.textContent).toContain("Okunacaklar");
  });

  it("menü Escape ile kapanır", async () => {
    const user = userEvent.setup();
    installFetch(() => ok(NOT));
    ciz();

    await menuyuAc(user);
    expect(screen.getByRole("menu")).toBeTruthy();

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("kaynak linki menüden düzenlenir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() =>
      ok({ ...NOT, sourceUrl: "https://example.com/b" }),
    );
    ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Linki Düzenle"));

    const alan = screen.getByLabelText("Kaynak linki");
    await user.clear(alan);
    await user.type(alan, "https://example.com/b");
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.path.includes("/source"));
    expect(istek.init.method).toBe("PATCH");
    expect(JSON.parse(istek.init.body)).toEqual({
      sourceUrl: "https://example.com/b",
    });
  });

  it("kaynak linki boşaltılabilir", async () => {
    // Not açılırken de link zorunlu değildi; sonradan zorunlu hâle
    // gelmesi tutarsız olurdu.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ ...NOT, sourceUrl: "" }));
    ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Linki Düzenle"));
    await user.clear(screen.getByLabelText("Kaynak linki"));
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.path.includes("/source"));
    expect(JSON.parse(istek.init.body)).toEqual({ sourceUrl: "" });
  });

  it("zararlı kaynak linki reddi gösterilir", async () => {
    const user = userEvent.setup();
    installFetch((path, init) =>
      init?.method === "PATCH"
        ? hata(
            400,
            "note.source_url_invalid",
            "Kaynak linki http:// ya da https:// ile başlamalı.",
          )
        : ok(NOT),
    );
    ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Linki Düzenle"));
    await user.clear(screen.getByLabelText("Kaynak linki"));
    await user.type(screen.getByLabelText("Kaynak linki"), "javascript:1");
    await user.click(screen.getByText("Kaydet"));

    expect(
      await screen.findByText(
        "Kaynak linki http:// ya da https:// ile başlamalı.",
      ),
    ).toBeTruthy();
  });

  it("yeniden adlandırma menüden açılır", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ ...NOT, title: "Yeni ad" }));
    ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Yeniden Adlandır"));

    const alan = screen.getByLabelText("Not adı");
    await user.clear(alan);
    await user.type(alan, "Yeni ad");
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.path.includes("/title"));
    expect(JSON.parse(istek.init.body)).toEqual({ title: "Yeni ad" });
  });

  it("taşıma hedefi AĞAÇTAN seçtirir ve kök sunmaz", async () => {
    const user = userEvent.setup();
    installFetch(() => ok(NOT));
    ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Taşı"));

    expect(screen.getByText(/statüsü değişmez/)).toBeTruthy();
    expect(screen.queryByText("En üst (kök başlık)")).toBeNull();
    expect(screen.getByText("Yazılım")).toBeTruthy();
  });

  it("silme ONAY ister ve vazgeçilince istek gitmez", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOT));
    ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Sil"));
    expect(screen.getByText(/geri alınamaz/)).toBeTruthy();

    await user.click(screen.getByText("Vazgeç"));

    expect(calls.filter((c) => c.init?.method === "DELETE")).toHaveLength(0);
  });

  it("onaylanınca silme isteği gider", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch((path, init) =>
      init?.method === "DELETE" ? { status: 204, body: null } : ok(NOT),
    );
    const onChanged = ciz();

    await menuyuAc(user);
    await user.click(screen.getByText("Sil"));

    // Menü seçimle kapanıyor, yani kalan "Sil" pencerenin düğmesi.
    const silmeler = screen.getAllByText("Sil");
    await user.click(silmeler[silmeler.length - 1]);

    const istek = calls.find((c) => c.init?.method === "DELETE");
    expect(istek.path).toContain("/notes/n1");
    expect(onChanged).toHaveBeenCalledWith(true);
  });

  it("okunamayan not hatayı gösterir", async () => {
    installFetch(() => hata(404, "note.not_found", "Not bulunamadı."));
    ciz();

    expect(await screen.findByText("Not bulunamadı.")).toBeTruthy();
  });
});

describe("Hiza", () => {
  // Liste ve not sayfası orta kolonda AYNI kutuyu paylaşıyor. Hizaları
  // ayrı düşerse nota her geçişte içerik yana zıplar.
  //
  // Hiza bir SARMALAYICIDAN gelmiyor: not sayfasının künye çizgisi yatay
  // boşluğun dışına taşıyor, tek sarmalayıcı onu kenarlardan kırpardı.
  // Tek kaynak `ui.js`'teki iki sabit — sınanan şey iki sayfanın da
  // onları kullandığı.
  //
  // jsdom yerleşim hesaplamıyor, piksel ölçmenin anlamı yok. Sınanan şey
  // sabitlerin aynılığı.
  function hiza(container) {
    const bant = container.querySelector('[class*="lg:px-"]');
    const icerik = container.querySelector('[class*="max-w-"]');
    return {
      bosluk:
        bant &&
        bant.className
          .split(" ")
          .filter((c) => c.startsWith("px-") || c.startsWith("lg:px-"))
          .join(" "),
      olcu:
        icerik &&
        icerik.className.split(" ").find((c) => c.startsWith("max-w-")),
    };
  }

  function listeyiCiz() {
    return render(
      <NoteList
        flat={AGAC}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={[NOT]}
        onOpen={vi.fn()}
        onAdd={vi.fn()}
      />,
    );
  }

  function sayfayiCiz() {
    return render(
      <NotePage
        noteId="n1"
        flat={AGAC}
        statuses={STATULER}
        onChanged={vi.fn()}
      />,
    );
  }

  it("liste paylaşılan sabitleri kullanıyor", () => {
    const { container } = listeyiCiz();
    const h = hiza(container);

    expect(h.bosluk).toBe(kolon);
    expect(h.olcu).toBe(olcu);
  });

  it("not sayfası paylaşılan sabitleri kullanıyor", async () => {
    installFetch(() => ok(NOT));
    const { container } = sayfayiCiz();

    await screen.findByText("Aggregate nedir");
    const h = hiza(container);

    expect(h.bosluk).toBe(kolon);
    expect(h.olcu).toBe(olcu);
  });

  it("iki sayfanın hizası BİRBİRİNİN AYNISI", async () => {
    installFetch(() => ok(NOT));

    const liste = hiza(listeyiCiz().container);
    const { container } = sayfayiCiz();
    await screen.findByText("Aggregate nedir");
    const sayfa = hiza(container);

    expect(sayfa.bosluk).toBe(liste.bosluk);
    expect(sayfa.olcu).toBe(liste.olcu);
  });

  it("künye çizgisi yatay boşluğun DIŞINDA", async () => {
    // Çizgi raylın kenarından sayfanın sonuna kadar uzuyor: makalenin
    // header'ı o. Boşluğun içinde olsaydı iki yandan kırpılırdı.
    installFetch(() => ok(NOT));
    const { container } = sayfayiCiz();

    await screen.findByText("Aggregate nedir");

    const cizgi = container.querySelector(".border-t");
    expect(cizgi).toBeTruthy();
    expect(cizgi.className).not.toMatch(/px-|lg:px-|max-w-/);
  });

  it("yazı kutusu kendi içinde kaymıyor", async () => {
    // Sabit yükseklikteyken içerik taşınca kutu kendi içinde kayıyor ve
    // sayfa duruyordu. `overflow-hidden` bunu imkânsız kılıyor; yükseklik
    // içeriğe göre ayarlanıyor.
    installFetch(() => ok(NOT));
    sayfayiCiz();

    const alan = await screen.findByLabelText("Gövde");
    expect(alan.className).toContain("overflow-hidden");
    expect(alan.className).toContain("resize-none");
  });
});

describe("Liste sayfasının düzeni", () => {
  const NOT2 = {
    id: "n2",
    topicId: "b",
    title: "CQRS ne değildir",
    sourceUrl: "",
    body: "",
    status: "to-read",
  };

  function ciz(notlar, selectedId) {
    return render(
      <NoteList
        flat={AGAC}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={notlar}
        selectedId={selectedId}
        onOpen={vi.fn()}
        onAdd={vi.fn()}
      />,
    );
  }

  it("dolu listede Notlar başlığı ve not ekleme bağlantısı bulunur", () => {
    // Not ekleme ÖNCEDEN yalnız liste boşken vardı; dolu listeye not
    // eklemek için başlıktaki düğmeye gitmek gerekiyordu.
    ciz([NOT, NOT2]);

    expect(screen.getByText("Notlar")).toBeTruthy();
    expect(screen.getByText("Bu Başlığa Not Ekle")).toBeTruthy();
  });

  it("boş listede boşluk açıklaması durur", () => {
    ciz([]);

    expect(screen.getByText("Bu statüde not yok.")).toBeTruthy();
    expect(screen.getByText("Bu Başlığa Not Ekle")).toBeTruthy();
  });

  it("satırlar numarasız işaretlenir", () => {
    ciz([NOT, NOT2]);

    const satirlar = screen.getAllByRole("listitem");
    expect(satirlar).toHaveLength(2);
    // Sıra sunucudan geliyor ve son dokunulana göre değişiyor; numara
    // olmayan bir sıralamayı varmış gibi gösterirdi.
    expect(screen.queryByText("1.")).toBeNull();
    expect(screen.queryByText("2.")).toBeNull();
    expect(satirlar[0].textContent).toContain("•");
  });

  it("satırda yalnız alan adı yazar, tam adres yazmaz", () => {
    ciz([NOT]);

    expect(screen.getByText("example.com")).toBeTruthy();
    expect(screen.queryByText("https://example.com/a")).toBeNull();
  });

  it("kaynağı olmayan notta kaynak satırı hiç çizilmez", () => {
    // Boş bir satır bırakmak satırları farklı yükseklikte gösterirdi.
    ciz([NOT2]);

    const satir = screen.getAllByRole("listitem")[0];
    const yazi = satir.textContent.replace(/\s/g, "");
    expect(yazi).toBe("•CQRSnedeğildir");
  });

  it("açık olan notun satırı diğerlerinden ayırt edilir", () => {
    ciz([NOT, NOT2], "n2");

    const dugmeler = screen
      .getAllByRole("listitem")
      .map((li) => li.querySelector("button"));

    expect(dugmeler[0].getAttribute("aria-current")).toBeNull();
    expect(dugmeler[1].getAttribute("aria-current")).toBe("true");
  });
});
