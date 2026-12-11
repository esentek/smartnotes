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
  RESIM_MAX,
  RESIM_MIN,
  RESIM_ONEKI,
  eklentiler,
  kendiResmimizMi,
} from "./editorSchema.js";
import { resimleriSatirIciYap } from "./document.js";
import { resimDosyalari, resimleriYukle } from "./resimYukle.js";

let editor = null;
let kutu = null;

afterEach(() => {
  if (editor) editor.destroy();
  editor = null;
  if (kutu) kutu.remove();
  kutu = null;
});

function kur(content) {
  kutu = document.createElement("div");
  editor = new Editor({ element: kutu, extensions: eklentiler(), content });
  return editor;
}

const BIZIM = RESIM_ONEKI + "6512a1b2c3d4e5f6a7b8c9d0";

// resimDugumu, belgedeki ilk resmi bulur.
//
// Resim SATIR İÇİ: belgenin doğrudan çocuğu değil, bir paragrafın
// içinde duruyor. Doğrudan `content[0]` okumak, resmin nerede
// durduğuna dair bir varsayım olurdu.
function resimDugumu(e) {
  let bulunan = null;
  e.state.doc.descendants((n) => {
    if (!bulunan && n.type.name === "image") bulunan = n;
  });
  return bulunan;
}

describe("adres denetimi", () => {
  it("kendi adresimizi tanıyor", () => {
    expect(kendiResmimizMi(BIZIM)).toBe(true);
  });

  it("dış adresi REDDEDİYOR", () => {
    const kotu = [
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

    for (const k of kotu) {
      expect(kendiResmimizMi(k)).toBe(false);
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

    const m = /fileSrcOneki = "([^"]+)"/.exec(go);
    expect(m).not.toBeNull();
    expect(RESIM_ONEKI).toBe(m[1]);
  });
});

describe("yapıştırılan HTML", () => {
  it("DIŞ adresli resim gövdeye GİRMİYOR", () => {
    // Sayfa kopyasındaki `<img>`'ler tam burada ölüyor
    // (07 design → karar 14).
    const e = kur(
      '<p>metin</p><img src="https://baskasite.com/takip.gif" alt="x">',
    );

    expect(e.getHTML()).not.toContain("baskasite");
    expect(e.getHTML()).not.toContain("<img");

    // Metin KAYBOLMUYOR: giden yalnız resim.
    expect(e.getText()).toContain("metin");
  });

  it("KENDİ adresimizdeki resim giriyor", () => {
    const e = kur('<p>metin</p><img src="' + BIZIM + '" alt="şema">');

    const json = JSON.stringify(e.getJSON());
    expect(json).toContain('"image"');
    expect(json).toContain(BIZIM);
    expect(json).toContain("şema");
  });

  it("YAPIŞTIRILAN boyut nitelikleri saklanmıyor", () => {
    // Resmin boyutu artık saklanıyor (07 design → karar 16) ama
    // YALNIZ KENDİ niteliğimizden: `data-width`, yüzde olarak.
    //
    // Yapıştırılan sayfanın `width`/`height`/`style` nitelikleri
    // piksel ve serbest CSS taşıyor; ikisi de beyaz listede yok.
    const e = kur(
      '<img src="' + BIZIM + '" width="800" height="600" style="border:1px">',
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
    const e = kur('<img src="' + BIZIM + '" width="50" height="50">');

    expect(resimDugumu(e).attrs.width).toBeNull();
  });

  it("KENDİ genişliğimiz okunuyor ve çiziliyor", () => {
    const e = kur('<img src="' + BIZIM + '" data-width="50">');

    expect(resimDugumu(e).attrs.width).toBe(50);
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
    for (const kotu of ["0", "5", "101", "99999", "abc", "-50"]) {
      const e = kur('<img src="' + BIZIM + '" data-width="' + kotu + '">');
      expect(resimDugumu(e).attrs.width).toBeNull();
      e.destroy();
    }
    editor = null;
  });

  it("resim PARAGRAFIN İÇİNDE duruyor, belgenin çocuğu değil", () => {
    // Blok olduğunda kendi satırını kaplıyordu: yanına boşluk
    // konamıyor, imleçle itilemiyor, önündeki harf silinemiyordu.
    // Satır içi olunca bir KARAKTER gibi davranıyor.
    const e = kur('<img src="' + BIZIM + '">');

    const json = e.getJSON();
    expect(json.content[0].type).toBe("paragraph");
    expect(json.content[0].content[0].type).toBe("image");
  });

  it("resmin YANINA metin yazılabiliyor", () => {
    // Kullanıcının istediği şey tam olarak buydu: boşlukla sağa it,
    // sil tuşuyla geri çek.
    const e = kur('<p>once <img src="' + BIZIM + '"> sonra</p>');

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
    const ust = Number(/MaxImageWidth = (\d+)/.exec(go)[1]);

    expect(RESIM_MIN).toBe(alt);
    expect(RESIM_MAX).toBe(ust);
  });
});

describe("yükleme", () => {
  // sahteGorunum, ProseMirror görünümünün sınanan kadarı: şema ve
  // işlem gönderme.
  function sahteGorunum(e) {
    const gonderilen = [];
    return {
      state: e.state,
      dispatch(tr) {
        gonderilen.push(tr);
        e.view.dispatch(tr);
        this.state = e.state;
      },
      gonderilen,
    };
  }

  it("başarılı yükleme gövdeye ADRESİ koyuyor", async () => {
    const e = kur("<p>metin</p>");
    const g = sahteGorunum(e);

    installFetch((path) => {
      if (path.endsWith("/images")) {
        return ok({ id: "6512a1b2c3d4e5f6a7b8c9d0", src: BIZIM });
      }
      return ok({});
    });

    const bildirimler = [];
    await resimleriYukle(g, "n1", [dosya("a.png")], (d) =>
      bildirimler.push(d),
    );

    expect(e.getHTML()).toContain(BIZIM);
    expect(bildirimler.at(-1)).toBeNull();
  });

  it("YÜKLEME BAŞARISIZSA gövde DEĞİŞMİYOR", async () => {
    // Tersi sıra — önce yer tutucu, sonra yükleme — başarısızlıkta
    // gövdede kırık bir resim bırakırdı ve o gövde oto-kayıtla
    // sunucuya giderdi (07 design → karar 15).
    const e = kur("<p>metin</p>");
    const once = e.getHTML();
    const g = sahteGorunum(e);

    installFetch(() => ({
      status: 400,
      body: { code: "file.too_large", message: "Dosya en fazla 10 MB olabilir." },
    }));

    const bildirimler = [];
    await resimleriYukle(g, "n1", [dosya("a.png")], (d) =>
      bildirimler.push(d),
    );

    expect(e.getHTML()).toBe(once);
    expect(e.getHTML()).not.toContain("<img");

    // Sebep kullanıcıya SÖYLENİYOR.
    const son = bildirimler.at(-1);
    expect(son.tur).toBe("hata");
    expect(son.mesaj).toContain("10 MB");
  });

  it("panodaki resim dosyaları ayıklanıyor", () => {
    const pano = {
      files: [dosya("a.png"), dosya("b.txt", "text/plain"), dosya("c.jpg", "image/jpeg")],
    };

    const cikan = resimDosyalari(pano);
    expect(cikan.length).toBe(2);
    expect(cikan[0].name).toBe("a.png");
    expect(cikan[1].name).toBe("c.jpg");
  });
});

// dosya, panodan gelmiş gibi duran bir dosya üretir.
function dosya(ad, tip = "image/png") {
  return new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], ad, { type: tip });
}

