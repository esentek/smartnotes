// Not sayfasının sağındaki etiket rayı.

import { useEffect, useState } from "react";

import { tags as tagsApi } from "../api/tags.js";

import { RailToggle } from "../ui/RailToggle.jsx";
import { ResizeHandle } from "../ui/ResizeHandle.jsx";
import {
  TAG,
  readCollapsed,
  readWidth,
  writeCollapsed,
  writeWidth,
} from "../ui/sidebarWidth.js";

// TagRail, not sayfasının sağındaki etiket rayı.
//
// Yeri KÜNYE ÇİZGİSİNİN ALTINDA, gövdenin sağında — künyenin içinden
// geçmiyor, çünkü künyenin sağı biçim araçlarına ayrıldı.
//
// İÇİ BU FAZDA BOŞ. Etiket NOTA değil SEÇİME takılıyor
// (01-kullanici-akislari → 7) ve açıklama henüz yok. Kabuğu şimdi
// çizmenin sebebi tasarımın bütün olarak görülmesi; verisi `tag-index`
// ile geliyor.
//
// ZEMİNİ YOK. Önce `rail` zeminliydi ve not yüzeyinin beyazını bölüyordu;
// rayı ayıran şey zemin değil sol kenarındaki çizgi.
//
// Genişliği ve açık/kapalı durumu KENDİ tutuyor, Desk'ten gelmiyor: ray
// yalnız not sayfasında var ve durumu yukarı taşımak Desk'e kullanmadığı
// alanlar eklemek olurdu.
// GORUNUMLER, rayın iki görünümü (08 design → karar 7).
const VIEWS = [
  { value: "not", name: "Bu notun etiketleri" },
  { value: "hepsi", name: "Tüm etiketler" },
];

export function TagRail({ annotations, sectionTags, onTag }) {
  const [width, setWidth] = useState(() => readWidth(TAG));
  const [closed, setClosed] = useState(() => readCollapsed(TAG));

  const [view, setView] = useState("not");

  // hepsi, hesaptaki bütün etiketler ve sayıları.
  //
  // "Bu notun etiketleri" görünümünde de LAZIM: orada gösterilen sayı
  // nottaki değil TOPLAM eşleşme sayısı — kullanıcının merak ettiği
  // şey "bu etikete tıklarsam kaç şey göreceğim"
  // (08 design → karar 7).
  const [all, setAll] = useState([]);

  useEffect(() => {
    let cancel = false;

    tagsApi
      .list()
      .then((r) => {
        if (!cancel) setAll(r?.tags || []);
      })
      .catch(() => {
        // Ray boş kalıyor. Hata dili kullanılmıyor: etiketi olmayan
        // bir defter de geçerli bir defter.
      });

    return () => {
      cancel = true;
    };
    // `aciklamalar` değişince tazeleniyor: etiket eklendiğinde
    // sayılar da değişiyor. Bölümlerin etiketleri de aynı sebeple
    // bağımlılıkta.
  }, [annotations, sectionTags]);

  // noteOwn, açık olan NOTUN etiket adları — açık SAYFANIN değil.
  //
  // İki kaynaktan birleşiyor: bulunulan sayfanın açıklamaları ve
  // notun ÖBÜR sayfalarının etiket adları (`bolumEtiketleri`).
  //
  // NEDEN NOTUN TAMAMI: ray notun yanında duruyor ve "bu notta hangi
  // konular var" sorusunu cevaplıyor. Yalnız bulunulan sayfayı
  // gösterseydi liste sayfa değiştirdikçe değişir ve kullanıcı
  // etiketlediği şeyi başka bir sayfadayken bulamazdı
  // (`tag-index` spec'i: liste hangi sayfada bulunulduğundan
  // BAĞIMSIZ).
  const noteOwn = new Set();
  for (const a of annotations || []) {
    for (const e of a.tags || []) noteOwn.add(e);
  }
  for (const e of sectionTags || []) noteOwn.add(e);

  const list = view === "hepsi" ? all : all.filter((t) => noteOwn.has(t.tag));

  function fold() {
    const next = !closed;
    setClosed(next);
    writeCollapsed(TAG, next);
  }

  return (
    <>
      {/* Tutamak TERS: ray ekranın sağ kenarında, sağa çekmek onu
          daraltıyor. Kapalıyken yok — kapalı bir rayı sürüklemenin
          anlamı yok. */}
      {!closed && (
        <ResizeHandle
          settings={TAG}
          label="Etiket rayı genişliği"
          width={width}
          onChange={setWidth}
          onCommit={(w) => writeWidth(TAG, w)}
          reverse
        />
      )}

      {/* Dar ekranda gizli — ağaç da öyle davranıyor, orada çekmece var.

          Kart UNMOUNT EDİLMİYOR, yalnız genişliği değişiyor: kapalı ve
          açık hâl ayrı elemanlar olsaydı genişlik animasyonu çalışmaz,
          ray birden zıplardı. İçerik yine de değişiyor.

          Ayıran şey SERT ÇİZGİ değil solgun bir kenarlık: not yüzeyini
          dikey olarak kesen koyu bir çizgi sert duruyordu. */}
      <aside
        className={
          "hidden shrink-0 overflow-hidden border-l border-line/60 py-8 " +
          "transition-[width] duration-200 ease-out lg:block " +
          (closed ? "px-1.5" : "px-3")
        }
        style={{ width: (closed ? 52 : width) + "px" }}
      >
        {closed ? (
          <RailToggle closed onToggle={fold} label="Etiketleri göster" />
        ) : (
          <>
            <div className="flex items-center gap-2">
              <h2 className="min-w-0 flex-1 text-sm font-medium text-muted">
                <span aria-hidden="true">#</span> Etiketler
              </h2>
              {/* Düğme başlığın SAĞINDA: ray sağ kenarda, katlama yönü
                  de o tarafa bakıyor. */}
              <RailToggle
                closed={false}
                onToggle={fold}
                label="Etiketleri gizle"
              />
            </div>

            {/* İKİ GÖRÜNÜM. "Tüm etiketler" defterin tamamını
                gösteriyor: etiket evrensel, konu başlığı ağacından
                bağımsız (08 design → karar 3, 7). */}
            <div className="mt-3 flex gap-1 border-t border-line/60 pt-3">
              {VIEWS.map((g) => (
                <button
                  key={g.value}
                  type="button"
                  onClick={() => setView(g.value)}
                  aria-pressed={view === g.value}
                  className={
                    "min-w-0 flex-1 truncate rounded-lg px-1.5 py-1 text-[0.6875rem] " +
                    (view === g.value
                      ? "bg-accentSoft text-accent"
                      : "text-muted hover:bg-card")
                  }
                >
                  {g.name}
                </button>
              ))}
            </div>

            {/* Boş olmak HATA DEĞİL: etiketi olmayan bir defter de
                geçerli bir defter. Kırmızı bir uyarı ya da "hata" dili
                kullanılmıyor. */}
            {list.length === 0 ? (
              <p className="mt-3 text-xs leading-5 text-muted">
                {view === "not"
                  ? "Bu notta etiket yok. Bir cümle seçip etiket ekleyebilirsin."
                  : "Henüz hiç etiket yok."}
              </p>
            ) : (
              <ul className="mt-3 space-y-0.5">
                {list.map((t) => (
                  <li key={t.tag}>
                    <button
                      type="button"
                      onClick={() => onTag(t.tag)}
                      className="flex w-full items-baseline gap-2 rounded-lg px-1.5 py-1 text-left hover:bg-card"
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
          </>
        )}
      </aside>
    </>
  );
}
