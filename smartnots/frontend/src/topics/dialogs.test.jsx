// ROL:     DRIVING ADAPTER
//          Konu başlığı ekleme, adlandırma, taşıma ve silme akışlarının
//          testleri. Sunucu taklit ediliyor; sınanan şey istemcinin
//          sunucuya ne gönderdiği ve reddi nasıl gösterdiği.
// KALIP:   -

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { AddTopicDialog } from "./AddTopicDialog.jsx";
import { TopicsPanel } from "./TopicsPanel.jsx";
import { MoveTopicDialog } from "./MoveTopicDialog.jsx";
import { RenameTopicDialog } from "./RenameTopicDialog.jsx";

const AGAC = [
  { id: "a", parentId: "", name: "Yazılım" },
  { id: "b", parentId: "a", name: "Mimari" },
  { id: "c", parentId: "b", name: "DDD" },
  { id: "d", parentId: "", name: "Spor" },
];

const STATULER = [{ value: "to-read", label: "Okunacaklar" }];

// hata, sunucunun reddini üretir.
const hata = (status, code, message) => ({
  status,
  body: { code, message },
});

beforeEach(() => {
  vi.restoreAllMocks();
});

describe("Konu Başlığı Ekle penceresi", () => {
  it("yalnız ad ve üst başlık sorar — NOT ALANI YOK", () => {
    // İlk sürümde konu başlığı ve not aynı pencerede sorulduğu için kullanıcı
    // hangisini oluşturduğunu karıştırıyordu; iki iş ayrıldı.
    installFetch(() => ok({}));
    render(
      <AddTopicDialog
        flat={AGAC}
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.getByLabelText("Başlık adı")).toBeTruthy();
    expect(screen.getByText("Üst başlık")).toBeTruthy();
    expect(screen.getByText("En üst (kök başlık)")).toBeTruthy();

    // Not alanının HİÇ olmadığının kanıtı.
    expect(screen.queryByLabelText(/not/i)).toBeNull();
    expect(screen.queryByText(/gövde/i)).toBeNull();
    expect(screen.queryByText(/kaynak/i)).toBeNull();
  });

  it("seçenekleri İÇ İÇE çizer, yolu ayraçla yazmaz", () => {
    // Yol ayraçla yazılsaydı her satır atalarını tekrar ederdi:
    // "Yazılım" üç satırda görünür, satırlar uzayıp kesilir ve göz doğru
    // satırı bulmak için aynı adı birden çok yerde okur.
    installFetch(() => ok({}));
    render(<AddTopicDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.getByText("Mimari")).toBeTruthy();
    expect(screen.getByText("DDD")).toBeTruthy();

    // Ayraçlı yol HİÇ yok.
    expect(screen.queryByText(/Yazılım \/ Mimari/)).toBeNull();

    // Girinti derinlikle artıyor.
    const yazilim = screen.getByText("Yazılım").closest("label");
    const mimari = screen.getByText("Mimari").closest("label");
    const ddd = screen.getByText("DDD").closest("label");

    expect(yazilim.style.paddingLeft).toBe("12px");
    expect(mimari.style.paddingLeft).toBe("28px");
    expect(ddd.style.paddingLeft).toBe("44px");
  });

  it("seçicide NOTLAR düğümü bulunmaz", () => {
    // Notlar sanal bir düğüm; üst başlık olamaz. Ağaca `flattenVisible`
    // ekliyor, `pickerRows` eklemiyor (design → karar 17).
    installFetch(() => ok({}));
    render(<AddTopicDialog flat={AGAC} onClose={vi.fn()} onDone={vi.fn()} />);

    expect(screen.queryByText("Notlar")).toBeNull();
  });

  it("bağlam VARSA üst başlık SORULMAZ, hedef yol yazılır", () => {
    // Ekleme bir ağaç satırından başlamışsa üst başlık belli. Önceki sürüm
    // onu önceden seçip yine de seçici gösteriyordu; kullanıcı zaten
    // bildiği bir şeyi okumak, doğrulamak ve kapatmak zorunda kalıyordu.
    installFetch(() => ok({}));
    render(
      <AddTopicDialog
        flat={AGAC}
        fixedParentId="b"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.getByText(/altına eklenecek/)).toBeTruthy();
    expect(screen.getByText("Yazılım / Mimari")).toBeTruthy();

    // Seçici HİÇ çizilmiyor.
    expect(screen.queryByText("Üst başlık")).toBeNull();
    expect(screen.queryByText("En üst (kök başlık)")).toBeNull();
    expect(screen.getByLabelText("Başlık adı")).toBeTruthy();
  });

  it("boş ad sunucuya GÖNDERİLMEZ", async () => {
    // İstemci doğrulaması güvenlik sınırı değil (sunucu da kontrol
    // ediyor); amaç gereksiz ağ turunu önlemek.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({}));

    render(
      <AddTopicDialog
        flat={AGAC}
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    await user.type(screen.getByLabelText("Başlık adı"), "   ");
    await user.click(screen.getByText("Kaydet"));

    expect(screen.getByText("Başlık adı yaz")).toBeTruthy();
    expect(calls.filter((c) => c.init?.method === "POST")).toHaveLength(0);
  });

  it("kaydedince konu başlığını doğru üst başlıkle gönderir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "yeni" }));
    const onDone = vi.fn();

    render(
      <AddTopicDialog
        flat={AGAC}
        fixedParentId="a"
        onClose={vi.fn()}
        onDone={onDone}
      />,
    );

    await user.type(screen.getByLabelText("Başlık adı"), "Go");
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.init?.method === "POST");
    expect(istek.path).toContain("/topics");
    expect(JSON.parse(istek.init.body)).toEqual({ name: "Go", parentId: "a" });
    expect(onDone).toHaveBeenCalled();
  });

  it("adın başındaki ve sonundaki boşluğu kırpıp gönderir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "yeni" }));

    render(
      <AddTopicDialog
        flat={AGAC}
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    await user.type(screen.getByLabelText("Başlık adı"), "  Go  ");
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.init?.method === "POST");
    expect(JSON.parse(istek.init.body).name).toBe("Go");
  });

  it("aynı ad reddini gösterir ve pencereyi KAPATMAZ", async () => {
    // Pencere kapanırsa kullanıcı yazdığını kaybeder ve neyin yanlış
    // olduğunu okuyamaz.
    const user = userEvent.setup();
    installFetch(() =>
      hata(
        409,
        "topic.name_taken",
        "bu adda bir konu başlığı aynı üst başlıkta zaten var",
      ),
    );
    const onDone = vi.fn();

    render(
      <AddTopicDialog
        flat={AGAC}
        fixedParentId="a"
        onClose={vi.fn()}
        onDone={onDone}
      />,
    );

    await user.type(screen.getByLabelText("Başlık adı"), "Mimari");
    await user.click(screen.getByText("Kaydet"));

    expect(
      await screen.findByText("bu adda bir konu başlığı aynı üst başlıkta zaten var"),
    ).toBeTruthy();

    // Pencere hâlâ açık ve yazılan ad duruyor.
    expect(screen.getByLabelText("Başlık adı").value).toBe("Mimari");
    expect(onDone).not.toHaveBeenCalled();
  });

  it("derinlik sınırı reddini ne yapılacağını söyleyecek biçimde gösterir", async () => {
    const user = userEvent.setup();
    installFetch(() =>
      hata(
        400,
        "topic.depth_exceeded",
        "konu ağacı en fazla 20 seviye derin olabilir; konu başlığını daha üst bir seviyeye taşıyın",
      ),
    );

    render(
      <AddTopicDialog
        flat={AGAC}
        fixedParentId="c"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    await user.type(screen.getByLabelText("Başlık adı"), "Derin");
    await user.click(screen.getByText("Kaydet"));

    const mesaj = await screen.findByText(/20 seviye/);
    expect(mesaj.textContent).toContain("taşıyın");
  });
});

