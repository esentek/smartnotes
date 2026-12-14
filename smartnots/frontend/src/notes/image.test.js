// Resim düğümünün testleri.
//
// Sınanan şey tek bir soru: BİZİM olmayan bir adres gövdeye girebiliyor
// mu? Girebilseydi gövde hotlink taşırdı — başka bir siteden çekilen her
// resim, o siteye "bu kullanıcı bu notu şu an açtı" demek olurdu.

import { Editor } from "@tiptap/core";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { afterEach, describe, expect, it } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import {
  IMAGE_MAX,
  IMAGE_MIN,
  IMAGE_PREFIX,
  extensions,
  isOwnImage,
} from "./editorSchema.js";
import { inlineImages } from "./document.js";
import { imageFiles, uploadImages } from "./uploadImage.js";

let editor = null;
let box = null;

afterEach(() => {
  if (editor) editor.destroy();
  editor = null;
  if (box) box.remove();
  box = null;
});

function setup(content) {
  box = document.createElement("div");
  editor = new Editor({ element: box, extensions: extensions(), content });
  return editor;
}

const OURS = IMAGE_PREFIX + "6512a1b2c3d4e5f6a7b8c9d0";

// imageNode, belgedeki ilk resmi bulur.
//
// Resim SATIR İÇİ: belgenin doğrudan çocuğu değil, bir paragrafın
// içinde duruyor. Doğrudan `content[0]` okumak, resmin nerede
// durduğuna dair bir varsayım olurdu.
function imageNode(e) {
  let found = null;
  e.state.doc.descendants((n) => {
    if (!found && n.type.name === "image") found = n;
  });
  return found;
}

describe("adres denetimi", () => {
  it("kendi adresimizi tanıyor", () => {
    expect(isOwnImage(OURS)).toBe(true);
  });

  it("dış adresi REDDEDİYOR", () => {
    const bad = [
      "https://baskasite.com/takip.gif",
      "//baskasite.com/x.png",
      "data:image/png;base64,AAAA",
      "/api/v1/files/../../etc/passwd",
      "/api/v1/files/KISA",
      "/api/v1/files/6512a1b2c3d4e5f6a7b8c9d0x",
      "/api/v1/files/",
      "",
      null,
      undefined,
    ];

    for (const k of bad) {
      expect(isOwnImage(k)).toBe(false);
    }
  });

  it("önek sunucudakiyle AYNI", () => {
    // Ad iki tarafta aynı olmazsa istemcinin koyduğu adres kayıt
    // sırasında beyaz listeden geçmez ve resim sessizce düşer.
    const go = readFileSync(
      resolve(
        __dirname,
        "../../../backend/modules/notes/internal/domain/file.go",
      ),
      "utf8",
    );

    const m = /fileSrcPrefix = "([^"]+)"/.exec(go);
    expect(m).not.toBeNull();
    expect(IMAGE_PREFIX).toBe(m[1]);
  });
});

