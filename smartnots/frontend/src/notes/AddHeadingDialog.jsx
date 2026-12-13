// Ara Başlık Ekle penceresi: bulunulan sayfanın gövdesine başlık
// koyar (ADR-0036 madde 4).

import { useState } from "react";

import { Sheet } from "../ui/Sheet.jsx";
import { HEADINGS } from "./editorSchema.js";
import { btn, field, ghost } from "../ui.js";

// AddHeadingDialog, gövdeye ara başlık ekler.
//
// ARA BAŞLIK BÖLÜM DEĞİL ve bu ayrım kararın kendisi (ADR-0036):
//
//   bolum        kendi kaydi, kendi SAYFASI. Tiklayinca sayfa degisir.
//   ara baslik   bu sayfanin GOVDESINDEKI baslik. Tiklayinca sayfa
//                kaydirilir. Saklanmiyor, govdeden turetiliyor.
//
// Kullanıcı "alt başlık" diyor; sözlükteki adı ARA BAŞLIK, çünkü "alt
// başlık" konu ağacının terimi (ADR-0031) ve ikisi karışırsa hangi
// ağaçtan söz edildiği belirsizleşiyor.
//
// SUNUCUYA GİTMİYOR: başlık gövdenin içine giriyor ve gövde zaten
// kendiliğinden kaydediliyor. Ayrı bir uç olsaydı aynı gövdeye iki
// ayrı yazma yolu açılırdı.
export function AddHeadingDialog({ editor, onClose }) {
  const [title, setTitle] = useState("");
  const [level, setLevel] = useState(1);
  const [err, setErr] = useState("");

  function submit(e) {
    e.preventDefault();
    setErr("");

    const name = title.trim();
    if (!name) {
      setErr("Ara başlık yaz");
      return;
    }
    if (!editor) {
      setErr("Gövde henüz hazır değil.");
      return;
    }

    // İMLECİN BULUNDUĞU YERE ekleniyor, sayfanın sonuna değil:
    // kullanıcı okuduğu yerde bölüyor. Odak önce gövdeye alınıyor,
    // yoksa pencere açıkken imleç kaybolmuş olabilir.
    editor
      .chain()
      .focus()
      .insertContent({
        type: "heading",
        attrs: { level },
        content: [{ type: "text", text: name }],
      })
      .run();

    onClose();
  }

  return (
    <Sheet title="Ara Başlık Ekle" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <p className="text-sm leading-6 text-muted">
          Ara başlık bu sayfanın içinde kalır — ayrı bir sayfa açmaz. Sol rayda
          id sayfanın altında listelenir.
        </p>

        <input
          className={field}
          placeholder="Ara başlık"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          aria-label="Ara başlık"
          autoFocus
        />

        <div>
          <p className="mb-1 text-xs text-muted">Seviye</p>
          {/* ÜÇ SEVİYE: sunucunun beyaz listesi 1-3 kabul ediyor
              (ADR-0032). Dördüncüsü bir makale parçasında ayırt
              edilemiyor. */}
          <select
            className={field}
            value={level}
            onChange={(e) => setLevel(Number(e.target.value))}
            aria-label="Seviye"
          >
            {HEADINGS.map((s) => (
              <option key={s} value={s}>
                {s}. level
              </option>
            ))}
          </select>
        </div>

        {err && <p className="text-sm text-red-700">{err}</p>}

        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn}>Ekle</button>
        </div>
      </form>
    </Sheet>
  );
}
