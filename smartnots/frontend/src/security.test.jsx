// İstemci güvenlik kurallarını BÜTÜN kaynak ağacı üzerinde koşturan
// test. Arka uçtaki modules/arch_test.go'nun istemci karşılığı
// (ADR-0021, ADR-0027).
//
// UZANTISI `.jsx`: dosya artık metin taramasının yanında bir de ÇİZİM
// sınıyor (dil notu, güvenilmeyen içerik). Vitest ikisini de topluyor
// (`src/**/*.test.{js,jsx}`).

// Bu test kuralları metin üzerinde arıyor. Kaba bir yöntem ama etkili:
// ilk sürümdeki iki gerçek açığın ikisi de "kimse yazmaz" varsayımıyla
// doğmuştu. Varsayım yerine nöbetçi konuyor.

import fs from "node:fs";
import path from "node:path";
import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { DilNotuGorunumu } from "./notes/DilNotuGorunumu.jsx";

const KAYNAK = path.join(process.cwd(), "src");

// IZINLI_DEPO, tarayıcı deposuna yazmasına izin verilen dosyalar ve her
// birinin kullanabileceği anahtarlar.
//
// ADR-0027 kural 30 JETONU yasaklıyor, deponun kendisini değil. Liste
// burada tek yerde duruyor: aşağıdaki iki test de onu okuyor — biri
// listede olmayan dosyayı, öteki listede olan dosyanın ne sakladığını
// sınırlıyor.
const IZINLI_DEPO = {
  "src/ui/tema.js": ['"smartnots.tema"'],
  "src/ui/sidebarWidth.js": [
    '"smartnots.headerCollapsed"',
    '"smartnots.sidebarCollapsed"',
    '"smartnots.sidebarWidth"',
    '"smartnots.tagsCollapsed"',
    '"smartnots.tagsWidth"',
  ],
};

// kaynakDosyalari, src/ altındaki üretim dosyalarını döner.
// Test dosyaları HARİÇ: onlar yasaklı deseni anlatmak için yazıyor.
function kaynakDosyalari(dir = KAYNAK, out = []) {
  for (const giris of fs.readdirSync(dir, { withFileTypes: true })) {
    const tam = path.join(dir, giris.name);
    if (giris.isDirectory()) {
      if (giris.name === "test") continue;
      kaynakDosyalari(tam, out);
      continue;
    }
    if (!/\.(js|jsx)$/.test(giris.name)) continue;
    if (/\.test\.(js|jsx)$/.test(giris.name)) continue;
    out.push(tam);
  }
  return out;
}

const dosyalar = kaynakDosyalari();

function oku(dosya) {
  return fs.readFileSync(dosya, "utf8");
}

function kisaYol(dosya) {
  return path.relative(process.cwd(), dosya).split(path.sep).join("/");
}

