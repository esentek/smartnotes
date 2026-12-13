// Bütün pencerelerin paylaştığı kabuk. Desk.jsx içinde tanımlıydı; konu
// başlığı pencereleri de aynı kabuğu kullandığı için ortak bir yere
// taşındı.

// Sheet, ekranın üzerine açılan pencere.
//
// Mobilde alttan, geniş ekranda ortada açılıyor. Arkaplan düğmesi
// `<button>`: tıklanabilir bir alanın klavyeyle de erişilebilir olması
// gerekiyor ve `<div onClick>` bunu vermiyor.
// `genis` GENİŞ İÇERİK İÇİN. Varsayılan `max-w-md` bir ad ya da kısa
// form soran pencerelere göre; üretilen prompt gibi uzun metinler o
// genişlikte okunmuyor, satırlar kırpılıp sarmalanıyor.
export function Sheet({ title, children, onClose, genis = false }) {
  return (
    <div className="fixed inset-0 z-50 flex items-end lg:items-center justify-center p-0 lg:p-6">
      <button
        className="absolute inset-0 bg-ink/25"
        onClick={onClose}
        aria-label="Kapat"
      />
      <div
        className={
          "relative w-full rounded-t-3xl lg:rounded-2xl border " +
          "border-stone-200 bg-white shadow-lg p-6 space-y-3 mb-0 " +
          (genis ? "max-w-2xl max-h-[90vh] overflow-y-auto" : "max-w-md")
        }
      >
        <h2 className="text-lg font-medium tracking-tight">{title}</h2>
        {children}
      </div>
    </div>
  );
}