describe("Yeniden adlandırma penceresi", () => {
  it("mevcut adla açılır", () => {
    installFetch(() => ok({}));
    render(
      <RenameTopicDialog
        id="b"
        name="Mimari"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.getByLabelText("Başlık adı").value).toBe("Mimari");
  });

  it("yeni adı gönderir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "b", name: "Yeni" }));
    const onDone = vi.fn();

    render(
      <RenameTopicDialog
        id="b"
        name="Mimari"
        onClose={vi.fn()}
        onDone={onDone}
      />,
    );

    const alan = screen.getByLabelText("Başlık adı");
    await user.clear(alan);
    await user.type(alan, "Yazılım Mimarisi");
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.init?.method === "PATCH");
    expect(istek.path).toContain("/topics/b/name");
    expect(JSON.parse(istek.init.body)).toEqual({ name: "Yazılım Mimarisi" });
    expect(onDone).toHaveBeenCalled();
  });

  it("boş ad sunucuya gönderilmez", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({}));

    render(
      <RenameTopicDialog
        id="b"
        name="Mimari"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    await user.clear(screen.getByLabelText("Başlık adı"));
    await user.click(screen.getByText("Kaydet"));

    expect(screen.getByText("Başlık adı yaz")).toBeTruthy();
    expect(calls.filter((c) => c.init?.method === "PATCH")).toHaveLength(0);
  });
});

