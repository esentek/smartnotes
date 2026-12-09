// ROL:     DRIVING ADAPTER
//          Not ekleme, liste ve not sayfası akışlarının testleri. Sunucu
//          taklit ediliyor; sınanan şey istemcinin ne gönderdiği ve reddi
//          nasıl gösterdiği.
// KALIP:   -

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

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
    render(
      <AddNoteDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />,
    );

    expect(screen.getByLabelText("Not adı")).toBeTruthy();
    expect(screen.getByLabelText("Kaynak linki")).toBeTruthy();
    expect(screen.getByText("Konu başlığı")).toBeTruthy();
  });

  it("GÖVDE SORMAZ", () => {
    // Not boş gövdeyle açılıyor; gövde not sayfasında doldurulur. Pencere
    // ne kadar az şey sorarsa kullanıcı o kadar çabuk not açıyor.
    installFetch(() => ok({}));
    render(
      <AddNoteDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />,
    );

    expect(screen.queryByLabelText(/gövde/i)).toBeNull();
  });

  it("köke not eklenemez — seçicide kök seçeneği yok", () => {
    // Not bir başlığın altında yaşıyor.
    installFetch(() => ok({}));
    render(
      <AddNoteDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />,
    );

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
    await user.click(screen.getByText("Bu başlığa not ekle"));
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

    const satirlar = screen.getAllByRole("listitem").map((li) => li.textContent);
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

  it("adı, linki ve gövdeyi gösterir", async () => {
    installFetch(() => ok(NOT));
    ciz();

    expect(await screen.findByText("Aggregate nedir")).toBeTruthy();
    expect(screen.getByText("ilk gövde")).toBeTruthy();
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

  it("gövde düzenlenip kaydedilir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ ...NOT, body: "yeni gövde" }));
    const onChanged = ciz();

    await user.click(await screen.findByText("Metni düzenle"));

    const alan = screen.getByLabelText("Gövde");
    await user.clear(alan);
    await user.type(alan, "yeni gövde");
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.init?.method === "PATCH");
    expect(istek.path).toContain("/notes/n1/body");
    expect(JSON.parse(istek.init.body)).toEqual({ body: "yeni gövde" });
    expect(onChanged).toHaveBeenCalled();
  });

  it("gövde alanında karakter sayacı var", async () => {
    // Kullanıcı sınıra çarpmadan önce nerede olduğunu görüyor.
    const user = userEvent.setup();
    installFetch(() => ok(NOT));
    ciz();

    await user.click(await screen.findByText("Metni düzenle"));

    expect(screen.getByText(/karakter/)).toBeTruthy();
  });

  it("statü sayfadan değişir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ ...NOT, status: "read" }));
    const onChanged = ciz();

    await screen.findByText("Aggregate nedir");
    await user.selectOptions(screen.getByLabelText("Okuma statüsü"), "read");

    const istek = calls.find((c) => c.init?.method === "PATCH");
    expect(istek.path).toContain("/notes/n1/status");
    expect(JSON.parse(istek.init.body)).toEqual({ status: "read" });
    expect(onChanged).toHaveBeenCalled();
  });

  it("taşıma hedefi AĞAÇTAN seçtirir ve kök sunmaz", async () => {
    const user = userEvent.setup();
    installFetch(() => ok(NOT));
    ciz();

    await user.click(await screen.findByText("Taşı"));

    expect(screen.getByText(/statüsü değişmez/)).toBeTruthy();
    expect(screen.queryByText("En üst (kök başlık)")).toBeNull();
    expect(screen.getByText("Yazılım")).toBeTruthy();
  });

  it("silme ONAY ister ve vazgeçilince istek gitmez", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOT));
    ciz();

    await user.click(await screen.findByText("Sil"));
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

    await user.click(await screen.findByText("Sil"));
    await user.click(screen.getAllByText("Sil")[1]);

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
