// Renk seçici: hazır kutucuklar ve serbest renk.

import { useEffect, useRef, useState } from "react";

// ColorPicker, bir renk seçtiren açılır kutu.
//
// Hazır kutucuklar HIZLI SEÇİM için; altındaki serbest seçici her rengi
// veriyor. Sunucu sabit bir liste değil `#rrggbb` BİÇİMİ doğruluyor —
// yani seçilen her renk geçiyor, serbest CSS geçmiyor.
//
// Tarayıcının kendi renk girdisi kullanılıyor, elle yazılmış bir çark
// değil: işletim sisteminin seçicisi her platformda tanıdık ve
// erişilebilir.
export function ColorPicker({ tag, colors, value, onPick, children }) {
  const [open, setOpen] = useState(false);
  const box = useRef(null);

  useEffect(() => {
    if (!open) return;

    function outside(e) {
      if (box.current && !box.current.contains(e.target)) setOpen(false);
    }
    function handleKey(e) {
      if (e.key === "Escape") setOpen(false);
    }
    document.addEventListener("mousedown", outside);
    document.addEventListener("keydown", handleKey);
    return () => {
      document.removeEventListener("mousedown", outside);
      document.removeEventListener("keydown", handleKey);
    };
  }, [open]);

  function pick(color) {
    onPick(color);
    setOpen(false);
  }

  return (
    <div className="relative" ref={box}>
      <button
        type="button"
        aria-label={tag}
        aria-expanded={open}
        title={tag}
        // onMouseDown DEĞİL onClick: açılır kutu odağı zaten alıyor,
        // seçim editörün kendi kaydında duruyor ve komut çalışınca geri
        // geliyor.
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => setOpen((v) => !v)}
        className={
          "flex h-7 items-center gap-1 rounded-lg px-1.5 text-xs " +
          "transition-colors " +
          (open ? "bg-accentSoft text-accent" : "text-muted hover:bg-card")
        }
      >
        {children}
        {/* Seçili rengin kendisi düğmenin altında bir şerit olarak
            duruyor: hangi rengin açık olduğu menüyü açmadan görünüyor. */}
        <span
          aria-hidden="true"
          className="h-3 w-3 rounded-sm border border-line"
          style={{ background: value || "transparent" }}
        />
      </button>

      {open && (
        <div className="absolute right-0 z-30 mt-1 w-[13.5rem] rounded-xl border border-line bg-white p-2 shadow-xl">
          <div className="grid grid-cols-10 gap-1">
            {colors.map((r) => (
              <button
                key={r}
                type="button"
                aria-label={r}
                title={r}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => pick(r)}
                className={
                  "h-4 w-4 rounded border transition-transform hover:scale-125 " +
                  (value === r ? "border-accent" : "border-line/70")
                }
                style={{ background: r }}
              />
            ))}
          </div>

          <div className="mt-2 flex items-center gap-2 border-t border-line pt-2">
            <label className="flex flex-1 items-center gap-1.5 text-[11px] text-muted">
              Kendi rengin
              <input
                type="color"
                aria-label={tag + " — kendi rengin"}
                value={value || "#152128"}
                onChange={(e) => onPick(e.target.value)}
                className="h-6 w-8 cursor-pointer rounded border border-line bg-white"
              />
            </label>

            <button
              type="button"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => pick(null)}
              className="rounded-lg px-2 py-1 text-[11px] text-muted hover:bg-card"
            >
              Kaldır
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
