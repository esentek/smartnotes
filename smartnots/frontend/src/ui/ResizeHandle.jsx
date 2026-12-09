import { clampWidth } from "./sidebarWidth.js";

// Klavyeyle bir basışta değişen miktar.
const ADIM = 16;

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
  ayar,
  label,
  width,
  onChange,
  onCommit,
  ters = false,
}) {
  const isaret = ters ? -1 : 1;

  function suruklemeBasla(e) {
    e.preventDefault();

    const baslangicX = e.clientX;
    const baslangicGenislik = width;

    // Son genişlik BURADA tutuluyor, bileşenin durumunda değil: `birak`
    // kapanışı sürükleme başladığı andaki çizimden geliyor ve o çizimin
    // `width` değeri sürükleme bitince eskimiş olurdu.
    let son = baslangicGenislik;

    function hareket(ev) {
      son = clampWidth(
        ayar,
        baslangicGenislik + isaret * (ev.clientX - baslangicX),
      );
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
    const adim = (e.key === "ArrowRight" ? ADIM : -ADIM) * isaret;
    const yeni = clampWidth(ayar, width + adim);
    onChange(yeni);
    onCommit(yeni);
  }

  return (
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label={label}
      aria-valuenow={width}
      tabIndex={0}
      onMouseDown={suruklemeBasla}
      onKeyDown={tus}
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
