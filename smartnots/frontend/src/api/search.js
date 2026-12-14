// Arama ucunun istemci tarafı.

import { request } from "./client.js";

// search, arama ucu.
//
// `/notes` ALTINDA: aradığı şey notlar — notun adı, gövdesi ve
// açıklamaları. Etiket araması BURADA DEĞİL, `tags.list()` ile
// yapılıyor: var olan uç zaten bütün etiketleri sayılarıyla
// döndürüyor ve ikinci bir yol açmak aynı işi iki yere bölerdi
// (09 design → karar 6).
export const search = {
  // notlar, bir kapsamda arar.
  //
  // Üç parametre de SORGU DİZİSİNDE: aranan söz kullanıcının yazdığı
  // serbest metin ve yolda taşınması adresi kaçışlı karakterlerle
  // doldururdu.
  //
  // `limit` verilmezse sunucu sekiz satır döndürüyor — açılır listenin
  // gösterdiği sayı. Tam sayfa sonuç daha yükseğini istiyor.
  notes: (query, mode, limit) => {
    const p = new URLSearchParams({ q: query, mode: mode });
    if (limit) p.set("limit", String(limit));
    return request(`/notes/search?${p.toString()}`);
  },
};
