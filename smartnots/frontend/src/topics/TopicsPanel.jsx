// ROL:     DRIVING ADAPTER
//          Konu ağacı ve üzerindeki işlemleri bir arada tutan kapsayıcı.
//          Desk.jsx bu bileşeni tek parça olarak kullanıyor.
// KALIP:   -

import { useState } from "react";

import { AddTopicDialog } from "./AddTopicDialog.jsx";
import { AddNoteDialog } from "../notes/AddNoteDialog.jsx";
import { DeleteTopicDialog } from "./DeleteTopicDialog.jsx";
import { TopicTree } from "./TopicTree.jsx";
import { MoveTopicDialog } from "./MoveTopicDialog.jsx";
import { RenameTopicDialog } from "./RenameTopicDialog.jsx";

// TopicsPanel, ağacı çizer ve pencereleri yönetir.
//
// Pencerelerin hangisinin açık olduğu BURADA tutuluyor, ağacın içinde
// değil: ağaç yalnız çiziyor ve "şunu yapmak istiyorum" diyor. Pencere
// durumu ağaçta olsaydı her yeniden çizimde kapanabilirdi.
//
// Dört işlemin DÖRDÜ de aynı kalıpta: pencere açılıyor, sunucuya o
// pencereden gidiliyor, red o pencerede kalıyor. Silme ilk sürümde
// ayrıksıydı — `window.confirm` ve ağacın altında çıplak hata yazısı —
// ve artık değil (design → karar 14).
//
// `flat`, sunucudan gelen düz konu başlığı listesi. `onReload`, Desk'in veriyi
// yeniden çeken fonksiyonu — bir işlem bittiğinde ağaç sayfa
// yenilenmeden güncelleniyor.
export function TopicsPanel({
  flat,
  statuses,
  selectedId,
  onSelect,
  counts,
  noteSelection,
  onPickStatus,
  onNeedTopic,
  onReload,
}) {
  const [dialog, setDialog] = useState(null);

  async function kapatVeYenile() {
    setDialog(null);
    await onReload();
  }

  return (
    <>
      <TopicTree
        flat={flat}
        statuses={statuses}
        selectedId={selectedId}
        onSelect={onSelect}
        counts={counts}
        noteSelection={noteSelection}
        onPickStatus={onPickStatus}
        // Ağaçtan gelen ekleme BAĞLAMLI: üst başlık o satır. Pencere üst
        // konu başlığı sormuyor (design → karar 11).
        onAddTopic={(parentId) => setDialog({ kind: "add", parentId })}
        onAddNote={(parentId) => setDialog({ kind: "note", parentId })}
        onRename={(id, name) => setDialog({ kind: "rename", id, name })}
        onMove={(id, name) => setDialog({ kind: "move", id, name })}
        onDelete={(id, name) => setDialog({ kind: "delete", id, name })}
      />

      {dialog?.kind === "add" && (
        <AddTopicDialog
          flat={flat}
          fixedParentId={dialog.parentId}
          onClose={() => setDialog(null)}
          onDone={kapatVeYenile}
        />
      )}

      {dialog?.kind === "note" && (
        <AddNoteDialog
          flat={flat}
          fixedTopicId={dialog.parentId}
          onClose={() => setDialog(null)}
          onDone={kapatVeYenile}
          onNeedTopic={onNeedTopic}
        />
      )}

      {dialog?.kind === "rename" && (
        <RenameTopicDialog
          id={dialog.id}
          name={dialog.name}
          onClose={() => setDialog(null)}
          onDone={kapatVeYenile}
        />
      )}

      {dialog?.kind === "move" && (
        <MoveTopicDialog
          flat={flat}
          id={dialog.id}
          name={dialog.name}
          onClose={() => setDialog(null)}
          onDone={kapatVeYenile}
        />
      )}

      {dialog?.kind === "delete" && (
        <DeleteTopicDialog
          id={dialog.id}
          name={dialog.name}
          onClose={() => setDialog(null)}
          onDone={kapatVeYenile}
        />
      )}
    </>
  );
}
