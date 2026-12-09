// Gövdenin zengin metin editörü.

import { EditorContent, useEditor } from "@tiptap/react";
import { useEffect, useRef, useState } from "react";

import { eklentiler } from "./editorSchema.js";
import { LinkBubble } from "./LinkBubble.jsx";
import { normalleBicimler } from "./pasteNormalize.js";

// BodyEditor, gövdeyi biçimli olarak yazdırır.
//
// GÖVDE HER ZAMAN YAZILABİLİR. "Metni düzenle" adımı yok: sayfanın
// kendisi yazı yüzeyi (05-not-yuzeyi design → karar 10).
//
// Editörün belgesi ProseMirror JSON'u. Sunucuda aynı küme beyaz liste
// olarak duruyor ve istemcinin gönderdiğine GÜVENİLMİYOR — belge
// ileride paylaşım yoluyla başka bir hesabın tarayıcısında çizilecek.
//
// `onEditor` yukarı veriliyor çünkü araç çubuğu künyenin SAĞINDA, yani
// bu bileşenin dışında. Editör örneğini orası da görmek zorunda.
export function BodyEditor({ belge, onDegisti, onEditor, yerTutucu }) {
  // sonYapistirma, en son yapıştırılan parçanın yeri ve düz metni.
  // "Düz metin olarak yapıştır" şeridi bunu kullanıyor.
  const [sonYapistirma, setSonYapistirma] = useState(null);
  const bekleyen = useRef(null);

  const editor = useEditor({
    extensions: eklentiler(yerTutucu),
    content: belge && belge.type === "doc" ? belge : "",
    editorProps: {
      attributes: {
        "aria-label": "Gövde",
        // `min-h` boş notta imlecin geniş bir alanda yanıp sönmesi
        // için: tıklanacak küçük bir kutu değil.
        class: "prose-govde min-h-[60vh] outline-none",
      },

      handleDOMEvents: {
        // BAĞLANTI `Ctrl` (macOS'ta `Cmd`) ile tıklanınca açılıyor.
        //
        // Düz tıklama AÇMIYOR çünkü gövde her zaman düzenlenebilir:
        // bağlantının ortasına imleç koymak isteyen her tıklama
        // kullanıcıyı sayfadan atardı. Kelime işlemcilerin tamamı bu
        // yüzden aynı kuralı kullanıyor.
        click(view, event) {
          const a = event.target?.closest?.("a[href]");
          if (!a) return false;
          if (!event.ctrlKey && !event.metaKey) return false;

          event.preventDefault();
          // `noopener`: açılan sayfa window.opener üzerinden bizi başka
          // bir adrese yönlendirebilir (ADR-0021).
          window.open(a.getAttribute("href"), "_blank", "noopener,noreferrer");
          return true;
        },
      },

      // Yapıştırılan biçimler sunucunun kabul ettiği hâle çevriliyor.
      // Çevrilmeseydi `rgb(...)` renkler ve ondalık boyutlar kayıt
      // sırasında sessizce atılırdı (pasteNormalize.js).
      transformPasted(slice, view) {
        return normalleBicimler(slice, view.state.schema);
      },

      handlePaste(view, event) {
        const duz = event.clipboardData?.getData("text/plain") || "";
        const html = event.clipboardData?.getData("text/html") || "";

        // Biçim taşımayan yapıştırmada seçenek sunmanın anlamı yok.
        if (!html || !duz) return false;

        const bas = view.state.selection.from;

        // Yapıştırma HENÜZ OLMADI: `false` döndürüp ProseMirror'ın
        // kendi işini yapmasına izin veriyoruz. Parçanın nerede bittiği
        // ancak o iş bittikten sonra belli oluyor, o yüzden ölçüm bir
        // sonraki turda alınıyor.
        bekleyen.current = { bas, duz };
        setTimeout(() => {
          const b = bekleyen.current;
          if (!b) return;
          bekleyen.current = null;
          setSonYapistirma({
            bas: b.bas,
            son: view.state.selection.from,
            duz: b.duz,
          });
        }, 0);

        return false;
      },
    },
    onUpdate: ({ editor: e }) => onDegisti(e.getJSON()),
  });

  useEffect(() => {
    if (onEditor) onEditor(editor);
  }, [editor, onEditor]);

  // `Ctrl` (macOS'ta `Cmd`) BASILIYKEN bağlantının imleci el işaretine
  // dönüyor.
  //
  // `contenteditable` içinde tarayıcı her zaman metin imleci gösteriyor;
  // bağlantı renkli ve altı çizili görünse de "burası tıklanır" demiyor.
  // Düz tıklama zaten AÇMIYOR (imleç yerleştiriyor), o yüzden imleci her
  // zaman el yapmak yalan söylemek olurdu — yalnız tuş basılıyken
  // değişiyor. VS Code'un yaptığı da bu.
  useEffect(() => {
    if (!editor) return;

    const dom = editor.view.dom;
    const SINIF = "baglanti-acilabilir";

    function guncelle(e) {
      dom.classList.toggle(SINIF, e.ctrlKey || e.metaKey);
    }
    function birak() {
      dom.classList.remove(SINIF);
    }

    window.addEventListener("keydown", guncelle);
    window.addEventListener("keyup", guncelle);
    // Sekme değişince `keyup` gelmiyor ve sınıf asılı kalıyor.
    window.addEventListener("blur", birak);

    return () => {
      window.removeEventListener("keydown", guncelle);
      window.removeEventListener("keyup", guncelle);
      window.removeEventListener("blur", birak);
      birak();
    };
  }, [editor]);

  // Not değişince editörün içeriği yenileniyor.
  //
  // `emitUpdate: false` ZORUNLU: yoksa içeriği programla değiştirmek
  // `onUpdate` tetikler ve oto-kayıt, kullanıcı hiçbir şey yazmadan
  // yeni notun üstüne eskisini yazmaya kalkardı.
  useEffect(() => {
    if (!editor) return;
    const gelen = belge && belge.type === "doc" ? belge : { type: "doc" };
    if (JSON.stringify(editor.getJSON()) === JSON.stringify(gelen)) return;
    editor.commands.setContent(gelen, { emitUpdate: false });
    setSonYapistirma(null);
  }, [editor, belge]);

  function duzeCevir() {
    if (!editor || !sonYapistirma) return;
    const { bas, son, duz } = sonYapistirma;

    // Düz metin PARAGRAF DÜĞÜMLERİNE çevriliyor, dize olarak
    // eklenmiyor.
    //
    // Dize olarak eklendiğinde ProseMirror onu tek bir metin parçası
    // sayıyor: satır sonları gidiyor ve araya giren bütün paragraflar
    // TEK BLOĞA çöküyor. Sonrasında alıntıya ya da kod bloğuna
    // basıldığında o tek dev blok sarmalanıyor — "bütün sayfa
    // etkilendi" diye görünen şey buydu.
    const paragraflar = duz.split(/\r?\n/).map((satir) => ({
      type: "paragraph",
      content: satir ? [{ type: "text", text: satir }] : [],
    }));

    editor
      .chain()
      .focus()
      .insertContentAt({ from: bas, to: son }, paragraflar)
      .run();
    setSonYapistirma(null);
  }

  return (
    <>
      <EditorContent editor={editor} />

      {/* İmleç bağlantıdayken beliren kutu: adresi okunur biçimde
          gösteriyor ve açılabilir kılıyor. `Ctrl` + tık da çalışmaya
          devam ediyor; kutu onu BİLMEK ZORUNDA kalmayı kaldırıyor. */}
      <LinkBubble editor={editor} />

      {/* YAPIŞTIRMA ŞERİDİ.
          Yapıştırmadan ÖNCE soru sorulmuyor: her yapıştırmada bir
          pencere açmak, en sık yapılan işi en yavaş iş hâline
          getirirdi. Şerit yapıştırmadan sonra beliriyor ve tek tıkla
          geri alınabiliyor — Google Docs'un yaptığı da bu. */}
      {sonYapistirma && (
        <div className="sticky bottom-3 z-10 mt-3 flex items-center gap-2 rounded-xl border border-line bg-white px-3 py-2 text-xs shadow-lg">
          <span className="text-muted">Biçimiyle yapıştırıldı.</span>
          <button
            type="button"
            onClick={duzeCevir}
            className="rounded-lg bg-accentSoft px-2 py-1 text-accent hover:opacity-90"
          >
            Düz metin olarak yapıştır
          </button>
          <button
            type="button"
            onClick={() => setSonYapistirma(null)}
            aria-label="Kapat"
            className="ml-auto rounded-lg px-1.5 py-1 text-muted hover:bg-card"
          >
            ✕
          </button>
        </div>
      )}
    </>
  );
}
