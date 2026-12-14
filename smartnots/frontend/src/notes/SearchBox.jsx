// Header'ın ortasındaki arama kapsülü: kutu, altındaki çipler ve
// kutunun altından inen sonuç listesi.

import { useCallback, useEffect, useRef, useState } from "react";

import { search as searchApi } from "../api/search.js";
import { tags as tagsApi } from "../api/tags.js";
import { TAG_MODE, MODES, findMode, DEFAULT_MODE } from "./searchModes.js";
import { SearchResultRow } from "./SearchResultRow.jsx";

// DROPDOWN_LIMIT, açılır listede en çok kaç satır görünüyor.
//
// Sekiz: daha fazlası listeyi kaydırma kutusuna çeviriyor ve açılır
// liste kaydırılacak bir yer değil — tam sayfa sonuç o iş için var.
export const DROPDOWN_LIMIT = 8;

// TAG_LIMIT, etiket modunda gösterilen en çok satır.
const TAG_LIMIT = 12;

// fold, dile duyarlı küçültme.
//
// `toLowerCase()` DEĞİL: Türkçe'yi bilmiyor (ADR-0034).
// `toLocaleLowerCase("tr")` dile duyarlı ve `localeCompare(a,b,"tr")`
// ile aynı aileden. Etiket adlarını süzerken kullanılıyor: kullanıcı
// "agg" yazdığında "Aggregate" de görünmeli. Etiketin KİMLİĞİ
// etkilenmiyor — `Aggregate` ile `aggregate` hâlâ iki ayrı etiket,
// ikisi de sonuçta görünüyor (ADR-0035).
const fold = (s) => String(s || "").toLocaleLowerCase("tr");

