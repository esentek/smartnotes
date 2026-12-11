// Notun kaynakları: gövdenin altındaki bölüm.

import { useState } from "react";

import { notes as notesApi } from "../api/notes.js";
import { btn, field, ghost } from "../ui.js";

// SourcesSection, notun kaynak listesi ve ekleme yolu.
//
// GÖVDENİN ALTINDA, künyede değil (07 design → karar 19). Künyenin sağı
// biçim araçlarına ayrıldı ve üç dört kaynak orayı okunmaz yapardı.
// Altta durması okuma sırasına da uyuyor: kaynakça makalenin sonunda
// olur.
//
// TEK KAYNAKLI NOTTA DA AYNI YERDE. Künyedeki "Kaynak:" satırı kalktı;
// iki ayrı yerde kaynak göstermek, kullanıcının hangisine bakacağını
// bilememesi demekti.
export function SourcesSection({ noteId, sources, onDegisti }) {
  const [acik, setAcik] = useState(false);
  const [url, setUrl] = useState("");
  const [label, setLabel] = useState("");
  const [hata, setHata] = useState("");
  const [calisiyor, setCalisiyor] = useState(false);

  const liste = sources || [];

  async function cagir(is) {
    setHata("");
    setCalisiyor(true);
    try {
      onDegisti(await is());
      return true;
    } catch (ex) {
      setHata(ex.message);
      return false;
    } finally {
      setCalisiyor(false);
    }
  }

  async function ekle(e) {
    e.preventDefault();

    const tamam = await cagir(() =>
      notesApi.addSource(noteId, url.trim(), label.trim()),
    );
    if (!tamam) return;

    setUrl("");
    setLabel("");
    setAcik(false);
  }

  return (
    <section className="mt-10 border-t border-line pt-5">
      <h2 className="mb-2.5 text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-muted">
        Kaynaklar
      </h2>

      {liste.length === 0 && !acik && (
        // HATA DİLİ YOK: kaynaksız not geçerli bir not.
        <p className="mb-2 text-sm leading-6 text-muted">
          Bu notun kaynağı yazılmamış.
        </p>
      )}

      {liste.length > 0 && (
        <ul className="mb-2 space-y-1.5">
          {liste.map((s) => (
            <li key={s.id} className="flex items-baseline gap-2">
              {/* rel="noopener": bu olmadan açılan sayfa window.opener
                  üzerinden bizi başka bir adrese yönlendirebilir. */}
              <a
                className="min-w-0 flex-1 truncate text-sm leading-6 text-accent hover:underline"
                href={s.url}
                target="_blank"
                rel="noopener noreferrer"
                title={s.url}
              >
                {/* Ad varsa o yazılıyor, yoksa adresin kendisi. Adı
                    zorunlu kılmak her kaynak eklemeyi iki alanlık bir
                    forma çevirirdi. */}
                {s.label || s.url}
              </a>

              {s.label && (
                <span className="shrink-0 text-xs text-muted">{s.url}</span>
              )}

              <button
                type="button"
                onClick={() => cagir(() => notesApi.removeSource(noteId, s.id))}
                disabled={calisiyor}
                title="Kaynağı kaldır"
                className="shrink-0 rounded-lg px-2 py-0.5 text-xs font-medium text-muted hover:bg-red-50 hover:text-red-700"
              >
                {/* "Sil" DEĞİL: notun kendisini silen düğme de "Sil"
                    diyor ve ikisi aynı sayfada. Aynı kelime iki ayrı
                    şeyi silerse yanlış olana basmak an meselesi. */}
                Kaldır
              </button>
            </li>
          ))}
        </ul>
      )}

      {hata && <p className="mb-2 text-sm leading-6 text-red-700">{hata}</p>}

      {acik ? (
        <form onSubmit={ekle} className="max-w-xl space-y-2">
          <input
            className={field}
            value={url}
            onChange={(e) => setUrl(e.target.value)}
            aria-label="Kaynak adresi"
            placeholder="https://..."
            autoFocus
          />
          <input
            className={field}
            value={label}
            onChange={(e) => setLabel(e.target.value)}
            aria-label="Kaynağın adı"
            placeholder="Adı (isteğe bağlı)"
            maxLength={200}
          />

          {/* Linkin ne İŞE YARAMADIĞI yazılı: kullanıcı sunucunun o
              adresi okuduğunu sanıp "içeriği çekmiyor mu" diye
              bekliyor. */}
          <p className="text-xs leading-5 text-muted">
            Link yalnızca künye olarak saklanıyor; sunucu o adrese istek
            atmıyor ve içeriğini çekmiyor.
          </p>

          <div className="flex gap-2 pt-1">
            <button className={btn} disabled={calisiyor}>
              Ekle
            </button>
            <button
              type="button"
              className={ghost}
              onClick={() => {
                setAcik(false);
                setHata("");
              }}
            >
              Vazgeç
            </button>
          </div>
        </form>
      ) : (
        <button
          type="button"
          onClick={() => setAcik(true)}
          className="rounded-lg border border-line bg-white px-3 py-1 text-xs font-medium text-accent shadow-sm hover:border-accent"
        >
          + Kaynak ekle
        </button>
      )}
    </section>
  );
}
