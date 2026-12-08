// ROL:     -
//          Ağaç kurma fonksiyonlarının testleri. Saf fonksiyonlar, ağ ve
//          DOM yok.
// KALIP:   -

import { describe, expect, it } from "vitest";

import {
  buildTree,
  descendantIds,
  flattenVisible,
  notesIdFor,
  topicPath,
  pickerRows,
} from "./tree.js";

describe("buildTree", () => {
  it("boş liste için boş ağaç döner", () => {
    expect(buildTree([])).toEqual([]);
  });

  it("listeyi hiç almazsa çökmez", () => {
    // Sunucu hatasında çağıran taraf undefined geçebilir; ağaç kurma
    // bunu boş liste saymalı, yoksa bütün ekran patlar.
    expect(buildTree(undefined)).toEqual([]);
    expect(buildTree(null)).toEqual([]);
  });

  it("tek kök konu başlığını çocuksuz döner", () => {
    const tree = buildTree([{ id: "a", parentId: "", name: "Yazılım" }]);

    expect(tree).toHaveLength(1);
    expect(tree[0].name).toBe("Yazılım");
    expect(tree[0].children).toEqual([]);
  });

  it("çok seviyeli ağacı iç içe kurar", () => {
    const tree = buildTree([
      { id: "c", parentId: "b", name: "DDD" },
      { id: "a", parentId: "", name: "Yazılım" },
      { id: "b", parentId: "a", name: "Mimari" },
    ]);

    expect(tree).toHaveLength(1);
    expect(tree[0].name).toBe("Yazılım");
    expect(tree[0].children).toHaveLength(1);
    expect(tree[0].children[0].name).toBe("Mimari");
    expect(tree[0].children[0].children[0].name).toBe("DDD");
  });

  it("her seviyeyi ada göre sıralar", () => {
    const tree = buildTree([
      { id: "a", parentId: "", name: "Yazılım" },
      { id: "b", parentId: "", name: "Müzik" },
      { id: "c", parentId: "a", name: "Go" },
      { id: "d", parentId: "a", name: "Mimari" },
    ]);

    expect(tree.map((n) => n.name)).toEqual(["Müzik", "Yazılım"]);
    expect(tree[0].children).toEqual([]);
    expect(tree[1].children.map((n) => n.name)).toEqual(["Go", "Mimari"]);
  });

  it("Türkçe harfleri Türkçe alfabe sırasına göre sıralar", () => {
    // Varsayılan karşılaştırma Ç'yi C'den çok sonraya atıyor; Türkçe
    // alfabede Ç, C'den hemen sonra ve D'den önce.
    const tree = buildTree([
      { id: "1", parentId: "", name: "Konu başlığı" },
      { id: "2", parentId: "", name: "Çağrışım" },
      { id: "3", parentId: "", name: "Cihaz" },
    ]);

    expect(tree.map((n) => n.name)).toEqual(["Cihaz", "Çağrışım", "Konu başlığı"]);
  });

  it("gelen nesneleri değiştirmez", () => {
    // Çağıran taraf aynı listeyi başka yerde de kullanıyor olabilir.
    const flat = [
      { id: "a", parentId: "", name: "Yazılım" },
      { id: "b", parentId: "a", name: "Mimari" },
    ];
    buildTree(flat);

    expect(flat[0].children).toBeUndefined();
    expect(flat[1].children).toBeUndefined();
  });

  it("üst başlığı listede olmayan kaydı ATMAZ, köke alır", () => {
    // Böyle bir kayıt normalde oluşmaz. Oluşursa kullanıcının onu görüp
    // taşıyabilmesi gerekir; atılsaydı konu başlığı veritabanında durur ama
    // ekranda hiç görünmez ve kurtarılamazdı.
    const tree = buildTree([
      { id: "a", parentId: "", name: "Yazılım" },
      { id: "yetim", parentId: "silinmis-id", name: "Yetim Konu başlığı" },
    ]);

    expect(tree.map((n) => n.name)).toEqual(["Yazılım", "Yetim Konu başlığı"]);
  });

  it("kimliği olmayan kaydı atar", () => {
    const tree = buildTree([
      { id: "a", parentId: "", name: "Yazılım" },
      { parentId: "", name: "Kimliksiz" },
      null,
    ]);

    expect(tree).toHaveLength(1);
    expect(tree[0].name).toBe("Yazılım");
  });
});

