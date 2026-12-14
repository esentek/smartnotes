// Bölüm uçlarının istemci tarafı (ADR-0036). Her çağrı
// api/client.js üzerinden geçiyor; oturum yenileme ve 401 davranışı
// orada (ADR-0022).

import { request } from "./client.js";

// AYRI DOSYA, `api/notes.js`'in içinde değil.
//
// Bölüm ayrı bir koleksiyonda ve kendi yaşam döngüsü var; `notes.js`
// zaten yirmi çağrı taşıyor. Adresler yine `/notes/...` altında, çünkü
// bölüm notun dışında yaşamıyor (10 design → karar 9).

// sectionPath, bir bölümün adres öneki.
//
// Hem not hem bölüm kimliği KAÇIRILIYOR (`encodeURIComponent`): kimlik
// sunucudan geliyor ve onaltılık ama adres kurma alışkanlığı her yerde
// aynı olmalı — bir gün kullanıcı metninden gelen bir parça eklenirse
// kaçırma zaten yerinde durur.
function sectionPath(noteId, sectionId) {
  return (
    `/notes/${encodeURIComponent(noteId)}` +
    `/sections/${encodeURIComponent(sectionId)}`
  );
}

export const sections = {
  // list, notun bölümlerini sıraya göre getirir — GÖVDESİZ.
  //
  // Yanıt yalnız ad ve sıra taşıyor (10 design → karar 4). Sol ray ve
  // "Bölümler" kutusu bununla çiziliyor; gövde için `get` çağrılıyor.
  list: (noteId) => request(`/notes/${encodeURIComponent(noteId)}/sections`),

  // get, tek bölümü gövdesiyle getirir.
  get: (noteId, sectionId) => request(sectionPath(noteId, sectionId)),

  // referrers, bu bölüme referans veren SAYFALARI getirir.
  //
  // YALNIZ SİLME ONAYINDA çağrılıyor: sunucu bütün sayfaların
  // gövdelerini tarıyor ve bu pahalı. Sayfa açılışında çağrılsaydı her
  // açılışta o tarama koşardı.
  //
  // Dönen kayıtta `sectionId` boşsa referans notun kendi gövdesinde,
  // yani birinci sayfada.
  referrers: (noteId, sectionId) =>
    request(`${sectionPath(noteId, sectionId)}/referrers`),

  // create, nota bölüm ekler.
  //
  // SIRA GÖNDERİLMİYOR: sunucu veriyor ve yeni bölüm sona ekleniyor
  // (ADR-0036 madde 6). Gövde de gönderilmiyor; bölüm boş gövdeyle
  // açılıyor ve metni sayfada yazılıyor.
  create: (noteId, title) =>
    request(`/notes/${encodeURIComponent(noteId)}/sections`, {
      method: "POST",
      body: JSON.stringify({ title }),
    }),

  rename: (noteId, sectionId, title) =>
    request(`${sectionPath(noteId, sectionId)}/title`, {
      method: "PATCH",
      body: JSON.stringify({ title }),
    }),

  updateBody: (noteId, sectionId, body) =>
    request(`${sectionPath(noteId, sectionId)}/body`, {
      method: "PATCH",
      body: JSON.stringify({ body }),
    }),

  // reorder, bölümü yeni bir sıraya taşır ve BÜTÜN listeyi döndürür.
  //
  // `order` SIFIR TABANLI hedef konum, görünen numara değil: numara
  // sıradan hesaplanıyor (ADR-0036 madde 6) ve hesaplanmış numara
  // gönderilse iki taraf aynı dönüşümü iki kere yapardı.
  //
  // Liste dönüyor çünkü taşıma aradaki bütün bölümlerin sırasını
  // değiştiriyor; tek kayıt dönseydi istemci diğerlerini eski bilirdi.
  reorder: (noteId, sectionId, order) =>
    request(`${sectionPath(noteId, sectionId)}/order`, {
      method: "PATCH",
      body: JSON.stringify({ order }),
    }),

  // remove, bölümü siler.
  //
  // İÇİ DOLUYKEN DE SİLİYOR (10 design → karar 6). Ne gittiğini sayıp
  // onay istemek ÇAĞIRANIN işi: sunucu onay beklemiyor.
  remove: (noteId, sectionId) =>
    request(sectionPath(noteId, sectionId), { method: "DELETE" }),

  // AÇIKLAMA UÇLARI.
  //
  // Davranış notun açıklamalarıyla AYNI; tek fark adresin bölüm
  // kimliğini de taşıması. Hepsi BÖLÜMÜN tamamını döndürüyor, yalnız
  // değişen parçayı değil — istemcinin gövdeye işareti koyabilmesi
  // için yeni kimliği, ipliği çizebilmesi için kayıtların son hâlini
  // bilmesi gerekiyor.
  //
  // AÇIKLAMA SİLME UCU YOK: istemci editörde işareti kaldırıyor, gövde
  // kaydı karşılığı olmayan ipliği düşürüyor (07 design → karar 13).

  addAnnotation: (noteId, sectionId, selectedText) =>
    request(`${sectionPath(noteId, sectionId)}/annotations`, {
      method: "POST",
      body: JSON.stringify({ selectedText }),
    }),

  addTurn: (noteId, sectionId, annotationId, payload) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}/turns`,
      { method: "POST", body: JSON.stringify({ payload }) },
    ),

  updateTurn: (noteId, sectionId, annotationId, turnId, payload) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/turns/${encodeURIComponent(turnId)}`,
      { method: "PATCH", body: JSON.stringify({ payload }) },
    ),

  deleteTurn: (noteId, sectionId, annotationId, turnId) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/turns/${encodeURIComponent(turnId)}`,
      { method: "DELETE" },
    ),

  // Dil notu uçları: not tarafının aynısı, yol bölüm kimliğini de
  // taşıyor.
  setForm: (noteId, sectionId, annotationId, schemaId, pasted) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}/form`,
      { method: "PUT", body: JSON.stringify({ schemaId, pasted }) },
    ),

  setFormLayout: (
    noteId,
    sectionId,
    annotationId,
    turnId,
    label,
    fieldOrder,
    groups,
  ) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/turns/${encodeURIComponent(turnId)}/layout`,
      { method: "PUT", body: JSON.stringify({ label, fieldOrder, groups }) },
    ),

  setPartOrder: (noteId, sectionId, annotationId, partOrder) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}/part-order`,
      { method: "PUT", body: JSON.stringify({ partOrder }) },
    ),

  // addTag, bölümün açıklamasına etiket takar.
  //
  // `#` GÖNDERİLMİYOR: kullanıcı yalnız adı yazıyor ve işaret çizim
  // anında ekleniyor (08 design → karar 5).
  addTag: (noteId, sectionId, annotationId, tag) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}/tags`,
      { method: "POST", body: JSON.stringify({ tag }) },
    ),

  removeTag: (noteId, sectionId, annotationId, tag) =>
    request(
      `${sectionPath(noteId, sectionId)}` +
        `/annotations/${encodeURIComponent(annotationId)}` +
        `/tags/${encodeURIComponent(tag)}`,
      { method: "DELETE" },
    ),
};

// PAGE_ONE, notun kendi gövdesinin sayfa numarası.
//
// Not birinci sayfadır (ADR-0036 madde 2), yani bölümler İKİNCİ
// sayfadan başlıyor. Sabit olarak duruyor çünkü üç yer buna dayanıyor:
// sol ray, bölüm kutusundaki liste ve bölüm sayfasının künyesi.
export const PAGE_ONE = 1;

// withNumbers, bölüm listesine SAYFA numaralarını ekler.
//
// NUMARA SUNUCUDAN GELMİYOR, sıradan hesaplanıyor (ADR-0036 madde 6).
// Saklanmasının bedeli her ekleme ve taşımada bütün numaraların
// yeniden yazılması olurdu ve yarıda kalan bir yazma numaraları
// sırayla uyuşmaz hâle getirirdi.
//
// NUMARA İKİDEN BAŞLIYOR ve bu bir düzeltme. Önce bölümler kendi
// aralarında 1'den sayılıyordu: sol ray "2. Deneme 1.2" diyor, o
// bölümün sayfası ise başlığında "1." yazıyordu. Aynı şeyin iki ayrı
// numarası vardı ve kullanıcı hangisinin doğru olduğunu bilemiyordu.
//
// Tek kural: NOT BİRİNCİ SAYFA, bölümler ondan sonra. Hesap burada,
// çizim bileşenlerinde değil — üç yer aynı numarayı gösteriyor ve üç
// ayrı hesap biri değiştiğinde ötekileri sessizce ayrı düşürürdü.
export function withNumbers(list) {
  return (list || []).map((s, i) => ({ ...s, number: i + PAGE_ONE + 1 }));
}

// pageCount, notun toplam sayfa sayısı: birinci sayfa + bölümler.
export function pageCount(sections) {
  return (sections || []).length + PAGE_ONE;
}
