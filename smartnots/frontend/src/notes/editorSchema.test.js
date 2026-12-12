// İstemci beyaz listesinin sunucudakiyle aynı olduğunu sınar.

import { readFileSync } from "node:fs";
import { resolve } from "node:path";

import { describe, expect, it } from "vitest";

import {
  ACIKLAMA_ISARETI,
  BOLUM_REFERANSI,
  BolumReferansi,
  BOYUTLAR,
  BOYUT_ALT,
  BOYUT_UST,
  RENKLER,
  VURGULAR,
  YAZI_TIPLERI,
  boyutNormalle,
  renkNormalle,
} from "./editorSchema.js";

// Sunucunun beyaz listesi Go tarafında. İKİSİ AYNI OLMAK ZORUNDA:
// istemci sunucunun tanımadığı bir biçim üretirse o biçim kayıt
// sırasında sessizce atılıyor ve kullanıcı yazdığının kaybolduğunu
// görüyor.
//
// Dosya METİN OLARAK okunuyor çünkü Go kodu JavaScript'ten
// çağrılamıyor. Kaba ama tam da kaçması istenen şeyi yakalıyor: biri
// listeyi tek tarafta değiştirirse bu test kırmızıya düşüyor.
const GO = readFileSync(
  resolve(
    __dirname,
    "../../../backend/modules/notes/internal/domain/document.go",
  ),
  "utf8",
);

// goKumesi, Go dosyasındaki bir `map[string]bool` sabitinin
// anahtarlarını döndürür.
//
// Satır satır okunuyor, tek bir düzenli ifadeyle değil: anahtarların
// içinde kaçışlı tırnak olabiliyor (Times New Roman gibi) ve onu tek
// bir ifadeyle doğru yakalamak kırılgan. Her satırdaki anahtar geçerli
// bir JSON dizesi olduğu için çözümü JSON'a bırakıyoruz.
function goKumesi(ad) {
  const blok = GO.split("var " + ad + " = map[string]bool{")[1];
  if (!blok) throw new Error(ad + " kümesi Go dosyasında bulunamadı");

  const kume = new Set();
  for (const satir of blok.split("}")[0].split("\n")) {
    const t = satir.trim();
    if (!t.startsWith('"')) continue;

    const son = t.lastIndexOf('"');
    if (son <= 0) continue;
    kume.add(JSON.parse(t.slice(0, son + 1)));
  }
  return kume;
}

