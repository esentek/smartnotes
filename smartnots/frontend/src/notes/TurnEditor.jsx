// Bir açıklama halkasının yazı yüzeyi.

import { EditorContent, useEditor } from "@tiptap/react";
import { useEffect, useRef, useState } from "react";

import { EditorToolbar } from "./EditorToolbar.jsx";
import { BOS_BELGE, ayniMi, bosMu, plainText } from "./document.js";
import { eklentiler } from "./editorSchema.js";
import { MAX_TURN } from "./limits.js";

// ONIZLEME, katlı halkada gösterilen metnin uzunluğu.
const ONIZLEME = 90;

// TurnEditor, tek bir halkayı yazdırır.
//
// HALKA DA ZENGİN METİN, gövde gibi: aynı eklenti kümesi, aynı beyaz
// liste. Ayrı bir küme olsaydı sunucuda ikinci bir doğrulama yolu
// gerekirdi; şimdi halkanın içeriği gövdeyle AYNI yoldan geçiyor.
//
// İKİ KİPİ VAR:
//
//   var olan halka   tıkla ve yaz, odak çıkınca kaydediliyor; "Sil" var
//   yeni halka       "Ekle" düğmesiyle kaydediliyor; "Vazgeç" var
//
// Yeni halkada odakla kaydetmek YANLIŞ olurdu: kullanıcı yazmaya
// başlayıp vazgeçse bile boşluğa her tıklaması bir halka doğururdu.
// Var olan halkada ise tersi doğru — orada "kaydet" düğmesi, gövdede
// olmayan bir adımı geri getirirdi.
export function TurnEditor({
  belge,
  etiket,
  yeni,
  onKaydet,
  onSil,
  onVazgec,
  yerTutucu,
  otomatikOdak,
}) {
  const [odakli, setOdakli] = useState(false);
  const [katli, setKatli] = useState(false);
  const [uyari, setUyari] = useState("");

  // sonYazilan, sunucuya en son giden içerik: aynı içeriği iki kere
  // göndermemek için. Gövdedeki `sonYazilan` ile aynı iş.
  const sonYazilan = useRef(belge || BOS_BELGE);

  const editor = useEditor({
    extensions: eklentiler(yerTutucu || "Buraya yaz…"),
    content: belge && belge.type === "doc" ? belge : "",
    editorProps: {
      attributes: {
        "aria-label": etiket || "Açıklama",

        // `min-h`: kutu tek satırlık bir form alanı gibi durmasın.
        // Buraya paragraflarca not yazılıyor ve dar bir şerit, yazmadan
        // önce "buraya uzun bir şey yazılmaz" diyordu.
        class: "prose-govde min-h-[5.5rem] outline-none",
      },
    },
  });

  useEffect(() => {
    if (!editor || !otomatikOdak) return;
    editor.commands.focus("end");
  }, [editor, otomatikOdak]);

  // icerik, kutudaki metnin kaydedilebilir hâli. Kaydedilemiyorsa
  // sebebini `uyari`ya yazıp `null` dönüyor.
  function icerik() {
    if (!editor) return null;
    const yeniBelge = editor.getJSON();

    // BOŞ HALKA KAYDEDİLMİYOR. Sunucu da boş içeriği reddediyor; burada
    // durdurmak kullanıcıya hata penceresi yerine bir satır uyarı
    // gösteriyor.
    //
    // Boşaltmak SİLME SAYILMIYOR: silmenin kendi düğmesi var. Metni
    // yanlışlıkla seçip silen kullanıcının halkası kaybolmuyor.
    if (bosMu(yeniBelge)) {
      setUyari(
        ayniMi(sonYazilan.current, BOS_BELGE)
          ? ""
          : "Boş açıklama kaydedilmiyor — yazdığın hâli duruyor.",
      );
      return null;
    }

    if (plainText(yeniBelge).length > MAX_TURN) {
      setUyari(
        `Açıklama en fazla ${MAX_TURN.toLocaleString("tr")} karakter olabilir. Kaydedilmiyor.`,
      );
      return null;
    }

    setUyari("");
    return yeniBelge;
  }

  function birakildi() {
    setOdakli(false);

    // YENİ HALKADA ODAKLA KAYDETME YOK: kaydı "Ekle" düğmesi yapıyor.
    if (yeni) return;

    const yeniBelge = icerik();
    if (!yeniBelge) return;
    if (ayniMi(yeniBelge, sonYazilan.current)) return;

    sonYazilan.current = yeniBelge;
    onKaydet(yeniBelge);
  }

  function ekle() {
    const yeniBelge = icerik();
    if (!yeniBelge) return;

    sonYazilan.current = yeniBelge;
    onKaydet(yeniBelge);
  }

  // onizleme, katlıyken etiketin yanında duran metin.
  const metin = plainText(editor ? editor.getJSON() : belge || BOS_BELGE);
  const onizleme =
    metin.length > ONIZLEME ? metin.slice(0, ONIZLEME).trimEnd() + "…" : metin;

  return (
    <div className="group/halka">
      {/* ETİKET BİR DÜĞME ve kutuyu KATLIYOR.
          Üç beş açıklamalı bir iplik ekranı dolduruyor; kullanıcının
          ilgilenmediklerini kapatıp aradığına bakabilmesi gerekiyor.
          Katlıyken metnin ilk satırı etiketin yanında duruyor, yani
          hangisini açacağını kapağa bakarak biliyor. */}
      {etiket && (
        <button
          type="button"
          onClick={yeni ? undefined : () => setKatli((k) => !k)}
          disabled={!!yeni}
          aria-expanded={!katli}
          title={yeni ? "" : katli ? "Aç" : "Kapat"}
          className={
            "-mb-px flex max-w-full items-center gap-1.5 rounded-t-lg border border-threadLine bg-white px-2.5 py-1 text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-muted" +
            (yeni ? "" : " hover:text-accent")
          }
        >
          {!yeni && (
            <span className="text-[0.625rem] leading-none text-muted">
              {katli ? "▶" : "▼"}
            </span>
          )}
          <span className="shrink-0">{etiket}</span>

          {katli && onizleme && (
            <span className="min-w-0 truncate font-normal normal-case tracking-normal text-muted/80">
              — {onizleme}
            </span>
          )}
        </button>
      )}

      {/* ARAÇ ÇUBUĞU AKIŞTA, YÜZMÜYOR.
          Önce kutunun üstünde `fixed` duruyordu ve üstündeki metnin
          üzerine biniyordu — okunan cümleyi kapatıyordu. Akışta durunca
          kutuyu aşağı itiyor, hiçbir şeyi örtmüyor.

          `onMouseDown` ile odak korunuyor: çubuğa tıklamak odağı
          halkadan alırsa basılan düğme uygulanacak bir seçim bulamaz. */}
      {odakli && !katli && (
        <div className="mb-1" onMouseDown={(e) => e.preventDefault()}>
          <EditorToolbar editor={editor} />
        </div>
      )}

      {/* KATLIYKEN KUTU GİZLENİYOR, SÖKÜLMÜYOR.
          Sökülseydi editör her açılışta yeniden kurulur, imleç ve geri
          alma geçmişi sıfırlanırdı. */}
      <div className={katli ? "hidden" : ""}>
        <div
          onFocus={() => setOdakli(true)}
          onBlur={birakildi}
          className={
            "rounded-xl border border-threadLine bg-white px-3.5 py-2.5 font-content text-[1.0625rem] leading-[1.7] shadow-sm transition-colors focus-within:border-mark" +
            (etiket ? " rounded-tl-none" : "")
          }
        >
          <EditorContent editor={editor} />
        </div>

        <div className="mt-1.5 flex items-center gap-2">
          {uyari && <p className="text-xs leading-5 text-muted">{uyari}</p>}

          <div className="ml-auto flex items-center gap-1">
            {yeni && (
              <button
                type="button"
                onMouseDown={(e) => e.preventDefault()}
                onClick={ekle}
                className="rounded-lg bg-mark px-3 py-1 text-xs font-medium text-white hover:opacity-90"
              >
                Ekle
              </button>
            )}

            {(onSil || onVazgec) && (
              <button
                type="button"
                // Odak korunuyor: olmasa tıklama önce `onBlur`u, yani
                // gereksiz bir kaydı tetiklerdi.
                onMouseDown={(e) => e.preventDefault()}
                onClick={yeni ? onVazgec : onSil}
                className="rounded-lg px-2.5 py-1 text-xs font-medium text-muted hover:bg-red-50 hover:text-red-700"
              >
                {yeni ? "Vazgeç" : "Sil"}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
