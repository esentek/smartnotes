import { clampWidth } from "./sidebarWidth.js";

// Klavyeyle bir basışta değişen miktar.
const STEP = 16;

// ResizeHandle, iki sütun arasındaki sürüklenebilir çizgi.
//
// Fare olayları kullanılıyor, pointer olayları değil: raylar zaten yalnız
// geniş ekranda görünüyor (dar ekranda çekmece var), dolayısıyla
// dokunmatik sürükleme bu tutamağın işi değil.
//
// KLAVYEYLE de çalışıyor: `role="separator"` ve ok tuşları. Yalnız
// sürüklemeyle çalışsaydı fare kullanamayan biri genişliği hiç
// değiştiremezdi.
//
// `onChange` sürükleme boyunca her hareket için çağrılıyor (ekran canlı
// güncelleniyor), `onCommit` yalnız bırakınca — saklamanın her piksel
// hareketinde yapılması gereksiz.
//
// `ters`, SAĞ ray için. Sol rayda sağa çekmek genişletiyor; sağ rayda
// sağa çekmek DARALTIYOR, çünkü ray ekranın öbür kenarında. İşaret
// çevrilmezse tutamak imlecin tersine kaçıyor.
//
// `ayar` ve `label` prop olarak geliyor: dosya önce tek raya göre
// yazılmıştı ve sınırları doğrudan import ediyordu. İki tutamağın aynı
// erişilebilirlik etiketini taşıması da ekran okuyucuda ikisini
// ayırt edilemez yapardı.
export function ResizeHandle({
  settings,
  label,
  width,
  onChange,
  onCommit,
  reverse = false,
}) {
  const mark = reverse ? -1 : 1;

  function startDrag(e) {
    e.preventDefault();

    const startX = e.clientX;
    const startWidth = width;

    // Son genişlik BURADA tutuluyor, bileşenin durumunda değil: `birak`
    // kapanışı sürükleme başladığı andaki çizimden geliyor ve o çizimin
    // `width` değeri sürükleme bitince eskimiş olurdu.
    let last = startWidth;

    function move(ev) {
      last = clampWidth(settings, startWidth + mark * (ev.clientX - startX));
      onChange(last);
    }

    function release() {
      window.removeEventListener("mousemove", move);
      window.removeEventListener("mouseup", release);
      onCommit(last);
    }

    window.addEventListener("mousemove", move);
    window.addEventListener("mouseup", release);
  }

  function handleKey(e) {
    if (e.key !== "ArrowLeft" && e.key !== "ArrowRight") return;
    e.preventDefault();
    const step = (e.key === "ArrowRight" ? STEP : -STEP) * mark;
    const next = clampWidth(settings, width + step);
    onChange(next);
    onCommit(next);
  }

  return (
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label={label}
      aria-valuenow={width}
      tabIndex={0}
      onMouseDown={startDrag}
      onKeyDown={handleKey}
      className="group flex w-1.5 shrink-0 cursor-col-resize items-center justify-center focus:outline-none"
    >
      {/* Tutamağın kendisi GÖRÜNMEZ; imleç ya da odak gelince içinde
          yuvarlak bir çubuk beliriyor. Önce kenardan kenara dolu bir
          çizgiydi ve sayfayı dikey olarak kesiyordu. */}
      <span
        aria-hidden="true"
        className="h-10 w-1 rounded-full bg-transparent transition-colors duration-150 group-hover:bg-accent/60 group-focus:bg-accent"
      />
    </div>
  );
}
