// Panodan gelen resim dosyalarının yüklenip gövdeye konması.

import { notes as notesApi } from "../api/notes.js";

// resimleriYukle, dosyaları sırayla yükler ve her birini gövdeye koyar.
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
export async function resimleriYukle(view, noteId, dosyalar, bildir) {
  bildir({ tur: "yukleniyor", sayi: dosyalar.length });

  try {
    for (const d of dosyalar) {
      const r = await notesApi.uploadImage(noteId, d);

      const tip = view.state.schema.nodes.image;
      if (!tip) return;

      view.dispatch(
        view.state.tr.replaceSelectionWith(
          tip.create({ src: r.src, alt: d.name || "" }),
        ),
      );
    }
    bildir(null);
  } catch (ex) {
    bildir({ tur: "hata", mesaj: ex.message });
  }
}

// resimDosyalari, panodaki resim dosyalarını ayıklar.
//
// Kullanıcı resme sağ tıklayıp kopyaladığında pano METİN değil DOSYA
// taşıyor. Tarayıcının kendi yapıştırması bu durumda ya hiçbir şey
// yapmıyor ya da base64 bir `img` bırakıyor — ikisi de istediğimiz şey
// değil.
export function resimDosyalari(clipboardData) {
  return [...(clipboardData?.files || [])].filter((f) =>
    (f.type || "").startsWith("image/"),
  );
}
