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
  const [open, setAcik] = useState(false);
  const box = useRef(null);

  // Dışarı tıklayınca ve Escape ile kapanıyor. İkisi de olmazsa menü
  // açık kalıyor ve sayfanın geri kalanı tıklanamıyormuş gibi duruyor.
  useEffect(() => {
    if (!open) return;

    function disariTikla(e) {
      if (box.current && !box.current.contains(e.target)) setAcik(false);
    }
    function pressKey(e) {
      if (e.key === "Escape") setAcik(false);
    }

    document.addEventListener("mousedown", disariTikla);
    document.addEventListener("keydown", pressKey);
    return () => {
      document.removeEventListener("mousedown", disariTikla);
      document.removeEventListener("keydown", pressKey);
    };
  }, [open]);

  function sec(islem) {
    setAcik(false);
    islem();
  }

  return (
    <div className="relative shrink-0" ref={box}>
      <button
        type="button"
        aria-label="İşlemler"
        aria-expanded={open}
        aria-haspopup="menu"
        onClick={() => setAcik((v) => !v)}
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
            const simdiki = s.value === note.status;
            return (
              <button
                key={s.value}
                type="button"
                role="menuitemradio"
                aria-checked={simdiki}
                onClick={() => sec(() => onPickStatus(s.value))}
                className={
                  "flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm hover:bg-card " +
                  (simdiki ? "text-accent" : "")
                }
              >
                <span className="w-4 shrink-0">{simdiki ? "✓" : ""}</span>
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
              <Ayirici />
              {onAddSection && (
                <Oge onClick={() => sec(onAddSection)}>Bölüm ekle</Oge>
              )}
              {/* ARA BAŞLIK bölüm DEĞİL: bu sayfanın gövdesine başlık
                  koyuyor (ADR-0036 madde 4). Bölümler düz, iç içe
                  geçmiyor; sayfa içindeki derinlik bununla
                  sağlanıyor. */}
              {onAddSubheading && (
                <Oge onClick={() => sec(onAddSubheading)}>Ara başlık ekle</Oge>
              )}
            </>
          )}

          <Ayirici />
          <Oge onClick={() => sec(onRename)}>Yeniden Adlandır</Oge>
          <Oge onClick={() => sec(onMove)}>Taşı</Oge>

          <Ayirici />
          {/* Sil ayrı bölmede: geri alınamayan tek işlem, diğerlerinin
              arasında dururken yanlışlıkla tıklanmaya en yakın olan oydu. */}
          <Oge onClick={() => sec(onDelete)} tehlike>
            Sil
          </Oge>
        </div>
      )}
    </div>
  );
}

function Ayirici() {
  return <div className="my-1.5 border-t border-line" />;
}

function Oge({ onClick, tehlike, children }) {
  return (
    <button
      type="button"
      role="menuitem"
      onClick={onClick}
      className={
        "block w-full px-3 py-1.5 text-left text-sm " +
        (tehlike ? "text-red-700 hover:bg-red-50" : "hover:bg-card")
      }
    >
      {children}
    </button>
  );
}