describe("Taşıma penceresi", () => {
  it("konu başlığının KENDİSİ hedef olarak seçilemez", async () => {
    // Sunucu da reddediyor ama kullanıcıya reddedilecek bir seçenek
    // sunmak kötü — tıklayıp hata almak yerine seçeneği hiç görmüyor.
    installFetch(() => ok({}));
    render(
      <MoveTopicDialog
        flat={AGAC}
        id="a"
        name="Yazılım"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.queryByText("Yazılım")).toBeNull();
  });

  it("konu başlığının TORUNLARI hedef olarak seçilemez", async () => {
    installFetch(() => ok({}));
    render(
      <MoveTopicDialog
        flat={AGAC}
        id="a"
        name="Yazılım"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.queryByText("Mimari")).toBeNull();
    expect(screen.queryByText("DDD")).toBeNull();

    // İlgisiz dal seçilebilir olmalı — kısıt fazla geniş olmamalı.
    expect(screen.getByText("Spor")).toBeTruthy();
  });

  it("köke taşıma seçeneği sunar", () => {
    installFetch(() => ok({}));
    render(
      <MoveTopicDialog
        flat={AGAC}
        id="b"
        name="Mimari"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(screen.getByText("En üst (kök başlık)")).toBeTruthy();
  });

  it("alt ağacın birlikte taşınacağını söyler", () => {
    installFetch(() => ok({}));
    render(
      <MoveTopicDialog
        flat={AGAC}
        id="b"
        name="Mimari"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    expect(
      screen.getByText(/Alt başlıkları de birlikte taşınır/),
    ).toBeTruthy();
  });

  it("seçilen hedefi gönderir", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "b", parentId: "d" }));
    const onDone = vi.fn();

    render(
      <MoveTopicDialog
        flat={AGAC}
        id="b"
        name="Mimari"
        onClose={vi.fn()}
        onDone={onDone}
      />,
    );

    await user.click(screen.getByText("Spor"));
    await user.click(screen.getByText("Taşı"));

    const istek = calls.find((c) => c.init?.method === "PATCH");
    expect(istek.path).toContain("/topics/b/parent");
    expect(JSON.parse(istek.init.body)).toEqual({ parentId: "d" });
    expect(onDone).toHaveBeenCalled();
  });

  it("sunucunun döngü reddini gösterir", async () => {
    const user = userEvent.setup();
    installFetch(() =>
      hata(
        400,
        "topic.cycle",
        "bir konu başlığı kendisinin ya da alt başlıklarının altına taşınamaz",
      ),
    );

    render(
      <MoveTopicDialog
        flat={AGAC}
        id="b"
        name="Mimari"
        onClose={vi.fn()}
        onDone={vi.fn()}
      />,
    );

    await user.click(screen.getByText("Taşı"));

    expect(
      await screen.findByText(/alt başlıklarının altına taşınamaz/),
    ).toBeTruthy();
  });
});

