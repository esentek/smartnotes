// Not uçlarının istemci tarafı. Her çağrı api/client.js üzerinden
// geçiyor; oturum yenileme ve 401 davranışı orada (ADR-0022).

import { request } from "./client.js";

// notes, not uçları.
//
// Ad, gövde, statü ve konu başlığı AYRI uçlar: sunucuda da ayrı, çünkü
// dördü farklı kurallara bakıyor ve tek bir "güncelle" ucu her istekte
// hangi alanın değiştiğini çözmek zorunda kalırdı (ADR-0022).
//
// Bu dosya ilk sürümde VAR OLMAYAN uçları tarif ediyordu — not fazından
// önce yazılmıştı. Artık uçların hepsi gerçek.
export const notes = {
  // list, bir konu başlığının belirli statüdeki notlarını getirir.
  //
  // Sıra sunucudan geliyor: en son dokunulan başta. İstemci yeniden
  // sıralamıyor, yoksa iki sıralama kuralı olurdu.
  list: (topicId, status) =>
    request(
      `/topics/${encodeURIComponent(topicId)}/notes` +
        `?status=${encodeURIComponent(status)}`,
    ),

  // counts, bütün not sayılarını TEK istekte getirir.
  //
  // Ağaçtaki her statü satırı yanında sayı gösteriyor. Satır başına istek
  // yapılsaydı yirmi başlıklı bir ağaçta seksen istek olurdu.
  counts: () => request("/notes/counts"),

  // summary, defterin dört sayısını getirir: not, konu başlığı, açıklama
  // ve etiket.
  //
  // Sayılar SUNUCUDAN geliyor, istemci kendi elindeki listeden saymıyor:
  // ekranda o an yalnız açık konu başlığının notları duruyor, yani
  // elindeki liste defterin tamamı değil.
  summary: () => request("/notes/summary"),

  // get, tek bir notu getirir.
  get: (id) => request(`/notes/${encodeURIComponent(id)}`),

  // create, yeni not açar.
  //
  // Gövde GÖNDERİLMİYOR: not boş gövdeyle açılıyor ve gövde not
  // sayfasında dolduruluyor.
  //
  // STATÜ GÖNDERİLİYOR ama isteğe bağlı: verilmezse sunucu
  // Okunacaklar'a düşürüyor. Önce hiç gönderilmiyordu ve kullanıcı
  // "okunmayacak" bir notu açtıktan sonra açıp statüsünü değiştirmek
  // zorunda kalıyordu.
  create: (topicId, title, sourceUrl, status) =>
    request("/notes", {
      method: "POST",
      body: JSON.stringify({ topicId, title, sourceUrl, status }),
    }),

  rename: (id, title) =>
    request(`/notes/${encodeURIComponent(id)}/title`, {
      method: "PATCH",
      body: JSON.stringify({ title }),
    }),

  updateBody: (id, body) =>
    request(`/notes/${encodeURIComponent(id)}/body`, {
      method: "PATCH",
      body: JSON.stringify({ body }),
    }),

  // KAYNAKLAR BİR LİSTE, tek alan değil (07 design → karar 18).
  //
  // Eski `updateSource` ucu KALKTI: tek bir adresi değiştiren bir
  // çağrı, listeye eklemeyi ve listeden çıkarmayı anlatamıyor.
  //
  // İkisi de notun TAMAMINI döndürüyor: kimliği sunucu üretiyor ve
  // istemci listeyi yeniden çiziyor.
  addSource: (id, url, label) =>
    request(`/notes/${encodeURIComponent(id)}/sources`, {
      method: "POST",
      body: JSON.stringify({ url, label }),
    }),

  removeSource: (id, sourceId) =>
    request(
      `/notes/${encodeURIComponent(id)}/sources/` +
        encodeURIComponent(sourceId),
      { method: "DELETE" },
    ),
  setStatus: (id, status) =>
    request(`/notes/${encodeURIComponent(id)}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    }),

  move: (id, topicId) =>
    request(`/notes/${encodeURIComponent(id)}/topic`, {
      method: "PATCH",
      body: JSON.stringify({ topicId }),
    }),

  remove: (id) =>
    request(`/notes/${encodeURIComponent(id)}`, { method: "DELETE" }),

  // AÇIKLAMA UÇLARI.
  //
  // Dördü de NOTUN TAMAMINI döndürüyor, yalnız değişen parçayı değil:
  // istemcinin gövdeye işareti koyabilmesi için yeni kimliği, ipliği
  // çizebilmesi için de kayıtların son hâlini bilmesi gerekiyor.
  //
  // AÇIKLAMA SİLME UCU YOK ve olmayacak: istemci editörde işareti
  // kaldırıyor, gövde kaydı karşılığı olmayan ipliği düşürüyor
  // (07 design → karar 13).

  // addAnnotation, seçime yeni bir açıklama kaydı açar.
  //
  // KİMLİK GÖNDERİLMİYOR, sunucu üretiyor. Sıra bu yönde olmak zorunda:
  // gövdeye konacak işaretin taşıdığı kimlik buradan geliyor, yani
  // kayıt işaretten ÖNCE doğuyor.
  addAnnotation: (id, selectedText) =>
    request(`/notes/${encodeURIComponent(id)}/annotations`, {
      method: "POST",
      body: JSON.stringify({ selectedText }),
    }),

  // uploadImage, nota resim yükler.
  //
  // `FormData` KULLANILIYOR, JSON değil: baytlar base64'e çevrilseydi
  // %33 şişerdi ve bellekte iki kopya dururdu.
  //
  // `Content-Type` ELLE VERİLMİYOR: tarayıcı onu multipart sınırıyla
  // birlikte kendisi yazıyor. Elle yazılsaydı sınır eksik kalır ve
  // sunucu gövdeyi çözemezdi.
  uploadImage: (id, file) => {
    const fd = new FormData();
    fd.append("file", file);

    return request(`/notes/${encodeURIComponent(id)}/images`, {
      method: "POST",
      body: fd,
    });
  },

  // ETİKET UÇLARI.
  //
  // Açıklamanın ALTINDA: etiket açıklamaya takılı ve sahiplik o
  // açıklamanın notu üzerinden kontrol ediliyor. Etiketleri OKUMA
  // uçları ise kendi kökünde (`api/tags.js`).
  //
  // İkisi de notun TAMAMINI döndürüyor: istemci hem ipliği hem sağ
  // rayı yeniden çiziyor ve ikisi de notun bütün açıklamalarına
  // bakıyor.

  // addTag, açıklamaya etiket takar.
  //
  // `#` GÖNDERİLMİYOR: kullanıcı yalnız adı yazıyor ve işaret çizim
  // anında ekleniyor (08 design → karar 5).
  addTag: (id, annotationId, tag) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}/tags`,
      { method: "POST", body: JSON.stringify({ tag }) },
    ),

  // removeTag, etiketi açıklamadan çıkarır.
  //
  // Aynı adın BAŞKA açıklamalardaki kullanımları etkilenmiyor.
  removeTag: (id, annotationId, tag) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/tags/${encodeURIComponent(tag)}`,
      { method: "DELETE" },
    ),

  // addTurn, ipliğe halka ekler.
  addTurn: (id, annotationId, payload) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}/turns`,
      { method: "POST", body: JSON.stringify({ payload }) },
    ),

  // updateTurn, bir halkanın içeriğini değiştirir.
  updateTurn: (id, annotationId, turnId, payload) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/turns/${encodeURIComponent(turnId)}`,
      { method: "PATCH", body: JSON.stringify({ payload }) },
    ),

  // deleteTurn, bir halkayı siler.
  //
  // AÇIKLAMAYI SİLMİYOR: son halka da gitse açıklama ve işareti yerinde
  // kalıyor, kullanıcı sonra yeniden yazabilir.
  deleteTurn: (id, annotationId, turnId) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/turns/${encodeURIComponent(turnId)}`,
      { method: "DELETE" },
    ),

  // setForm, yapıştırılan çıktıyı dil notuna çevirir.
  //
  // PUT, POST DEĞİL: bir açıklamada en fazla bir dil notu var. İkinci
  // yapıştırma var olanı TAZELİYOR, yenisini eklemiyor.
  //
  // HAM METİN gönderiliyor, ayrıştırılmış form değil: ayrıştırma
  // sunucuda (11 design → karar 15).
  setForm: (id, annotationId, schemaId, pasted) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}/form`,
      { method: "PUT", body: JSON.stringify({ schemaId, pasted }) },
    ),

  // setFormLayout, dil notunun alan sırasını ve kayıt gruplarını yazar.
  //
  // İKİSİ BİRLİKTE: aynı işin iki yüzü. Ayrı uçlar olsaydı birini yazan
  // istek diğerini okumadan göndermek zorunda kalırdı.
  setFormLayout: (id, annotationId, turnId, label, fieldOrder, groups) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/turns/${encodeURIComponent(turnId)}/layout`,
      { method: "PUT", body: JSON.stringify({ label, fieldOrder, groups }) },
    ),

  // setPartOrder, ipliğin parça sırasını yazar.
  setPartOrder: (id, annotationId, partOrder) =>
    request(
      `/notes/${encodeURIComponent(id)}` +
        `/annotations/${encodeURIComponent(annotationId)}/part-order`,
      { method: "PUT", body: JSON.stringify({ partOrder }) },
    ),
};

// PAYLAŞIM UÇLARI BU DOSYADA DEĞİL. İlk sürümde buradaydılar ama arka uç
// karşılıkları yok; not-sharing ayrı bir yetenek ve ayrı bir faz. Var
// olmayan uçları şimdiden tarif etmek, o faz geldiğinde yanlış yolları
// düzeltmek demek olurdu — bu dosyanın başına gelen tam olarak buydu.
