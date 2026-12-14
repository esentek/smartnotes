// Gövdedeki resmin çizimi: köşesinden sürüklenerek boyutlandırılıyor.

import { NodeViewWrapper } from "@tiptap/react";
import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";

import { IMAGE_MAX, IMAGE_MIN } from "./editorSchema.js";

// ImageView, resmi ve sağ alt köşesindeki tutamağı çizer.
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
export function ImageView({ node, updateAttributes, selected, editor }) {
  const box = useRef(null);
  const [dragging, setDragging] = useState(false);

  // onizleme, sürükleme SIRASINDA gösterilen genişlik.
  //
  // Her fare hareketinde belgeye yazmak yüzlerce işlem demekti ve her
  // biri geri alma geçmişine bir adım eklerdi: tek bir boyutlandırma
  // sonrası Ctrl+Z yüz kere basılması gerekirdi. Belgeye YALNIZ fare
  // bırakılınca yazılıyor.
  const [preview, setPreview] = useState(null);

  // tamEkran, resmin büyütülmüş hâlinin açık olduğu.
  const [fullScreen, setFullScreen] = useState(false);

  const width = preview ?? node.attrs.width;

  // ESC KAPATIYOR. Tam ekran bir resim sayfanın tamamını örtüyor ve
  // kapatma düğmesini aramak zorunda kalmak, en sık yapılacak işi
  // yavaşlatırdı.
  useEffect(() => {
    if (!fullScreen) return;

    function handleKey(e) {
      if (e.key === "Escape") setFullScreen(false);
    }
    window.addEventListener("keydown", handleKey);
    return () => window.removeEventListener("keydown", handleKey);
  }, [fullScreen]);

  function handlePressed(e) {
    e.preventDefault();
    e.stopPropagation();

    const el = box.current;
    if (!el) return;

    // Ölçünün paydası GÖVDENİN genişliği: yüzde ona göre anlamlı.
    const text2 = editor?.view?.dom;
    const exact = text2 ? text2.clientWidth : el.parentElement?.clientWidth;
    if (!exact) return;

    const left = el.getBoundingClientRect().left;
    setDragging(true);

    let last = node.attrs.width || IMAGE_MAX;

    function move(ev) {
      const ratio = ((ev.clientX - left) / exact) * 100;
      last = Math.round(Math.min(IMAGE_MAX, Math.max(IMAGE_MIN, ratio)));
      setPreview(last);
    }

    function release() {
      window.removeEventListener("mousemove", move);
      window.removeEventListener("mouseup", release);

      setDragging(false);
      setPreview(null);
      updateAttributes({ width: last });
    }

    window.addEventListener("mousemove", move);
    window.addEventListener("mouseup", release);
  }

  return (
    <NodeViewWrapper
      as="span"
      ref={box}
      className={"resim-kutu" + (selected ? " secili" : "")}
      style={width ? { width: width + "%" } : undefined}
      data-drag-handle
    >
      <img src={node.attrs.src} alt={node.attrs.alt || ""} draggable={false} />

      {/* TUTAMAK YALNIZ SEÇİLİYKEN görünüyor: her resmin köşesinde
          sürekli duran bir kare, okunan sayfayı arayüzle doldururdu. */}
      {selected && (
        <span
          className="resim-tutamak"
          onMouseDown={handlePressed}
          title="Sürükleyerek boyutlandır"
          aria-hidden="true"
        />
      )}

      {/* Sürüklerken oran YAZILI: kullanıcı bıraktığında ne olacağını
          bırakmadan önce görüyor. */}
      {dragging && <span className="resim-olcu">%{width || IMAGE_MAX}</span>}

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
          setFullScreen(true);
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
      {fullScreen &&
        typeof document !== "undefined" &&
        createPortal(
          <div
            className="resim-tam-ekran"
            onClick={() => setFullScreen(false)}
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
              onClick={() => setFullScreen(false)}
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