describe("kaynak ağacı taraması", () => {
  it("taranacak dosya bulur", () => {
    // Tarama boş geçerse bu testler hiçbir şey sınamaz.
    expect(dosyalar.length).toBeGreaterThan(5);
  });

  it("dangerouslySetInnerHTML ve innerHTML hiçbir yerde geçmez", () => {
    // İSTİSNASI YOK (ADR-0027 kural 16). İlk sürümde bu yüzden depolanmış
    // bir XSS açığı vardı: kullanıcı metni HTML olarak çiziliyordu ve
    // paylaşım yoluyla başka hesapların tarayıcısında çalışıyordu.
    const ihlaller = dosyalar.filter((d) => {
      const k = oku(d);
      return k.includes("dangerouslySetInnerHTML") || k.includes("innerHTML");
    });

    expect(ihlaller.map(kisaYol)).toEqual([]);
  });

  it("jeton tarayıcı deposuna yazılmaz", () => {
    // ADR-0027 kural 30: JETON `localStorage`'a yazılmaz. Jeton HttpOnly
    // çerezde duruyor ve istemci ona erişemiyor.
    //
    // Kural jetonu yasaklıyor, tarayıcı deposunu değil. Bu test başta
    // deponun tamamını yasaklıyordu — o zaman depoya ihtiyaç duyan
    // hiçbir şey yoktu ve en katı biçim en ucuzuydu. Şimdi kenar çubuğu
    // genişliği saklanıyor (design → karar 18), bu yüzden kural ADR'nin
    // söylediği yere çekildi.
    //
    // İZİNLİ DOSYALAR TEK TEK yazılıyor, dizin ya da desenle değil: yeni
    // bir dosya depoya yazmaya başlarsa bu test kırmızıya düşsün ve biri
    // bakmak zorunda kalsın. Altındaki test her izinli dosyanın ne
    // sakladığını ayrıca sınırlıyor.
    //
    // İkincisi 09'dan sonra girdi: seçilen tema (`src/ui/tema.js`).
    const izinli = new Set(Object.keys(IZINLI_DEPO));

    const yasak = /localStorage|sessionStorage|document\.cookie/;
    const ihlaller = dosyalar.filter(
      (d) => !izinli.has(kisaYol(d)) && yasak.test(oku(d)),
    );

    expect(ihlaller.map(kisaYol)).toEqual([]);
  });

  it("depoya izinli dosyalar jetonla ilgili hiçbir şey tutmaz", () => {
    // İzin dar: bu dosyalar bir sayı ve bir tema adı saklıyor. Jeton,
    // oturum ya da kullanıcı kimliğine dair bir kelime geçerse izin
    // geçersiz.
    for (const [yol, beklenen] of Object.entries(IZINLI_DEPO)) {
      const dosya = dosyalar.find((d) => kisaYol(d) === yol);
      expect(dosya, yol + " bulunamadı").toBeTruthy();

      const metin = oku(dosya);

      expect(
        /token|jeton|session|oturum|password|şifre|email|auth/i.test(metin),
        yol + " jetonla ilgili bir kelime taşıyor",
      ).toBe(false);

      // Kullandığı anahtarlar TEK TEK sayılı. Desen değil liste: yeni
      // bir anahtar eklenirse bu test kırmızıya düşsün ve biri bakmak
      // zorunda kalsın.
      //
      // Deseni `[a-zA-Z.]+` ile serbest bırakmak da bir seçenekti —
      // reddedildi: o zaman "smartnots." ile başlayan her şey sessizce
      // geçerdi ve bu testin tek işi tam olarak sessiz geçişi engellemek.
      const anahtarlar = metin.match(/"smartnots\.[a-zA-Z.]+"/g) || [];
      expect([...new Set(anahtarlar)].sort(), yol).toEqual(beklenen);
    }
  });

  it("eski getToken / setToken fonksiyonları kaldırılmıştır", () => {
    // İlk sürüm jetonu localStorage'da tutuyordu ve aynı sürümdeki HTML
    // enjeksiyonu açığı onu okuyabiliyordu (ADR-0029).
    const ihlaller = dosyalar.filter((d) => /getToken|setToken/.test(oku(d)));

    expect(ihlaller.map(kisaYol)).toEqual([]);
  });

  it("Authorization başlığı istemciden elle eklenmez", () => {
    // Tarayıcı çerezi kendisi ekliyor. Başlık yolu tarayıcı DIŞI
    // istemciler için duruyor; web istemcisi onu kullanmıyor.
    const ihlaller = dosyalar.filter((d) =>
      /Authorization|Bearer /.test(oku(d)),
    );

    expect(ihlaller.map(kisaYol)).toEqual([]);
  });

  it("fetch yalnız api/client.js içinde çağrılır", () => {
    // 401 dalı TEK MERKEZDE olmak zorunda. Başka bir dosya doğrudan
    // fetch çağırsaydı o istek oturum sönmesini karşılamaz ve kullanıcının
    // yazdığı sessizce kaybolurdu (spec → "İstemci oturum sönmesini tek
    // yerde karşılar").
    const izinli = "src/api/client.js";
    const ihlaller = dosyalar.filter(
      (d) => oku(d).includes("fetch(") && !kisaYol(d).endsWith(izinli),
    );

    expect(ihlaller.map(kisaYol)).toEqual([]);
  });

  it("her istek credentials: include taşır", () => {
    // Bu satır olmazsa tarayıcı oturum çerezini göndermez ve her istek
    // 401 alır.
    const client = oku(path.join(KAYNAK, "api", "client.js"));
    expect(client).toContain('credentials: "include"');
  });

  it("dış bağlantılar rel taşır", () => {
    // target="_blank" kullanan her yerde rel="noopener noreferrer"
    // olmalı (ADR-0027 kural 19).
    for (const d of dosyalar) {
      const k = oku(d);
      if (!k.includes('target="_blank"')) continue;
      expect(k, kisaYol(d)).toContain('rel="noopener noreferrer"');
    }
  });
});

// DİL NOTU AYRI SINANIYOR: içeriği kullanıcının DİL MODELİNDEN geliyor,
// yani uygulamanın hiç görmediği bir kaynaktan. Gövde en azından
// uygulamanın kendi editöründen geçiyor; dil notu geçmiyor.
describe("dil notu güvenilmeyen içerik taşıyor", () => {
  const kotuMetinler = [
    '<img src=x onerror="alert(1)">',
    "<script>alert(1)</script>",
    '<a href="javascript:alert(1)">tıkla</a>',
    "<svg onload=alert(1)>",
  ];

  it("işaretleme görünümlü içerik DÜZ YAZI olarak kalıyor", () => {
    for (const kotu of kotuMetinler) {
      const { container, unmount } = render(
        <DilNotuGorunumu
          form={{
            schemaId: "sentence",
            text: kotu,
            meaning: kotu,
            fieldOrder: ["text", "meaning"],
            entries: [{ title: kotu, question: kotu, answer: kotu }],
          }}
        />,
      );

      // Metin GÖRÜNÜYOR ama çizime dönmüyor.
      expect(container.querySelector("img")).toBeNull();
      expect(container.querySelector("script")).toBeNull();
      expect(container.querySelector("svg")).toBeNull();
      expect(container.querySelector("a")).toBeNull();
      expect(container.textContent).toContain(kotu);

      unmount();
    }
  });

  it("grup başlığı da düz yazı olarak kalıyor", () => {
    const kotu = "<img src=x onerror=alert(1)>";
    const { container } = render(
      <DilNotuGorunumu
        form={{
          schemaId: "sentence",
          text: "a",
          fieldOrder: ["text"],
          entries: [{ question: "s", answer: "c" }],
          groups: [{ title: kotu, questions: ["s"] }],
        }}
      />,
    );

    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toContain(kotu);
  });
});
