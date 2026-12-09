// ROL:     DRIVING ADAPTER
//          Not Ekle penceresi. Ad, kaynak linki ve üst başlığı soruyor.
// KALIP:   -

import { useState } from "react";

import { notes } from "../api/notes.js";
import { ParentPicker } from "../topics/ParentPicker.jsx";
import { topicPath } from "../topics/tree.js";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, field, ghost } from "../ui.js";

// AddNoteDialog, yeni not açar.
//
// GÖVDE SORULMUYOR. Not boş gövdeyle açılıyor ve kullanıcı makaleyi not
// sayfasında yapıştırıyor (01-kullanici-akislari → 3, 4). Pencere ne kadar
// az şey sorarsa kullanıcı o kadar çabuk not açıyor.
//
// `fixedTopicId` DOLUYSA pencere üst başlık sormaz: ekleme bir ağaç
// satırından başlamış, başlık belli. Konu başlığı penceresindeki kararın
// aynısı (03-topic-tree, karar 11).
//
// Hiç konu başlığı yoksa not açılamaz: not bir başlığın altında yaşıyor.
// Kullanıcı başlık eklemeye yönlendiriliyor.
export function AddNoteDialog({
  flat,
  fixedTopicId,
  onClose,
  onDone,
  onNeedTopic,
}) {
  const bagliMi = Boolean(fixedTopicId);
  const basliksiz = !bagliMi && (flat || []).length === 0;

  const [title, setTitle] = useState("");
  const [sourceUrl, setSourceUrl] = useState("");
  const [topicId, setTopicId] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  const hedef = bagliMi ? fixedTopicId : topicId;

  async function submit(e) {
    e.preventDefault();
    setErr("");

    // İstemci doğrulaması güvenlik sınırı DEĞİL — sunucu da aynı
    // kontrolleri yapıyor (ADR-0027 kural 21). Amaç gereksiz ağ turu
    // önlemek ve hatayı kullanıcının yanında göstermek.
    if (!title.trim()) {
      setErr("Not adı yaz");
      return;
    }
    if (!hedef) {
      setErr("Bir konu başlığı seç");
      return;
    }

    setBusy(true);
    try {
      const created = await notes.create(hedef, title.trim(), sourceUrl.trim());
      await onDone(created?.id || null);
    } catch (ex) {
      // Pencere KAPANMIYOR: kapanırsa kullanıcı yazdığını kaybeder ve
      // neyin yanlış olduğunu okuyamaz.
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  if (basliksiz) {
    return (
      <Sheet title="Not Ekle" onClose={onClose}>
        <div className="space-y-3">
          <p className="text-sm text-stone-600 leading-6">
            Not bir konu başlığının altında yaşıyor. Henüz hiç başlığın yok.
          </p>
          <div className="flex justify-end gap-2 pt-1">
            <button type="button" className={ghost} onClick={onClose}>
              Vazgeç
            </button>
            <button className={btn} onClick={onNeedTopic}>
              Konu Başlığı Ekle
            </button>
          </div>
        </div>
      </Sheet>
    );
  }

  return (
    <Sheet title="Not Ekle" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        {bagliMi && (
          <p className="text-sm text-stone-600">
            <span className="font-medium">{topicPath(flat, fixedTopicId)}</span>{" "}
            altına eklenecek
          </p>
        )}

        <input
          className={field}
          placeholder="Not adı"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          aria-label="Not adı"
          maxLength={200}
          autoFocus
        />

        {/* Kaynak linki YALNIZCA künye: sunucu bu adrese istek atmıyor
            ve not adını oradan çekmiyor (ADR-0020). */}
        <input
          className={field}
          placeholder="Kaynak linki (isteğe bağlı)"
          value={sourceUrl}
          onChange={(e) => setSourceUrl(e.target.value)}
          aria-label="Kaynak linki"
        />

        {!bagliMi && (
          <>
            <p className="text-xs text-stone-500">Konu başlığı</p>
            {/* allowRoot YOK: not köke bağlanamaz, bir başlığın altında
                yaşamak zorunda. */}
            <ParentPicker flat={flat} value={topicId} onChange={setTopicId} />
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
