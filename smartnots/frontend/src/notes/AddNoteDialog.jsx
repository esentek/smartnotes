// Not Ekle penceresi. Ad, kaynak linki ve üst başlığı soruyor.

import { useState } from "react";

import { notes } from "../api/notes.js";
import { ParentPicker } from "../topics/ParentPicker.jsx";
import { topicPath } from "../topics/tree.js";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, field, ghost } from "../ui.js";

// VARSAYILAN_STATU, not açılırken seçili gelen statü.
//
// Sunucudaki varsayılanla AYNI (create_note_handler.go →
// StatusToRead). İki yerde olması bilinçli: bu bir KURAL değil,
// kutuda hangisinin seçili geleceği. Sunucu statüyü hiç almasa da
// aynı değere düşürüyor, yani ikisi ayrı düşse bile kullanıcıya
// yanlış bir şey gösterilmiyor — yalnız seçili seçenek değişirdi.
const VARSAYILAN_STATU = "to-read";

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
  statuses,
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

  // status, notun açılış statüsü.
  //
  // VARSAYILAN AÇIKÇA SEÇİLİ, boş dize DEĞİL.
  //
  // Önce boş dizeyle duruyordu ve "sunucu zaten Okunacaklar'a
  // düşürür" diye bırakılmıştı. Ama boş değer listedeki hiçbir
  // seçenekle eşleşmiyor ve tarayıcı İLK seçeneği gösteriyor: kutuda
  // "Tekrar Okunacaklar" yazıyor, gönderilen ise Okunacaklar oluyordu.
  // Pencere ne yapacağını göstermek zorunda.
  //
  // Statü adları ve değerleri SUNUCUDAN geliyor (`statuses`),
  // istemcide sabit yazılmıyor — ağaçtaki satırlar da aynı listeden
  // çiziliyor. `VARSAYILAN_STATU` yalnız hangisinin seçili geleceğini
  // söylüyor; listede yoksa ilk sıradaki kullanılıyor.
  const [status, setStatus] = useState(() => {
    const liste = statuses || [];
    if (liste.some((s) => s.value === VARSAYILAN_STATU)) {
      return VARSAYILAN_STATU;
    }
    return liste[0]?.value || "";
  });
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
      const created = await notes.create(
        hedef,
        title.trim(),
        sourceUrl.trim(),
        status,
      );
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

        {/* STATÜ PENCEREDE SORULUYOR.
            
            Önce sorulmuyordu ve her not Okunacaklar'a düşüyordu;
            "okunmayacak" bir not açan kullanıcı sonra notu açıp
            statüsünü değiştirmek zorunda kalıyordu.
            
            KAYNAK LİNKİNDEN SONRA, konu başlığından önce: ad ve kaynak
            notun KENDİSİNE ait, statü ve başlık ise onun NEREDE
            duracağına. */}
        {(statuses || []).length > 0 && (
          <div>
            <p className="mb-1 text-xs text-stone-500">Okuma statüsü</p>
            <select
              className={field}
              value={status}
              onChange={(e) => setStatus(e.target.value)}
              aria-label="Okuma statüsü"
            >
              {statuses.map((s) => (
                <option key={s.value} value={s.value}>
                  {s.label}
                </option>
              ))}
            </select>
          </div>
        )}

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
