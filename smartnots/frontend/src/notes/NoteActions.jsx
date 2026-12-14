// Not sayfasındaki işlemler menüsü: üç noktaya tıklanınca açılan liste.

import { useEffect, useRef, useState } from "react";

// NoteActions, notun bütün işlemlerini tek menüde toplar.
//
// Önce beş düğme sayfanın üstünde yan yana duruyordu ve künyenin yarısını
// kaplıyorlardı. Menü iki şey kazandırıyor: künye yalnız ada ve kaynağa
// kalıyor, ve işlemler büyüdükçe (paylaşım, etiket) satır taşmıyor.
//
// Statü menünün İÇİNDE, ayrı bir açılır liste olarak değil: dört seçenek
// tek bakışta görünüyor ve hangisinde olduğun işaretli duruyor. Ayrı bir
// alt menü, dört satır için bir tık daha isterdi.
export function NoteActions({
  note,
  statuses,
  onPickStatus,
  onRename,
  onMove,
  onDelete,

  // Sayfa işlemleri (ADR-0036). Bölüm eklemek yalnız not listesindeki
  // kutudan yapılabiliyordu; nota girdikten sonra geri dönmek
  // gerekiyordu. İkisi de buradan yapılabiliyor artık.
  onAddSection,
  onAddSubheading,
}) {
  const [open, setOpen] = useState(false);
  const box = useRef(null);

  // Dışarı tıklayınca ve Escape ile kapanıyor. İkisi de olmazsa menü
  // açık kalıyor ve sayfanın geri kalanı tıklanamıyormuş gibi duruyor.
  useEffect(() => {
    if (!open) return;

    function clickOutside(e) {
      if (box.current && !box.current.contains(e.target)) setOpen(false);
    }
    function pressKey(e) {
      if (e.key === "Escape") setOpen(false);
    }

    document.addEventListener("mousedown", clickOutside);
    document.addEventListener("keydown", pressKey);
    return () => {
      document.removeEventListener("mousedown", clickOutside);
      document.removeEventListener("keydown", pressKey);
    };
  }, [open]);

  function pick(action) {
    setOpen(false);
    action();
  }

  return (
    <div className="relative shrink-0" ref={box}>
      <button
        type="button"
        aria-label="İşlemler"
        aria-expanded={open}
        aria-haspopup="menu"
        onClick={() => setOpen((v) => !v)}
        // KUTU HER ZAMAN GÖRÜNÜR. Önce yalnız imleçle beliriyordu;
        // dinlenme hâlinde çıplak üç nokta tıklanabilir görünmüyordu.
        // İmleç tepkisi zemine düşüyor.
        className={
          "rounded-xl border border-line px-2.5 py-1 text-xl leading-none " +
          "text-muted " +
          (open ? "bg-card" : "bg-white hover:bg-card")
        }
      >
        {/* Üç nokta TEK KARAKTER (U+22EF): üç ayrı nokta yazıldığında
            yazı tipine göre araları açılıyor ve hizası kayıyor. */}
        ⋯
      </button>

      {open && (
        <div
          role="menu"
          // Menü SOLA hizalı: düğme artık künyenin sol tarafında, sağa
          // hizalı açılsa ekranın soluna doğru taşardı.
          className="absolute left-0 z-20 mt-1 w-64 rounded-2xl border border-line bg-white py-2 shadow-xl"
        >
          <p className="px-3 pb-1.5 text-[11px] uppercase tracking-wider text-muted">
            Not Statüsünü Değiştir
          </p>

          {(statuses || []).map((s) => {
            const current = s.value === note.status;
            return (
              <button
                key={s.value}
                type="button"
                role="menuitemradio"
                aria-checked={current}
                onClick={() => pick(() => onPickStatus(s.value))}
                className={
                  "flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm hover:bg-card " +
                  (current ? "text-accent" : "")
                }
              >
                <span className="w-4 shrink-0">{current ? "✓" : ""}</span>
                {s.label}
              </button>
            );
          })}

          {/* SAYFA İŞLEMLERİ, not işlemlerinden ÖNCE ve ayrı bölmede.
              İkisi farklı şeye dokunuyor: biri notun kendisine, öteki
              notun sayfalarına. Aynı bölmede dururken "Taşı" ile
              "Bölüm ekle" aynı türden iş gibi okunuyordu. */}
          {(onAddSection || onAddSubheading) && (
            <>
              <Divider />
              {onAddSection && (
                <Item onClick={() => pick(onAddSection)}>Bölüm ekle</Item>
              )}
              {/* ARA BAŞLIK bölüm DEĞİL: bu sayfanın gövdesine başlık
                  koyuyor (ADR-0036 madde 4). Bölümler düz, iç içe
                  geçmiyor; sayfa içindeki derinlik bununla
                  sağlanıyor. */}
              {onAddSubheading && (
                <Item onClick={() => pick(onAddSubheading)}>
                  Ara başlık ekle
                </Item>
              )}
            </>
          )}

          <Divider />
          <Item onClick={() => pick(onRename)}>Yeniden Adlandır</Item>
          <Item onClick={() => pick(onMove)}>Taşı</Item>

          <Divider />
          {/* Sil ayrı bölmede: geri alınamayan tek işlem, diğerlerinin
              arasında dururken yanlışlıkla tıklanmaya en yakın olan oydu. */}
          <Item onClick={() => pick(onDelete)} danger>
            Sil
          </Item>
        </div>
      )}
    </div>
  );
}

function Divider() {
  return <div className="my-1.5 border-t border-line" />;
}

function Item({ onClick, danger, children }) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={onClick}
      className={
        "block w-full px-3 py-1.5 text-left text-sm " +
        (danger ? "text-red-700 hover:bg-red-50" : "hover:bg-card")
      }
    >
      {children}
    </button>
  );
}
