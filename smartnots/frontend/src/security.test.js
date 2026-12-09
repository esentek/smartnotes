// İstemci güvenlik kurallarını BÜTÜN kaynak ağacı üzerinde koşturan
// test. Arka uçtaki modules/arch_test.go'nun istemci karşılığı
// (ADR-0021, ADR-0027).

// Bu test kuralları metin üzerinde arıyor. Kaba bir yöntem ama etkili:
// ilk sürümdeki iki gerçek açığın ikisi de "kimse yazmaz" varsayımıyla
// doğmuştu. Varsayım yerine nöbetçi konuyor.

import fs from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";

const KAYNAK = path.join(process.cwd(), "src");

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
    // İZİNLİ DOSYA TEK TEK yazılıyor, dizin ya da desenle değil: yeni bir
    // dosya depoya yazmaya başlarsa bu test kırmızıya düşsün ve biri
    // bakmak zorunda kalsın. Altındaki test de izinli dosyanın ne
    // sakladığını ayrıca sınırlıyor.
    const izinli = new Set(["src/ui/sidebarWidth.js"]);

    const yasak = /localStorage|sessionStorage|document\.cookie/;
    const ihlaller = dosyalar.filter(
      (d) => !izinli.has(kisaYol(d)) && yasak.test(oku(d)),
    );

    expect(ihlaller.map(kisaYol)).toEqual([]);
  });

  it("depoya izinli dosya jetonla ilgili hiçbir şey tutmaz", () => {
    // İzin dar: o dosya yalnız bir sayı saklıyor. Jeton, oturum ya da
    // kullanıcı kimliğine dair bir kelime geçerse izin geçersiz.
    const dosya = dosyalar.find((d) => kisaYol(d) === "src/ui/sidebarWidth.js");
    expect(dosya).toBeTruthy();

    const metin = oku(dosya);

    expect(
      /token|jeton|session|oturum|password|şifre|email|auth/i.test(metin),
    ).toBe(false);

    // Kullandığı anahtarlar TEK TEK sayılı. Desen değil liste: üçüncü
    // bir anahtar eklenirse bu test kırmızıya düşsün ve biri bakmak
    // zorunda kalsın.
    //
    // İkincisi 06-zengin-metin'de girdi (sağ etiket rayının genişliği).
    // Deseni `[a-zA-Z.]+` ile serbest bırakmak da bir seçenekti —
    // reddedildi: o zaman "smartnots." ile başlayan her şey sessizce
    // geçerdi ve bu testin tek işi tam olarak sessiz geçişi engellemek.
    const anahtarlar = metin.match(/"smartnots\.[a-zA-Z.]+"/g) || [];
    expect([...new Set(anahtarlar)].sort()).toEqual([
      '"smartnots.sidebarCollapsed"',
      '"smartnots.sidebarWidth"',
      '"smartnots.tagsCollapsed"',
      '"smartnots.tagsWidth"',
    ]);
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