describe("flattenVisible", () => {
  const flat = [
    { id: "a", parentId: "", name: "Yazılım" },
    { id: "b", parentId: "a", name: "Mimari" },
    { id: "c", parentId: "b", name: "DDD" },
    { id: "d", parentId: "", name: "Spor" },
  ];

  it("kapalı başlıkların çocuklarını göstermez", () => {
    const rows = flattenVisible(buildTree(flat), new Set());

    expect(rows.map((r) => r.name)).toEqual(["Spor", "Yazılım"]);
  });

  it("açık başlığın altına önce NOTLAR sonra alt başlıklar gelir", () => {
    // Önce başlığın kendi içeriği, sonra alt konular (design → karar 17).
    const rows = flattenVisible(buildTree(flat), new Set(["a"]));

    expect(rows.map((r) => r.name)).toEqual([
      "Spor",
      "Yazılım",
      "Notlar",
      "Mimari",
    ]);
  });

  it("iç içe açık başlıkları sırayla açar", () => {
    const rows = flattenVisible(buildTree(flat), new Set(["a", "b"]));

    expect(rows.map((r) => r.name)).toEqual([
      "Spor",
      "Yazılım",
      "Notlar",
      "Mimari",
      "Notlar",
      "DDD",
    ]);
  });

  it("her satırın derinliğini bildirir", () => {
    const rows = flattenVisible(buildTree(flat), new Set(["a", "b"]));

    expect(rows.map((r) => [r.name, r.depth])).toEqual([
      ["Spor", 0],
      ["Yazılım", 0],
      ["Notlar", 1],
      ["Mimari", 1],
      ["Notlar", 2],
      ["DDD", 2],
    ]);
  });

  it("Notlar satırı kimliğinden ayırt edilir", () => {
    const rows = flattenVisible(buildTree(flat), new Set(["a"]));
    const notlar = rows.find((r) => r.name === "Notlar");

    expect(notlar.kind).toBe("notes");
    expect(notlar.id).toBe(notesIdFor("a"));
    expect(notlar.parentId).toBe("a");
  });

  it("konu başlığı satırları topic türünde", () => {
    const rows = flattenVisible(buildTree(flat), new Set());

    expect(rows.every((r) => r.kind === "topic")).toBe(true);
  });

  it("alt başlığı olmayan başlık da açılabilir", () => {
    // Notlar düğümü her başlıkta var, dolayısıyla her başlık açılabilir.
    const rows = flattenVisible(buildTree(flat), new Set());
    const spor = rows.find((r) => r.name === "Spor");

    expect(spor.hasChildren).toBe(true);
  });

  it("alt başlığı olmayan başlık açılınca yalnız Notlar çıkar", () => {
    const rows = flattenVisible(buildTree(flat), new Set(["d"]));

    expect(rows.map((r) => r.name)).toEqual(["Spor", "Notlar", "Yazılım"]);
  });

  it("Notlar kapalıyken isExpanded false", () => {
    const rows = flattenVisible(buildTree(flat), new Set(["a"]));
    const notlar = rows.find((r) => r.name === "Notlar");

    expect(notlar.isExpanded).toBe(false);
  });

  it("Notlar açıkken isExpanded true", () => {
    const acik = new Set(["a", notesIdFor("a")]);
    const rows = flattenVisible(buildTree(flat), acik);
    const notlar = rows.find((r) => r.name === "Notlar");

    expect(notlar.isExpanded).toBe(true);
  });
});