describe("eski blok resimlerin göçü", () => {
  // Resim önce BLOK bir düğümdü ve belgenin doğrudan çocuğu olarak
  // saklandı. Satır içi hâline geçince o kayıtlar şemaya uymuyor:
  // editör onları sessizce ATIYOR ve kullanıcı resimlerinin
  // kaybolduğunu görüyor.

  const ESKI = {
    type: "doc",
    content: [
      { type: "paragraph", content: [{ type: "text", text: "metin" }] },
      { type: "image", attrs: { src: BIZIM, alt: "sema" } },
    ],
  };

  it("blok resim PARAGRAFA alınıyor", () => {
    const yeni = resimleriSatirIciYap(ESKI);

    expect(yeni.content[1].type).toBe("paragraph");
    expect(yeni.content[1].content[0].type).toBe("image");
    expect(yeni.content[1].content[0].attrs.src).toBe(BIZIM);
    expect(yeni.content[1].content[0].attrs.alt).toBe("sema");

    // Metin paragrafına DOKUNULMUYOR.
    expect(yeni.content[0]).toEqual(ESKI.content[0]);
  });

  it("göçen resim editöre YÜKLENEBİLİYOR", () => {
    // Asıl sınanan bu: dönüşümden geçmeyen belge yüklenince resim
    // kayboluyor.
    const e = kur(resimleriSatirIciYap(ESKI));

    expect(resimDugumu(e)).not.toBeNull();
    expect(e.getHTML()).toContain(BIZIM);
  });

  it("eski resmin HİZASI paragrafa taşınıyor", () => {
    // Ortalanmış bir resim ortalanmış kalıyor.
    const yeni = resimleriSatirIciYap({
      type: "doc",
      content: [
        { type: "image", attrs: { src: BIZIM, textAlign: "center" } },
      ],
    });

    expect(yeni.content[0].attrs.textAlign).toBe("center");
    expect(yeni.content[0].content[0].attrs.textAlign).toBeUndefined();
  });

  it("resmi olmayan belgeye DOKUNMUYOR", () => {
    const duz = { type: "doc", content: [{ type: "paragraph" }] };
    expect(resimleriSatirIciYap(duz)).toBe(duz);
  });
});
