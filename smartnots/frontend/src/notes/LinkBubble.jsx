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
  const [status, setStatus] = useState(null);

  useEffect(() => {
    if (!editor) return;

    function update() {
      if (!editor.isActive("link")) {
        setStatus(null);
        return;
      }

      const href = editor.getAttributes("link").href || "";
      if (!href) {
        setStatus(null);
        return;
      }

      // Bağlantının DOM karşılığı imlecin olduğu yerden bulunuyor:
      // koordinatı ondan alıyoruz ki kutu tam bağlantının üstünde
      // dursun, sayfanın bir köşesinde değil.
      const { from } = editor.state.selection;
      const at = editor.view.domAtPos(from);
      const node = at?.node?.nodeType === 1 ? at.node : at?.node?.parentElement;
      const a = node?.closest?.("a[href]");
      if (!a) {
        setStatus(null);
        return;
      }

      const r = a.getBoundingClientRect();
      setStatus({ href, top: r.top, left: r.left });
    }

    editor.on("selectionUpdate", update);
    editor.on("transaction", update);
    return () => {
      editor.off("selectionUpdate", update);
      editor.off("transaction", update);
    };
  }, [editor]);

  if (!status) return null;

  function edit() {
    const next = window.prompt(
      "Bağlantı adresi (http:// ya da https://)",
      status.href,
    );
    if (next === null) return;

    if (next.trim() === "") {
      editor.chain().focus().unsetLink().run();
      return;
    }
    editor.chain().focus().setLink({ href: next.trim() }).run();
  }

  return (
    <div
      // `fixed`: bağlantının ekran koordinatını doğrudan kullanıyor.
      // Kapsayıcıya göre konumlansaydı iki rayın genişliği ve sayfanın
      // kaydırması hesaba katılmak zorunda kalırdı.
      style={{ top: Math.max(8, status.top - 44), left: status.left }}
      className="fixed z-40 flex max-w-[26rem] items-center gap-2 rounded-xl border border-line bg-white px-2.5 py-1.5 text-xs shadow-xl"
    >
      <a
        href={status.href}
        target="_blank"
        rel="noopener noreferrer"
        className="min-w-0 flex-1 truncate text-accent underline"
        title={status.href}
      >
        {status.href}
      </a>

      <button
        type="button"
        onClick={edit}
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
