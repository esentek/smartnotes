// Header'ın ortasındaki arama kapsülü: kutu, altındaki çipler ve
// kutunun altından inen sonuç listesi.

import { useCallback, useEffect, useRef, useState } from "react";

import { search as searchApi } from "../api/search.js";
import { tags as tagsApi } from "../api/tags.js";
import { TAG_MODE, MODLAR, findMode, DEFAULT_MODE } from "./searchModes.js";
import { SearchResultRow } from "./SearchResultRow.jsx";

// ACILIR_SINIR, açılır listede en çok kaç satır görünüyor.
//
// Sekiz: daha fazlası listeyi kaydırma kutusuna çeviriyor ve açılır
// liste kaydırılacak bir yer değil — tam sayfa sonuç o iş için var.
export const ACILIR_SINIR = 8;

// ETIKET_SINIRI, etiket modunda gösterilen en çok satır.
const TAG_LIMIT = 12;

// katla, dile duyarlı küçültme.
//
// `toLowerCase()` DEĞİL: Türkçe'yi bilmiyor (ADR-0034).
// `toLocaleLowerCase("tr")` dile duyarlı ve `localeCompare(a,b,"tr")`
// ile aynı aileden. Etiket adlarını süzerken kullanılıyor: kullanıcı
// "agg" yazdığında "Aggregate" de görünmeli. Etiketin KİMLİĞİ
// etkilenmiyor — `Aggregate` ile `aggregate` hâlâ iki ayrı etiket,
// ikisi de sonuçta görünüyor (ADR-0035).
const katla = (s) => String(s || "").toLocaleLowerCase("tr");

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
export function SearchBox({ onNotaGit, onEtikete, onTumunuGor, otomatikOdak }) {
  const [mod, setMod] = useState(DEFAULT_MODE);
  const [written, setYazilan] = useState("");

  // arananSoz, SON ARANAN söz. `yazilan`'dan ayrı: kullanıcı yazmaya
  // devam ederken sonuçlar hâlâ eski sorguya ait ve vurgulama onun
  // üzerinden yapılmalı.
  const [arananSoz, setArananSoz] = useState("");
  const [arananMod, setArananMod] = useState(DEFAULT_MODE);

  const [sonuc, setSonuc] = useState(null);
  const [yukleniyor, setYukleniyor] = useState(false);
  const [err, setHata] = useState("");
  const [open, setAcik] = useState(false);
  const [imlec, setImlec] = useState(-1);

  const kapsulRef = useRef(null);
  const girdiRef = useRef(null);

  const selected = findMode(mod);

  // ara, aramayı çalıştırır.
  //
  // AÇIK BİR HAREKETLE çağrılıyor: Enter, ara düğmesi ya da çip
  // değişikliği. Yazarken çağrılmıyor — her tuşta veritabanına gitmek
  // ve yarım yazılmış kelimenin sonucunu göstermek yanıltıcı olurdu
  // (09 design → karar 9).
  const ara = useCallback(async (query, hangiMod) => {
    const temiz = String(query || "").trim();
    if (!temiz) return;

    setArananSoz(temiz);
    setArananMod(hangiMod);
    setImlec(-1);
    setHata("");
    setYukleniyor(true);
    setAcik(true);

    try {
      if (hangiMod === TAG_MODE) {
        // ETİKET MODU var olan ucu okuyor: bütün etiketler
        // sayılarıyla tek istekte geliyor ve adlar burada süzülüyor.
        const r = await tagsApi.list();
        const k = katla(temiz);
        const eslesen = (r.tags || []).filter((t) => katla(t.tag).includes(k));
        setSonuc({
          tags: eslesen.slice(0, TAG_LIMIT),
          total: eslesen.length,
        });
      } else {
        const r = await searchApi.notes(temiz, hangiMod, ACILIR_SINIR);
        setSonuc({ hits: r.hits || [], total: r.total || 0 });
      }
    } catch (ex) {
      setSonuc(null);
      setHata(ex.message);
    } finally {
      setYukleniyor(false);
    }
  }, []);

  // Çip değişince KUTUDA YAZI VARSA yeniden aranıyor.
  //
  // Kullanıcıdan Enter'a ikinci kez basması istenmiyor: kutuda yazı
  // varken çip değiştirmek açık bir niyet (spec → "Kapsam değişikliği
  // aramayı yeniler").
  function modSec(next) {
    setMod(next);
    girdiRef.current?.focus();

    if (written.trim()) ara(written, next);
  }

  // Esc kapatıyor ve KUTUDAKİ YAZI KALIYOR: kullanıcı aramayı
  // kapatmak istedi, yazdığını silmek istemedi.
  //
  // Ctrl+K kutuya odaklanıyor — nerede olursa olsun. Açılır liste
  // kapalıyken de çalışıyor, çünkü işi aramayı başlatmak.
  useEffect(() => {
    function tus(e) {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        girdiRef.current?.focus();
        girdiRef.current?.select();
      }
    }
    window.addEventListener("keydown", tus);
    return () => window.removeEventListener("keydown", tus);
  }, []);

  // Açılışta odak YALNIZ istenirse. Bağımlılık listesi boş: kutu her
  // çizildiğinde değil, ilk çizildiğinde bakılıyor — şerit Ctrl+K ile
  // açıldıysa bu bileşen zaten yeni doğmuş oluyor.
  useEffect(() => {
    if (otomatikOdak) girdiRef.current?.focus();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Dışına tıklamak kapatıyor. Kapsülün İÇİNE tıklamak kapatmıyor:
  // çipe basmak da bir tıklama ve listeyi kapatmaması gerekiyor.
  useEffect(() => {
    if (!open) return;

    function tikla(e) {
      if (!kapsulRef.current?.contains(e.target)) setAcik(false);
    }
    document.addEventListener("mousedown", tikla);
    return () => document.removeEventListener("mousedown", tikla);
  }, [open]);

  const rows = sonuc?.hits || [];
  const tags = sonuc?.tags || [];
  const total = sonuc?.total || 0;
  const tagMode = arananMod === TAG_MODE;
  const count = tagMode ? tags.length : rows.length;

  function ac(i) {
    if (tagMode) {
      const t = tags[i];
      if (t) {
        setAcik(false);
        onEtikete(t.tag);
      }
      return;
    }
    const h = rows[i];
    if (h) {
      setAcik(false);
      onNotaGit(h.noteId);
    }
  }

  function girdiTus(e) {
    if (e.key === "Escape") {
      e.preventDefault();
      setAcik(false);
      return;
    }
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (count > 0) setImlec((i) => (i + 1) % count);
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      if (count > 0) setImlec((i) => (i <= 0 ? count - 1 : i - 1));
      return;
    }
    if (e.key === "Enter") {
      e.preventDefault();
      // İmleç bir satırdaysa Enter o satırı AÇIYOR, yeniden
      // aramıyor: klavyeyle gezinen kullanıcı seçtiği sonuca
      // gitmek istiyor.
      if (open && imlec >= 0) ac(imlec);
      else ara(written, mod);
    }
  }

  return (
    <div ref={kapsulRef} className="relative min-w-0 flex-1 max-w-xl">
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
          ref={girdiRef}
          value={written}
          onChange={(e) => setYazilan(e.target.value)}
          onFocus={() => setAcik(true)}
          onKeyDown={girdiTus}
          placeholder={selected.ipucu}
          aria-label={selected.ipucu}
          className="min-w-0 flex-1 bg-transparent py-2 text-sm outline-none placeholder:text-muted/80"
        />

        <button
          type="button"
          onClick={() => ara(written, mod)}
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
          {yukleniyor ? "…" : "Ara"}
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
        {MODLAR.map((m) => (
          <button
            key={m.value}
            type="button"
            onClick={() => modSec(m.value)}
            aria-pressed={m.value === mod}
            className={
              "rounded-full px-2.5 py-0.5 font-label text-[0.6875rem] " +
              "font-semibold uppercase tracking-[0.08em] transition-colors " +
              (m.value === mod
                ? "bg-accentSoft text-accent"
                : "text-muted hover:bg-mist")
            }
          >
            {m.label}
          </button>
        ))}
      </div>

      {open && (arananSoz || err) && (
        <div
          role="listbox"
          aria-label={'"' + arananSoz + '" için sonuçlar'}
          className="absolute left-0 right-0 top-full z-50 mt-2 overflow-hidden rounded-2xl border border-line bg-white shadow-xl"
        >
          {err && <p className="px-4 py-3 text-sm text-red-700">{err}</p>}

          {!err && yukleniyor && (
            <p className="px-4 py-3 text-sm text-muted">Aranıyor…</p>
          )}

          {!err && !yukleniyor && count === 0 && (
            <EmptyResult soz={arananSoz} mod={arananMod} onModSec={modSec} />
          )}

          {!err && !yukleniyor && count > 0 && tagMode && (
            <ul>
              {tags.map((t, i) => (
                <li key={t.tag}>
                  <button
                    type="button"
                    onClick={() => ac(i)}
                    aria-current={i === imlec ? "true" : undefined}
                    className={
                      "flex w-full items-baseline gap-2 border-b border-threadLine " +
                      "px-4 py-2.5 text-left last:border-b-0 hover:bg-card/60 " +
                      (i === imlec ? "bg-card/80" : "")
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

          {!err && !yukleniyor && count > 0 && !tagMode && (
            <>
              {rows.map((h, i) => (
                <SearchResultRow
                  key={h.noteId + (h.annotationId || "") + i}
                  hit={h}
                  query={arananSoz}
                  selected={i === imlec}
                  onAc={(id) => {
                    setAcik(false);
                    onNotaGit(id);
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
                    setAcik(false);
                    onTumunuGor(arananMod, arananSoz);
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

// BosSonuc, sonuç çıkmadığında görünen ileti.
//
// ÇİPLER KENDİSİ ÖNERİ OLUYOR: yeni bir ekran yok, var olan seçenekler
// öne çıkıyor. Kullanıcı sorguyu yeniden yazmak zorunda kalmıyor
// (spec → "Sonuç yoksa başka kapsam önerilir").
function EmptyResult({ soz, mod, onModSec }) {
  const digerleri = MODLAR.filter((m) => m.value !== mod);

  return (
    <div className="px-4 py-3">
      <p className="text-sm text-ink">
        <span className="font-medium">{"“" + soz + "”"}</span>{" "}
        {findMode(mod).label.toLocaleLowerCase("tr")} kapsamında bulunamadı.
      </p>

      <p className="mt-2 text-xs text-muted">Başka bir yerde dene:</p>

      <div className="mt-1.5 flex flex-wrap gap-1">
        {digerleri.map((m) => (
          <button
            key={m.value}
            type="button"
            onClick={() => onModSec(m.value)}
            className="rounded-full border border-line px-2.5 py-1 font-label text-[0.6875rem] font-semibold uppercase tracking-[0.08em] text-muted hover:bg-mist"
          >
            {m.label}
          </button>
        ))}
      </div>
    </div>
  );
}