describe("istemci ve sunucu beyaz listesi", () => {
  it("yazı tipleri aynı", () => {
    const sunucu = goKumesi("izinliYaziTipleri");
    const istemci = new Set(YAZI_TIPLERI.map((y) => y.deger));

    expect([...istemci].sort()).toEqual([...sunucu].sort());
  });

  it("hazır boyutlar sunucunun ARALIĞININ içinde", () => {
    // Boyut sabit liste değil aralık: istemcinin hazır değerleri
    // sunucuya dokunmadan genişleyebiliyor. Sınanan şey listenin
    // aynılığı değil, hepsinin aralığa SIĞMASI.
    const alt = Number(/minYaziBoyutu = (\d+)/.exec(GO)[1]);
    const ust = Number(/maxYaziBoyutu = (\d+)/.exec(GO)[1]);

    expect(BOYUTLAR.length).toBeGreaterThan(0);
    for (const b of BOYUTLAR) {
      expect(b).toMatch(/^\d+px$/);

      const n = Number(b.replace("px", ""));
      expect(n).toBeGreaterThanOrEqual(alt);
      expect(n).toBeLessThanOrEqual(ust);
    }
  });

  it("renkler sunucunun kabul ettiği biçimde", () => {
    // Sunucu sabit bir renk listesi tutmuyor, `#rrggbb` BİÇİMİNİ
    // doğruluyor — yani kullanıcının seçtiği her renk geçiyor ve
    // `url(...)`, `expression(...)` gibi serbest CSS geçmiyor.
    //
    // Hazır kutucukların da o biçimde olması gerekiyor, yoksa
    // tıklandığında sessizce atılırlardı.
    const hepsi = [...RENKLER, ...VURGULAR];

    expect(hepsi.length).toBeGreaterThan(0);
    for (const renk of hepsi) {
      expect(renk).toMatch(/^#[0-9a-f]{6}$/);
    }
  });

  it("sunucunun düğüm listesi istemcinin kapattıklarını içermiyor", () => {
    // StarterKit'te açık gelen ama beyaz listede OLMAYAN düğümler
    // editörde kapatılıyor. Açık kalsalardı kullanıcı onları yazar,
    // kayıtta sessizce kaybolurlardı.
    //
    // BAŞLIK, ALINTI VE KOD BLOĞU ARTIK AÇIK: yapıştırılan makalenin
    // yapısı onlarda duruyordu ve düz paragrafa düşmeleri bilgi
    // kaybıydı. Kapalı kalanlar bir makalede bilgi taşımayanlar.
    const dugumler = goKumesi("izinliDugumler");

    for (const kapali of ["horizontalRule", "table", "tableRow"]) {
      expect(dugumler.has(kapali)).toBe(false);
    }
    for (const yeni of [
      "heading",
      "blockquote",
      "codeBlock",
      "taskList",
      "taskItem",

      // RESİM ARTIK AÇIK (ADR-0033). Önce bu satır `kapali`
      // listesindeydi: gövde resim taşıyamıyordu.
      "image",
    ]) {
      expect(dugumler.has(yeni)).toBe(true);
    }
    for (const acik of [
      "paragraph",
      "text",
      "bulletList",
      "orderedList",
      "listItem",
    ]) {
      expect(dugumler.has(acik)).toBe(true);
    }
  });

  it("açıklama işaretinin ADI iki tarafta aynı", () => {
    // Bu işaret `goKumesi` ile okunamıyor: sunucuda beyaz listeye
    // tırnaklı bir dize değil `markAnnotation` SABİTİ yazılı — ad üç
    // yerde geçtiği için orada sabite çıkarılmış.
    //
    // O yüzden sabitin DEĞERİ okunuyor. Ad iki tarafta aynı olmazsa
    // istemcinin koyduğu işaret kayıt sırasında beyaz listeden geçmez
    // ve sessizce atılır: kullanıcı noktalı çizgiyi görür, kaydedip
    // yenileyince gitmiş olur.
    const m = /markAnnotation = "([a-zA-Z]+)"/.exec(GO);
    expect(m).not.toBeNull();
    expect(ACIKLAMA_ISARETI).toBe(m[1]);
  });

  it("açıklama işareti sunucunun beyaz listesinde", () => {
    // Adın aynı olması yetmiyor; işaretin listede olması da gerekiyor.
    //
    // YORUM SATIRLARI AYIKLANIYOR. İlk hâli `toContain` ile arıyordu ve
    // deneyle görüldü: satır `// markAnnotation: true,` hâline
    // getirildiğinde — yani işaret beyaz listeden ÇIKARILDIĞINDA — test
    // yeşil kalıyordu, çünkü yorumun içinde de o metin var.
    const blok = GO.split("var izinliIsaretler = map[string]bool{")[1];
    expect(blok).toBeTruthy();

    const satirlar = blok
      .split("}")[0]
      .split("\n")
      .map((t) => t.trim())
      .filter((t) => t && !t.startsWith("//"));

    expect(satirlar.some((t) => t.startsWith("markAnnotation:"))).toBe(true);
  });

  it("bölüm referansı işaretinin ADI iki tarafta aynı", () => {
    // Açıklama işaretiyle aynı sebep: sunucuda beyaz listeye tırnaklı
    // bir dize değil `markSectionRef` SABİTİ yazılı, o yüzden sabitin
    // DEĞERİ okunuyor.
    //
    // Ad iki tarafta aynı olmazsa istemcinin koyduğu referans kayıt
    // sırasında beyaz listeden geçmez: kullanıcı kesik çizgiyi görür,
    // kaydedip yenileyince referans gitmiş olur.
    const m = /markSectionRef = "([a-zA-Z]+)"/.exec(GO);
    expect(m).not.toBeNull();
    expect(BOLUM_REFERANSI).toBe(m[1]);
  });

  it("bölüm referansı sunucunun beyaz listesinde", () => {
    // Adın aynı olması yetmiyor; işaretin listede olması da gerekiyor.
    // Yorum satırları ayıklanıyor — açıklama işaretinde deneyle
    // görülmüştü: satır yoruma çevrildiğinde, yani işaret listeden
    // ÇIKARILDIĞINDA, `toContain` ile arayan test yeşil kalıyordu.
    const blok = GO.split("var izinliIsaretler = map[string]bool{")[1];
    expect(blok).toBeTruthy();

    const satirlar = blok
      .split("}")[0]
      .split("\n")
      .map((t) => t.trim())
      .filter((t) => t && !t.startsWith("//"));

    expect(satirlar.some((t) => t.startsWith("markSectionRef:"))).toBe(true);
  });

  it("bölüm referansının NİTELİK ADI iki tarafta aynı", () => {
    // İstemci `sectionId` yazıp sunucu başka bir ad bekliyorsa nitelik
    // çözülmez, işaret niteliksiz kalır ve sunucu onu ATAR — referans
    // sessizce kaybolur.
    //
    // Sunucu tarafında ad JSON etiketinde yazılı.
    expect(GO).toMatch(/json:"sectionId,omitempty"/);

    const sema = BolumReferansi.config.addAttributes();
    expect(Object.keys(sema)).toEqual(["sectionId"]);
  });

  it("bölüm referansı `link` işaretini yeniden kullanmıyor", () => {
    // Karar: iç referans bağlantı işaretiyle taşınmıyor (ADR-0036).
    // Birisi kolay yola sapıp referansı `link` olarak üretirse bu test
    // kırmızıya düşmüyor — ama ad ayrı kaldığı sürece iki işaret
    // karışmıyor. Burada sınanan şey ikisinin AYRI olduğu.
    expect(BOLUM_REFERANSI).not.toBe("link");
    expect(BOLUM_REFERANSI).not.toBe(ACIKLAMA_ISARETI);
  });

  it("sunucunun işaret listesi araç çubuğunu karşılıyor", () => {
    const isaretler = goKumesi("izinliIsaretler");

    for (const gereken of [
      "bold",
      "italic",
      "underline",
      "strike",
      "textStyle",
      "highlight",
      "link",
    ]) {
      expect(isaretler.has(gereken)).toBe(true);
    }
  });
});

describe("yapıştırma normalleştirme", () => {
  it("rgb rengi altılık koda çeviriyor", () => {
    // Web sayfasından kopyalanan metin rengi böyle geliyor ve sunucu
    // yalnız #rrggbb kabul ediyordu; çevrilmezse kayıt sırasında
    // SESSİZCE atılıyordu.
    expect(renkNormalle("rgb(14, 116, 144)")).toBe("#0e7490");
    expect(renkNormalle("rgba(255, 0, 0, 0.5)")).toBe("#ff0000");
    expect(renkNormalle("rgb(0,0,0)")).toBe("#000000");
  });

  it("kısa altılık kodu uzatıyor", () => {
    expect(renkNormalle("#abc")).toBe("#aabbcc");
  });

  it("zaten doğru olanı bozmuyor", () => {
    expect(renkNormalle("#0E7490")).toBe("#0e7490");
  });

  it("çevrilemeyeni null döndürüyor", () => {
    // Yanlış bir renge dönüştürmek, kaybetmekten beter.
    for (const kotu of [
      "url(javascript:alert(1))",
      "var(--x)",
      "red",
      "",
      null,
      undefined,
    ]) {
      expect(renkNormalle(kotu)).toBeNull();
    }
  });

  it("ondalık boyutu yuvarlıyor", () => {
    // Web sayfalarından 13.3333px gibi değerler geliyor.
    expect(boyutNormalle("13.3333px")).toBe("13px");
    expect(boyutNormalle("16.8px")).toBe("17px");
  });

  it("aralık dışını kırpıyor", () => {
    // 200px yapıştıran kullanıcının "büyük olsun" niyeti belli;
    // atmak yerine sınıra çekiliyor.
    expect(boyutNormalle("200px")).toBe(BOYUT_UST + "px");
    expect(boyutNormalle("2px")).toBe(BOYUT_ALT + "px");
  });

  it("px olmayan birimi reddediyor", () => {
    for (const kotu of ["2em", "150%", "calc(10px*9)", "16", "", null]) {
      expect(boyutNormalle(kotu)).toBeNull();
    }
  });
});
