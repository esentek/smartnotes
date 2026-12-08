// ROL:     DRIVING ADAPTER
//          Yeniden adlandırma penceresi.
// KALIP:   -

import { useState } from "react";

import { topics } from "../api/topics.js";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, field, ghost } from "../ui.js";

// RenameTopicDialog, konu başlığının adını değiştirir.
//
// Ayrı bir pencere, yerinde düzenleme değil: yerinde düzenlemede
// sunucunun reddini (aynı ad zaten var) gösterecek yer yok — satır
// içinde hata mesajı ağacın yerleşimini bozar.
export function RenameTopicDialog({ id, name, onClose, onDone }) {
  const [value, setValue] = useState(name || "");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");

    if (!value.trim()) {
      setErr("Başlık adı yaz");
      return;
    }

    setBusy(true);
    try {
      await topics.rename(id, value.trim());
      await onDone();
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Yeniden adlandır" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <input
          className={field}
          value={value}
          onChange={(e) => setValue(e.target.value)}
          aria-label="Başlık adı"
          maxLength={100}
          autoFocus
        />

        {err && <p className="text-red-700 text-sm">{err}</p>}

        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn} disabled={busy}>
            Kaydet
          </button>
        </div>
      </form>
    </Sheet>
  );
}