describe("descendantIds", () => {
  const flat = [
    { id: "a", parentId: "", name: "Yazılım" },
    { id: "b", parentId: "a", name: "Mimari" },
    { id: "c", parentId: "b", name: "DDD" },
    { id: "d", parentId: "a", name: "Go" },
    { id: "e", parentId: "", name: "Spor" },
  ];

  it("bütün torunları bulur", () => {
    expect(descendantIds(flat, "a")).toEqual(new Set(["b", "c", "d"]));
  });

  it("ara konu başlığının yalnız kendi dalını bulur", () => {
    expect(descendantIds(flat, "b")).toEqual(new Set(["c"]));
  });

  it("yaprak konu başlığının torunu yoktur", () => {
    expect(descendantIds(flat, "c")).toEqual(new Set());
  });

  it("konu başlığının kendisini sonuca katmaz", () => {
    // Çağıran taraf kendisini ayrıca ekliyor; burada olması çift
    // sayıma yol açardı.
    expect(descendantIds(flat, "a").has("a")).toBe(false);
  });

  it("döngüsel veri karşısında sonsuz döngüye girmez", () => {
    // Sunucu böyle bir veri üretmiyor (döngü kontrolü var), ama istemci
    // bozuk veriyle kilitlenmemeli.
    const dongulu = [
      { id: "x", parentId: "y", name: "X" },
      { id: "y", parentId: "x", name: "Y" },
    ];

    expect(descendantIds(dongulu, "x")).toEqual(new Set(["y", "x"]));
  });
});

describe("pickerRows", () => {
  const AGAC = [
    { id: "a", parentId: "", name: "Yazılım" },
    { id: "b", parentId: "a", name: "Mimari" },
    { id: "c", parentId: "b", name: "DDD" },
    { id: "d", parentId: "a", name: "Go" },
    { id: "e", parentId: "", name: "Spor" },
  ];

  it("her satır derinliğini taşır, yolunu taşımaz", () => {
    // Seçici girintiyle çiziliyor. Yol taşınsaydı satırda "Yazılım /
    // Mimari / DDD" yazardı ve atalar her satırda tekrarlanırdı.
    const rows = pickerRows(AGAC);

    expect(rows.map((r) => [r.name, r.depth])).toEqual([
      ["Spor", 0],
      ["Yazılım", 0],
      ["Go", 1],
      ["Mimari", 1],
      ["DDD", 2],
    ]);
    expect(rows.every((r) => r.label === undefined)).toBe(true);
  });

  it("ağaç sırasını korur: çocuk kendi üstünün hemen ardından gelir", () => {
    const rows = pickerRows(AGAC);
    const mimari = rows.findIndex((r) => r.name === "Mimari");

    expect(rows[mimari + 1].name).toBe("DDD");
  });

  it("exclude verilen konu başlığı listede yok", () => {
    const rows = pickerRows(AGAC, new Set(["b"]));

    expect(rows.find((r) => r.name === "Mimari")).toBeUndefined();
  });

  it("exclude bütün DALI düşürür", () => {
    // Taşıma penceresi konu başlığının kendisini ve torunlarını birlikte veriyor.
    // Dalın tamamı düşmeli — yoksa torunlar kök seviyesinde belirir ve
    // ağaç yalan söyler.
    const exclude = descendantIds(AGAC, "b");
    exclude.add("b");

    const rows = pickerRows(AGAC, exclude);

    expect(rows.map((r) => r.name)).toEqual(["Spor", "Yazılım", "Go"]);
  });

  it("liste hiç gelmezse boş döner", () => {
    expect(pickerRows(undefined)).toEqual([]);
    expect(pickerRows([])).toEqual([]);
  });
});

describe("topicPath", () => {
  const AGAC = [
    { id: "a", parentId: "", name: "Yazılım" },
    { id: "b", parentId: "a", name: "Mimari" },
    { id: "c", parentId: "b", name: "DDD" },
  ];

  it("kökten itibaren yolu yazar", () => {
    expect(topicPath(AGAC, "c")).toBe("Yazılım / Mimari / DDD");
  });

  it("kök konu başlığının yolu kendi adıdır", () => {
    expect(topicPath(AGAC, "a")).toBe("Yazılım");
  });

  it("bulunmayan kimlik için boş döner", () => {
    expect(topicPath(AGAC, "yok")).toBe("");
  });

  it("zincirde kayıp halka varsa bulunan kadarını yazar", () => {
    // Yetim kayıt: üst başlığı listede yok. Döngüye girmemeli.
    const yetim = [{ id: "x", parentId: "kayip", name: "Tek" }];

    expect(topicPath(yetim, "x")).toBe("Tek");
  });

  it("kendi kendine üst olan bozuk kayıtta döngüye girmez", () => {
    const dongu = [{ id: "x", parentId: "x", name: "Tek" }];

    // 64 adımla sınırlı: donmuyor, bir dize dönüyor.
    expect(typeof topicPath(dongu, "x")).toBe("string");
  });
});
