// Etiket uçlarının istemci tarafı.

import { request } from "./client.js";

// tags, etiket uçları.
//
// `/notes` ALTINDA DEĞİL, kendi kökünde: etiket evrensel, yani bir
// notun ya da konu başlığının altında yaşamıyor (08 design → karar 3).
//
// Etiket TAKMA ve ÇIKARMA ise `notes` içinde: onlar bir açıklamaya
// dokunuyor ve sahiplik o açıklamanın notu üzerinden kontrol ediliyor.
export const tags = {
  // list, kullanıcının bütün etiketlerini eşleşme sayılarıyla getirir.
  //
  // Sıra sunucudan geliyor: çok kullanılan önce. İstemci yeniden
  // sıralamıyor, yoksa iki sıralama kuralı olurdu.
  list: () => request("/tags"),

  // get, bir etiketin bütün eşleşmelerini getirir.
  //
  // Ad adreste, bu yüzden kaçışlanıyor: boşluklu ve Türkçe harfli adlar
  // da geçiyor.
  get: (tag) => request(`/tags/${encodeURIComponent(tag)}`),
};