describe("yapıştırılan HTML", () => {
  it("DIŞ adresli resim gövdeye GİRMİYOR", () => {
    // Sayfa kopyasındaki `<img>`'ler tam burada ölüyor
    // (07 design → karar 14).
    const e = setup(
      '<p>metin</p><img src="https://baskasite.com/takip.gif" alt="x">',
    );

    expect(e.getHTML()).not.toContain("baskasite");
    expect(e.getHTML()).not.toContain("<img");

    // Metin KAYBOLMUYOR: giden yalnız resim.
    expect(e.getText()).toContain("metin");
  });

  it("KENDİ adresimizdeki resim giriyor", () => {
    const e = setup('<p>metin</p><img src="' + OURS + '" alt="şema">');

    const json = JSON.stringify(e.getJSON());
    expect(json).toContain('"image"');
    expect(json).toContain(OURS);
    expect(json).toContain("şema");
  });

  it("YAPIŞTIRILAN boyut nitelikleri saklanmıyor", () => {
    // Resmin boyutu artık saklanıyor (07 design → karar 16) ama
    // YALNIZ KENDİ niteliğimizden: `data-width`, yüzde olarak.
    //
    // Yapıştırılan sayfanın `width`/`height`/`style` nitelikleri
    // piksel ve serbest CSS taşıyor; ikisi de beyaz listede yok.
    const e = setup(
      '<img src="' + OURS + '" width="800" height="600" style="border:1px">',
    );

    const json = JSON.stringify(e.getJSON());
    expect(json).not.toContain("800");
    expect(json).not.toContain("600");
    expect(json).not.toContain("border");
  });

  it("YAPIŞTIRILAN width ARALIK İÇİNDE olsa bile alınmıyor", () => {
    // Bu testin sebebi bir deney: `width="800"` ile sınamak yetmiyordu,
    // çünkü 800 zaten aralığın dışında ve kod onu yine düşürüyordu.
    // Kodu "önce `width` niteliğine bak" diye bozduğumda test yeşil
    // kaldı.
    //
    // Aradaki fark ÖLÇÜ BİRİMİ: `width="50"` sayfadan gelen 50
    // PİKSEL demek, bizim `data-width="50"` ise %50. Karıştırılırsa
    // yapıştırılan küçük bir ikon sayfanın yarısını kaplar.
    const e = setup('<img src="' + OURS + '" width="50" height="50">');

    expect(imageNode(e).attrs.width).toBeNull();
  });

  it("KENDİ genişliğimiz okunuyor ve çiziliyor", () => {
    const e = setup('<img src="' + OURS + '" data-width="50">');

    expect(imageNode(e).attrs.width).toBe(50);
    // Tarayıcı satır içi stili normalleştiriyor ("width: 50%;"), o
    // yüzden okunur nitelik üzerinden sınanıyor.
    expect(e.getHTML()).toContain('data-width="50"');
    expect(e.getHTML()).toMatch(/width:\s*50%/);
  });

  it("aralık dışındaki genişlik DÜŞÜYOR", () => {
    // Kırpmak yerine düşürmek: aralığın dışında bir değer gönderen
    // istemci zaten bozuk, sayısını "düzeltmek" uydurma bir boyut
    // üretmek olurdu. Nitelik düşünce resim varsayılan boyutta
    // çiziliyor.
    for (const bad of ["0", "5", "101", "99999", "abc", "-50"]) {
      const e = setup('<img src="' + OURS + '" data-width="' + bad + '">');
      expect(imageNode(e).attrs.width).toBeNull();
      e.destroy();
    }
    editor = null;
  });

  it("resim PARAGRAFIN İÇİNDE duruyor, belgenin çocuğu değil", () => {
    // Blok olduğunda kendi satırını kaplıyordu: yanına boşluk
    // konamıyor, imleçle itilemiyor, önündeki harf silinemiyordu.
    // Satır içi olunca bir KARAKTER gibi davranıyor.
    const e = setup('<img src="' + OURS + '">');

    const json = e.getJSON();
    expect(json.content[0].type).toBe("paragraph");
    expect(json.content[0].content[0].type).toBe("image");
  });

  it("resmin YANINA metin yazılabiliyor", () => {
    // Kullanıcının istediği şey tam olarak buydu: boşlukla sağa it,
    // sil tuşuyla geri çek.
    const e = setup('<p>once <img src="' + OURS + '"> sonra</p>');

    const p = e.getJSON().content[0];
    expect(p.type).toBe("paragraph");
    expect(p.content.length).toBe(3);
    expect(p.content[1].type).toBe("image");
    expect(e.getText()).toContain("once");
    expect(e.getText()).toContain("sonra");
  });

  it("genişlik aralığı SUNUCUYLA aynı", () => {
    const go = readFileSync(
      resolve(
        __dirname,
        "../../../backend/modules/notes/internal/domain/document.go",
      ),
      "utf8",
    );

    const alt = Number(/MinImageWidth = (\d+)/.exec(go)[1]);
    const top = Number(/MaxImageWidth = (\d+)/.exec(go)[1]);

    expect(IMAGE_MIN).toBe(alt);
    expect(IMAGE_MAX).toBe(top);
  });
});

