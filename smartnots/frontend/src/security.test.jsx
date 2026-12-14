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

import { LanguageNoteView } from "./notes/LanguageNoteView.jsx";

const SOURCE = path.join(process.cwd(), "src");

// ALLOWED_STORE, tarayıcı deposuna yazmasına izin verilen dosyalar ve her
// birinin kullanabileceği anahtarlar.
//
// ADR-0027 kural 30 JETONU yasaklıyor, deponun kendisini değil. Liste
// burada tek yerde duruyor: aşağıdaki iki test de onu okuyor — biri
// listede olmayan dosyayı, öteki listede olan dosyanın ne sakladığını
// sınırlıyor.
const ALLOWED_STORE = {
  "src/ui/theme.js": ['"smartnots.tema"'],
  "src/ui/sidebarWidth.js": [
    '"smartnots.headerCollapsed"',
    '"smartnots.sidebarCollapsed"',
    '"smartnots.sidebarWidth"',
    '"smartnots.tagsCollapsed"',
    '"smartnots.tagsWidth"',
  ],
};

// sourceFiles, src/ altındaki üretim dosyalarını döner.
// Test dosyaları HARİÇ: onlar yasaklı deseni anlatmak için yazıyor.
function sourceFiles(dir = SOURCE, out = []) {
  for (const signIn of fs.readdirSync(dir, { withFileTypes: true })) {
    const exact = path.join(dir, signIn.name);
    if (signIn.isDirectory()) {
      if (signIn.name === "test") continue;
      sourceFiles(exact, out);
      continue;
    }
    if (!/\.(js|jsx)$/.test(signIn.name)) continue;
    if (/\.test\.(js|jsx)$/.test(signIn.name)) continue;
    out.push(exact);
  }
  return out;
}

const files = sourceFiles();

function read(file) {
  return fs.readFileSync(file, "utf8");
}

function shortcut(file) {
  return path.relative(process.cwd(), file).split(path.sep).join("/");
}

