// ROL:     DRIVING ADAPTER
//          Not Ekle penceresi. Bu fazda KAPALI: ne olduğunu söylüyor,
//          sunucuya hiçbir istek göndermiyor.
// KALIP:   -

import { Sheet } from "../ui/Sheet.jsx";
import { btn } from "../ui.js";
import { topicPath } from "./tree.js";

// AddNoteDialog, not eklemenin bu fazda neden çalışmadığını söyler.
//
// Seçenek menülerde DURUYOR ama kapalı. İki seçenek vardı:
//
//  1. Seçeneği hiç göstermemek. O zaman not fazı menü yerleşimini
//     yeniden tartışmak zorunda kalırdı.
//  2. Göstermek ama kapalı tutmak. Menü yerleşimi şimdi oturuyor, not
//     fazı yalnız bu pencerenin içini dolduruyor.
//
// İkincisi seçildi (design → karar 11).
//
// ÖNEMLİ: burada ağ çağrısı YOK. Önceki sürüm `api.createNote` çağırıyordu
// ve arka uçta o uç olmadığı için kullanıcı 404 görüyordu.
export function AddNoteDialog({ flat, parentId, onClose }) {
  const yol = parentId ? topicPath(flat, parentId) : "";

  return (
    <Sheet title="Not Ekle" onClose={onClose}>
      <div className="space-y-3">
        {yol && (
          <p className="text-sm text-stone-600">
            <span className="font-medium">{yol}</span> altına eklenecekti
          </p>
        )}

        <p className="text-sm text-stone-600 leading-6">
          Not ekleme henüz hazır değil. Şu an konu ağacı çalışıyor: konu başlığı
          açabilir, yeniden adlandırabilir, taşıyabilir ve silebilirsin.
        </p>

        <p className="text-sm text-stone-600 leading-6">
          Not, açıklama ve etiketler sonraki aşamada geliyor. O aşama
          bittiğinde bu pencere not sorar; menüde yeri aramak gerekmeyecek.
        </p>

        <div className="flex justify-end pt-1">
          <button className={btn} onClick={onClose}>
            Anladım
          </button>
        </div>
      </div>
    </Sheet>
  );
}
