// Yapıştırılan içeriğin biçimlerini sunucunun kabul ettiği hâle çeviren
// saf dönüşüm.

import { Fragment, Slice } from "@tiptap/pm/model";

import {
  ANNOTATION_MARK,
  normalizeSize,
  normalizeColor,
} from "./editorSchema.js";

// YAPISTIRMA YUZUNDEN VAR.
//
// Web sayfasından kopyalanan metin şöyle geliyor:
//
//   color:     "rgb(14, 116, 144)"      sunucu "#rrggbb" istiyor
//   font-size: "13.3333px"              sunucu tam sayı istiyor
//
// İkisi de beyaz listeden geçemiyordu. Sonuç: kullanıcı makaleyi
// yapıştırıyor, renkleri görüyor, kaydedip yenileyince GİTMİŞ oluyor.
// Sessizce kaybolan biçim en kötü hata türü — kullanıcı neyin yanlış
// gittiğini anlayamıyor.
//
// Düzeltme burada, yapıştırma anında: tek bir biçim saklanıyor ve
// sunucu listesi gevşemiyor.

// normalleBicimler, yapıştırılan parçanın işaretlerini düzeltir.
export function normalleBicimler(slice, schema) {
  const json = slice.content.toJSON();
  if (!json) return slice;

  const duzeltilmis = Array.isArray(json) ? json.map(node) : node(json);

  return new Slice(
    Fragment.fromJSON(schema, duzeltilmis),
    slice.openStart,
    slice.openEnd,
  );
}

function node(n) {
  if (!n || typeof n !== "object") return n;

  const out = { ...n };
  if (Array.isArray(n.marks)) out.marks = n.marks.map(mark).filter(Boolean);
  if (Array.isArray(n.content)) out.content = n.content.map(node);
  return out;
}

function mark(m) {
  if (!m || typeof m !== "object") return m;

  // AÇIKLAMA İŞARETİ DÜŞÜYOR, metin geliyor (07 design → karar 9).
  //
  // İşaret bir açıklama KAYDINA bağlı ve o kayıt yapıştırılan metinle
  // birlikte gelmiyor. İki ayrı şekilde bozardı:
  //
  //   başka nota yapıştırma    o notta o kimlikli açıklama yok;
  //                            sunucu işareti gövde kaydında siliyor
  //                            (gövde kazanır) — yani çizgi bir
  //                            kaydedişe kadar duruyor, sonra gidiyor
  //
  //   aynı nota yapıştırma     aynı kimlik İKİ ayrı aralıkta görünüyor;
  //                            sunucu bunu bölünmüş açıklama sayıp
  //                            kaydı reddediyor (ErrAnnotationSplit)
  //
  // İkisi de kullanıcıya "yazdığım kayboldu" ya da "kaydedilemiyor"
  // olarak görünürdü. Burada düşürmek ikisini de kaynakta kesiyor.
  if (m.type === ANNOTATION_MARK) return null;

  if (m.type === "textStyle") {
    const attrs = {
      ...m.attrs,
      color: normalizeColor(m.attrs?.color),
      fontSize: normalizeSize(m.attrs?.fontSize),
    };

    // Çevrilemeyen değerler `null` döndü ve nitelik olarak kalkıyor.
    // Hiçbir niteliği kalmadıysa işaretin kendisi de atılıyor: boş bir
    // `textStyle` belgede yer kaplayıp hiçbir şey yapmıyor.
    if (!attrs.color && !attrs.fontSize && !attrs.fontFamily) return null;
    return { ...m, attrs };
  }

  if (m.type === "highlight") {
    const color = normalizeColor(m.attrs?.color);
    if (!color) return null;
    return { ...m, attrs: { ...m.attrs, color: color } };
  }

  return m;
}
