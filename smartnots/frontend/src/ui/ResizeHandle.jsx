// ROL:     DRIVING ADAPTER
//          Kenar çubuğunun genişliğini değiştiren tutamak.
// KALIP:   -

import { clampWidth } from "./sidebarWidth.js";

// Klavyeyle bir basışta değişen miktar.
const ADIM = 16;

// ResizeHandle, iki sütun arasındaki sürüklenebilir çizgi.
//
// Fare olayları kullanılıyor, pointer olayları değil: kenar çubuğu zaten
// yalnız geniş ekranda görünüyor (dar ekranda çekmece var), dolayısıyla
// dokunmatik sürükleme bu tutamağın işi değil.
//
// KLAVYEYLE de çalışıyor: `role="separator"` ve ok tuşları. Yalnız
// sürüklemeyle çalışsaydı fare kullanamayan biri genişliği hiç
// değiştiremezdi.
//
// `onChange` sürükleme boyunca her hareket için çağrılıyor (ekran canlı
// güncelleniyor), `onCommit` yalnız bırakınca — saklamanın her piksel
// hareketinde yapılması gereksiz.
export function ResizeHandle({ width, onChange, onCommit }) {
  function suruklemeBasla(e) {
    e.preventDefault();

    const baslangicX = e.clientX;
    const baslangicGenislik = width;

    // Son genişlik BURADA tutuluyor, bileşenin durumunda değil: `birak`
    // kapanışı sürükleme başladığı andaki çizimden geliyor ve o çizimin
    // `width` değeri sürükleme bitince eskimiş olurdu.
    let son = baslangicGenislik;

    function hareket(ev) {
      son = clampWidth(baslangicGenislik + (ev.clientX - baslangicX));
      onChange(son);
    }

    function birak() {
      window.removeEventListener("mousemove", hareket);
      window.removeEventListener("mouseup", birak);
      onCommit(son);
    }

    window.addEventListener("mousemove", hareket);
    window.addEventListener("mouseup", birak);
  }

  function tus(e) {
    if (e.key !== "ArrowLeft" && e.key !== "ArrowRight") return;
    e.preventDefault();
    const yeni = clampWidth(width + (e.key === "ArrowRight" ? ADIM : -ADIM));
    onChange(yeni);
    onCommit(yeni);
  }

  return (
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label="Kenar çubuğu genişliği"
      aria-valuenow={width}
      tabIndex={0}
      onMouseDown={suruklemeBasla}
      onKeyDown={tus}
      className="w-1 shrink-0 cursor-col-resize bg-stone-200/80 hover:bg-accent focus:bg-accent focus:outline-none"
    />
  );
}
