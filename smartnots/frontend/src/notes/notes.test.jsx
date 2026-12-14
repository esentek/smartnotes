// Not ekleme, liste ve not sayfası akışlarının testleri. Sunucu taklit
// ediliyor; sınanan şey istemcinin ne gönderdiği ve reddi nasıl
// gösterdiği.

import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { column, measure } from "../ui.js";
import { TREE as TREE_SETTINGS, TAG, writeWidth } from "../ui/sidebarWidth.js";
import { plainText } from "./document.js";
import { MAX_BODY } from "./limits.js";
import { installFetch, ok } from "../test/fetchMock.js";
import { AddNoteDialog } from "./AddNoteDialog.jsx";
import { NoteList } from "./NoteList.jsx";
import { TagRail } from "./TagRail.jsx";
import { NotePage } from "./NotePage.jsx";

const TREE = [
  { id: "a", parentId: "", name: "Yazılım" },
  { id: "b", parentId: "a", name: "Mimari" },
  { id: "d", parentId: "", name: "Spor" },
];

const STATUSES = [
  { value: "to-reread", label: "Tekrar Okunacaklar" },
  { value: "to-read", label: "Okunacaklar" },
  { value: "read", label: "Okunanlar" },
  { value: "wont-read", label: "Okunmayacaklar" },
];

// DOCUMENT, tek paragraflı bir gövde belgesi. Gövde 06-zengin-metin ile
// dize olmaktan çıkıp belgeye döndü.
function DOCUMENT(s) {
  return {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: s ? [{ type: "text", text: s }] : [],
      },
    ],
  };
}

const NOTE = {
  id: "n1",
  topicId: "b",
  title: "Aggregate nedir",
  sources: [{ id: "s1", url: "https://example.com/a" }],
  body: DOCUMENT("ilk gövde"),
  status: "to-read",
};

const err = (status, code, message) => ({ status, body: { code, message } });

beforeEach(() => {
  vi.restoreAllMocks();
});

