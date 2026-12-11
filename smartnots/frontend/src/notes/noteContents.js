// Bir notun NE TAŞIDIĞINI sayan saf fonksiyon. Ağ, React, tarayıcı —
// hiçbirini bilmiyor.

// resimSay, belge ağacındaki resim düğümlerini sayar.
//
// ÖZYİNELİ olmak zorunda: resimler artık SATIR İÇİ (07 düzeltmesi),
// yani paragrafların içinde duruyorlar. Yalnız en üst seviyeye
// bakmak bugün sıfır sayardı.
function resimSay(dugum) {
  if (!dugum || typeof dugum !== "object") return 0;

  let n = dugum.type === "image" ? 1 : 0;
  if (Array.isArray(dugum.content)) {
    for (const cocuk of dugum.content) n += resimSay(cocuk);
  }
  return n;
}

// noteContents, notun içindekilerin dökümünü çıkarır.
//
// NİÇİN VAR: silme onayı "bu not silinecek" diyordu ve kullanıcı neyi
// kaybettiğini ancak sildikten sonra öğreniyordu. Çöp kutusu yok
// (ADR-0010), yani o öğrenme geri dönüşsüz. Onayın NE GİDİYOR'u
// sayması gerekiyor.
//
// SAF FONKSİYON ve ayrı dosyada: pencerenin içinde yazılsaydı
// sayımın doğruluğu ancak pencere çizilerek sınanabilirdi.
//
// `body` AYRI PARAMETRE, `note.body` okunmuyor: kullanıcının ekranda
// gördüğü gövde henüz kaydedilmemiş olabilir ve sayım onu saymalı.
export function noteContents(note, body) {
  const aciklamalar = (note && note.annotations) || [];

  // ETİKETLER TEKİLLEŞTİRİLİYOR: aynı ad notun birkaç cümlesinde
  // birden olabilir ve kullanıcıya "5 etiket" demek yanıltıcı olurdu
  // — gözüyle gördüğü iki ad var.
  const etiketler = new Set();
  let yazi = 0;

  for (const a of aciklamalar) {
    yazi += ((a && a.turns) || []).length;
    for (const e of (a && a.tags) || []) etiketler.add(e);
  }

  const out = {
    annotations: aciklamalar.length,
    turns: yazi,

    // Sıra SABİT: `Set` ekleme sırasını koruyor ama o sıra gövdedeki
    // işaret sırası, kullanıcının beklediği sıra değil.
    tags: [...etiketler].sort((a, b) => a.localeCompare(b, "tr")),
    images: resimSay(body),
    sources: ((note && note.sources) || []).length,
  };

  // BOŞ NOT: sayılacak hiçbir şey yok, onay da döküm göstermiyor.
  // Boş bir notun silinmesinde kaybedilen şey yok; orada uzun bir
  // uyarı, gerçek uyarıları da değersizleştirirdi.
  out.empty =
    out.annotations === 0 &&
    out.turns === 0 &&
    out.tags.length === 0 &&
    out.images === 0 &&
    out.sources === 0;

  return out;
}
