// Açıklama çağrılarının tek kapısı: aynı arayüz, iki hedef (ADR-0036).

import { notes as notesApi } from "../api/notes.js";
import { sections as sectionsApi } from "../api/sections.js";

// NEDEN BU DOSYA VAR.
//
// Açıklama bileşenleri (AnnotationBubble, ThreadView) dokuz uç
// çağırıyor: açıklama ekle, halka ekle/değiştir/sil, etiket
// ekle/çıkar, dil notu yaz, formun düzeni, parça sırası.
// ADR-0036'dan sonra bu çağrıların İKİ hedefi var —
// notun gövdesi ve bölümün gövdesi.
//
// ELENEN YOL: bileşenlere `sectionId` prop'u geçirip içlerinde
// `if (sectionId) sections.x(...) else notes.x(...)` yazmak. Altı
// çağrının her birinde aynı dallanma tekrarlanırdı ve biri unutulsa
// bölüm sayfasında o işlem sessizce NOTUN kaydına yazardı — yani
// kullanıcının açıklaması yanlış sayfada görünürdü.
//
// SEÇİLEN YOL: hedefi bir kere seçip arayüzü sabit tutmak. Bileşenler
// hangi hedefe yazdıklarını BİLMİYOR; yalnız kapıyı çağırıyorlar.
//
// Yanıt tipi de aynı şekle sahip: ikisi de kaydın tamamını döndürüyor
// (`NoteResponse` / `SectionResponse`), yani çağıranın yanıtı ayrı
// işlemesi gerekmiyor.

// notKapisi, notun kendi gövdesine yazan kapı — birinci sayfa.
export function notKapisi(noteId) {
  return {
    noteId,
    sectionId: null,

    addAnnotation: (metin) => notesApi.addAnnotation(noteId, metin),

    addTurn: (annotationId, payload) =>
      notesApi.addTurn(noteId, annotationId, payload),

    updateTurn: (annotationId, turnId, payload) =>
      notesApi.updateTurn(noteId, annotationId, turnId, payload),

    deleteTurn: (annotationId, turnId) =>
      notesApi.deleteTurn(noteId, annotationId, turnId),

    addTag: (annotationId, tag) => notesApi.addTag(noteId, annotationId, tag),

    removeTag: (annotationId, tag) =>
      notesApi.removeTag(noteId, annotationId, tag),

    setForm: (annotationId, schemaId, pasted) =>
      notesApi.setForm(noteId, annotationId, schemaId, pasted),

    setFormLayout: (annotationId, turnId, label, fieldOrder, groups) =>
      notesApi.setFormLayout(
        noteId,
        annotationId,
        turnId,
        label,
        fieldOrder,
        groups,
      ),

    setPartOrder: (annotationId, partOrder) =>
      notesApi.setPartOrder(noteId, annotationId, partOrder),
  };
}

// bolumKapisi, bir bölümün gövdesine yazan kapı.
export function bolumKapisi(noteId, sectionId) {
  return {
    noteId,
    sectionId,

    addAnnotation: (metin) =>
      sectionsApi.addAnnotation(noteId, sectionId, metin),

    addTurn: (annotationId, payload) =>
      sectionsApi.addTurn(noteId, sectionId, annotationId, payload),

    updateTurn: (annotationId, turnId, payload) =>
      sectionsApi.updateTurn(noteId, sectionId, annotationId, turnId, payload),

    deleteTurn: (annotationId, turnId) =>
      sectionsApi.deleteTurn(noteId, sectionId, annotationId, turnId),

    addTag: (annotationId, tag) =>
      sectionsApi.addTag(noteId, sectionId, annotationId, tag),

    removeTag: (annotationId, tag) =>
      sectionsApi.removeTag(noteId, sectionId, annotationId, tag),

    setForm: (annotationId, schemaId, pasted) =>
      sectionsApi.setForm(noteId, sectionId, annotationId, schemaId, pasted),

    setFormLayout: (annotationId, turnId, label, fieldOrder, groups) =>
      sectionsApi.setFormLayout(
        noteId,
        sectionId,
        annotationId,
        turnId,
        label,
        fieldOrder,
        groups,
      ),

    setPartOrder: (annotationId, partOrder) =>
      sectionsApi.setPartOrder(noteId, sectionId, annotationId, partOrder),
  };
}