describe("Not Ekle penceresi", () => {
  it("ad, kaynak linki ve konu başlığı sorar", () => {
    installFetch(() => ok({}));
    render(<AddNoteDialog flat={TREE} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.getByLabelText("Not adı")).toBeTruthy();
    expect(screen.getByLabelText("Kaynak linki")).toBeTruthy();
    expect(screen.getByText("Konu başlığı")).toBeTruthy();
  });

  it("GÖVDE SORMAZ", () => {
    // Not boş gövdeyle açılıyor; gövde not sayfasında doldurulur. Pencere
    // ne kadar az şey sorarsa kullanıcı o kadar çabuk not açıyor.
    installFetch(() => ok({}));
    render(<AddNoteDialog flat={TREE} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.queryByLabelText(/gövde/i)).toBeNull();
  });

  it("köke not eklenemez — seçicide kök seçeneği yok", () => {
    // Not bir başlığın altında yaşıyor.
    installFetch(() => ok({}));
    render(<AddNoteDialog flat={TREE} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.queryByText("En üst (kök başlık)")).toBeNull();
  });

  it("bağlam VARSA konu başlığı sorulmaz, hedef yol yazılır", () => {
    installFetch(() => ok({}));
    render(
      <AddNoteDialog
        flat={TREE}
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
        flat={TREE}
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
        flat={TREE}
        statuses={STATUSES}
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

    const req = calls.find((c) => c.init?.method === "POST");
    expect(req.path).toContain("/notes");
    // NOT AÇARKEN TEK KAYNAK veriliyor ve sunucu onu listenin ilk
    // öğesi yapıyor. Penceredeki tek alan bilerek duruyor: en sık
    // yapılan işi liste yönetimiyle ağırlaştırmamak için
    // (07 design → karar 18).
    expect(JSON.parse(req.init.body)).toEqual({
      topicId: "b",
      title: "Aggregate nedir",
      sourceUrl: "https://example.com/a",
      // STATÜ DE GİDİYOR ve varsayılanı Okunacaklar. Pencerede
      // seçili olan ne ise o gönderiliyor — kutuda bir şey yazıp
      // başkasını göndermek olmaz.
      status: "to-read",
    });
    expect(onDone).toHaveBeenCalledWith("n9");
  });

  it("statü seçici dört statüyü gösteriyor ve varsayılan Okunacaklar", () => {
    installFetch(() => ok({ id: "n9" }));

    render(
      <AddNoteDialog
        flat={TREE}
        statuses={STATUSES}
        fixedTopicId="b"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    const selector = screen.getByLabelText("Okuma statüsü");

    // Adlar SUNUCUDAN geliyor, istemcide sabit yazılmıyor.
    for (const s of STATUSES) {
      expect(selector.textContent).toContain(s.label);
    }

    // VARSAYILAN AÇIKÇA SEÇİLİ: boş dize bırakılsaydı tarayıcı ilk
    // seçeneği ("Tekrar Okunacaklar") gösterir, gönderilen ise
    // Okunacaklar olurdu.
    expect(selector.value).toBe("to-read");
  });

  it("seçilen statü sunucuya GİDİYOR", async () => {
    // Kullanıcıların bir kısmı notu "okunmayacak" olarak açıyor ve
    // her seferinde açıp statüsünü değiştirmek zorunda kalıyordu.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n9" }));

    render(
      <AddNoteDialog
        flat={TREE}
        statuses={STATUSES}
        fixedTopicId="b"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    await user.type(screen.getByLabelText("Not adı"), "Okumayacağım");
    await user.selectOptions(
      screen.getByLabelText("Okuma statüsü"),
      "wont-read",
    );
    await user.click(screen.getByText("Kaydet"));

    const req = calls.find((c) => c.init?.method === "POST");
    expect(JSON.parse(req.init.body).status).toBe("wont-read");
  });

  it("statü listesi gelmezse seçici ÇİZİLMİYOR", () => {
    // Ağaç henüz yüklenmemiş olabilir. Boş bir seçici çizmek
    // kullanıcıya seçemeyeceği bir kutu göstermek olurdu; sunucu da
    // statüsüz isteği varsayılana düşürüyor.
    installFetch(() => ok({ id: "n9" }));

    render(
      <AddNoteDialog
        flat={TREE}
        statuses={[]}
        fixedTopicId="b"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.queryByLabelText("Okuma statüsü")).toBeNull();
    expect(screen.getByLabelText("Not adı")).toBeTruthy();
  });

  it("zararlı link reddini gösterir ve pencereyi KAPATMAZ", async () => {
    const user = userEvent.setup();
    installFetch(() =>
      err(
        400,
        "note.source_url_invalid",
        "Kaynak linki http:// ya da https:// ile başlamalı.",
      ),
    );
    const onDone = vi.fn();

    render(
      <AddNoteDialog
        flat={TREE}
        statuses={STATUSES}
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
        flat={TREE}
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
        flat={TREE}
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
        flat={TREE}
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

    const rows = screen.getAllByRole("listitem").map((li) => li.textContent);
    expect(rows[0]).toContain("İkinci");
    expect(rows[1]).toContain("Birinci");
  });

  it("nota tıklayınca açar", async () => {
    const user = userEvent.setup();
    const onOpen = vi.fn();

    render(
      <NoteList
        flat={TREE}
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
  function renderAt(note = NOTE, onChanged = vi.fn()) {
    render(
      <NotePage
        noteId={note.id}
        flat={TREE}
        statuses={STATUSES}
        onChanged={onChanged}
      />,
    );
    return onChanged;
  }

  // openNoteMenu, işlemler menüsünü açar. Beş işlem artık künyede yan yana
  // durmuyor; hepsi üç noktanın altında.
  async function openNoteMenu(user) {
    await user.click(await screen.findByLabelText("İşlemler"));
  }

  it("adı, linki ve gövdeyi gösterir", async () => {
    installFetch(() => ok(NOTE));
    renderAt();

    expect(await screen.findByText("Aggregate nedir")).toBeTruthy();
    expect(screen.getByLabelText("Gövde").textContent).toContain("ilk gövde");
  });

  it("kaynak linki yeni sekmede ve noopener ile açılır", async () => {
    // noopener olmadan açılan sayfa window.opener üzerinden bizi başka
    // bir adrese yönlendirebilir.
    //
    // Bağlantı artık KÜNYEDE DEĞİL, gövdenin altındaki kaynaklar
    // bölümünde (07 design → karar 19).
    installFetch(() => ok(NOTE));
    renderAt();

    const link = await screen.findByText("https://example.com/a");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toContain("noopener");
    expect(link.getAttribute("rel")).toContain("noreferrer");
  });

  it("GÖVDE DOĞRUDAN YAZILABİLİR, düzenleme düğmesi yok", async () => {
    // Sayfanın kendisi yazı yüzeyi. "Metni düzenle" adımı kalktı:
    // kullanıcı tıklayıp yazıyor, Word'de olduğu gibi.
    installFetch(() => ok(NOTE));
    renderAt();

    expect(await screen.findByLabelText("Gövde")).toBeTruthy();
    expect(screen.queryByText("Metni Düzenle")).toBeNull();
    expect(screen.queryByText("Metni düzenle")).toBeNull();
    expect(screen.queryByText("Kaydet")).toBeNull();
  });

  it("boş gövdede yapıştırmaya çağıran bir yer tutucu var", async () => {
    // Eskiden kesikli çerçeveli bir kutu ve "Gövde henüz boş" yazısı
    // vardı; boş gövde bir hata değil, akışın normal adımı.
    installFetch(() => ok({ ...NOTE, body: DOCUMENT("") }));
    renderAt();

    const field = await screen.findByLabelText("Gövde");
    expect(
      field.querySelector("[data-placeholder]").dataset.placeholder,
    ).toMatch(/yapıştır/);
    expect(screen.queryByText(/Gövde henüz boş/)).toBeNull();
  });

  it("yazmak HEMEN istek göndermiyor", async () => {
    // Her tuşta kaydetmek yüz istek/dakika demek olurdu.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOTE));
    renderAt();

    const field = await screen.findByLabelText("Gövde");
    await user.clear(field);
    await user.type(field, "abc");

    expect(calls.filter((c) => c.init?.method === "PATCH")).toHaveLength(0);
  });

  it("odak gövdeden çıkınca değişiklik kaydedilir", async () => {
    // Listeden başka bir nota tıklamak önce odağı düşürüyor; son cümle
    // bu yolla kurtuluyor.
    const user = userEvent.setup();
    // Sahte sunucu OKUMA ile YAZMAYI ayırıyor. İkisi aynı gövdeyi
    // döndürseydi not zaten "taze gövde" ile açılırdı, kullanıcının
    // yazdığı metin mevcut gövdeyle aynı olurdu ve kayıt haklı olarak
    // atlanırdı — test de olmayan bir yolu sınamış olurdu.
    const { calls } = installFetch((path, init) =>
      init?.method === "PATCH" ? ok({ ...NOTE, body: DOCUMENT("") }) : ok(NOTE),
    );
    const onChanged = renderAt();

    // DEĞİŞİKLİK "boşaltma" ile yapılıyor, yazma ile değil.
    //
    // jsdom contenteditable düzenlemeyi UYGULAMIYOR: tuş olayları
    // gidiyor ama DOM değişmiyor, dolayısıyla ProseMirror'a metin
    // yazdırmak buradan mümkün değil. Boşaltma ise seçip silmeye
    // dayandığı için çalışıyor ve AYNI yolu sınıyor: belge değişti →
    // odak çıktı → kayıt gitti.
    //
    // Yazarak kaydetme tarayıcı doğrulamasında sınanıyor.
    const field = await screen.findByLabelText("Gövde");
    await user.clear(field);
    await user.tab();

    // Kayıt isteği odak düşünce başlıyor ama ağ çağrısı bir sonraki
    // mikro görevde gidiyor; gösterge beklenmezse istek henüz
    // kaydedilmemiş oluyor.
    await screen.findByText("Kaydedildi");

    const req = calls.find((c) => c.init?.method === "PATCH");
    expect(req.path).toContain("/notes/n1/body");
    // Gönderilen şey BELGE, dize değil: gövde 06-zengin-metin ile
    // biçim taşıyor ve biçim yapının içinde duruyor.
    const sent = JSON.parse(req.init.body).body;
    expect(sent.type).toBe("doc");
    expect(plainText(sent).trim()).toBe("");
    expect(onChanged).toHaveBeenCalled();
  });

  it("aynı gövde iki kere gönderilmiyor", async () => {
    // Odak girip çıkınca metin değişmemişse istek atmanın anlamı yok.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOTE));
    renderAt();

    const field = await screen.findByLabelText("Gövde");
    await user.click(field);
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
    installFetch(() => ok(NOTE));
    renderAt();

    await screen.findByLabelText("Gövde");
    expect(screen.queryByText(/karakter/)).toBeNull();
  });

  it("sınır aşılınca kaydedilmediği yazılı", async () => {
    installFetch(() =>
      ok({ ...NOTE, body: DOCUMENT("a".repeat(MAX_BODY + 1)) }),
    );
    renderAt();

    await screen.findByLabelText("Gövde");
    expect(screen.getByText(/Kaydedilmiyor/)).toBeTruthy();
  });

  it("statü işlemler menüsünden değişir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ ...NOTE, status: "read" }));
    const onChanged = renderAt();

    await openNoteMenu(user);
    await user.click(screen.getByText("Okunanlar"));

    const req = calls.find((c) => c.init?.method === "PATCH");
    expect(req.path).toContain("/notes/n1/status");
    expect(JSON.parse(req.init.body)).toEqual({ status: "read" });
    expect(onChanged).toHaveBeenCalled();
  });

  it("menüde içinde bulunulan statü işaretli", async () => {
    const user = userEvent.setup();
    installFetch(() => ok(NOTE));
    renderAt();

    await openNoteMenu(user);

    const current = screen.getByRole("menuitemradio", { checked: true });
    expect(current.textContent).toContain("Okunacaklar");
  });

  it("menü Escape ile kapanır", async () => {
    const user = userEvent.setup();
    installFetch(() => ok(NOTE));
    renderAt();

    await openNoteMenu(user);
    expect(screen.getByRole("menu")).toBeTruthy();

    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("kaynak GÖVDENİN ALTINDAKİ bölümden eklenir", async () => {
    // Künyedeki tek satırlık kaynak kalktı: bir not birden çok
    // kaynaktan besleniyor (07 design → karar 18).
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOTE));
    renderAt();

    await user.click(await screen.findByText("+ Kaynak ekle"));
    await user.type(
      screen.getByLabelText("Kaynak adresi"),
      "https://example.com/b",
    );
    await user.type(screen.getByLabelText("Kaynağın adı"), "İkinci makale");
    await user.click(screen.getByText("Ekle"));

    const req = calls.find((c) => c.path.endsWith("/sources"));
    expect(req.init.method).toBe("POST");
    expect(JSON.parse(req.init.body)).toEqual({
      url: "https://example.com/b",
      label: "İkinci makale",
    });
  });

  it("kaynak silinir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOTE));
    renderAt();

    await user.click(await screen.findByText("Kaldır"));

    const req = calls.find((c) => c.path.includes("/sources/"));
    expect(req.init.method).toBe("DELETE");
    expect(req.path).toContain("/sources/s1");
  });

  it("zararlı kaynak linki reddi gösterilir", async () => {
    const user = userEvent.setup();
    installFetch((path, init) =>
      init?.method === "POST" && path.endsWith("/sources")
        ? err(
            400,
            "note.source_url_invalid",
            "Kaynak linki http:// ya da https:// ile başlamalı.",
          )
        : ok(NOTE),
    );
    renderAt();

    await user.click(await screen.findByText("+ Kaynak ekle"));
    await user.type(screen.getByLabelText("Kaynak adresi"), "javascript:1");
    await user.click(screen.getByText("Ekle"));

    expect(
      await screen.findByText(/http:\/\/ ya da https:\/\/ ile başlamalı/),
    ).toBeTruthy();
  });

  it("yeniden adlandırma menüden açılır", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ ...NOTE, title: "Yeni ad" }));
    renderAt();

    await openNoteMenu(user);
    await user.click(screen.getByText("Yeniden Adlandır"));

    const field = screen.getByLabelText("Not adı");
    await user.clear(field);
    await user.type(field, "Yeni ad");
    await user.click(screen.getByText("Kaydet"));

    const req = calls.find((c) => c.path.includes("/title"));
    expect(JSON.parse(req.init.body)).toEqual({ title: "Yeni ad" });
  });

  it("taşıma hedefi AĞAÇTAN seçtirir ve kök sunmaz", async () => {
    const user = userEvent.setup();
    installFetch(() => ok(NOTE));
    renderAt();

    await openNoteMenu(user);
    await user.click(screen.getByText("Taşı"));

    expect(screen.getByText(/statüsü değişmez/)).toBeTruthy();
    expect(screen.queryByText("En üst (kök başlık)")).toBeNull();
    expect(screen.getByText("Yazılım")).toBeTruthy();
  });

  it("silme ONAY ister ve vazgeçilince istek gitmez", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok(NOTE));
    renderAt();

    await openNoteMenu(user);
    await user.click(screen.getByText("Sil"));
    expect(screen.getByText(/geri alınamaz/)).toBeTruthy();

    await user.click(screen.getByText("Vazgeç"));

    expect(calls.filter((c) => c.init?.method === "DELETE")).toHaveLength(0);
  });

  it("onaylanınca silme isteği gider", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch((path, init) =>
      init?.method === "DELETE" ? { status: 204, body: null } : ok(NOTE),
    );
    const onChanged = renderAt();

    await openNoteMenu(user);
    await user.click(screen.getByText("Sil"));

    // Menü seçimle kapanıyor, yani kalan "Sil" pencerenin düğmesi.
    const deletions = screen.getAllByText("Sil");
    await user.click(deletions[deletions.length - 1]);

    const req = calls.find((c) => c.init?.method === "DELETE");
    expect(req.path).toContain("/notes/n1");
    expect(onChanged).toHaveBeenCalledWith(true);
  });

  // 404 İLE DİĞER HATALAR AYRI DAVRANIYOR ve bu ayrım bilinçli.
  //
  // 404, "böyle bir not yok" ile "bu not senin değil"in ikisini birden
  // karşılıyor — sunucu ayrımı yapmıyor (ADR-0012). İstemci bunu ekrana
  // yazarsa ayrım ekranda geri doğuyor: uydurma kimlikte boş ekran,
  // başkasının kimliğinde "Not bulunamadı." gören kullanıcı o notun var
  // olduğunu öğrenir. O yüzden 404 hiçbir şey söylemiyor.
  //
  // Sunucu çökmesi ya da ağ kopması ise söylenmek ZORUNDA, yoksa
  // kullanıcı notu boş sanıp üstüne yazar.
  it("var olmayan not boş ekrana düşüyor, hata yazmıyor", async () => {
    installFetch(() => err(404, "note.not_found", "Not bulunamadı."));
    renderAt();

    expect(await screen.findByText(/Soldan bir statü seç/)).toBeTruthy();
    expect(screen.queryByText("Not bulunamadı.")).toBeNull();
  });

  it("sunucu hatası GÖSTERİLİYOR", async () => {
    installFetch(() => err(500, "internal", "Sunucu hatası."));
    renderAt();

    expect(await screen.findByText("Sunucu hatası.")).toBeTruthy();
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
  function align(container) {
    const band = container.querySelector('[class*="lg:px-"]');

    // Araç çubuğu dışarıda bırakılıyor: seçicileri de `max-w-` taşıyor
    // ve ilk eşleşen o oluyordu. Aranan şey İÇERİĞİN okuma ölçüsü.
    const content = [...container.querySelectorAll('[class*="max-w-"]')].find(
      (el) => !el.closest('[data-field="arac-cubugu"]'),
    );
    return {
      gap:
        band &&
        band.className
          .split(" ")
          .filter((c) => c.startsWith("px-") || c.startsWith("lg:px-"))
          .join(" "),
      measure: content
        ? content.className.split(" ").find((c) => c.startsWith("max-w-"))
        : null,
    };
  }

  function renderList() {
    return render(
      <NoteList
        flat={TREE}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={[NOTE]}
        onOpen={vi.fn()}
        onAdd={vi.fn()}
      />,
    );
  }

  function renderPage() {
    return render(
      <NotePage
        noteId="n1"
        flat={TREE}
        statuses={STATUSES}
        onChanged={vi.fn()}
      />,
    );
  }

  it("liste paylaşılan sabitleri kullanıyor", () => {
    const { container } = renderList();
    const h = align(container);

    expect(h.gap).toBe(column);
    expect(h.measure).toBe(measure);
  });

  it("not sayfası aynı boşluk sabitini kullanıyor", async () => {
    installFetch(() => ok(NOTE));
    const { container } = renderPage();

    await screen.findByText("Aggregate nedir");
    const h = align(container);

    expect(h.gap).toBe(column);
  });

  it("iki sayfanın yatay BOŞLUĞU birbirinin aynısı", async () => {
    // Kaymayı engelleyen şey bu: ikisi de aynı yerden başlıyor.
    // Okuma ölçüsü artık paylaşılmıyor — aşağıdaki test onu sınıyor.
    installFetch(() => ok(NOTE));

    const list = align(renderList().container);
    const { container } = renderPage();
    await screen.findByText("Aggregate nedir");
    const page = align(container);

    expect(page.gap).toBe(list.gap);
  });

  it("okuma ölçüsü LİSTEDE kalıyor, not sayfasında kalkıyor", async () => {
    // Gövde iki rayın arasındaki alanın tamamını kaplıyor. Liste ise
    // kısa satırlardan oluşuyor; tam genişlikte germek onları okunmaz
    // yapardı.
    installFetch(() => ok(NOTE));

    expect(align(renderList().container).measure).toBe(measure);

    const { container } = renderPage();
    await screen.findByText("Aggregate nedir");
    expect(align(container).measure).toBeNull();
  });

  it("künye çizgisi yatay boşluğun DIŞINDA", async () => {
    // Çizgi raylın kenarından sayfanın sonuna kadar uzuyor: makalenin
    // header'ı o. Boşluğun içinde olsaydı iki yandan kırpılırdı.
    installFetch(() => ok(NOTE));
    const { container } = renderPage();

    await screen.findByText("Aggregate nedir");

    const line = container.querySelector(".border-t");
    expect(line).toBeTruthy();
    expect(line.className).not.toMatch(/px-|lg:px-|max-w-/);
  });

  it("gövde alanı kendi içinde kaymıyor", async () => {
    // Sabit yükseklikli bir kutu içerik taşınca kendi içinde kayıyor ve
    // sayfa duruyor; metin bir pencerenin içinde akıyor. Editör
    // içeriğiyle birlikte büyüyor, SAYFA kayıyor.
    //
    // Sınanan şey yükseklik değil (jsdom yerleşim hesaplamıyor), kutuyu
    // kaydırabilecek sınıfların YOKLUĞU ve alt sınırın varlığı.
    installFetch(() => ok(NOTE));
    renderPage();

    const field = await screen.findByLabelText("Gövde");
    expect(field.className).not.toMatch(/overflow-(auto|scroll|y-auto)/);
    expect(field.className).toMatch(/min-h-/);
    // Sınıf başına bakılıyor: `\b` kullanılsaydı `min-h-[60vh]`
    // içindeki `h-[` de eşleşir ve test kendi kendini kırardı.
    expect(field.className).not.toMatch(/(^|\s)(h-\[|max-h-)/);
  });
});

describe("Liste sayfasının düzeni", () => {
  const NOTE2 = {
    id: "n2",
    topicId: "b",
    title: "CQRS ne değildir",
    sources: [],
    body: "",
    status: "to-read",
  };

  function renderAt(notes, selectedId) {
    return render(
      <NoteList
        flat={TREE}
        topicId="b"
        statusLabel="Okunacaklar"
        notes={notes}
        selectedId={selectedId}
        onOpen={vi.fn()}
        onAdd={vi.fn()}
      />,
    );
  }

  it("dolu listede Notlar başlığı ve not ekleme bağlantısı bulunur", () => {
    // Not ekleme ÖNCEDEN yalnız liste boşken vardı; dolu listeye not
    // eklemek için başlıktaki düğmeye gitmek gerekiyordu.
    renderAt([NOTE, NOTE2]);

    expect(screen.getByText("Notlar")).toBeTruthy();
    expect(screen.getByText("Bu Başlığa Not Ekle")).toBeTruthy();
  });

  it("boş listede boşluk açıklaması durur", () => {
    renderAt([]);

    expect(screen.getByText("Bu statüde not yok.")).toBeTruthy();
    expect(screen.getByText("Bu Başlığa Not Ekle")).toBeTruthy();
  });

  it("satırlar numarasız işaretlenir", () => {
    renderAt([NOTE, NOTE2]);

    const rows = screen.getAllByRole("listitem");
    expect(rows).toHaveLength(2);
    // Sıra sunucudan geliyor ve son dokunulana göre değişiyor; numara
    // olmayan bir sıralamayı varmış gibi gösterirdi.
    expect(screen.queryByText("1.")).toBeNull();
    expect(screen.queryByText("2.")).toBeNull();
    expect(rows[0].textContent).toContain("•");
  });

  it("satırda yalnız alan adı yazar, tam adres yazmaz", () => {
    renderAt([NOTE]);

    expect(screen.getByText("example.com")).toBeTruthy();
    expect(screen.queryByText("https://example.com/a")).toBeNull();
  });

  it("kaynağı olmayan notta kaynak satırı hiç çizilmez", () => {
    // Boş bir satır bırakmak satırları farklı yükseklikte gösterirdi.
    renderAt([NOTE2]);

    // ÖLÇÜM `listitem`'IN TAMAMI DEĞİL, NOT KARTI. Satır artık iki kutu
    // taşıyor: not kartı ve bölüm kutusu (ADR-0036). `listitem`'ın
    // metnini saymak bölüm kutusunun yazısını da sayardı ve bu testin
    // sorduğu şey o değil — sorduğu şey KAYNAK satırının çizilmediği.
    const card = screen.getByRole("button", { name: /CQRS ne değildir/ });
    const text2 = card.textContent.replace(/\s/g, "");
    expect(text2).toBe("•CQRSnedeğildir");
  });

  it("açık olan notun satırı diğerlerinden ayırt edilir", () => {
    renderAt([NOTE, NOTE2], "n2");

    // KART ADIYLA SEÇİLİYOR, satırın ilk düğmesiyle değil.
    //
    // Satır artık iki kutu taşıyor ve ilk düğme bölüm kutusunun
    // ("Bölüm ekle"). `querySelector("button")` onu buluyordu, yani
    // test yanlış elemana bakıyordu.
    const first = screen.getByRole("button", { name: /Aggregate nedir/ });
    const open = screen.getByRole("button", { name: /CQRS ne değildir/ });

    expect(first.getAttribute("aria-current")).toBeNull();
    expect(open.getAttribute("aria-current")).toBe("true");
  });
});

describe("Künye düzeni", () => {
  function renderAt() {
    return render(
      <NotePage
        noteId="n1"
        flat={TREE}
        statuses={STATUSES}
        onChanged={vi.fn()}
      />,
    );
  }

  it("işlemler menüsü adın SOLUNDA, aynı satırda", async () => {
    // Altında dururken künyeye üçüncü bir satır yüksekliği ekliyordu.
    // "Solunda" DOM sırasıyla sınanıyor: satır bir flex satırı, yani
    // sıra soldan sağa.
    installFetch(() => ok(NOTE));
    renderAt();

    const title = await screen.findByText("Aggregate nedir");
    const button = screen.getByLabelText("İşlemler");
    const row = title.parentElement;

    expect(row.contains(button)).toBe(true);
    expect(row.children[0].contains(button)).toBe(true);
    expect(row.children[1]).toBe(title);

    // DOM sırası tek başına YETMİYOR: flex `order` sınıfı görsel sırayı
    // ters çevirebiliyor ve jsdom yerleşim hesaplamadığı için bunu
    // göremiyor. Bu yüzden sıra sınıflarının YOKLUĞU da sınanıyor —
    // yoksa DOM sırası görsel sıranın garantisi olmuyor.
    for (const el of [row, ...row.children]) {
      expect(el.className).not.toMatch(/(^|\s)(lg:)?order-/);
    }
  });

  it("künye iki bölmeli: solda künye, sağda biçim araçları", async () => {
    // Araçlar grup 7'de geliyor; bölme şimdilik boş. Sahte bir "yakında"
    // yazısı yazılmıyor.
    installFetch(() => ok(NOTE));
    const { container } = renderAt();

    await screen.findByText("Aggregate nedir");

    const split = container.querySelector('[data-field="bicim-araclari"]');
    expect(split).toBeTruthy();

    // Bölmenin içinde ARAÇ ÇUBUĞU duruyor. 06'nın başında boştu;
    // editör gelince orayı doldurdu.
    expect(split.querySelector('[data-field="arac-cubugu"]')).toBeTruthy();

    // ÇİZGİ ORTADA: iki bölme de `flex-1`, aralarındaki ayırıcı kendi
    // elemanı. Ayırıcı araç bölmesinin kenarlığı olsaydı yeri bölmenin
    // genişliğine bağlı kalırdı.
    const row = split.parentElement;
    const [left, divider, right] = row.children;

    expect(left.className).toContain("flex-1");
    expect(right).toBe(split);
    expect(right.className).toContain("flex-1");
    expect(divider.className).toContain("w-px");

    // BOYDAN uzuyor: sabit yüksekliği yok ve satır `items-stretch`.
    expect(divider.className).not.toMatch(/min-h-|h-\[/);
    expect(row.className).toContain("items-stretch");
  });

  it("uzun başlık alta taşıyor, çizgiyi geçmiyor", () => {
    // Başlık uzayınca künye yükseliyor ve çizgi onunla uzuyor. Sol
    // bölme `flex-1` ile yarıda sınırlı olduğu için başlık çizgiyi
    // geçemiyor; `truncate` ile kesilmiyor, alta sarıyor.
    installFetch(() =>
      ok({ ...NOTE, title: "Çok uzun bir not başlığı ".repeat(6) }),
    );
    const { container } = renderAt();

    return screen.findByText(/Çok uzun bir not başlığı/).then((title) => {
      expect(title.className).not.toContain("truncate");

      const split = container.querySelector('[data-field="bicim-araclari"]');
      const left = split.parentElement.children[0];
      expect(left.contains(title)).toBe(true);
      expect(left.className).toContain("min-w-0");
    });
  });

  it("künyede kaynak satırı YOK", async () => {
    // Kaynaklar gövdenin altına taşındı. İki ayrı yerde kaynak
    // göstermek, kullanıcının hangisine bakacağını bilememesi
    // demekti (07 design → karar 19).
    installFetch(() => ok(NOTE));
    renderAt();

    expect(
      await screen.findByRole("heading", { name: "Aggregate nedir" }),
    ).toBeTruthy();
    expect(screen.queryByText(/^Kaynak:/)).toBeNull();

    // Ama kaynaklar bölümü duruyor.
    expect(screen.getByText("Kaynaklar")).toBeTruthy();
  });
});

describe("Etiket rayı", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("başlığıyla görünür", () => {
    render(<TagRail annotations={[]} onTag={vi.fn()} />);

    // Başlık rolüyle aranıyor: açıklama metninde de "Etiketler" geçiyor
    // ve düz metin araması ikisini ayırt etmiyor.
    //
    // Erişilebilir ad "#" işaretini İÇERMİYOR: o `aria-hidden`, yani
    // ekran okuyucu "diyez Etiketler" demiyor.
    expect(screen.getByRole("heading", { name: "Etiketler" })).toBeTruthy();
  });

  it("boş olmak HATA gibi gösterilmiyor", () => {
    // Etiketi olmayan bir defter de geçerli bir defter. Kırmızı uyarı
    // ya da "hata" dili kullanılmıyor.
    installFetch(() => ok({ tags: [] }));
    const { container } = render(<TagRail annotations={[]} onTag={vi.fn()} />);

    expect(screen.getByText(/Bu notta etiket yok/)).toBeTruthy();
    expect(container.querySelector(".text-red-700")).toBeNull();
  });

  it("iki görünüm var ve TÜM ETİKETLER defterin tamamını gösteriyor", async () => {
    // Etiket evrensel: konu başlığı ağacından bağımsız
    // (08 design → karar 3, 7).
    const user = userEvent.setup();
    installFetch(() =>
      ok({
        tags: [
          { tag: "aggregate", count: 3 },
          { tag: "baska-notta", count: 1 },
        ],
      }),
    );

    render(
      <TagRail
        annotations={[{ id: "a1", tags: ["aggregate"] }]}
        onTag={vi.fn()}
      />,
    );

    // Varsayılan görünüm: yalnız bu nottakiler.
    expect(await screen.findByText("#aggregate")).toBeTruthy();
    expect(screen.queryByText("#baska-notta")).toBeNull();

    await user.click(screen.getByText("Tüm etiketler"));

    expect(await screen.findByText("#baska-notta")).toBeTruthy();
  });

  it("sayı DEFTERİN TAMAMINDAN geliyor, nottaki sayıdan değil", async () => {
    // Kullanıcının merak ettiği şey "bu etikete tıklarsam kaç şey
    // göreceğim".
    installFetch(() => ok({ tags: [{ tag: "aggregate", count: 7 }] }));

    render(
      <TagRail
        annotations={[{ id: "a1", tags: ["aggregate"] }]}
        onTag={vi.fn()}
      />,
    );

    expect(await screen.findByText("7")).toBeTruthy();
  });

  it("etikete tıklamak yukarı bildiriliyor", async () => {
    const user = userEvent.setup();
    const onTag = vi.fn();
    installFetch(() => ok({ tags: [{ tag: "aggregate", count: 1 }] }));

    render(
      <TagRail
        annotations={[{ id: "a1", tags: ["aggregate"] }]}
        onTag={onTag}
      />,
    );

    await user.click(await screen.findByText("#aggregate"));

    expect(onTag).toHaveBeenCalledWith("aggregate");
  });

  it("genişliği KENDİ anahtarında saklanıyor", () => {
    // Ağaçla aynı anahtarı paylaşsaydı birini sürüklemek diğerini de
    // değiştirirdi.
    render(<TagRail annotations={[]} onTag={vi.fn()} />);

    const handle = screen.getByLabelText("Etiket rayı genişliği");
    fireEvent.mouseDown(handle, { clientX: 500 });
    fireEvent.mouseMove(window, { clientX: 480 });
    fireEvent.mouseUp(window);

    expect(window.localStorage.getItem(TAG.key)).toBe("240");
    expect(window.localStorage.getItem(TREE_SETTINGS.key)).toBeNull();
  });

  it("saklanan genişlikle açılıyor", () => {
    writeWidth(TAG, 300);
    const { container } = render(<TagRail annotations={[]} onTag={vi.fn()} />);

    const rail = container.querySelector("aside");
    expect(rail.style.width).toBe("300px");
  });

  it("not sayfasının GÖVDE bandında, künyede değil", () => {
    // Künyenin sağı biçim araçlarına ayrıldı; ray oradan geçseydi ikisi
    // üst üste binerdi.
    installFetch(() => ok(NOTE));
    const { container } = render(
      <NotePage
        noteId="n1"
        flat={TREE}
        statuses={STATUSES}
        onChanged={vi.fn()}
      />,
    );

    return screen.findByText("Aggregate nedir").then(() => {
      const meta = container.querySelector('[data-field="bicim-araclari"]');
      const rail = container.querySelector("aside");

      expect(rail).toBeTruthy();
      expect(meta.contains(rail)).toBe(false);

      // Çizgi künyeyle gövde bandının arasında; ray çizgiden SONRA
      // geliyor.
      const line = container.querySelector(".border-t");
      expect(line.compareDocumentPosition(rail)).toBe(
        Node.DOCUMENT_POSITION_FOLLOWING,
      );
    });
  });
});

describe("Etiket rayı katlanması", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("ızgaraya basınca ray kapanıyor", async () => {
    const user = userEvent.setup();
    render(<TagRail annotations={[]} onTag={vi.fn()} />);

    await user.click(screen.getByLabelText("Etiketleri gizle"));

    expect(screen.queryByRole("heading", { name: "Etiketler" })).toBeNull();
  });

  it("kapalıyken ızgara DURUYOR", async () => {
    // Tamamen kaybolsaydı rayı geri açmanın yolu başka bir yere
    // taşınırdı — aynı işin iki ayrı yeri olurdu.
    const user = userEvent.setup();
    render(<TagRail annotations={[]} onTag={vi.fn()} />);

    await user.click(screen.getByLabelText("Etiketleri gizle"));

    expect(screen.getByLabelText("Etiketleri göster")).toBeTruthy();
  });

  it("tekrar açılıyor", async () => {
    const user = userEvent.setup();
    render(<TagRail annotations={[]} onTag={vi.fn()} />);

    await user.click(screen.getByLabelText("Etiketleri gizle"));
    await user.click(screen.getByLabelText("Etiketleri göster"));

    expect(screen.getByRole("heading", { name: "Etiketler" })).toBeTruthy();
  });

  it("kapalılık hatırlanıyor", async () => {
    const user = userEvent.setup();
    const { unmount } = render(<TagRail annotations={[]} onTag={vi.fn()} />);

    await user.click(screen.getByLabelText("Etiketleri gizle"));
    unmount();
    render(<TagRail annotations={[]} onTag={vi.fn()} />);

    expect(screen.getByLabelText("Etiketleri göster")).toBeTruthy();
  });

  it("kapalıyken genişlik tutamağı yok", async () => {
    // Kapalı bir rayı sürüklemenin anlamı yok.
    const user = userEvent.setup();
    render(<TagRail annotations={[]} onTag={vi.fn()} />);

    await user.click(screen.getByLabelText("Etiketleri gizle"));

    expect(screen.queryByLabelText("Etiket rayı genişliği")).toBeNull();
  });

  it("rayın kendi ZEMİNİ yok", () => {
    // Önce `rail` zeminliydi ve not yüzeyinin beyazını bölüyordu; rayı
    // ayıran şey zemin değil sol kenarındaki çizgi.
    const { container } = render(<TagRail annotations={[]} onTag={vi.fn()} />);

    const rail = container.querySelector("aside");
    expect(rail.className).not.toMatch(/bg-rail|bg-card|bg-mist/);
    expect(rail.className).toContain("border-l");
  });
});

