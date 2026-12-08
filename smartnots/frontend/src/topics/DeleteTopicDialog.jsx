// ROL:     DRIVING ADAPTER
//          Konu başlığı silme penceresi. Onayı da sunucunun reddini de AYNI
//          pencerede gösteriyor.
// KALIP:   -

import { useState } from "react";

import { topics } from "../api/topics.js";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, btnSoft, ghost } from "../ui.js";

// DeleteTopicDialog, bir konu başlığını siler.
//
// Tarayıcının `window.confirm` kutusu KULLANILMIYOR. Üç sebep:
//
//  1. Gri sistem kutusu uygulamanın hiçbir yerine benzemiyor.
//  2. Sunucunun reddini içine koyamıyorsun — kapandıktan sonra hata
//     başka bir yerde beliriyor ve kullanıcı neyin reddedildiğini
//     bağlamsız okuyor.
//  3. Konu başlığı adını biçimlendirerek gösteremiyorsun.
//
// Red AYNI PENCEREDE kalıyor ve pencere kapanmıyor — Konu başlığı Ekle ile Taşı
// pencerelerinin zaten izlediği kalıp (design → karar 14).
//
// Reddin ardından SİL DÜĞMESİ KALKIYOR: konu başlığı hâlâ dolu, aynı istek aynı
// reddi alır. Çalışmayacak bir düğme bırakmak kullanıcıya yanlış bir şey
// yaptığını düşündürür.
export function DeleteTopicDialog({ id, name, onClose, onDone }) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function sil() {
    setErr("");
    setBusy(true);

    try {
      await topics.remove(id);
      await onDone();
    } catch (ex) {
      // Sunucunun mesajı OLDUĞU GİBİ gösteriliyor, istemci onu yeniden
      // yazmıyor. Yazsaydı aynı cümle iki yerde dururdu ve biri
      // değişince diğeri sessizce eskirdi.
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Konu Başlığını Sil" onClose={onClose}>
      <div className="space-y-4">
        {err ? (
          <div className="rounded-2xl border border-red-200 bg-red-50 p-4 space-y-1">
            <p className="text-sm font-medium text-red-800">
              “{name}” silinemez
            </p>
            <p className="text-sm text-red-700 leading-6">{err}</p>
          </div>
        ) : (
          <div className="space-y-1">
            <p className="text-sm text-stone-700 leading-6">
              <span className="font-medium">“{name}”</span> silinecek.
            </p>
            <p className="text-sm text-stone-500 leading-6">
              Bu işlem geri alınamaz: çöp kutusu yok.
            </p>
          </div>
        )}

        <div className="flex justify-end gap-2">
          {err ? (
            <button className={btnSoft} onClick={onClose}>
              Kapat
            </button>
          ) : (
            <>
              <button className={ghost} onClick={onClose}>
                Vazgeç
              </button>
              <button className={btn} onClick={sil} disabled={busy}>
                Sil
              </button>
            </>
          )}
        </div>
      </div>
    </Sheet>
  );
}