// SearchBox, arama kapsülü.
//
// DURUM BURADA, adreste değil: açılır liste geçici bir katman, Esc
// kapatıyor, dışına tıklamak kapatıyor ve sayfa yenilenince gitmesi
// beklenen davranış. Kalıcı olan tam sayfa sonucun adresi var
// (09 design → karar 10).
// `otomatikOdak`, kutu çizilir çizilmez ona odaklanılmasını ister.
//
// ŞERİT KAPANABİLİYOR ve kapalıyken bu bileşen hiç çizilmiyor — yani
// aşağıdaki Ctrl+K dinleyicisi de yok. Kapalı şeritte Ctrl+K'ya basmak
// şeridi AÇIYOR (Desk.jsx) ve kutu yeni çizildiği için odak buradan
// veriliyor. Olmasaydı kısayol şeridi açar, imleç boşta kalırdı.
export function SearchBox({ onGoToNote, onTagPick, onSeeAll, autoFocus }) {
  const [mode, setMode] = useState(DEFAULT_MODE);
  const [written, setTyped] = useState("");

  // arananSoz, SON ARANAN söz. `yazilan`'dan ayrı: kullanıcı yazmaya
  // devam ederken sonuçlar hâlâ eski sorguya ait ve vurgulama onun
  // üzerinden yapılmalı.
  const [searchedPhrase, setSearchedPhrase] = useState("");
  const [searchedMode, setSearchedMode] = useState(DEFAULT_MODE);

  const [result, setResult] = useState(null);
  const [loading, setLoading] = useState(false);
  const [err, setError] = useState("");
  const [open, setOpen] = useState(false);
  const [cursor, setCursor] = useState(-1);

  const shellRef = useRef(null);
  const inputRef = useRef(null);

  const selected = findMode(mode);

  // search, aramayı çalıştırır.
  //
  // AÇIK BİR HAREKETLE çağrılıyor: Enter, ara düğmesi ya da çip
  // değişikliği. Yazarken çağrılmıyor — her tuşta veritabanına gitmek
  // ve yarım yazılmış kelimenin sonucunu göstermek yanıltıcı olurdu
  // (09 design → karar 9).
  const search = useCallback(async (query, searchMode) => {
    const clean = String(query || "").trim();
    if (!clean) return;

    setSearchedPhrase(clean);
    setSearchedMode(searchMode);
    setCursor(-1);
    setError("");
    setLoading(true);
    setOpen(true);

    try {
      if (searchMode === TAG_MODE) {
        // ETİKET MODU var olan ucu okuyor: bütün etiketler
        // sayılarıyla tek istekte geliyor ve adlar burada süzülüyor.
        const r = await tagsApi.list();
        const k = fold(clean);
        const matching = (r.tags || []).filter((t) => fold(t.tag).includes(k));
        setResult({
          tags: matching.slice(0, TAG_LIMIT),
          total: matching.length,
        });
      } else {
        const r = await searchApi.notes(clean, searchMode, DROPDOWN_LIMIT);
        setResult({ hits: r.hits || [], total: r.total || 0 });
      }
    } catch (ex) {
      setResult(null);
      setError(ex.message);
    } finally {
      setLoading(false);
    }
  }, []);

  // Çip değişince KUTUDA YAZI VARSA yeniden aranıyor.
  //
  // Kullanıcıdan Enter'a ikinci kez basması istenmiyor: kutuda yazı
  // varken çip değiştirmek açık bir niyet (spec → "Kapsam değişikliği
  // aramayı yeniler").
  function pickMode(next) {
    setMode(next);
    inputRef.current?.focus();

    if (written.trim()) search(written, next);
  }

  // Esc kapatıyor ve KUTUDAKİ YAZI KALIYOR: kullanıcı aramayı
  // kapatmak istedi, yazdığını silmek istemedi.
  //
  // Ctrl+K kutuya odaklanıyor — nerede olursa olsun. Açılır liste
  // kapalıyken de çalışıyor, çünkü işi aramayı başlatmak.
  useEffect(() => {
    function handleKey(e) {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        inputRef.current?.focus();
        inputRef.current?.select();
      }
    }
    window.addEventListener("keydown", handleKey);
    return () => window.removeEventListener("keydown", handleKey);
  }, []);

  // Açılışta odak YALNIZ istenirse. Bağımlılık listesi boş: kutu her
  // çizildiğinde değil, ilk çizildiğinde bakılıyor — şerit Ctrl+K ile
  // açıldıysa bu bileşen zaten yeni doğmuş oluyor.
  useEffect(() => {
    if (autoFocus) inputRef.current?.focus();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Dışına tıklamak kapatıyor. Kapsülün İÇİNE tıklamak kapatmıyor:
  // çipe basmak da bir tıklama ve listeyi kapatmaması gerekiyor.
  useEffect(() => {
    if (!open) return;

    function click(e) {
      if (!shellRef.current?.contains(e.target)) setOpen(false);
    }
    document.addEventListener("mousedown", click);
    return () => document.removeEventListener("mousedown", click);
  }, [open]);

  const rows = result?.hits || [];
  const tags = result?.tags || [];
  const total = result?.total || 0;
  const tagMode = searchedMode === TAG_MODE;
  const count = tagMode ? tags.length : rows.length;

  function openResult(i) {
    if (tagMode) {
      const t = tags[i];
      if (t) {
        setOpen(false);
        onTagPick(t.tag);
      }
      return;
    }
    const h = rows[i];
    if (h) {
      setOpen(false);
      onGoToNote(h.noteId);
    }
  }

  function inputKey(e) {
    if (e.key === "Escape") {
      e.preventDefault();
      setOpen(false);
      return;
    }
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (count > 0) setCursor((i) => (i + 1) % count);
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      if (count > 0) setCursor((i) => (i <= 0 ? count - 1 : i - 1));
      return;
    }
    if (e.key === "Enter") {
      e.preventDefault();
      // İmleç bir satırdaysa Enter o satırı AÇIYOR, yeniden
      // aramıyor: klavyeyle gezinen kullanıcı seçtiği sonuca
      // gitmek istiyor.
      if (open && cursor >= 0) openResult(cursor);
      else search(written, mode);
    }
  }

  return (
    <div ref={shellRef} className="relative min-w-0 flex-1 max-w-xl">
      {/* KAPSÜL. Odaklanınca accent halkası ve yumuşak gölge: aramanın
          açık olduğu, kutuya bakmadan da belli oluyor. */}
      <div
        className={
          "flex items-center gap-1.5 rounded-full border bg-white pl-3 pr-1 " +
          "transition-shadow " +
          (open
            ? "border-accent/60 shadow-md shadow-accent/5"
            : "border-line hover:border-accent/40")
        }
      >
        <input
          ref={inputRef}
          value={written}
          onChange={(e) => setTyped(e.target.value)}
          onFocus={() => setOpen(true)}
          onKeyDown={inputKey}
          placeholder={selected.hint}
          aria-label={selected.hint}
          className="min-w-0 flex-1 bg-transparent py-2 text-sm outline-none placeholder:text-muted/80"
        />

        <button
          type="button"
          onClick={() => search(written, mode)}
          disabled={!written.trim()}
          aria-label="Ara"
          title="Ara  (Enter)"
          className={
            "shrink-0 rounded-full px-3 py-1.5 text-sm transition-colors " +
            (written.trim()
              ? "bg-accent text-white hover:opacity-90"
              : "text-muted/60")
          }
        >
          {loading ? "…" : "Ara"}
        </button>
      </div>

      {/* ÇİPLER HER ZAMAN GÖRÜNÜR, açılır bir listenin içinde
          saklanmıyor (09 design → karar 12).

          Yazı tipi `font-label` (Manrope): ipliğin "İŞARETLİ CÜMLE" /
          "ETİKETLER" başlıkları da o ailede, yani arayüz aynı dili
          konuşuyor. */}
      <div
        role="group"
        aria-label="Nerede aranacak"
        className="mt-1.5 flex items-center justify-center gap-1"
      >
        {MODES.map((m) => (
          <button
            key={m.value}
            type="button"
            onClick={() => pickMode(m.value)}
            aria-pressed={m.value === mode}
            className={
              "rounded-full px-2.5 py-0.5 font-label text-[0.6875rem] " +
              "font-semibold uppercase tracking-[0.08em] transition-colors " +
              (m.value === mode
                ? "bg-accentSoft text-accent"
                : "text-muted hover:bg-mist")
            }
          >
            {m.label}
          </button>
        ))}
      </div>

      {open && (searchedPhrase || err) && (
        <div
          role="listbox"
          aria-label={'"' + searchedPhrase + '" için sonuçlar'}
          className="absolute left-0 right-0 top-full z-50 mt-2 overflow-hidden rounded-2xl border border-line bg-white shadow-xl"
        >
          {err && <p className="px-4 py-3 text-sm text-red-700">{err}</p>}

          {!err && loading && (
            <p className="px-4 py-3 text-sm text-muted">Aranıyor…</p>
          )}

          {!err && !loading && count === 0 && (
            <EmptyResult
              phrase={searchedPhrase}
              mode={searchedMode}
              onPickMode={pickMode}
            />
          )}

          {!err && !loading && count > 0 && tagMode && (
            <ul>
              {tags.map((t, i) => (
                <li key={t.tag}>
                  <button
                    type="button"
                    onClick={() => openResult(i)}
                    aria-current={i === cursor ? "true" : undefined}
                    className={
                      "flex w-full items-baseline gap-2 border-b border-threadLine " +
                      "px-4 py-2.5 text-left last:border-b-0 hover:bg-card/60 " +
                      (i === cursor ? "bg-card/80" : "")
                    }
                  >
                    <span className="min-w-0 flex-1 truncate text-sm text-mark">
                      #{t.tag}
                    </span>
                    <span className="shrink-0 text-xs text-muted">
                      {t.count}
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          )}

          {!err && !loading && count > 0 && !tagMode && (
            <>
              {rows.map((h, i) => (
                <SearchResultRow
                  key={h.noteId + (h.annotationId || "") + i}
                  hit={h}
                  query={searchedPhrase}
                  selected={i === cursor}
                  onOpen={(id) => {
                    setOpen(false);
                    onGoToNote(id);
                  }}
                />
              ))}

              {/* TÜMÜNÜ GÖR yalnız sonuç sığmadığında: her aramada
                  görünen bir satır, sekiz sonucun hepsi listede
                  dururken kullanıcıyı boşa tıklatırdı. */}
              {total > rows.length && (
                <button
                  type="button"
                  onClick={() => {
                    setOpen(false);
                    onSeeAll(searchedMode, searchedPhrase);
                  }}
                  className="flex w-full items-center justify-between gap-2 bg-card/40 px-4 py-2.5 text-left text-sm text-accent hover:bg-card"
                >
                  <span>{total} sonucun tümünü gör</span>
                  <span aria-hidden="true">→</span>
                </button>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
}

// EmptyResult, sonuç çıkmadığında görünen ileti.
//
// ÇİPLER KENDİSİ ÖNERİ OLUYOR: yeni bir ekran yok, var olan seçenekler
// öne çıkıyor. Kullanıcı sorguyu yeniden yazmak zorunda kalmıyor
// (spec → "Sonuç yoksa başka kapsam önerilir").
function EmptyResult({ phrase, mode, onPickMode }) {
  const others = MODES.filter((m) => m.value !== mode);

  return (
    <div className="px-4 py-3">
      <p className="text-sm text-ink">
        <span className="font-medium">{"“" + phrase + "”"}</span>{" "}
        {findMode(mode).label.toLocaleLowerCase("tr")} kapsamında bulunamadı.
      </p>

      <p className="mt-2 text-xs text-muted">Başka bir yerde dene:</p>

      <div className="mt-1.5 flex flex-wrap gap-1">
        {others.map((m) => (
          <button
            key={m.value}
            type="button"
            onClick={() => onPickMode(m.value)}
            className="rounded-full border border-line px-2.5 py-1 font-label text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-muted hover:bg-mist"
          >
            {m.label}
          </button>
        ))}
      </div>
    </div>
  );
}
