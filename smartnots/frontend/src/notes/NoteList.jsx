// ROL:     DRIVING ADAPTER
//          Bir konu başlığının belirli statüdeki notlarının listesi.
//          Orta kolonda çiziliyor, ağacın içinde değil.
// KALIP:   -

import { topicPath } from "../topics/tree.js";

// NoteList, seçilen başlık ve statünün notlarını listeler.
//
// Liste AĞACIN İÇİNDE DEĞİL. Kenar çubuğu dar ve girinti her seviyede yer
// yiyor; yirmi notlu bir statü ağacı okunamaz hâle getirirdi
// (04 design → kullanıcı kararı).
//
// Sıra SUNUCUDAN geliyor: en son dokunulan başta. İstemci yeniden
// sıralamıyor, yoksa iki sıralama kuralı olurdu ve biri sessizce
// diğerini ezerdi.
export function NoteList({
  flat,
  topicId,
  statusLabel,
  notes,
  selectedId,
  onOpen,
  onAdd,
}) {
  const yol = topicPath(flat, topicId);

  return (
    <div className="mx-auto max-w-[42rem] px-5 py-8">
      <div className="mb-4">
        <h2 className="text-lg font-medium tracking-tight">{statusLabel}</h2>
        <p className="text-sm text-stone-500">{yol}</p>
      </div>

      {(notes || []).length === 0 ? (
        <div className="text-sm text-stone-500 leading-6">
          <p>Bu statüde not yok.</p>
          <button className="mt-2 text-accent underline" onClick={onAdd}>
            Bu başlığa not ekle
          </button>
        </div>
      ) : (
        <ul className="space-y-1">
          {(notes || []).map((n) => (
            <li key={n.id}>
              <button
                className={
                  "w-full text-left rounded-xl px-3 py-2.5 " +
                  (selectedId === n.id ? "bg-mist" : "hover:bg-mist")
                }
                onClick={() => onOpen(n.id)}
              >
                <span className="block truncate">{n.title}</span>
                {n.sourceUrl && (
                  <span className="block text-xs text-stone-400 truncate">
                    {n.sourceUrl}
                  </span>
                )}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