describe("silme", () => {
  // Panel üzerinden sürülüyor: zincirin tamamı sınanıyor — satır
  // menüsü -> pencere -> istek -> red.
  function panel(onReload = vi.fn()) {
    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={onReload}
      />,
    );
  }

  it("tarayıcının onay kutusu KULLANILMIYOR", async () => {
    // Gri sistem kutusu uygulamanın hiçbir yerine benzemiyor ve
    // sunucunun reddini içine koyamıyorsun.
    const user = userEvent.setup();
    installFetch(() => ok({}));
    vi.spyOn(window, "confirm");

    panel();

    await user.click(screen.getByLabelText("Spor işlemleri"));
    await user.click(screen.getByText("Sil"));

    expect(window.confirm).not.toHaveBeenCalled();
  });

  it("onay penceresi konu başlığı adını ve geri alınamazlığı söyler", async () => {
    const user = userEvent.setup();
    installFetch(() => ok({}));

    panel();

    await user.click(screen.getByLabelText("Spor işlemleri"));
    await user.click(screen.getByText("Sil"));

    expect(screen.getByText("Konu Başlığını Sil")).toBeTruthy();
    expect(screen.getByText(/silinecek/).textContent).toContain("Spor");
    expect(screen.getByText(/geri alınamaz/)).toBeTruthy();
  });

  it("vazgeçilince istek GİTMEZ", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({}));

    panel();

    await user.click(screen.getByLabelText("Spor işlemleri"));
    await user.click(screen.getByText("Sil"));
    await user.click(screen.getByText("Vazgeç"));

    expect(calls.filter((c) => c.init?.method === "DELETE")).toHaveLength(0);
    expect(screen.queryByText("Konu Başlığını Sil")).toBeNull();
  });

  it("onaylanınca silme isteği gider", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ({ status: 204, body: null }));
    const onReload = vi.fn();

    panel(onReload);

    await user.click(screen.getByLabelText("Spor işlemleri"));
    await user.click(screen.getByText("Sil"));
    // Penceredeki Sil.
    await user.click(screen.getAllByText("Sil")[0]);

    const istek = calls.find((c) => c.init?.method === "DELETE");
    expect(istek.path).toContain("/topics/d");
    expect(onReload).toHaveBeenCalled();
  });

  it("dolu konu başlığı reddi AYNI pencerede kalır", async () => {
    const user = userEvent.setup();
    installFetch(() =>
      hata(
        409,
        "topic.not_empty",
        "İçinde not ya da alt başlık var. Silmek için önce onları başka bir konu başlığına taşı ya da sil.",
      ),
    );

    panel();

    await user.click(screen.getByLabelText("Yazılım işlemleri"));
    await user.click(screen.getByText("Sil"));
    await user.click(screen.getAllByText("Sil")[0]);

    // Pencere açık ve hangi konu başlığının reddedildiği yazıyor.
    expect(await screen.findByText(/“Yazılım” silinemez/)).toBeTruthy();
    expect(screen.getByText(/başka bir konu başlığına taşı/)).toBeTruthy();
    expect(screen.getByText("Konu Başlığını Sil")).toBeTruthy();
  });

  it("reddin ardından SİL DÜĞMESİ KALKAR", async () => {
    // Konu başlığı hâlâ dolu; aynı istek aynı reddi alır. Çalışmayacak bir
    // düğme bırakmak kullanıcıya yanlış bir şey yaptığını düşündürür.
    const user = userEvent.setup();
    installFetch(() =>
      hata(409, "topic.not_empty", "İçinde not ya da alt başlık var."),
    );

    panel();

    await user.click(screen.getByLabelText("Yazılım işlemleri"));
    await user.click(screen.getByText("Sil"));
    await user.click(screen.getAllByText("Sil")[0]);

    await screen.findByText(/silinemez/);

    expect(screen.queryByText("Sil")).toBeNull();
    expect(screen.queryByText("Vazgeç")).toBeNull();
    expect(screen.getByText("Kapat")).toBeTruthy();
  });

  it("red gösterilince ağacın altında çıplak hata yazısı KALMAZ", async () => {
    // İlk sürümde hata ağacın en altında, bağlamsız duruyordu ve
    // kapatılamıyordu.
    const user = userEvent.setup();
    installFetch(() =>
      hata(409, "topic.not_empty", "İçinde not ya da alt başlık var."),
    );

    panel();

    await user.click(screen.getByLabelText("Yazılım işlemleri"));
    await user.click(screen.getByText("Sil"));
    await user.click(screen.getAllByText("Sil")[0]);

    await screen.findByText(/silinemez/);

    // Mesaj TEK yerde: pencerede.
    expect(screen.getAllByText(/İçinde not ya da alt başlık var/)).toHaveLength(
      1,
    );
  });
});

