// Gövdedeki resmin çizimi: köşesinden sürüklenerek boyutlandırılıyor.

import { NodeViewWrapper } from "@tiptap/react";
import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";

import { RESIM_MAX, RESIM_MIN } from "./editorSchema.js";

// ResimGorunumu, resmi ve sağ alt köşesindeki tutamağı çizer.
//
// NİÇİN DÜĞME DEĞİL TUTAMAK: önce "küçült / büyüt" düğmeleri vardı ve
// dört basamak arasında geziyordu. Ekranda denenince kullanılamaz
// bulundu — kullanıcı resmi istediği boyda değil, izin verilen dört
// boydan birinde bırakabiliyordu. Her metin editöründe resim köşesinden
// tutulup çekiliyor; burada da öyle.
//
// GENİŞLİK YÜZDE olarak hesaplanıyor: farenin x'i ile resmin sol kenarı
// arasındaki mesafe, GÖVDENİN genişliğine bölünüyor. Piksel saklansaydı
// dar bir ekranda resim kolonu taşardı.
export function ResimGorunumu({ node, updateAttributes, selected, editor }) {
  const kutu = useRef(null);
  const [surukleniyor, setSurukleniyor] = useState(false);

  // onizleme, sürükleme SIRASINDA gösterilen genişlik.
  //
  // Her fare hareketinde belgeye yazmak yüzlerce işlem demekti ve her
  // biri geri alma geçmişine bir adım eklerdi: tek bir boyutlandırma
  // sonrası Ctrl+Z yüz kere basılması gerekirdi. Belgeye YALNIZ fare
  // bırakılınca yazılıyor.
  const [onizleme, setOnizleme] = useState(null);

  // tamEkran, resmin büyütülmüş hâlinin açık olduğu.
  const [tamEkran, setTamEkran] = useState(false);

  const genislik = onizleme ?? node.attrs.width;

  // ESC KAPATIYOR. Tam ekran bir resim sayfanın tamamını örtüyor ve
  // kapatma düğmesini aramak zorunda kalmak, en sık yapılacak işi
  // yavaşlatırdı.
  useEffect(() => {
    if (!tamEkran) return;

    function tus(e) {
      if (e.key === "Escape") setTamEkran(false);
    }
    window.addEventListener("keydown", tus);
    return () => window.removeEventListener("keydown", tus);
  }, [tamEkran]);

  function tutamakBasildi(e) {
    e.preventDefault();
    e.stopPropagation();

    const el = kutu.current;
    if (!el) return;

    // Ölçünün paydası GÖVDENİN genişliği: yüzde ona göre anlamlı.
    const yazi = editor?.view?.dom;
    const tam = yazi ? yazi.clientWidth : el.parentElement?.clientWidth;
    if (!tam) return;

    const sol = el.getBoundingClientRect().left;
    setSurukleniyor(true);

    let son = node.attrs.width || RESIM_MAX;

    function hareket(ev) {
      const oran = ((ev.clientX - sol) / tam) * 100;
      son = Math.round(Math.min(RESIM_MAX, Math.max(RESIM_MIN, oran)));
      setOnizleme(son);
    }

    function birak() {
      window.removeEventListener("mousemove", hareket);
      window.removeEventListener("mouseup", birak);

      setSurukleniyor(false);
      setOnizleme(null);
      updateAttributes({ width: son });
    }

    window.addEventListener("mousemove", hareket);
    window.addEventListener("mouseup", birak);
  }

  return (
    <NodeViewWrapper
      as="span"
      ref={kutu}
      className={"resim-kutu" + (selected ? " secili" : "")}
      style={genislik ? { width: genislik + "%" } : undefined}
      data-drag-handle
    >
      <img src={node.attrs.src} alt={node.attrs.alt || ""} draggable={false} />

      {/* TUTAMAK YALNIZ SEÇİLİYKEN görünüyor: her resmin köşesinde
          sürekli duran bir kare, okunan sayfayı arayüzle doldururdu. */}
      {selected && (
        <span
          className="resim-tutamak"
          onMouseDown={tutamakBasildi}
          title="Sürükleyerek boyutlandır"
          aria-hidden="true"
        />
      )}

      {/* Sürüklerken oran YAZILI: kullanıcı bıraktığında ne olacağını
          bırakmadan önce görüyor. */}
      {surukleniyor && (
        <span className="resim-olcu">%{genislik || RESIM_MAX}</span>
      )}

      {/* BÜYÜTEÇ: tam ekran açıyor.

          Resmin KENDİSİNE tıklamak onu SEÇİYOR — tutamağın çıkması
          için gerekli. Tıklamak hem seçip hem büyütseydi, boyut
          değiştirmek isteyen kullanıcı her seferinde tam ekrana
          düşerdi. O yüzden büyütmenin kendi düğmesi var.

          Fareyle üstüne gelince beliriyor (CSS): her resmin köşesinde
          sürekli duran bir ikon okunan sayfayı arayüzle doldururdu. */}
      <button
        type="button"
        className="resim-buyutec"
        onMouseDown={(e) => {
          // Seçimi ve sürüklemeyi tetiklemesin.
          e.preventDefault();
          e.stopPropagation();
        }}
        onClick={(e) => {
          e.preventDefault();
          e.stopPropagation();
          setTamEkran(true);
        }}
        title="Büyüt"
        aria-label="Resmi büyüt"
      >
        ⌕
      </button>

      {/* TAM EKRAN KATMANI gövdenin DIŞINDA çiziliyor (portal).

          İçeride kalsaydı editörün kendi yığılma bağlamına girer ve
          sayfanın tamamını örtemezdi; dahası basılan tuşlar
          ProseMirror'a ulaşır, Esc gövdeye yazılırdı. */}
      {tamEkran &&
        typeof document !== "undefined" &&
        createPortal(
          <div
            className="resim-tam-ekran"
            onClick={() => setTamEkran(false)}
            role="dialog"
            aria-modal="true"
            aria-label={node.attrs.alt || "Resim"}
          >
            <img
              src={node.attrs.src}
              alt={node.attrs.alt || ""}
              // Resme tıklamak KAPATMIYOR: kullanıcı resmi
              // incelerken üstüne tıklaması olağan.
              onClick={(e) => e.stopPropagation()}
            />

            <button
              type="button"
              className="resim-tam-ekran-kapat"
              onClick={() => setTamEkran(false)}
              aria-label="Kapat"
            >
              ✕
            </button>
          </div>,
          document.body,
        )}
    </NodeViewWrapper>
  );
}
