// Panodan gelen resim dosyalarının yüklenip gövdeye konması.

import { notes as notesApi } from "../api/notes.js";

// uploadImages, dosyaları sırayla yükler ve her birini gövdeye koyar.
//
// SIRA: yükle → düğümü koy. Tersi — önce yer tutucu, sonra yükleme —
// daha hızlı görünürdü ama başarısızlıkta gövdede kırık bir resim
// bırakırdı ve o gövde oto-kayıtla sunucuya giderdi
// (07 design → karar 15).
//
// BİLEŞENİN DIŞINDA duruyor çünkü sınanacak şey burada: yükleme
// başarısızken gövdenin değişmediği. Bileşenin içinde kalsaydı onu
// sınamak için contenteditable bir editörü jsdom'da sürmek gerekirdi ve
// orada düzenleme hiç çalışmıyor.
//
// `view` ProseMirror'ın görünümü; `bildir` şeridi yazan işlev.
export async function uploadImages(view, noteId, files, notify) {
  notify({ kind: "yukleniyor", count: files.length });

  try {
    for (const d of files) {
      const r = await notesApi.uploadImage(noteId, d);

      const kind = view.state.schema.nodes.image;
      if (!kind) return;

      view.dispatch(
        view.state.tr.replaceSelectionWith(
          kind.create({ src: r.src, alt: d.name || "" }),
        ),
      );
    }
    notify(null);
  } catch (ex) {
    notify({ kind: "hata", message: ex.message });
  }
}

// imageFiles, panodaki resim dosyalarını ayıklar.
//
// Kullanıcı resme sağ tıklayıp kopyaladığında pano METİN değil DOSYA
// taşıyor. Tarayıcının kendi yapıştırması bu durumda ya hiçbir şey
// yapmıyor ya da base64 bir `img` bırakıyor — ikisi de istediğimiz şey
// değil.
export function imageFiles(clipboardData) {
  return [...(clipboardData?.files || [])].filter((f) =>
    (f.type || "").startsWith("image/"),
  );
}