describe("panel akışı", () => {
  it("eklenen konu başlığı sayfa YENİLENMEDEN görünür", async () => {
    // Pencere kapanınca panel onReload çağırıyor; Desk yeni listeyi
    // çekiyor ve ağaç yeniden çiziliyor. Tam sayfa yenileme yok.
    const user = userEvent.setup();
    installFetch(() => ok({ id: "yeni", parentId: "a", name: "Go" }));

    let liste = AGAC;
    const onReload = vi.fn(async () => {
      liste = [...AGAC, { id: "yeni", parentId: "a", name: "Go" }];
    });

    const { rerender } = render(
      <TopicsPanel
        flat={liste}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={onReload}
      />,
    );

    await user.click(screen.getByLabelText("Yazılım altına ekle"));
    await user.click(screen.getByText("Konu Başlığı Ekle"));
    await user.type(screen.getByLabelText("Başlık adı"), "Go");
    await user.click(screen.getByText("Kaydet"));

    expect(onReload).toHaveBeenCalled();

    rerender(
      <TopicsPanel
        flat={liste}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={onReload}
      />,
    );

    expect(screen.getByText("Go")).toBeTruthy();
  });

  it("ağaçtan gelen ekleme o konu başlığını üst başlık olarak gönderir", async () => {
    // Bağlam zincirinin tamamının kanıtı: satırdaki düğme -> menü ->
    // pencere -> istek. Zincirin bir halkası kopsa konu başlığı yanlış yere
    // eklenirdi ve kullanıcı bunu ancak ağaçta görürdü.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "yeni" }));

    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={vi.fn()}
      />,
    );

    await user.click(screen.getByLabelText("Mimari altına ekle"));
    await user.click(screen.getByText("Konu Başlığı Ekle"));

    // Pencere üst başlık sormuyor, hedefi yazıyor.
    expect(screen.getByText("Yazılım / Mimari")).toBeTruthy();
    expect(screen.queryByText("En üst (kök başlık)")).toBeNull();

    await user.type(screen.getByLabelText("Başlık adı"), "DDD-2");
    await user.click(screen.getByText("Kaydet"));

    const istek = calls.find((c) => c.init?.method === "POST");
    expect(JSON.parse(istek.init.body)).toEqual({
      name: "DDD-2",
      parentId: "b",
    });
  });

  it("pencere kapanınca ağaç görünür kalır", async () => {
    const user = userEvent.setup();
    installFetch(() => ok({}));

    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={vi.fn()}
      />,
    );

    await user.click(screen.getByLabelText("Spor altına ekle"));
    await user.click(screen.getByText("Konu Başlığı Ekle"));
    expect(screen.getByLabelText("Başlık adı")).toBeTruthy();

    await user.click(screen.getByText("Vazgeç"));
    expect(screen.queryByLabelText("Başlık adı")).toBeNull();
    expect(screen.getByText("Spor")).toBeTruthy();
  });
});

describe("Not Ekle bu fazda kapalı", () => {
  it("ne olduğunu söyler, not alanı göstermez", async () => {
    const user = userEvent.setup();
    installFetch(() => ok({}));

    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={vi.fn()}
      />,
    );

    await user.click(screen.getByLabelText("Mimari altına ekle"));
    await user.click(screen.getByText("Not Ekle"));

    expect(screen.getByText(/henüz hazır değil/)).toBeTruthy();

    // Not oluşturma alanı YOK: kullanıcı doldurup kaydedemiyor.
    expect(screen.queryByLabelText(/başlık/i)).toBeNull();
    expect(screen.queryByText("Kaydet")).toBeNull();
  });

  it("HİÇBİR istek göndermez", async () => {
    // Önceki sürüm api.createNote çağırıyordu ve arka uçta o uç
    // olmadığı için kullanıcı 404 görüyordu.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({}));

    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={vi.fn()}
      />,
    );

    await user.click(screen.getByLabelText("Spor altına ekle"));
    await user.click(screen.getByText("Not Ekle"));

    expect(calls).toHaveLength(0);
  });

  it("hangi konu başlığının altına eklenecekti onu yazar", async () => {
    const user = userEvent.setup();
    installFetch(() => ok({}));

    render(
      <TopicsPanel
        flat={AGAC}
        statuses={STATULER}
        selectedId={null}
        onSelect={vi.fn()}
        onReload={vi.fn()}
      />,
    );

    await user.click(screen.getByLabelText("Mimari altına ekle"));
    await user.click(screen.getByText("Not Ekle"));

    expect(screen.getByText("Yazılım / Mimari")).toBeTruthy();
  });
});
