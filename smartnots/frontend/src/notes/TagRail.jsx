// Not sayfasının sağındaki etiket rayı.

import { useState } from "react";

import { RailToggle } from "../ui/RailToggle.jsx";
import { ResizeHandle } from "../ui/ResizeHandle.jsx";
import {
  ETIKET,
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
export function TagRail() {
  const [genislik, setGenislik] = useState(() => readWidth(ETIKET));
  const [kapali, setKapali] = useState(() => readCollapsed(ETIKET));

  function katla() {
    const yeni = !kapali;
    setKapali(yeni);
    writeCollapsed(ETIKET, yeni);
  }

  return (
    <>
      {/* Tutamak TERS: ray ekranın sağ kenarında, sağa çekmek onu
          daraltıyor. Kapalıyken yok — kapalı bir rayı sürüklemenin
          anlamı yok. */}
      {!kapali && (
        <ResizeHandle
          ayar={ETIKET}
          label="Etiket rayı genişliği"
          width={genislik}
          onChange={setGenislik}
          onCommit={(w) => writeWidth(ETIKET, w)}
          ters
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
          (kapali ? "px-1.5" : "px-3")
        }
        style={{ width: (kapali ? 52 : genislik) + "px" }}
      >
        {kapali ? (
          <RailToggle kapali onToggle={katla} label="Etiketleri göster" />
        ) : (
          <>
            <div className="flex items-center gap-2">
              <h2 className="min-w-0 flex-1 text-sm font-medium text-muted">
                <span aria-hidden="true">#</span> Etiketler
              </h2>
              {/* Düğme başlığın SAĞINDA: ray sağ kenarda, katlama yönü
                  de o tarafa bakıyor. */}
              <RailToggle
                kapali={false}
                onToggle={katla}
                label="Etiketleri gizle"
              />
            </div>

            {/* Boş olmak HATA DEĞİL: etiket açıklamaya takılıyor ve
                açıklama henüz yok. Kırmızı bir uyarı ya da "hata" dili
                kullanılmıyor. */}
            <p className="mt-3 border-t border-line/60 pt-3 text-xs leading-5 text-muted">
              Etiketler açıklamalara takılıyor. Açıklama eklemeye başlayınca
              buraya düşecek.
            </p>
          </>
        )}
      </aside>
    </>
  );
}
