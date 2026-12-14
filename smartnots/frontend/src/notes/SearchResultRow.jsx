// Bir arama sonucu satırı.
//
// AÇILIR LİSTE VE TAM SAYFA AYNI SATIRI KULLANIYOR. İki kopya yazılsaydı
// biri değiştiğinde öteki eskide kalırdı ve kullanıcı aynı sonucu iki
// farklı biçimde görürdü.

import { highlightParts } from "./highlight.js";

// SearchResultRow, tek bir eşleşme.
//
// ÜÇ AYRI YAZI TİPİ ve her biri ne olduğunu söylüyor:
//
//   not adı      content (Literata)  okunan şeyin adı
//   konu başlığı sans + muted        nerede durduğu
//   parça        sans + muted        metnin kendisi
//
// Satır okunurken neyin ne olduğu yazı tipinden anlaşılıyor; ayrıca
// etiket yazmaya gerek kalmıyor.
export function SearchResultRow({ hit, query, selected, onOpen }) {
  const parts = highlightParts(hit.snippet, query);

  return (
    <button
      type="button"
      onClick={() => onOpen(hit.noteId)}
      // `aria-current` seçili satırı ekran okuyucuya da söylüyor:
      // klavyeyle gezinen kullanıcı nerede olduğunu duyuyor.
      aria-current={selected ? "true" : undefined}
      className={
        "block w-full border-b border-threadLine px-4 py-3 text-left " +
        "last:border-b-0 hover:bg-card/60 " +
        (selected ? "bg-card/80" : "bg-transparent")
      }
    >
      <div className="flex items-baseline justify-between gap-3">
        <span className="truncate font-content text-[0.9375rem] text-ink">
          {hit.noteTitle}
        </span>
        {hit.topicName && (
          <span className="shrink-0 truncate text-xs text-muted">
            {hit.topicName}
          </span>
        )}
      </div>

      {hit.snippet && (
        <p className="mt-1 line-clamp-2 text-[0.8125rem] leading-6 text-muted">
          {parts.map((p, i) =>
            p.highlight ? (
              // VURGU YUVARLATILMIŞ ZEMİN, kalın yazı değil: kalınlık
              // parçanın kendi biçimiyle (gövdeden gelen kalın metin)
              // karışırdı.
              <mark key={i} className="rounded bg-accentSoft px-0.5 text-ink">
                {p.text}
              </mark>
            ) : (
              <span key={i}>{p.text}</span>
            ),
          )}
        </p>
      )}
    </button>
  );
}