// Silme onayı, notun NE TAŞIDIĞINI sayıyor.
//
// Çöp kutusu yok (ADR-0010): kullanıcı neyi kaybettiğini ancak
// sildikten sonra öğrenirse öğrenmenin ikinci bir şansı yok.
describe("not silme onayı", () => {
  const FULL = {
    ...NOTE,
    annotations: [
      { id: "a1", selectedText: "bir", turns: [{ id: "t1" }], tags: ["ddd"] },
      { id: "a2", selectedText: "iki", turns: [], tags: ["aggregate", "ddd"] },
    ],
  };

  async function openConfirm(note) {
    const user = userEvent.setup();
    installFetch(() => ok(note));
    render(
      <NotePage
        noteId={note.id}
        flat={TREE}
        statuses={STATUSES}
        onChanged={vi.fn()}
      />,
    );

    await user.click(await screen.findByLabelText("İşlemler"));
    await user.click(screen.getByText("Sil"));
    return user;
  }

  it("açıklamayı, yazıyı ve kaynağı SAYIYOR", async () => {
    await openConfirm(FULL);

    expect(screen.getByText("Bu notta ne var")).toBeTruthy();
    expect(screen.getByText("2 açıklama")).toBeTruthy();
    expect(screen.getByText(/içinde 1 yazı/)).toBeTruthy();
    expect(screen.getByText("1 kaynak bağlantısı")).toBeTruthy();
  });

  it("etiketleri ADLARIYLA yazıyor", async () => {
    // "2 etiket" bir şey anlatmıyor; `#aggregate` görünce kullanıcı
    // o notun defterdeki yerini hatırlıyor.
    await openConfirm(FULL);

    expect(screen.getByText("#aggregate")).toBeTruthy();
    expect(screen.getByText("#ddd")).toBeTruthy();

    // `ddd` iki açıklamada birden takılı ama BİR kere sayılıyor.
    expect(screen.getByText("2 etiket")).toBeTruthy();
  });

  it("etiketlerin BAŞKA NOTLARDA kalacağını söylüyor", async () => {
    await openConfirm(FULL);

    expect(screen.getByText(/başka notlardaki/)).toBeTruthy();
  });

  it("BOŞ notta döküm çıkmıyor", async () => {
    // Her silmede aynı kutuyu gören kullanıcı okumayı bırakıyor;
    // kaybedilecek şey yokken uyarı, gerçek uyarıyı da
    // değersizleştirir.
    await openConfirm({ ...NOTE, sources: [], annotations: [] });

    expect(screen.queryByText("Bu notta ne var")).toBeNull();
    expect(screen.getByText(/geri alınamaz/)).toBeTruthy();
  });
});
