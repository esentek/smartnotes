// ROL:     DRIVING ADAPTER
//          Taşıma penceresi. Konu başlığının kendisi ve torunları hedef olarak
//          SEÇİLEMEZ.
// KALIP:   -

import { useState } from "react";

import { topics } from "../api/topics.js";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, ghost } from "../ui.js";
import { ParentPicker } from "./ParentPicker.jsx";
import { descendantIds } from "./tree.js";

// MoveTopicDialog, konu başlığını başka bir üst başlığın altına taşır.
//
// Taşıma SÜRÜKLE-BIRAK ile değil pencereden yapılıyor: sürükleme hem
// klavyeyle erişilebilirlik hem dokunmatik tarafında ayrı bir iş ve bu
// fazın kapsamı dışında (design → Non-Goals).
//
// Konu başlığının kendisi ve torunları listede YOK. Sunucu onları zaten
// reddediyor (döngü kontrolü), ama kullanıcıya reddedilecek bir seçenek
// sunmak kötü — tıklayıp hata almak yerine seçeneği hiç görmüyor.
export function MoveTopicDialog({ flat, id, name, onClose, onDone }) {
  const [parentId, setParentId] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const exclude = descendantIds(flat, id);
  exclude.add(id);

  async function submit(e) {
    e.preventDefault();
    setErr("");
    setBusy(true);

    try {
      await topics.move(id, parentId);
      await onDone();
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title={name + " — Taşı"} onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <p className="text-xs text-stone-500">
          Yeni üst başlık. Alt başlıkları de birlikte taşınır.
        </p>

        <ParentPicker
          flat={flat}
          value={parentId}
          onChange={setParentId}
          allowRoot
          exclude={exclude}
        />

        {err && <p className="text-red-700 text-sm">{err}</p>}

        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn} disabled={busy}>
            Taşı
          </button>
        </div>
      </form>
    </Sheet>
  );
}
