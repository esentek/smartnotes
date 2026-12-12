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
// `bolumler` AYRI PARAMETRE ve İSTEĞE BAĞLI: bölüm listesi notun
// kaydında değil, ayrı koleksiyonda (ADR-0036, 10 design → karar 1).
// Gelmezse sayım bölümsüz bir not sayıyor — listeyi çekemeyen bir
// ekranda dökümün tamamen kaybolmasından iyi.
export function noteContents(note, body, bolumler) {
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

  // BÖLÜMLERİN İÇİNDEKİLERİ DE SAYILIYOR (`reading-notes` spec'i).
  //
  // Not silinince bölümleri de gidiyor; onay yalnız birinci sayfayı
  // sayarsa kullanıcı on bölümlük bir notu "boş" sanıp silebilir.
  //
  // Bölüm listesi GÖVDESİZ geliyor (10 design → karar 4), yani
  // bölümlerin yazı ve resim sayısı burada BİLİNMİYOR. Sayılan şey
  // bölüm SAYISI ve bölümlerin etiketleri — liste yanıtının taşıdığı
  // kadarı. Gövdeleri de saymak her bölüm için bir istek demekti ve
  // silme onayı on istek atmazdı.
  const sayfalar = bolumler || [];
  for (const s of sayfalar) {
    for (const e of (s && s.tags) || []) etiketler.add(e);
  }

  const out = {
    annotations: aciklamalar.length,
    turns: yazi,
    sections: sayfalar.length,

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
    out.sources === 0 &&
    out.sections === 0;

  return out;
}
