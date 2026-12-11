// Gövdede metin seçilince seçimin üstünde beliren kutu: seçilen cümleye
// açıklama açıyor.

import { useEffect, useRef, useState } from "react";

import { notes as notesApi } from "../api/notes.js";
import { kesisiyorMu, seciliMetin } from "./annotations.js";
import { ACIKLAMA_ISARETI } from "./editorSchema.js";
import { MAX_ANNOTATIONS, MAX_SELECTED_TEXT } from "./limits.js";

// AnnotationBubble, seçime açıklama açan kutu.
//
// NİÇİN BALON, NİÇİN ARAÇ ÇUBUĞUNDA BİR DÜĞME DEĞİL (07 design → karar
// 6): açıklama her zaman bir SEÇİME ait. Araç çubuğundaki düğme seçim
// yokken de orada durur ve basıldığında "önce metin seç" demek
// zorunda kalırdı. Balon yalnız seçim varken çıkıyor, yani düğme hiç
// anlamsız duruma düşmüyor.
//
// DÜĞME PASİFLEŞİYOR, GİZLENMİYOR. Gizlenen düğme kullanıcıya hiçbir şey
// söylemiyor — "neden olmuyor" sorusunun cevabı ekranda yok. Pasif
// düğmenin yanında sebebi yazılı (karar 7).
export function AnnotationBubble({ editor, noteId, annotations, onEklendi }) {
  // durum, kutunun yeri ve o anki seçim. Seçim BURAYA kopyalanıyor:
  // düğmeye tıklamak editörün odağını düşürüyor ve tıklama anında
  // seçimi yeniden okumak güvenilmez.
  const [durum, setDurum] = useState(null);
  const [calisiyor, setCalisiyor] = useState(false);
  const [hata, setHata] = useState("");

  // kapatilan, kullanıcının çarpıya basarak kapattığı seçim.
  //
  // SEÇİME BAĞLI, kalıcı değil: aynı seçim duruyorken balon geri
  // gelmiyor, başka bir yer seçilince geliyor. Kalıcı olsaydı kullanıcı
  // bir daha hiç açıklama ekleyemezdi.
  const kapatilan = useRef("");

  useEffect(() => {
    if (!editor) return;

    function guncelle() {
      const { from, to, empty } = editor.state.selection;

      // Boş seçimde kutu yok: imleç yerleştirmek bir seçim değil.
      if (empty || from === to) {
        setDurum(null);
        setHata("");
        return;
      }

      if (kapatilan.current === from + "-" + to) {
        setDurum(null);
        return;
      }

      const metin = seciliMetin(editor.state.doc, from, to).trim();
      if (!metin) {
        // Yalnız boşluk seçilmiş.
        setDurum(null);
        return;
      }

      // Koordinat seçimin BAŞINDAN alınıyor: kutu seçimin üstünde
      // duruyor, sayfanın köşesinde değil.
      const k = editor.view.coordsAtPos(from);

      setDurum({
        from,
        to,
        metin,
        ust: k.top,
        sol: k.left,
        kesisiyor: kesisiyorMu(editor.state.doc, from, to),
      });
    }

    editor.on("selectionUpdate", guncelle);
    editor.on("transaction", guncelle);
    return () => {
      editor.off("selectionUpdate", guncelle);
      editor.off("transaction", guncelle);
    };
  }, [editor]);

  if (!durum) return null;

  // SEBEP TEK YERDE belirleniyor: düğmenin pasifliği ve ekrana yazılan
  // açıklama aynı değerden okunuyor, yoksa ikisi zamanla ayrı düşer.
  const sayi = (annotations || []).length;
  const sebep = durum.kesisiyor
    ? "Seçimde açıklamalı metin var. Açıklamalar üst üste binemiyor."
    : durum.metin.length > MAX_SELECTED_TEXT
      ? `Seçim çok uzun — en fazla ${MAX_SELECTED_TEXT.toLocaleString("tr")} karakter.`
      : sayi >= MAX_ANNOTATIONS
        ? `Bu notta açıklama sınırı doldu (${MAX_ANNOTATIONS}).`
        : "";

  function kapat() {
    kapatilan.current = durum.from + "-" + durum.to;
    setDurum(null);
    setHata("");
  }

  // ekle, seçime açıklama kaydı açar.
  //
  // İKİ DÜĞME DE BURAYA GELİYOR ve ikisi de AYNI kaydı açıyor
  // (08 design → karar 1, 4). Fark yalnız sonrası: "Etiket ekle"
  // ipliği hemen açıyor, çünkü kullanıcının bir sonraki adımı
  // etiketi yazmak.
  async function ekle(etiketIcin) {
    setHata("");
    setCalisiyor(true);

    // Kimlikler ÇAĞRIDAN ÖNCE not ediliyor. Sunucu "işte yeni açıklama"
    // demiyor, notun TAMAMINI döndürüyor; yeni kayıt, önceden olmayan
    // kayıt. Dizinin SONUNU almak daha kısa olurdu ama sıraya güvenmek
    // demek olurdu — sunucu sırayı bir gün değiştirirse bu kod sessizce
    // yanlış açıklamayı işaretlerdi.
    const onceki = new Set((annotations || []).map((a) => a.id));

    try {
      // SIRA BU YÖNDE OLMAK ZORUNDA: işaretin taşıdığı kimliği sunucu
      // üretiyor, yani kayıt işaretten önce doğuyor.
      const n = await notesApi.addAnnotation(noteId, durum.metin);

      const yeniler = (n.annotations || []).filter((a) => !onceki.has(a.id));
      if (yeniler.length !== 1) {
        setHata("Açıklama açıldı ama kimliği okunamadı. Sayfayı yenile.");
        return;
      }

      editor
        .chain()
        .focus()
        .setTextSelection({ from: durum.from, to: durum.to })
        .setMark(ACIKLAMA_ISARETI, { id: yeniler[0].id })

        // SEÇİM EKLENDİKTEN SONRA KAPATILIYOR ve bu kasıtlı.
        //
        // Seçim olduğu gibi kalsaydı balon hemen yeniden çizilirdi — bu
        // sefer "seçimde açıklamalı metin var" diyerek, çünkü metin bir
        // saniye önce işaretlenmişti. Kullanıcı kendi yaptığı işin
        // reddedildiğini sanıyordu.
        //
        // Kural DEĞİŞMEDİ: sonradan bilerek üstüne gelip seçen kullanıcı
        // uyarıyı yine görüyor. Değişen şey, eklemenin kendisinin o
        // uyarıyı tetiklememesi.
        .setTextSelection({ from: durum.to, to: durum.to })
        .run();

      // İŞARET KONULDU AMA HENÜZ KAYDEDİLMEDİ: gövde oto-kayıtla
      // gidiyor. O kayda kadar sunucuda gövdede karşılığı olmayan bir
      // açıklama duruyor ve bir sonraki gövde kaydı onu düşürürdü
      // (gövde kazanır) — ama o kayıt işaretle birlikte gidiyor, yani
      // açıklama da işaretini bulmuş oluyor.
      //
      // Tek açık risk kullanıcının o 1,2 saniyede sekmeyi kapatması:
      // o zaman kayıt işaretsiz kalıyor ve ilk gövde kaydında düşüyor.
      // Kullanıcıya görünen şey "açıklama kaydolmamış" — veri kaybı
      // değil.
      setDurum(null);
      if (onEklendi) onEklendi(n, yeniler[0].id, { etiket: !!etiketIcin });
    } catch (ex) {
      setHata(ex.message);
    } finally {
      setCalisiyor(false);
    }
  }

  return (
    <div
      // `fixed`: seçimin ekran koordinatı doğrudan kullanılıyor.
      // Kapsayıcıya göre konumlansaydı iki rayın genişliği ve sayfanın
      // kaydırması hesaba katılmak zorunda kalırdı — LinkBubble da
      // aynı sebeple böyle.
      style={{ top: Math.max(8, durum.ust - 46), left: durum.sol }}
      className="fixed z-40 flex max-w-[24rem] items-start gap-1 rounded-xl border border-line bg-white px-2.5 py-1.5 text-xs shadow-xl"
    >
      <div className="min-w-0">
        <div className="flex items-center gap-0.5">
          <button
            type="button"
            onClick={() => ekle(false)}
            disabled={!!sebep || calisiyor}
            title={sebep || "Seçilen cümleye açıklama ekle"}
            className={
              sebep
                ? "cursor-not-allowed rounded-lg px-1.5 py-1 text-muted opacity-60"
                : "rounded-lg px-1.5 py-1 text-accent hover:bg-accentSoft"
            }
          >
            {calisiyor ? "Ekleniyor…" : "Açıklama ekle"}
          </button>

          <span className="h-4 w-px bg-line" />

          {/* İKİNCİ DÜĞME: yalnız etiket.

              Kullanıcı bazen cümle hakkında yazacak bir şey
              bulamıyor, yalnız "bu da şuraya ait" demek istiyor. O
              anda bir yazı kutusu açmak, yazacak bir şey yokken
              yazmaya zorlamak olurdu (08 design → karar 4).

              Açtığı kayıt AYNI kayıt: etiketli cümle, yazısı olmayan
              bir açıklama. */}
          <button
            type="button"
            onClick={() => ekle(true)}
            disabled={!!sebep || calisiyor}
            title={sebep || "Seçilen cümleye etiket ekle"}
            className={
              sebep
                ? "cursor-not-allowed rounded-lg px-1.5 py-1 text-muted opacity-60"
                : "rounded-lg px-1.5 py-1 text-mark hover:bg-markSoft"
            }
          >
            Etiket ekle
          </button>
        </div>

        {sebep && <p className="mt-1 leading-5 text-muted">{sebep}</p>}
        {hata && <p className="mt-1 leading-5 text-red-700">{hata}</p>}
      </div>

      {/* KAPATMA DÜĞMESİ. Balon seçim duruyorken ekranda kalıyor ve
          okumayı engelleyebiliyor; kullanıcının onu seçimi bozmadan
          kaldırabilmesi gerekiyor. */}
      <button
        type="button"
        onClick={kapat}
        aria-label="Kapat"
        title="Kapat"
        className="shrink-0 rounded-lg px-1.5 py-1 text-muted hover:bg-card"
      >
        ✕
      </button>
    </div>
  );
}
