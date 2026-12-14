// Bir açıklama halkasının yazı yüzeyi.

import { EditorContent, useEditor } from "@tiptap/react";
import { useEffect, useRef, useState } from "react";

import { EditorToolbar } from "./EditorToolbar.jsx";
import { EMPTY_DOC, isSame, isEmpty, plainText } from "./document.js";
import { extensions } from "./editorSchema.js";
import { MAX_TURN } from "./limits.js";

// PREVIEW, katlı halkada gösterilen metnin uzunluğu.
const PREVIEW = 90;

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
  doc,
  tag,
  next,
  onSave,
  onDelete,
  onCancel,
  placeholder,
  autoFocus,
}) {
  const [focused, setFocused] = useState(false);
  const [layered, setLayered] = useState(false);
  const [warning, setWarning] = useState("");

  // lastWritten, sunucuya en son giden içerik: aynı içeriği iki kere
  // göndermemek için. Gövdedeki `sonYazilan` ile aynı iş.
  const lastWritten = useRef(doc || EMPTY_DOC);

  const editor = useEditor({
    extensions: extensions(placeholder || "Buraya yaz…"),
    content: doc && doc.type === "doc" ? doc : "",
    editorProps: {
      attributes: {
        "aria-label": tag || "Açıklama",

        // `min-h`: kutu tek satırlık bir form alanı gibi durmasın.
        // Buraya paragraflarca not yazılıyor ve dar bir şerit, yazmadan
        // önce "buraya uzun bir şey yazılmaz" diyordu.
        class: "prose-govde min-h-[5.5rem] outline-none",
      },
    },
  });

  useEffect(() => {
    if (!editor || !autoFocus) return;
    editor.commands.focus("end");
  }, [editor, autoFocus]);

  // content, kutudaki metnin kaydedilebilir hâli. Kaydedilemiyorsa
  // sebebini `uyari`ya yazıp `null` dönüyor.
  function content() {
    if (!editor) return null;
    const newDoc = editor.getJSON();

    // BOŞ HALKA KAYDEDİLMİYOR. Sunucu da boş içeriği reddediyor; burada
    // durdurmak kullanıcıya hata penceresi yerine bir satır uyarı
    // gösteriyor.
    //
    // Boşaltmak SİLME SAYILMIYOR: silmenin kendi düğmesi var. Metni
    // yanlışlıkla seçip silen kullanıcının halkası kaybolmuyor.
    if (isEmpty(newDoc)) {
      setWarning(
        isSame(lastWritten.current, EMPTY_DOC)
          ? ""
          : "Boş açıklama kaydedilmiyor — yazdığın hâli duruyor.",
      );
      return null;
    }

    if (plainText(newDoc).length > MAX_TURN) {
      setWarning(
        `Açıklama en fazla ${MAX_TURN.toLocaleString("tr")} karakter olabilir. Kaydedilmiyor.`,
      );
      return null;
    }

    setWarning("");
    return newDoc;
  }

  function released() {
    setFocused(false);

    // YENİ HALKADA ODAKLA KAYDETME YOK: kaydı "Ekle" düğmesi yapıyor.
    if (next) return;

    const newDoc = content();
    if (!newDoc) return;
    if (isSame(newDoc, lastWritten.current)) return;

    lastWritten.current = newDoc;
    onSave(newDoc);
  }

  function add() {
    const newDoc = content();
    if (!newDoc) return;

    lastWritten.current = newDoc;
    onSave(newDoc);
  }

  // preview, katlıyken etiketin yanında duran metin.
  const text = plainText(editor ? editor.getJSON() : doc || EMPTY_DOC);
  const preview =
    text.length > PREVIEW ? text.slice(0, PREVIEW).trimEnd() + "…" : text;

  return (
    <div className="group/halka">
      {/* ETİKET BİR DÜĞME ve kutuyu KATLIYOR.
          Üç beş açıklamalı bir iplik ekranı dolduruyor; kullanıcının
          ilgilenmediklerini kapatıp aradığına bakabilmesi gerekiyor.
          Katlıyken metnin ilk satırı etiketin yanında duruyor, yani
          hangisini açacağını kapağa bakarak biliyor. */}
      {tag && (
        <button
          type="button"
          onClick={next ? undefined : () => setLayered((k) => !k)}
          disabled={!!next}
          aria-expanded={!layered}
          title={next ? "" : layered ? "Aç" : "Kapat"}
          className={
            "-mb-px flex max-w-full items-center gap-1.5 rounded-t-lg border border-threadLine bg-white px-2.5 py-1 text-[0.625rem] font-semibold uppercase tracking-[0.08em] text-muted" +
            (next ? "" : " hover:text-accent")
          }
        >
          {!next && (
            <span className="text-[0.625rem] leading-none text-muted">
              {layered ? "▶" : "▼"}
            </span>
          )}
          <span className="shrink-0">{tag}</span>

          {layered && preview && (
            <span className="min-w-0 truncate font-normal normal-case tracking-normal text-muted/80">
              — {preview}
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
      {focused && !layered && (
        <div className="mb-1" onMouseDown={(e) => e.preventDefault()}>
          <EditorToolbar editor={editor} />
        </div>
      )}

      {/* KATLIYKEN KUTU GİZLENİYOR, SÖKÜLMÜYOR.
          Sökülseydi editör her açılışta yeniden kurulur, imleç ve geri
          alma geçmişi sıfırlanırdı. */}
      <div className={layered ? "hidden" : ""}>
        <div
          onFocus={() => setFocused(true)}
          onBlur={released}
          className={
            "rounded-xl border border-threadLine bg-white px-3.5 py-2.5 font-content text-[1.0625rem] leading-[1.7] shadow-sm transition-colors focus-within:border-mark" +
            (tag ? " rounded-tl-none" : "")
          }
        >
          <EditorContent editor={editor} />
        </div>

        <div className="mt-1.5 flex items-center gap-2">
          {warning && <p className="text-xs leading-5 text-muted">{warning}</p>}

          <div className="ml-auto flex items-center gap-1">
            {next && (
              <button
                type="button"
                onMouseDown={(e) => e.preventDefault()}
                onClick={add}
                className="rounded-lg bg-mark px-3 py-1 text-xs font-medium text-white hover:opacity-90"
              >
                Ekle
              </button>
            )}

            {(onDelete || onCancel) && (
              <button
                type="button"
                // Odak korunuyor: olmasa tıklama önce `onBlur`u, yani
                // gereksiz bir kaydı tetiklerdi.
                onMouseDown={(e) => e.preventDefault()}
                onClick={next ? onCancel : onDelete}
                className="rounded-lg px-2.5 py-1 text-xs font-medium text-muted hover:bg-red-50 hover:text-red-700"
              >
                {next ? "Vazgeç" : "Sil"}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
