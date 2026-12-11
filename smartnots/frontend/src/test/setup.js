// Her test dosyasından önce koşan kurulum.

import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";

afterEach(() => {
  // Çizilen bileşenler sökülüyor; yoksa bir testin DOM'u diğerine sızar.
  cleanup();
  vi.restoreAllMocks();
});

// JSDOM'UN YERLEŞİM (LAYOUT) EKSİKLERİ.
//
// jsdom bir tarayıcı değil: hiçbir şeyi ÖLÇMÜYOR. Sayfayı çizmediği
// için elemanın ekranda nerede olduğunu veren bütün işlevler ya yok ya
// da sıfır döndürüyor.
//
// Editör bunlara dayanıyor: imlecin koordinatını, seçimin dikdörtgenini
// ve tıklanan noktadaki elemanı soruyor. Yoksa "getClientRects is not a
// function" diye SAHİPSİZ hatalar atıyordu — testler yeşil kalıyor,
// altta yedi hata birikiyordu.
//
// Burada verilen değerler UYDURMA ve öyle olmak zorunda: ölçülecek bir
// çizim yok. Sınanan şey de konum değil DAVRANIŞ — hangi düğme pasif,
// hangi pencere çıkıyor. Konumun doğruluğu yalnız tarayıcıda
// sınanabiliyor ve o kontroller insanda (tasks → 5.16-5.19).
const BOS_DIKDORTGEN = {
  top: 0,
  bottom: 0,
  left: 0,
  right: 0,
  width: 0,
  height: 0,
  x: 0,
  y: 0,
  toJSON: () => ({}),
};

function dikdortgenListesi() {
  const liste = [BOS_DIKDORTGEN];
  liste.item = (i) => liste[i] || null;
  return liste;
}

if (typeof Range !== "undefined") {
  Range.prototype.getClientRects = dikdortgenListesi;
  Range.prototype.getBoundingClientRect = () => BOS_DIKDORTGEN;
}

if (typeof Element !== "undefined") {
  Element.prototype.getClientRects = dikdortgenListesi;
  if (!Element.prototype.scrollIntoView) {
    Element.prototype.scrollIntoView = () => {};
  }
}

if (typeof document !== "undefined" && !document.elementFromPoint) {
  document.elementFromPoint = () => document.body;
}

// Seçim nesnesinin `modify` işlevi de jsdom'da yok. Editör onu imleci
// bir karakter/kelime ileri taşımak için çağırıyor. Boş bir karşılık
// yeterli: imlecin taşındığı yer çizim bilgisi ve burada çizim yok.
if (typeof window !== "undefined" && window.getSelection) {
  const sel = window.getSelection();
  if (sel && typeof sel.modify !== "function") {
    Object.getPrototypeOf(sel).modify = () => {};
  }
}
