// ROL:     DRIVING ADAPTER
//          Konu ağacının görünümü. Sunucudan gelen DÜZ listeyi ağaç
//          olarak çiziyor; iç içe yapıyı topics/tree.js kuruyor.
// KALIP:   -

import { useState } from "react";

import { buildTree, flattenVisible } from "./tree.js";

// GIRINTI, her seviyenin soldan kayması (piksel).
//
// 12'den 10'a indi: kenar çubuğu 240px ve girinti her seviyede birikiyor.
// Derin konu başlıklarında ada kalan yer bu iki pikselle gözle görülür biçimde
// artıyor, sığ ağaçta fark edilmiyor (design → karar 13).
const GIRINTI = 10;

// TopicTree, konu başlıklarını iç içe ağaç olarak çizer.
//
// Açık/kapalı durumu BURADA tutuluyor, her satırın kendi içinde değil.
// Satırda tutulsaydı ağaç yeniden çizildiğinde (konu başlığı eklenince,
// taşınınca) bütün dallar kapanırdı — kullanıcı her işlemden sonra
// ağacı baştan açmak zorunda kalırdı.
//
// `flat`, sunucudan gelen düz liste. `statuses`, dört okuma statüsü —
// istemcide sabit yazılmıyor, sunucudan geliyor.
export function TopicTree({
  flat,
  statuses,
  selectedId,
  onSelect,
  onAddTopic,
  onAddNote,
  onRename,
  onMove,
  onDelete,
}) {
  // Başlangıçta bütün kökler açık: kullanıcı defterini açtığında boş bir
  // liste değil kendi konularını görüyor.
  const [expanded, setExpanded] = useState(() => {
    const ids = new Set();
    for (const row of flat || []) {
      if (row && row.id && !row.parentId) ids.add(row.id);
    }
    return ids;
  });

  // Açık menü: hangi satırda ve hangi tür. İki menü var — ekleme ve
  // işlemler — ve aynı anda yalnız biri açık.
  const [menu, setMenu] = useState(null);

  const rows = flattenVisible(buildTree(flat), expanded);

  function toggle(id) {
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  function menuAc(id, kind) {
    setMenu((prev) => (prev && prev.id === id && prev.kind === kind ? null : { id, kind }));
  }

  if (rows.length === 0) {
    return (
      <div className="text-sm text-stone-500 leading-6">
        <p>Henüz konu başlığı yok.</p>
        <button
          className="mt-2 text-accent underline"
          onClick={() => onAddTopic("")}
        >
          İlk konu başlığını ekle
        </button>
      </div>
    );
  }

  return (
    <ul className="text-base space-y-0.5">
      {rows.map((row) => {
        const notlarMi = row.kind === "notes";
        const secili = selectedId === row.id;
        const menuAcik = menu !== null && menu.id === row.id;

        // Düğmeler AKIŞTAN ÇIKTI: satırın sağ kenarında, adın üstünde
        // duruyorlar. Akışta dursalardı her satırdan 48px yer yerlerdi
        // ve derin başlıkların adı okunamazdı (design → karar 13).
        //
        // Görünürlük: imleç satırın üzerinde, satır içinde klavye odağı
        // var, satır seçili ya da menüsü açık. İmleci olmayan cihazda
        // (dokunmatik) her satırda görünüyor — orada "üzerine gelme" yok.
        //
        // Düğmeler HER ZAMAN DOM'da; yalnız görünürlükleri değişiyor.
        // Koşullu çizilseydi klavyeyle gezen kullanıcı onlara hiç
        // ulaşamazdı.
        const gorunurluk =
          secili || menuAcik
            ? "opacity-100"
            : "opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 [@media(hover:none)]:opacity-100";

        return (
          <li key={row.id}>
            <div
              className={
                "group relative flex items-center rounded-xl " +
                (secili ? "bg-mist" : "hover:bg-mist focus-within:bg-mist")
              }
              style={{ paddingLeft: row.depth * GIRINTI + "px" }}
            >
              <button
                className="h-8 w-6 shrink-0 text-stone-400"
                onClick={() => toggle(row.id)}
                aria-label={row.isExpanded ? "Kapat" : "Aç"}
                aria-expanded={row.isExpanded}
              >
                {row.isExpanded ? "▾" : "▸"}
              </button>

              {/* Ada tıklamak İKİSİNİ BİRDEN yapıyor: seçiyor ve
                  açıp kapatıyor. Önce yalnız ok açıyordu, kullanıcı ada
                  tıklayıp hiçbir şey olmayınca takılıyordu. Ok ayrı
                  duruyor çünkü bazen seçimi değiştirmeden bir dalı
                  kapatmak isteniyor (design → karar 16).

                  Notlar satırı SEÇİLMİYOR: sanal bir düğüm, seçilince
                  gösterilecek bir içeriği yok. Yalnız açılıp kapanıyor. */}
              <button
                className={
                  "flex-1 min-w-0 text-left py-1.5 pr-1 truncate " +
                  (notlarMi ? "text-stone-500 italic" : "")
                }
                onClick={() => {
                  if (!notlarMi) onSelect(row.id);
                  toggle(row.id);
                }}
                title={row.name}
              >
                {row.name}
              </button>

              {notlarMi ? (
                // Notlar GERÇEK BİR KONU BAŞLIĞI DEĞİL: veritabanında
                // karşılığı yok. Bu yüzden yeniden adlandırma, taşıma,
                // silme ve ekleme sunulmuyor. Kullanıcının onu başlık
                // sanmaması için ne olduğunu söyleyen bir ipucu var.
                <span
                  className="mr-2 h-5 w-5 shrink-0 flex items-center justify-center rounded-full border border-stone-300 text-[10px] text-stone-500"
                  title="Bu başlığa ait notlar"
                  aria-label="Bu başlığa ait notlar"
                >
                  i
                </span>
              ) : (
                <div
                  className={
                    "absolute right-0 inset-y-0 flex items-center gap-0.5 pl-4 pr-1 rounded-r-xl bg-mist transition-opacity " +
                    gorunurluk
                  }
                >
                  <button
                    className="h-8 w-8 flex items-center justify-center rounded-lg text-stone-500 hover:bg-white"
                    aria-label={row.name + " altına ekle"}
                    onClick={() => menuAc(row.id, "add")}
                  >
                    +
                  </button>
                  <button
                    className="h-8 w-8 flex items-center justify-center rounded-lg text-stone-500 hover:bg-white"
                    aria-label={row.name + " işlemleri"}
                    onClick={() => menuAc(row.id, "actions")}
                  >
                    ⋯
                  </button>
                </div>
              )}

              {/* Menüler solmayan katmanda: düğme sarmalayıcısının içinde
                  olsalardı imleç satırdan çıkınca menü de kaybolurdu. */}
              {menuAcik && menu.kind === "add" && (
                <Menu>
                  <MenuItem
                    onClick={() => {
                      setMenu(null);
                      onAddTopic(row.id);
                    }}
                  >
                    Konu Başlığı Ekle
                  </MenuItem>
                  <MenuItem
                    onClick={() => {
                      setMenu(null);
                      onAddNote(row.id);
                    }}
                  >
                    Not Ekle
                  </MenuItem>
                </Menu>
              )}

              {menuAcik && menu.kind === "actions" && (
                <Menu>
                  <MenuItem
                    onClick={() => {
                      setMenu(null);
                      onRename(row.id, row.name);
                    }}
                  >
                    Yeniden adlandır
                  </MenuItem>
                  <MenuItem
                    onClick={() => {
                      setMenu(null);
                      onMove(row.id, row.name);
                    }}
                  >
                    Taşı
                  </MenuItem>
                  <MenuItem
                    danger
                    onClick={() => {
                      setMenu(null);
                      onDelete(row.id, row.name);
                    }}
                  >
                    Sil
                  </MenuItem>
                </Menu>
              )}
            </div>

            {/* Dört statü NOTLAR düğümünün altında; başlığın kendi altında
                değil. Seçime de bağlı değil — sıradan bir dal oldular,
                görünürlük açık/kapalı durumundan geliyor
                (design → karar 17). */}
            {notlarMi && row.isExpanded && (
              <StatusList statuses={statuses} depth={row.depth} />
            )}
          </li>
        );
      })}
    </ul>
  );
}

// Menu, satırın sağ altına açılan kutu.
function Menu({ children }) {
  return (
    <div className="absolute right-0 top-full z-20 mt-1 w-44 rounded-2xl border border-stone-200 bg-white shadow-sm py-1">
      {children}
    </div>
  );
}

// MenuItem, menü satırı. `danger`, geri alınamaz işlem (silme).
function MenuItem({ children, onClick, danger }) {
  return (
    <button
      className={
        "w-full text-left px-4 py-2.5 text-sm hover:bg-mist " +
        (danger ? "text-red-700" : "")
      }
      onClick={onClick}
    >
      {children}
    </button>
  );
}

// StatusList, bir konu başlığının altındaki dört okuma statüsü.
//
// Statüler ŞU AN BOŞ: not sonraki fazda geliyor. Yine de çizilmeleri
// gerekiyor, çünkü kullanıcı akışı "her konu başlığı altında dördü hazır
// görünür" diyor — kullanıcı notunu nereye koyacağını buradan görüyor.
function StatusList({ statuses, depth }) {
  if (!statuses || statuses.length === 0) return null;

  return (
    <div style={{ paddingLeft: depth * GIRINTI + 28 + "px" }}>
      {statuses.map((st) => (
        <div key={st.value} className="mt-1">
          <div className="text-[11px] uppercase tracking-wide text-stone-400">
            {st.label}
          </div>
          <p className="text-xs text-stone-400 pl-1">Boş</p>
        </div>
      ))}
    </div>
  );
}
