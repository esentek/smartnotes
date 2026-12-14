// Bütün sonuçlar: ekranın ortasında açılan katman.

import { useEffect, useState } from "react";

import { search as searchApi } from "../api/search.js";
import { tags as tagsApi } from "../api/tags.js";
import { TAG_MODE, findMode } from "./searchModes.js";
import { SearchResultRow } from "./SearchResultRow.jsx";

// FULL_PAGE_LIMIT, tam sayfa görünümün istediği satır sayısı.
//
// Sunucunun üst sınırıyla aynı: kullanıcı "tümünü gör" dediğinde
// gerçekten tümünü görmeli. Bu sayıdan fazla eşleşme varsa başlıkta
// kaç tanesinin gösterildiği yazıyor.
const FULL_PAGE_LIMIT = 500;

// SearchPage, bir aramanın bütün sonuçları.
//
// ADRESİ VAR: `/ara/<mode>/<sorgu>`. Sayfa yenilenince aynı görünüm
// geliyor ve geri düğmesi kullanıcıyı geldiği yere döndürüyor
// (09 design → karar 10). Etiket sonucu da aynı kalıpta çalışıyor
// (08 design → karar 8) — ikisi aynı dili konuşuyor.
export function SearchPage({ mode, query, onClose, onGoToNote, onTagPick }) {
  const [result, setResult] = useState(null);
  const [err, setError] = useState("");

  const selected = findMode(mode);
  const tagMode = selected.value === TAG_MODE;

  useEffect(() => {
    let cancel = false;

    setResult(null);
    setError("");

    const req = tagMode
      ? tagsApi.list().then((r) => {
          const k = query.toLocaleLowerCase("tr");
          const matching = (r.tags || []).filter((t) =>
            t.tag.toLocaleLowerCase("tr").includes(k),
          );
          return { tags: matching, total: matching.length };
        })
      : searchApi
          .notes(query, selected.value, FULL_PAGE_LIMIT)
          .then((r) => ({ hits: r.hits || [], total: r.total || 0 }));

    req
      .then((r) => {
        if (!cancel) setResult(r);
      })
      .catch((ex) => {
        if (!cancel) setError(ex.message);
      });

    return () => {
      cancel = true;
    };
  }, [selected.value, query, tagMode]);

  // ESC KAPATIYOR. Katman sayfanın tamamını örtüyor ve kapatma
  // düğmesini aramak zorunda kalmak en sık yapılacak işi yavaşlatırdı.
  useEffect(() => {
    function handleKey(e) {
      if (e.key === "Escape") onClose();
    }
    window.addEventListener("keydown", handleKey);
    return () => window.removeEventListener("keydown", handleKey);
  }, [onClose]);

  const rows = result?.hits || [];
  const tags = result?.tags || [];
  const total = result?.total || 0;
  const shown = tagMode ? tags.length : rows.length;

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-ink/35 p-4 lg:p-10"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      aria-label={"“" + query + "” için arama sonuçları"}
    >
      <div
        className="w-full max-w-2xl overflow-hidden rounded-2xl bg-white shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-baseline gap-3 border-b border-line bg-card/50 px-5 py-3.5">
          <div className="min-w-0 flex-1">
            <p className="truncate font-content text-[1.0625rem] text-ink">
              {"“" + query + "”"}
            </p>
            <p className="mt-0.5 font-label text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-muted">
              {selected.label}
              {result && " · " + total + " sonuç"}
              {/* Sınırı aşan eşleşme varsa kullanıcıya SÖYLENİYOR:
                  "tümünü gör" deyip bir kısmını görmek sessiz bir
                  yalan olurdu. */}
              {result && total > shown && " · ilk " + shown + " gösteriliyor"}
            </p>
          </div>

          <button
            type="button"
            onClick={onClose}
            aria-label="Kapat"
            className="shrink-0 rounded-full px-2 text-base text-muted hover:bg-mist"
          >
            ✕
          </button>
        </div>

        {err && <p className="px-5 py-4 text-sm text-red-700">{err}</p>}

        {!err && !result && (
          <p className="px-5 py-4 text-sm text-muted">Aranıyor…</p>
        )}

        {!err && result && shown === 0 && (
          <p className="px-5 py-4 text-sm text-muted">Bu kapsamda sonuç yok.</p>
        )}

        {!err && result && shown > 0 && tagMode && (
          <ul>
            {tags.map((t) => (
              <li key={t.tag}>
                <button
                  type="button"
                  onClick={() => onTagPick(t.tag)}
                  className="flex w-full items-baseline gap-2 border-b border-threadLine px-5 py-3 text-left last:border-b-0 hover:bg-card/60"
                >
                  <span className="min-w-0 flex-1 truncate text-sm text-mark">
                    #{t.tag}
                  </span>
                  <span className="shrink-0 text-xs text-muted">
                    {t.count} eşleşme
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}

        {!err && result && shown > 0 && !tagMode && (
          <div>
            {rows.map((h, i) => (
              <SearchResultRow
                key={h.noteId + (h.annotationId || "") + i}
                hit={h}
                query={query}
                onOpen={onGoToNote}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
