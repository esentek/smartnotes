// Bütün sonuçlar: ekranın ortasında açılan katman.

import { useEffect, useState } from "react";

import { search as searchApi } from "../api/search.js";
import { tags as tagsApi } from "../api/tags.js";
import { ETIKET_MODU, modBul } from "./searchModes.js";
import { SearchResultRow } from "./SearchResultRow.jsx";

// TAM_SAYFA_SINIRI, tam sayfa görünümün istediği satır sayısı.
//
// Sunucunun üst sınırıyla aynı: kullanıcı "tümünü gör" dediğinde
// gerçekten tümünü görmeli. Bu sayıdan fazla eşleşme varsa başlıkta
// kaç tanesinin gösterildiği yazıyor.
const TAM_SAYFA_SINIRI = 500;

// SearchPage, bir aramanın bütün sonuçları.
//
// ADRESİ VAR: `/ara/<mod>/<sorgu>`. Sayfa yenilenince aynı görünüm
// geliyor ve geri düğmesi kullanıcıyı geldiği yere döndürüyor
// (09 design → karar 10). Etiket sonucu da aynı kalıpta çalışıyor
// (08 design → karar 8) — ikisi aynı dili konuşuyor.
export function SearchPage({ mod, sorgu, onKapat, onNotaGit, onEtikete }) {
  const [sonuc, setSonuc] = useState(null);
  const [hata, setHata] = useState("");

  const secili = modBul(mod);
  const etiketModu = secili.value === ETIKET_MODU;

  useEffect(() => {
    let iptal = false;

    setSonuc(null);
    setHata("");

    const istek = etiketModu
      ? tagsApi.list().then((r) => {
          const k = sorgu.toLocaleLowerCase("tr");
          const eslesen = (r.tags || []).filter((t) =>
            t.tag.toLocaleLowerCase("tr").includes(k),
          );
          return { etiketler: eslesen, total: eslesen.length };
        })
      : searchApi
          .notlar(sorgu, secili.value, TAM_SAYFA_SINIRI)
          .then((r) => ({ hits: r.hits || [], total: r.total || 0 }));

    istek
      .then((r) => {
        if (!iptal) setSonuc(r);
      })
      .catch((ex) => {
        if (!iptal) setHata(ex.message);
      });

    return () => {
      iptal = true;
    };
  }, [secili.value, sorgu, etiketModu]);

  // ESC KAPATIYOR. Katman sayfanın tamamını örtüyor ve kapatma
  // düğmesini aramak zorunda kalmak en sık yapılacak işi yavaşlatırdı.
  useEffect(() => {
    function tus(e) {
      if (e.key === "Escape") onKapat();
    }
    window.addEventListener("keydown", tus);
    return () => window.removeEventListener("keydown", tus);
  }, [onKapat]);

  const satirlar = sonuc?.hits || [];
  const etiketler = sonuc?.etiketler || [];
  const toplam = sonuc?.total || 0;
  const gosterilen = etiketModu ? etiketler.length : satirlar.length;

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-ink/35 p-4 lg:p-10"
      onClick={onKapat}
      role="dialog"
      aria-modal="true"
      aria-label={"“" + sorgu + "” için arama sonuçları"}
    >
      <div
        className="w-full max-w-2xl overflow-hidden rounded-2xl bg-white shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-baseline gap-3 border-b border-line bg-card/50 px-5 py-3.5">
          <div className="min-w-0 flex-1">
            <p className="truncate font-content text-[1.0625rem] text-ink">
              {"“" + sorgu + "”"}
            </p>
            <p className="mt-0.5 font-label text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-muted">
              {secili.label}
              {sonuc && " · " + toplam + " sonuç"}
              {/* Sınırı aşan eşleşme varsa kullanıcıya SÖYLENİYOR:
                  "tümünü gör" deyip bir kısmını görmek sessiz bir
                  yalan olurdu. */}
              {sonuc && toplam > gosterilen && " · ilk " + gosterilen + " gösteriliyor"}
            </p>
          </div>

          <button
            type="button"
            onClick={onKapat}
            aria-label="Kapat"
            className="shrink-0 rounded-full px-2 text-base text-muted hover:bg-mist"
          >
            ✕
          </button>
        </div>

        {hata && <p className="px-5 py-4 text-sm text-red-700">{hata}</p>}

        {!hata && !sonuc && (
          <p className="px-5 py-4 text-sm text-muted">Aranıyor…</p>
        )}

        {!hata && sonuc && gosterilen === 0 && (
          <p className="px-5 py-4 text-sm text-muted">
            Bu kapsamda sonuç yok.
          </p>
        )}

        {!hata && sonuc && gosterilen > 0 && etiketModu && (
          <ul>
            {etiketler.map((t) => (
              <li key={t.tag}>
                <button
                  type="button"
                  onClick={() => onEtikete(t.tag)}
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

        {!hata && sonuc && gosterilen > 0 && !etiketModu && (
          <div>
            {satirlar.map((h, i) => (
              <SearchResultRow
                key={h.noteId + (h.annotationId || "") + i}
                hit={h}
                sorgu={sorgu}
                onAc={onNotaGit}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
