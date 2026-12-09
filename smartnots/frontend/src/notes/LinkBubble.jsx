// İmleç bir bağlantının içindeyken beliren kutu: adresi okunur biçimde
// gösteriyor, açıyor, düzenletiyor ve kaldırıyor.

import { useEffect, useState } from "react";

// LinkBubble, bağlantının üstünde beliren küçük kutu.
//
// NİÇİN VAR: gövde her zaman düzenlenebilir olduğu için bağlantıya düz
// tıklamak onu açmıyor, imleci yerleştiriyor. `Ctrl` + tık açıyor ama
// kimse bunu bilmiyor ve tarayıcının `title` ipucu hem küçük hem geç
// çıkıyor.
//
// Kutu adresi NORMAL BOYUTTA gösteriyor ve içindeki bağlantı gerçek bir
// bağlantı — tuş kombinasyonu bilmeye gerek kalmıyor.
export function LinkBubble({ editor }) {
  const [durum, setDurum] = useState(null);

  useEffect(() => {
    if (!editor) return;

    function guncelle() {
      if (!editor.isActive("link")) {
        setDurum(null);
        return;
      }

      const href = editor.getAttributes("link").href || "";
      if (!href) {
        setDurum(null);
        return;
      }

      // Bağlantının DOM karşılığı imlecin olduğu yerden bulunuyor:
      // koordinatı ondan alıyoruz ki kutu tam bağlantının üstünde
      // dursun, sayfanın bir köşesinde değil.
      const { from } = editor.state.selection;
      const at = editor.view.domAtPos(from);
      const dugum =
        at?.node?.nodeType === 1 ? at.node : at?.node?.parentElement;
      const a = dugum?.closest?.("a[href]");
      if (!a) {
        setDurum(null);
        return;
      }

      const r = a.getBoundingClientRect();
      setDurum({ href, ust: r.top, sol: r.left });
    }

    editor.on("selectionUpdate", guncelle);
    editor.on("transaction", guncelle);
    return () => {
      editor.off("selectionUpdate", guncelle);
      editor.off("transaction", guncelle);
    };
  }, [editor]);

  if (!durum) return null;

  function duzenle() {
    const yeni = window.prompt(
      "Bağlantı adresi (http:// ya da https://)",
      durum.href,
    );
    if (yeni === null) return;

    if (yeni.trim() === "") {
      editor.chain().focus().unsetLink().run();
      return;
    }
    editor.chain().focus().setLink({ href: yeni.trim() }).run();
  }

  return (
    <div
      // `fixed`: bağlantının ekran koordinatını doğrudan kullanıyor.
      // Kapsayıcıya göre konumlansaydı iki rayın genişliği ve sayfanın
      // kaydırması hesaba katılmak zorunda kalırdı.
      style={{ top: Math.max(8, durum.ust - 44), left: durum.sol }}
      className="fixed z-40 flex max-w-[26rem] items-center gap-2 rounded-xl border border-line bg-white px-2.5 py-1.5 text-xs shadow-xl"
    >
      <a
        href={durum.href}
        target="_blank"
        rel="noopener noreferrer"
        className="min-w-0 flex-1 truncate text-accent underline"
        title={durum.href}
      >
        {durum.href}
      </a>

      <button
        type="button"
        onClick={duzenle}
        className="shrink-0 rounded-lg px-1.5 py-1 text-muted hover:bg-card"
      >
        Düzenle
      </button>
      <button
        type="button"
        onClick={() => editor.chain().focus().unsetLink().run()}
        className="shrink-0 rounded-lg px-1.5 py-1 text-red-700 hover:bg-red-50"
      >
        Kaldır
      </button>
    </div>
  );
}
