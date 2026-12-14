// Bir rayı açıp kapatan ızgara düğmesi.

// RailToggle, rayı açıp kapatan düğme.
//
// İKİ RAY DA aynı düğmeyi kullanıyor: ağaç solda, etiketler sağda.
// Ayrı ayrı yazılsaydı biri değişip diğeri kalırdı.
//
// Düğme KAPALIYKEN DE görünüyor: ray kapandığında yerinde ince bir şerit
// kalıyor ve düğme orada duruyor. Tamamen kaybolsaydı rayı geri açmanın
// yolu başka bir yere taşınırdı — aynı işin iki ayrı yeri olurdu.
export function RailToggle({ closed, onToggle, label }) {
  return (
    <button
      type="button"
      onClick={onToggle}
      aria-label={label}
      aria-expanded={!closed}
      title={label}
      className="shrink-0 rounded-full p-2 text-muted transition-colors duration-150 hover:bg-card hover:text-ink focus:outline-none focus-visible:ring-2 focus-visible:ring-accent/40"
    >
      {/* Üç çizgi, SVG olarak. Metin karakteri (≡) yazı tipine göre
          kalınlığı ve hizası değişiyor. */}
      <svg
        width="18"
        height="18"
        viewBox="0 0 18 18"
        aria-hidden="true"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.6"
        strokeLinecap="round"
      >
        <path d="M3 5h12M3 9h12M3 13h12" />
      </svg>
    </button>
  );
}
