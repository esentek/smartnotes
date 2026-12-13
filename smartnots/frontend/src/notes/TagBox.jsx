// Etiket ekleme kutusu: yazarken var olanları öneriyor.

import { useEffect, useRef, useState } from "react";

import { tags as tagsApi } from "../api/tags.js";
import { MAX_TAG } from "./limits.js";

// ONERI_SINIRI, aynı anda gösterilen öneri sayısı.
const ONERI_SINIRI = 8;

// TagBox, etiket adını alan kutu.
//
// ÖNERİ LİSTESİ BİR GÜVENLİK DEĞİL KOLAYLIK AMA ASIL İŞİ ŞU:
// büyük/küçük harf bu projede AYRIM sayılıyor, yani "Aggregate" ile
// "aggregate" iki ayrı etiket (08 design → karar 9). Birleştirmek
// Türkçe'de elle yazılmış bir harf eşlemesi gerektiriyor —
// `strings.ToLower` "I" harfini "i" yapıyor, Türkçe'de "ı" olması
// gerekirken.
//
// Hatayı doğduğu yerde engellemek daha ucuz: kullanıcı `agg` yazınca
// var olan `aggregate` görünüyor ve tıklıyor. İkinci bir yazım açmak
// için bilerek öyle yazması gerekiyor.
//
// `#` KULLANICIDAN İSTENMİYOR, çizimde ekleniyor: saklanan ada girseydi
// aynı etiket `#ddd` ve `ddd` diye iki kere doğabilirdi.
export function TagBox({ current, onEkle, onClose }) {
  const [value, setDeger] = useState("");
  const [hepsi, setHepsi] = useState([]);
  const box = useRef(null);

  // Var olan etiketler BİR KERE çekiliyor, her tuşta değil: liste
  // kullanıcının kendi defterinden geliyor ve kutu açıkken değişmiyor.
  useEffect(() => {
    let iptal = false;

    tagsApi
      .list()
      .then((r) => {
        if (!iptal) setHepsi(r?.tags || []);
      })
      .catch(() => {
        // Öneri gelmemesi yazmayı ENGELLEMİYOR: kutu çalışmaya devam
        // ediyor, yalnız liste boş kalıyor.
      });

    return () => {
      iptal = true;
    };
  }, []);

  useEffect(() => {
    box.current?.focus();
  }, []);

  const written = value.trim();

  // Zaten takılı olanlar listede YOK: tıklandığında hiçbir şey
  // olmayacak bir öneri göstermek, kullanıcıyı boş yere uğraştırır.
  const takili = new Set(current || []);
  const oneriler = hepsi
    .filter((t) => !takili.has(t.tag))
    .filter((t) => !written || t.tag.includes(written))
    .slice(0, ONERI_SINIRI);

  function gonder(name) {
    const temiz = (name ?? written).trim();
    if (!temiz) return;

    onEkle(temiz);
    setDeger("");
  }

  return (
    <div className="rounded-xl border border-line bg-white p-2 shadow-lg">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          gonder();
        }}
        className="flex items-center gap-1"
      >
        <span aria-hidden="true" className="pl-1 text-sm text-muted">
          #
        </span>
        <input
          ref={box}
          value={value}
          onChange={(e) => setDeger(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Escape") onClose();
          }}
          aria-label="Etiket adı"
          placeholder="etiket adı"
          maxLength={MAX_TAG}
          className="min-w-0 flex-1 bg-transparent text-sm outline-none"
        />
        <button
          type="submit"
          disabled={!written}
          className="rounded-lg bg-accent px-2.5 py-1 text-xs font-medium text-white disabled:opacity-40"
        >
          Ekle
        </button>
        <button
          type="button"
          onClick={onClose}
          aria-label="Kapat"
          className="rounded-lg px-1.5 py-1 text-xs text-muted hover:bg-card"
        >
          ✕
        </button>
      </form>

      {oneriler.length > 0 && (
        <ul className="mt-1.5 max-h-40 overflow-y-auto border-t border-line/60 pt-1.5">
          {oneriler.map((t) => (
            <li key={t.tag}>
              <button
                type="button"
                onClick={() => gonder(t.tag)}
                className="flex w-full items-baseline gap-2 rounded-lg px-1.5 py-1 text-left text-sm hover:bg-card"
              >
                <span className="min-w-0 flex-1 truncate text-mark">
                  #{t.tag}
                </span>
                <span className="shrink-0 text-xs text-muted">{t.count}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
