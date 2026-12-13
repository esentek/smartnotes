// Gövdedeki açıklama işaretleri üzerine saf sorgular.
//
// Hiçbiri belgeyi DEĞİŞTİRMİYOR ve hiçbiri React bilmiyor: hepsi bir
// ProseMirror belgesi alıp bir cevap veriyor. Arayüz kararları (düğme
// pasif mi, onay penceresi çıkacak mı) bu cevaplara dayanıyor ve
// böylece tarayıcı olmadan sınanabiliyor.

import { ANNOTATION_MARK } from "./editorSchema.js";

// aciklamaIsareti, metin düğümünün taşıdığı açıklama işaretini verir.
function annotationMark(node) {
  if (!node.isText) return null;
  return node.marks.find((m) => m.type.name === ANNOTATION_MARK) || null;
}

// kesisiyorMu, seçilen aralıkta açıklamalı metin olup olmadığını söyler.
//
// NİÇİN GEREKİYOR: aynı metin iki açıklamaya ait olamıyor (şema
// seviyesinde). Var olanın üstüne yeni açıklama konulursa ProseMirror
// eskisini SESSİZCE siler. Sessiz silme reddetmekten kötü, o yüzden
// kesişen seçimde düğme pasif kalıyor (07 design → karar 7).
//
// ÖRTÜŞME AÇIKÇA ÖLÇÜLÜYOR ama bunun bir hatayı önlediği
// KANITLANAMADI. Ölçüm kaldırılıp her açıklamalı düğüm kesişme
// sayıldığında testler yeşil kaldı: `nodesBetween` sıfır uzunlukta
// örtüşen düğümü zaten vermiyor ve işaret her zaman bir metin
// düğümünün TAMAMINI kapsıyor, yani düğüm sınırı işaret sınırına
// eşit.
//
// Yine de duruyor: iki satır, niyeti okunur kılıyor ve
// `nodesBetween`'in sınır davranışına bağımlı olmaktan çıkarıyor.
// Yorum da olduğu gibi yazılıyor — "bu kontrol şu hatayı önlüyor"
// demek, deneyle doğrulanmamış bir iddia olurdu.
export function kesisiyorMu(doc, from, to) {
  let kesisti = false;

  doc.nodesBetween(from, to, (node, pos) => {
    if (kesisti) return false;
    if (!annotationMark(node)) return;

    const head = Math.max(pos, from);
    const last = Math.min(pos + node.nodeSize, to);
    if (last > head) kesisti = true;
  });

  return kesisti;
}

// seciliMetin, seçilen aralığın düz metnini verir.
//
// Blok sınırları SATIR SONU oluyor: iki paragrafı birden seçen
// kullanıcının metni tek satıra yapışmasın. Sunucu bu metni yalnız
// GÖSTERİM için saklıyor — konum bulmaya yaramıyor (07 design → karar
// 12).
export function selectedText2(doc, from, to) {
  return doc.textBetween(from, to, "\n", " ");
}

// aciklamaAraliklari, belgedeki her açıklamanın kapladığı aralığı verir.
//
// Bir açıklama birden çok metin düğümüne yayılabiliyor: işaretli
// cümlenin ortasındaki kalın kelime ayrı bir düğüm oluyor, iki paragrafa
// yayılan açıklamanın her paragrafı ayrı. O yüzden aralık en küçük
// başlangıç ve en büyük bitiş olarak toplanıyor.
export function annotationRanges(doc) {
  const harita = new Map();

  doc.descendants((node, pos) => {
    const m = annotationMark(node);
    if (!m || !m.attrs.id) return;

    const head = pos;
    const last = pos + node.nodeSize;
    const v = harita.get(m.attrs.id);

    if (!v) harita.set(m.attrs.id, { head, last });
    else
      harita.set(m.attrs.id, {
        head: Math.min(v.head, head),
        last: Math.max(v.last, last),
      });
  });

  return harita;
}

// aciklamaKimlikleri, belgedeki açıklama kimlikleri.
export function annotationIDs(doc) {
  return [...annotationRanges(doc).keys()];
}

// gidenAciklamalar, bir işlem uygulandığında gövdeden TAMAMEN kalkacak
// açıklamaların kimlikleri.
//
// ÖNCE/SONRA KARŞILAŞTIRMASI yapılıyor, silinen aralık hesaplanmıyor.
// Sebebi: kullanıcının açıklamayı yok edebileceği yol bir değil —
// seçimi silmek, üstüne yazmak, kesmek, yapıştırmak, geri almak. Hepsini
// tek tek saymak her yeni yolda bir boşluk bırakırdı. İki belgedeki
// kimlik kümesinin farkı hepsini birden kapsıyor.
//
// KISMİ SİLME BURADA GÖRÜNMÜYOR ve bu kasıtlı: işaretin bir kısmı
// silindiğinde kimlik gövdede duruyor, yani onay istenmiyor
// (07 design → karar 8).
export function removedAnnotations(prevDoc, nextDoc) {
  const sonra = new Set(annotationIDs(nextDoc));
  return annotationIDs(prevDoc).filter((id) => !sonra.has(id));
}

// isaretTuru, bir açıklamanın gövdedeki işaretinin ne göstereceğini
// söyler (08 design → karar 2).
//
// ```
//   "yazi"     (i)   okunacak bir sey var
//   "etiket"    #    yalnizca baglanti noktasi
// ```
//
// İKİSİ BİRDEN varsa "yazi": etiket zaten kutunun içinde görünüyor,
// yazı ise ancak açılınca. İki ikon çizmek bir cümlenin sonunu iki
// küçük işaretle doldurmak olurdu.
//
// KAYIT GELMEMİŞSE de "yazi": açıklama yeni açılmış ve notun son hâli
// henüz tazelenmemiş olabilir. O aralıkta yazı eklemek en olağan devam.
export function markType(annotation) {
  if (!annotation) return "yazi";
  return (annotation.turns || []).length > 0 ? "yazi" : "etiket";
}