describe("yükleme", () => {
  // fakeView, ProseMirror görünümünün sınanan kadarı: şema ve
  // işlem gönderme.
  function fakeView(e) {
    const sent = [];
    return {
      state: e.state,
      dispatch(tr) {
        sent.push(tr);
        e.view.dispatch(tr);
        this.state = e.state;
      },
      sent,
    };
  }

  it("başarılı yükleme gövdeye ADRESİ koyuyor", async () => {
    const e = setup("<p>metin</p>");
    const g = fakeView(e);

    installFetch((path) => {
      if (path.endsWith("/images")) {
        return ok({ id: "6512a1b2c3d4e5f6a7b8c9d0", src: OURS });
      }
      return ok({});
    });

    const notices = [];
    await uploadImages(g, "n1", [file("a.png")], (d) => notices.push(d));

    expect(e.getHTML()).toContain(OURS);
    expect(notices.at(-1)).toBeNull();
  });

  it("YÜKLEME BAŞARISIZSA gövde DEĞİŞMİYOR", async () => {
    // Tersi sıra — önce yer tutucu, sonra yükleme — başarısızlıkta
    // gövdede kırık bir resim bırakırdı ve o gövde oto-kayıtla
    // sunucuya giderdi (07 design → karar 15).
    const e = setup("<p>metin</p>");
    const once = e.getHTML();
    const g = fakeView(e);

    installFetch(() => ({
      status: 400,
      body: {
        code: "file.too_large",
        message: "Dosya en fazla 10 MB olabilir.",
      },
    }));

    const notices = [];
    await uploadImages(g, "n1", [file("a.png")], (d) => notices.push(d));

    expect(e.getHTML()).toBe(once);
    expect(e.getHTML()).not.toContain("<img");

    // Sebep kullanıcıya SÖYLENİYOR.
    const last = notices.at(-1);
    expect(last.kind).toBe("hata");
    expect(last.message).toContain("10 MB");
  });

  it("panodaki resim dosyaları ayıklanıyor", () => {
    const clipboard = {
      files: [
        file("a.png"),
        file("b.txt", "text/plain"),
        file("c.jpg", "image/jpeg"),
      ],
    };

    const outgoing = imageFiles(clipboard);
    expect(outgoing.length).toBe(2);
    expect(outgoing[0].name).toBe("a.png");
    expect(outgoing[1].name).toBe("c.jpg");
  });
});

// file, panodan gelmiş gibi duran bir dosya üretir.
function file(name, kind = "image/png") {
  return new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], name, {
    type: kind,
  });
}

describe("eski blok resimlerin göçü", () => {
  // Resim önce BLOK bir düğümdü ve belgenin doğrudan çocuğu olarak
  // saklandı. Satır içi hâline geçince o kayıtlar şemaya uymuyor:
  // editör onları sessizce ATIYOR ve kullanıcı resimlerinin
  // kaybolduğunu görüyor.

  const OLD = {
    type: "doc",
    content: [
      { type: "paragraph", content: [{ type: "text", text: "text" }] },
      { type: "image", attrs: { src: OURS, alt: "sema" } },
    ],
  };

  it("blok resim PARAGRAFA alınıyor", () => {
    const next = inlineImages(OLD);

    expect(next.content[1].type).toBe("paragraph");
    expect(next.content[1].content[0].type).toBe("image");
    expect(next.content[1].content[0].attrs.src).toBe(OURS);
    expect(next.content[1].content[0].attrs.alt).toBe("sema");

    // Metin paragrafına DOKUNULMUYOR.
    expect(next.content[0]).toEqual(OLD.content[0]);
  });

  it("göçen resim editöre YÜKLENEBİLİYOR", () => {
    // Asıl sınanan bu: dönüşümden geçmeyen belge yüklenince resim
    // kayboluyor.
    const e = setup(inlineImages(OLD));

    expect(imageNode(e)).not.toBeNull();
    expect(e.getHTML()).toContain(OURS);
  });

  it("eski resmin HİZASI paragrafa taşınıyor", () => {
    // Ortalanmış bir resim ortalanmış kalıyor.
    const next = inlineImages({
      type: "doc",
      content: [{ type: "image", attrs: { src: OURS, textAlign: "center" } }],
    });

    expect(next.content[0].attrs.textAlign).toBe("center");
    expect(next.content[0].content[0].attrs.textAlign).toBeUndefined();
  });

  it("resmi olmayan belgeye DOKUNMUYOR", () => {
    const plain = { type: "doc", content: [{ type: "paragraph" }] };
    expect(inlineImages(plain)).toBe(plain);
  });
});
