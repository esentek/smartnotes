// Gövdenin biçim araçları.

import { ColorPicker } from "./ColorPicker.jsx";
import {
  BASLIKLAR,
  BOYUTLAR,
  HIZALAR,
  RENKLER,
  VURGULAR,
  YAZI_TIPLERI,
} from "./editorSchema.js";

// EditorToolbar, künyenin sağ bölmesindeki biçim araçları.
//
// Araçlar SEÇİME uygulanıyor, gövdenin tamamına değil — editörün kendi
// davranışı bu ve değiştirilmiyor.
//
// Düğmeler `onMouseDown` ile `preventDefault` çağırıyor: tıklama odağı
// editörden alırsa seçim kaybolur ve araç uygulanacak bir şey bulamaz.
//
// Araçlar KENDİ KUTUSUNDA duruyor, künyenin içinde serbest değil: on
// dört denetim yan yana dizildiğinde nerede başlayıp nerede bittiği
// belli olmuyordu.
export function EditorToolbar({ editor }) {
  if (!editor) return null;

  function komut(fn) {
    return (e) => {
      e.preventDefault();
      fn(editor.chain().focus()).run();
    };
  }

  const stil = editor.getAttributes("textStyle");

  return (
    <div
      data-alan="arac-cubugu"
      className="inline-flex flex-wrap items-center gap-0.5 rounded-xl border border-line bg-card/50 p-1"
    >
      <Dugme
        etiket="Kalın"
        aktif={editor.isActive("bold")}
        onBas={komut((c) => c.toggleBold())}
      >
        <span className="font-bold">B</span>
      </Dugme>
      <Dugme
        etiket="İtalik"
        aktif={editor.isActive("italic")}
        onBas={komut((c) => c.toggleItalic())}
      >
        <span className="font-serif italic">I</span>
      </Dugme>
      <Dugme
        etiket="Altı çizili"
        aktif={editor.isActive("underline")}
        onBas={komut((c) => c.toggleUnderline())}
      >
        <span className="underline">U</span>
      </Dugme>
      <Dugme
        etiket="Üstü çizili"
        aktif={editor.isActive("strike")}
        onBas={komut((c) => c.toggleStrike())}
      >
        <span className="line-through">S</span>
      </Dugme>

      <Ayirici />

      <ColorPicker
        etiket="Yazı rengi"
        renkler={RENKLER}
        deger={stil.color || null}
        onSec={(v) =>
          v
            ? editor.chain().focus().setColor(v).run()
            : editor.chain().focus().unsetColor().run()
        }
      >
        <span className="font-bold leading-none">A</span>
      </ColorPicker>

      <ColorPicker
        etiket="Vurgu rengi"
        renkler={VURGULAR}
        deger={editor.getAttributes("highlight").color || null}
        onSec={(v) =>
          v
            ? editor.chain().focus().setHighlight({ color: v }).run()
            : editor.chain().focus().unsetHighlight().run()
        }
      >
        <span className="leading-none">▨</span>
      </ColorPicker>

      <Ayirici />

      {/* Yazı tipleri GRUPLU: on beş ad düz bir liste hâlinde okunmuyor.
          Her seçenek kendi yazı tipiyle çiziliyor, yani seçmeden önce
          nasıl göründüğü belli. */}
      <select
        aria-label="Yazı tipi"
        title="Yazı tipi"
        value={stil.fontFamily || ""}
        onChange={(e) =>
          e.target.value
            ? editor.chain().focus().setFontFamily(e.target.value).run()
            : editor.chain().focus().unsetFontFamily().run()
        }
        className={KUTU + " w-[6.5rem]"}
      >
        <option value="">Yazı tipi</option>
        {[...new Set(YAZI_TIPLERI.map((y) => y.grup))].map((grup) => (
          <optgroup key={grup} label={grup}>
            {YAZI_TIPLERI.filter((y) => y.grup === grup).map((y) => (
              <option
                key={y.deger}
                value={y.deger}
                style={{ fontFamily: y.deger }}
              >
                {y.ad}
              </option>
            ))}
          </optgroup>
        ))}
      </select>

      <select
        aria-label="Yazı boyutu"
        title="Yazı boyutu"
        value={stil.fontSize || ""}
        onChange={(e) =>
          e.target.value
            ? editor.chain().focus().setFontSize(e.target.value).run()
            : editor.chain().focus().unsetFontSize().run()
        }
        className={KUTU + " w-[3.6rem]"}
      >
        <option value="">Boyut</option>
        {BOYUTLAR.map((b) => (
          <option key={b} value={b}>
            {b.replace("px", "")}
          </option>
        ))}
      </select>

      <Ayirici />

      {/* BAŞLIK SEVİYESİ. Yapıştırılan makalenin başlıkları artık
          korunuyor; önce düz paragrafa düşüyorlardı. */}
      <select
        aria-label="Başlık seviyesi"
        title="Başlık seviyesi"
        value={
          editor.isActive("heading", { level: 1 })
            ? "1"
            : editor.isActive("heading", { level: 2 })
              ? "2"
              : editor.isActive("heading", { level: 3 })
                ? "3"
                : ""
        }
        onChange={(e) =>
          e.target.value
            ? editor
                .chain()
                .focus()
                .setHeading({ level: Number(e.target.value) })
                .run()
            : editor.chain().focus().setParagraph().run()
        }
        className={KUTU + " w-[5rem]"}
      >
        <option value="">Normal</option>
        {BASLIKLAR.map((s) => (
          <option key={s} value={String(s)}>
            Başlık {s}
          </option>
        ))}
      </select>

      <Ayirici />

      <Dugme
        etiket="Noktalı liste"
        aktif={editor.isActive("bulletList")}
        onBas={komut((c) => c.toggleBulletList())}
      >
        ≔
      </Dugme>
      <Dugme
        etiket="Numaralı liste"
        aktif={editor.isActive("orderedList")}
        onBas={komut((c) => c.toggleOrderedList())}
      >
        1.
      </Dugme>

      <Dugme
        etiket="Yapılacaklar listesi"
        aktif={editor.isActive("taskList")}
        onBas={komut((c) => c.toggleTaskList())}
      >
        ☑
      </Dugme>

      <Ayirici />

      <Dugme
        etiket="Alıntı"
        aktif={editor.isActive("blockquote")}
        onBas={komut((c) => c.toggleBlockquote())}
      >
        ❝
      </Dugme>
      <Dugme
        etiket="Satır içi kod"
        aktif={editor.isActive("code")}
        onBas={komut((c) => c.toggleCode())}
      >
        <span className="font-mono">{"<>"}</span>
      </Dugme>
      <Dugme
        etiket="Kod bloğu"
        aktif={editor.isActive("codeBlock")}
        onBas={komut((c) => c.toggleCodeBlock())}
      >
        <span className="font-mono">{"{}"}</span>
      </Dugme>

      <Ayirici />

      {/* BAĞLANTI. Spec'te yazılıydı ama düğmesi yoktu: yapıştırılan
          linkler çalışıyor, elle link eklenemiyordu.

          Adres `prompt` ile soruluyor. Ayrı bir pencere yazmak da
          olurdu; araç çubuğunda on sekiz denetim varken on dokuzuncu
          olarak bir pencere açmak, kazancından çok yer kaplıyor. */}
      <Dugme
        etiket="Bağlantı"
        aktif={editor.isActive("link")}
        onBas={(e) => {
          e.preventDefault();

          if (editor.isActive("link")) {
            editor.chain().focus().unsetLink().run();
            return;
          }

          const simdiki = editor.getAttributes("link").href || "";
          const adres = window.prompt(
            "Bağlantı adresi (http:// ya da https://)",
            simdiki,
          );
          if (adres === null) return;

          if (adres.trim() === "") {
            editor.chain().focus().unsetLink().run();
            return;
          }

          // Şemayı SUNUCU da doğruluyor; buradaki kontrol kullanıcıya
          // anında geri bildirim için, güvenlik sınırı değil.
          editor.chain().focus().setLink({ href: adres.trim() }).run();
        }}
      >
        🔗
      </Dugme>

      <select
        aria-label="Hizalama"
        title="Hizalama"
        value={
          HIZALAR.find((h) => editor.isActive({ textAlign: h.deger }))?.deger ||
          ""
        }
        onChange={(e) =>
          e.target.value
            ? editor.chain().focus().setTextAlign(e.target.value).run()
            : editor.chain().focus().unsetTextAlign().run()
        }
        className={KUTU + " w-[4.6rem]"}
      >
        <option value="">Hiza</option>
        {HIZALAR.map((h) => (
          <option key={h.deger} value={h.deger}>
            {h.ad}
          </option>
        ))}
      </select>

      <Ayirici />

      <Dugme etiket="Biçimi temizle" onBas={komut((c) => c.unsetAllMarks())}>
        ⌫
      </Dugme>
      <Dugme
        etiket="Geri al"
        onBas={komut((c) => c.undo())}
        pasif={!editor.can().undo()}
      >
        ↶
      </Dugme>
      <Dugme
        etiket="Yinele"
        onBas={komut((c) => c.redo())}
        pasif={!editor.can().redo()}
      >
        ↷
      </Dugme>
    </div>
  );
}

const KUTU =
  "h-7 rounded-lg border border-line bg-white px-1 text-xs text-muted";

function Ayirici() {
  return <span aria-hidden="true" className="mx-0.5 h-5 w-px bg-line" />;
}

function Dugme({ etiket, aktif, pasif, onBas, children }) {
  return (
    <button
      type="button"
      aria-label={etiket}
      aria-pressed={aktif === undefined ? undefined : aktif}
      title={etiket}
      disabled={pasif}
      // onMouseDown, onClick DEĞİL: tıklama odağı editörden alırsa seçim
      // kaybolur ve araç uygulanacak bir şey bulamaz.
      onMouseDown={onBas}
      className={
        "h-7 min-w-[1.75rem] rounded-lg px-1.5 text-xs transition-colors " +
        "disabled:opacity-35 " +
        (aktif ? "bg-accentSoft text-accent" : "text-muted hover:bg-card")
      }
    >
      {children}
    </button>
  );
}
