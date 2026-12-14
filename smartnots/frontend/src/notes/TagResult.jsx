// Bir etiketin bütün eşleşmeleri: ekranın ortasında açılan katman.

import { useEffect, useState } from "react";

import { tags as tagsApi } from "../api/tags.js";
import { plainText } from "./document.js";

// TagResult, bir etiketin eşleşmelerini gösterir.
//
// ADRESİ VAR, yani sayfa yenilenince aynı görünüm geliyor ve geri
// düğmesi kullanıcıyı geldiği yere döndürüyor (08 design → karar 8).
// 07'nin ilk grubu tam bunu öğretti: adreste olmayan durum sayfa
// yenilenince kayboluyor.
//
// KAPSAM YOK: defterin tamamı taranıyor. Etiketin işi dağınık
// yerlerdeki cümleleri birleştirmek; konu başlığıyla sınırlansaydı asıl
// ihtiyacın doğduğu yerde işe yaramazdı (08 design → karar 3).
export function TagResult({ tag, onClose, onGoToNote }) {
  const [result, setResult] = useState(null);
  const [err, setError] = useState("");

  useEffect(() => {
    let cancel = false;

    setResult(null);
    setError("");

    tagsApi
      .get(tag)
      .then((r) => {
        if (!cancel) setResult(r);
      })
      .catch((ex) => {
        if (!cancel) setError(ex.message);
      });

    return () => {
      cancel = true;
    };
  }, [tag]);

  // ESC KAPATIYOR. Katman sayfanın tamamını örtüyor ve kapatma
  // düğmesini aramak zorunda kalmak en sık yapılacak işi yavaşlatırdı.
  useEffect(() => {
    function handleKey(e) {
      if (e.key === "Escape") onClose();
    }
    window.addEventListener("keydown", handleKey);
    return () => window.removeEventListener("keydown", handleKey);
  }, [onClose]);

  const matches = result?.matches || [];

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-ink/35 p-4 lg:p-10"
      onClick={onClose}
      role="dialog"
      aria-modal="true"
      aria-label={"#" + tag}
    >
      <div
        // Katmanın İÇİNE tıklamak kapatmıyor: kullanıcı eşleşmeleri
        // okurken üstüne tıklaması olağan.
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-3xl rounded-2xl border border-line bg-white shadow-xl"
      >
        <div className="flex items-start gap-3 border-b border-line px-5 py-4">
          <h2 className="min-w-0 flex-1 text-lg font-medium tracking-tight text-mark">
            #{tag}
          </h2>

          {result && (
            <span className="shrink-0 pt-1 text-xs text-muted">
              {matches.length} eşleşme
            </span>
          )}

          <button
            type="button"
            onClick={onClose}
            aria-label="Kapat"
            className="shrink-0 rounded-lg px-2 py-1 text-sm text-muted hover:bg-card"
          >
            ✕
          </button>
        </div>

        <div className="px-5 py-4">
          {err && <p className="text-sm leading-6 text-red-700">{err}</p>}

          {!result && !err && <p className="text-sm text-muted">Yükleniyor…</p>}

          {/* BOŞ SONUÇ HATA DEĞİL: etiket ayrı bir kayıt değil, bir ad.
              "Yok" diyebilmek için var olan adların listesini tutmak
              gerekirdi ve o liste zaten açıklamaların içinden türüyor. */}
          {result && matches.length === 0 && (
            <p className="text-sm leading-6 text-muted">
              Bu etikete bağlı bir şey kalmamış.
            </p>
          )}

          <ul className="space-y-5">
            {matches.map((m) => (
              <li
                key={m.noteId + "-" + m.annotation.id}
                className="border-b border-line/60 pb-5 last:border-b-0 last:pb-0"
              >
                {/* İŞARETLİ CÜMLE: eşleşmenin neye bağlı olduğu. */}
                <p className="font-content text-[1.0625rem] italic leading-6 text-mark">
                  “{m.annotation.selectedText}”
                </p>

                {/* AÇIKLAMANIN TAMAMI. Düz metne çevriliyor: sonuç
                    görünümü okunacak bir liste, düzenlenecek bir yüzey
                    değil — biçimli çizmek her eşleşme için bir editör
                    kurmak olurdu. */}
                {(m.annotation.turns || []).map((h, i) => (
                  <p
                    key={h.id}
                    className="mt-2 font-content text-[0.9375rem] leading-6 text-ink"
                  >
                    <span className="mr-1.5 text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-muted">
                      {i + 1}
                    </span>
                    {plainText(h.payload)}
                  </p>
                ))}

                {(m.annotation.turns || []).length === 0 && (
                  <p className="mt-2 text-xs leading-5 text-muted">
                    Bu cümleye yazı yazılmamış, yalnız etiketlenmiş.
                  </p>
                )}

                {/* KAYNAK NOT: eşleşmenin nereden geldiği. */}
                <button
                  type="button"
                  onClick={() => onGoToNote(m.noteId)}
                  className="mt-2.5 text-xs text-accent hover:underline"
                >
                  → {m.noteTitle}
                </button>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </div>
  );
}
