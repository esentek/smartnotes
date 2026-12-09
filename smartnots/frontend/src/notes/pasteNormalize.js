// Yapıştırılan içeriğin biçimlerini sunucunun kabul ettiği hâle çeviren
// saf dönüşüm.

import { Fragment, Slice } from "@tiptap/pm/model";

import { boyutNormalle, renkNormalle } from "./editorSchema.js";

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

  const duzeltilmis = Array.isArray(json) ? json.map(dugum) : dugum(json);

  return new Slice(
    Fragment.fromJSON(schema, duzeltilmis),
    slice.openStart,
    slice.openEnd,
  );
}

function dugum(n) {
  if (!n || typeof n !== "object") return n;

  const out = { ...n };
  if (Array.isArray(n.marks)) out.marks = n.marks.map(isaret).filter(Boolean);
  if (Array.isArray(n.content)) out.content = n.content.map(dugum);
  return out;
}

function isaret(m) {
  if (!m || typeof m !== "object") return m;

  if (m.type === "textStyle") {
    const attrs = {
      ...m.attrs,
      color: renkNormalle(m.attrs?.color),
      fontSize: boyutNormalle(m.attrs?.fontSize),
    };

    // Çevrilemeyen değerler `null` döndü ve nitelik olarak kalkıyor.
    // Hiçbir niteliği kalmadıysa işaretin kendisi de atılıyor: boş bir
    // `textStyle` belgede yer kaplayıp hiçbir şey yapmıyor.
    if (!attrs.color && !attrs.fontSize && !attrs.fontFamily) return null;
    return { ...m, attrs };
  }

  if (m.type === "highlight") {
    const renk = renkNormalle(m.attrs?.color);
    if (!renk) return null;
    return { ...m, attrs: { ...m.attrs, color: renk } };
  }

  return m;
}