describe("kaynak ağacı taraması", () => {
  it("taranacak dosya bulur", () => {
    // Tarama boş geçerse bu testler hiçbir şey sınamaz.
    expect(files.length).toBeGreaterThan(5);
  });

  it("dangerouslySetInnerHTML ve innerHTML hiçbir yerde geçmez", () => {
    // İSTİSNASI YOK (ADR-0027 kural 16). İlk sürümde bu yüzden depolanmış
    // bir XSS açığı vardı: kullanıcı metni HTML olarak çiziliyordu ve
    // paylaşım yoluyla başka hesapların tarayıcısında çalışıyordu.
    const violations = files.filter((d) => {
      const k = read(d);
      return k.includes("dangerouslySetInnerHTML") || k.includes("innerHTML");
    });

    expect(violations.map(shortcut)).toEqual([]);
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
    const allowed = new Set(Object.keys(ALLOWED_STORE));

    const forbidden = /localStorage|sessionStorage|document\.cookie/;
    const violations = files.filter(
      (d) => !allowed.has(shortcut(d)) && forbidden.test(read(d)),
    );

    expect(violations.map(shortcut)).toEqual([]);
  });

  it("depoya izinli dosyalar jetonla ilgili hiçbir şey tutmaz", () => {
    // İzin dar: bu dosyalar bir sayı ve bir tema adı saklıyor. Jeton,
    // oturum ya da kullanıcı kimliğine dair bir kelime geçerse izin
    // geçersiz.
    for (const [path, expected] of Object.entries(ALLOWED_STORE)) {
      const file = files.find((d) => shortcut(d) === path);
      expect(file, path + " bulunamadı").toBeTruthy();

      const text = read(file);

      expect(
        /token|jeton|session|oturum|password|şifre|email|auth/i.test(text),
        path + " jetonla ilgili bir kelime taşıyor",
      ).toBe(false);

      // Kullandığı anahtarlar TEK TEK sayılı. Desen değil liste: yeni
      // bir anahtar eklenirse bu test kırmızıya düşsün ve biri bakmak
      // zorunda kalsın.
      //
      // Deseni `[a-zA-Z.]+` ile serbest bırakmak da bir seçenekti —
      // reddedildi: o zaman "smartnots." ile başlayan her şey sessizce
      // geçerdi ve bu testin tek işi tam olarak sessiz geçişi engellemek.
      const keys = text.match(/"smartnots\.[a-zA-Z.]+"/g) || [];
      expect([...new Set(keys)].sort(), path).toEqual(expected);
    }
  });

  it("eski getToken / setToken fonksiyonları kaldırılmıştır", () => {
    // İlk sürüm jetonu localStorage'da tutuyordu ve aynı sürümdeki HTML
    // enjeksiyonu açığı onu okuyabiliyordu (ADR-0029).
    const violations = files.filter((d) => /getToken|setToken/.test(read(d)));

    expect(violations.map(shortcut)).toEqual([]);
  });

  it("Authorization başlığı istemciden elle eklenmez", () => {
    // Tarayıcı çerezi kendisi ekliyor. Başlık yolu tarayıcı DIŞI
    // istemciler için duruyor; web istemcisi onu kullanmıyor.
    const violations = files.filter((d) =>
      /Authorization|Bearer /.test(read(d)),
    );

    expect(violations.map(shortcut)).toEqual([]);
  });

  it("fetch yalnız api/client.js içinde çağrılır", () => {
    // 401 dalı TEK MERKEZDE olmak zorunda. Başka bir dosya doğrudan
    // fetch çağırsaydı o istek oturum sönmesini karşılamaz ve kullanıcının
    // yazdığı sessizce kaybolurdu (spec → "İstemci oturum sönmesini tek
    // yerde karşılar").
    const allowed = "src/api/client.js";
    const violations = files.filter(
      (d) => read(d).includes("fetch(") && !shortcut(d).endsWith(allowed),
    );

    expect(violations.map(shortcut)).toEqual([]);
  });

  it("her istek credentials: include taşır", () => {
    // Bu satır olmazsa tarayıcı oturum çerezini göndermez ve her istek
    // 401 alır.
    const client = read(path.join(SOURCE, "api", "client.js"));
    expect(client).toContain('credentials: "include"');
  });

  it("dış bağlantılar rel taşır", () => {
    // target="_blank" kullanan her yerde rel="noopener noreferrer"
    // olmalı (ADR-0027 kural 19).
    for (const d of files) {
      const k = read(d);
      if (!k.includes('target="_blank"')) continue;
      expect(k, shortcut(d)).toContain('rel="noopener noreferrer"');
    }
  });
});

// DİL NOTU AYRI SINANIYOR: içeriği kullanıcının DİL MODELİNDEN geliyor,
// yani uygulamanın hiç görmediği bir kaynaktan. Gövde en azından
// uygulamanın kendi editöründen geçiyor; dil notu geçmiyor.
describe("dil notu güvenilmeyen içerik taşıyor", () => {
  const badTexts = [
    '<img src=x onerror="alert(1)">',
    "<script>alert(1)</script>",
    '<a href="javascript:alert(1)">tıkla</a>',
    "<svg onload=alert(1)>",
  ];

  it("işaretleme görünümlü içerik DÜZ YAZI olarak kalıyor", () => {
    for (const bad of badTexts) {
      const { container, unmount } = render(
        <LanguageNoteView
          form={{
            schemaId: "sentence",
            text: bad,
            meaning: bad,
            fieldOrder: ["text", "meaning"],
            entries: [{ title: bad, question: bad, answer: bad }],
          }}
        />,
      );

      // Metin GÖRÜNÜYOR ama çizime dönmüyor.
      expect(container.querySelector("img")).toBeNull();
      expect(container.querySelector("script")).toBeNull();
      expect(container.querySelector("svg")).toBeNull();
      expect(container.querySelector("a")).toBeNull();
      expect(container.textContent).toContain(bad);

      unmount();
    }
  });

  it("grup başlığı da düz yazı olarak kalıyor", () => {
    const bad = "<img src=x onerror=alert(1)>";
    const { container } = render(
      <LanguageNoteView
        form={{
          schemaId: "sentence",
          text: "a",
          fieldOrder: ["text"],
          entries: [{ question: "s", answer: "c" }],
          groups: [{ title: bad, questions: ["s"] }],
        }}
      />,
    );

    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toContain(bad);
  });
});
