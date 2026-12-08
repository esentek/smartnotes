// ROL:     DRIVING ADAPTER
//          Üst başlık seçicisi. Konu başlığı ekleme ve taşıma pencerelerinin
//          paylaştığı parça.
// KALIP:   -

import { pickerRows } from "./tree.js";

// ParentPicker, üst başlığı seçtirir.
//
// Seçenekler İÇ İÇE AĞAÇ olarak çiziliyor. Önceki biçim her satırda yolu
// ayraçla yazıyordu ("Yazılım / Mimari / DDD"): atalar her satırda
// tekrarlanıyor, satırlar uzayıp kesiliyor ve göz doğru satırı bulmak için
// aynı adı birden çok yerde okuyor. Girinti aynı bilgiyi tekrarsız veriyor
// ve ağacın kendisiyle aynı dili konuşuyor (design → karar 12).
//
// Seçici AÇILIP KAPANMIYOR, hepsi açık geliyor. Açılır kapanır olsaydı
// ikinci bir açık/kapalı durumu tutmak gerekirdi; pencere kısa ömürlü ve
// liste zaten kaydırılabilir.
//
// exclude, seçilemeyecek kimlikler. Taşıma penceresi konu başlığının kendisini ve
// torunlarını buraya veriyor.
export function ParentPicker({ flat, value, onChange, allowRoot, exclude }) {
  const rows = pickerRows(flat, exclude);

  return (
    <div
      className="max-h-56 overflow-auto rounded-2xl border border-stone-200 py-1"
      role="group"
      aria-label="Üst başlık"
    >
      {allowRoot && (
        <label className="flex items-center gap-2 px-3 py-2 text-sm cursor-pointer hover:bg-mist">
          <input
            type="radio"
            name="parent"
            checked={value === ""}
            onChange={() => onChange("")}
          />
          En üst (kök başlık)
        </label>
      )}

      {rows.map((row) => (
        <label
          key={row.id}
          className="flex items-center gap-2 py-2 pr-3 text-sm cursor-pointer hover:bg-mist"
          // Girinti satır içinde değil satırın kendisinde: tıklanabilir
          // alan girintiyle birlikte kayarsa derin konu başlıklarında seçmek
          // zorlaşır. Sol boşluk padding, iç içe kutu değil.
          style={{ paddingLeft: row.depth * 16 + 12 + "px" }}
        >
          <input
            type="radio"
            name="parent"
            checked={value === row.id}
            onChange={() => onChange(row.id)}
          />
          {row.name}
        </label>
      ))}

      {rows.length === 0 && !allowRoot && (
        <p className="px-3 py-3 text-sm text-stone-500">
          Taşınabilecek başka konu başlığı yok.
        </p>
      )}
    </div>
  );
}
