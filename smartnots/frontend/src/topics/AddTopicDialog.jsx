// ROL:     DRIVING ADAPTER
//          Konu başlığı Ekle penceresi. Adı her zaman sorar; üst başlığı yalnız
//          bağlam yoksa sorar.
// KALIP:   -

import { useState } from "react";

import { topics } from "../api/topics.js";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, field, ghost } from "../ui.js";
import { ParentPicker } from "./ParentPicker.jsx";
import { topicPath } from "./tree.js";

// AddTopicDialog, yeni konu başlığı açar.
//
// Bu pencerede NOT OLUŞTURULMAZ. İlk sürümde konu başlığı ve not aynı pencerede
// sorulduğu için kullanıcı hangisini oluşturduğunu karıştırıyordu; iki iş
// ayrıldı (01-kullanici-akislari → 2).
//
// `fixedParentId` DOLUYSA pencere üst başlık SORMAZ: ekleme bir ağaç
// satırından başlamış, üst başlık belli. Soru yerine cevap yazılıyor
// ("Yazılım / Mimari altına eklenecek"). Önceki sürüm üst başlığı önceden
// doldurup yine de seçici gösteriyordu; kullanıcı zaten bildiği bir şeyi
// okumak, doğrulamak ve kapatmak zorunda kalıyordu (design → karar 11).
//
// `fixedParentId` YOKSA ekleme kenar çubuğunun üstündeki düğmeden başlamış
// ve hiçbir bağlam yok: üst başlık ağaç seçicisiyle sorulur, kök de seçilir.
export function AddTopicDialog({ flat, fixedParentId, onClose, onDone }) {
  const bagliMi = Boolean(fixedParentId);

  const [name, setName] = useState("");
  const [parentId, setParentId] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const hedef = bagliMi ? fixedParentId : parentId;

  async function submit(e) {
    e.preventDefault();
    setErr("");

    // İstemci doğrulaması: boş ad sunucuya hiç gönderilmiyor. Bu bir
    // güvenlik sınırı DEĞİL — sunucu da aynı kontrolü yapıyor
    // (ADR-0027 kural 21). Buradaki amaç gereksiz ağ turunu önlemek.
    if (!name.trim()) {
      setErr("Başlık adı yaz");
      return;
    }

    setBusy(true);
    try {
      await topics.create(name.trim(), hedef);
      await onDone();
    } catch (ex) {
      // Sunucunun reddi pencerede gösteriliyor ve pencere KAPANMIYOR:
      // kapanırsa kullanıcı yazdığını kaybeder ve neyin yanlış
      // olduğunu okuyamaz.
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Konu Başlığı Ekle" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        {bagliMi && (
          <p className="text-sm text-stone-600">
            <span className="font-medium">{topicPath(flat, fixedParentId)}</span>{" "}
            altına eklenecek
          </p>
        )}

        <input
          className={field}
          placeholder="Başlık adı"
          value={name}
          onChange={(e) => setName(e.target.value)}
          aria-label="Başlık adı"
          maxLength={100}
          autoFocus
        />

        {!bagliMi && (
          <>
            <p className="text-xs text-stone-500">Üst başlık</p>
            <ParentPicker
              flat={flat}
              value={parentId}
              onChange={setParentId}
              allowRoot
            />
          </>
        )}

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
