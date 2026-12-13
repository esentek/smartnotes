// Gövdenin biçim araçları.

import { ColorPicker } from "./ColorPicker.jsx";
import {
  HEADINGS,
  SIZES,
  ALIGNS,
  COLORS,
  VURGULAR,
  FONT_FAMILIES,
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
      data-field="arac-cubugu"
      className="inline-flex flex-wrap items-center gap-0.5 rounded-xl border border-line bg-card/50 p-1"
    >
      <Button
        tag="Kalın"
        aktif={editor.isActive("bold")}
        onPress={komut((c) => c.toggleBold())}
      >
        <span className="font-bold">B</span>
      </Button>
      <Button
        tag="İtalik"
        aktif={editor.isActive("italic")}
        onPress={komut((c) => c.toggleItalic())}
      >
        <span className="font-serif italic">I</span>
      </Button>
      <Button
        tag="Altı çizili"
        aktif={editor.isActive("underline")}
        onPress={komut((c) => c.toggleUnderline())}
      >
        <span className="underline">U</span>
      </Button>
      <Button
        tag="Üstü çizili"
        aktif={editor.isActive("strike")}
        onPress={komut((c) => c.toggleStrike())}
      >
        <span className="line-through">S</span>
      </Button>

      <Ayirici />

      <ColorPicker
        tag="Yazı rengi"
        colors={COLORS}
        value={stil.color || null}
        onSec={(v) =>
          v
            ? editor.chain().focus().setColor(v).run()
            : editor.chain().focus().unsetColor().run()
        }
      >
        <span className="font-bold leading-none">A</span>
      </ColorPicker>

      <ColorPicker
        tag="Vurgu rengi"
        colors={VURGULAR}
        value={editor.getAttributes("highlight").color || null}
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
        className={BOX + " w-[6.5rem]"}
      >
        <option value="">Yazı tipi</option>
        {[...new Set(FONT_FAMILIES.map((y) => y.grup))].map((grup) => (
          <optgroup key={grup} label={grup}>
            {FONT_FAMILIES.filter((y) => y.grup === grup).map((y) => (
              <option
                key={y.value}
                value={y.value}
                style={{ fontFamily: y.value }}
              >
                {y.name}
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
        className={BOX + " w-[3.6rem]"}
      >
        <option value="">Boyut</option>
        {SIZES.map((b) => (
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
        className={BOX + " w-[5rem]"}
      >
        <option value="">Normal</option>
        {HEADINGS.map((s) => (
          <option key={s} value={String(s)}>
            Başlık {s}
          </option>
        ))}
      </select>

      <Ayirici />

      <Button
        tag="Noktalı liste"
        aktif={editor.isActive("bulletList")}
        onPress={komut((c) => c.toggleBulletList())}
      >
        ≔
      </Button>
      <Button
        tag="Numaralı liste"
        aktif={editor.isActive("orderedList")}
        onPress={komut((c) => c.toggleOrderedList())}
      >
        1.
      </Button>

      <Button
        tag="Yapılacaklar listesi"
        aktif={editor.isActive("taskList")}
        onPress={komut((c) => c.toggleTaskList())}
      >
        ☑
      </Button>

      <Ayirici />

      <Button
        tag="Alıntı"
        aktif={editor.isActive("blockquote")}
        onPress={komut((c) => c.toggleBlockquote())}
      >
        ❝
      </Button>
      <Button
        tag="Satır içi kod"
        aktif={editor.isActive("code")}
        onPress={komut((c) => c.toggleCode())}
      >
        <span className="font-mono">{"<>"}</span>
      </Button>
      <Button
        tag="Kod bloğu"
        aktif={editor.isActive("codeBlock")}
        onPress={komut((c) => c.toggleCodeBlock())}
      >
        <span className="font-mono">{"{}"}</span>
      </Button>

      <Ayirici />

      {/* BAĞLANTI. Spec'te yazılıydı ama düğmesi yoktu: yapıştırılan
          linkler çalışıyor, elle link eklenemiyordu.

          Adres `prompt` ile soruluyor. Ayrı bir pencere yazmak da
          olurdu; araç çubuğunda on sekiz denetim varken on dokuzuncu
          olarak bir pencere açmak, kazancından çok yer kaplıyor. */}
      <Button
        tag="Bağlantı"
        aktif={editor.isActive("link")}
        onPress={(e) => {
          e.preventDefault();

          if (editor.isActive("link")) {
            editor.chain().focus().unsetLink().run();
            return;
          }

          const simdiki = editor.getAttributes("link").href || "";
          const address = window.prompt(
            "Bağlantı adresi (http:// ya da https://)",
            simdiki,
          );
          if (address === null) return;

          if (address.trim() === "") {
            editor.chain().focus().unsetLink().run();
            return;
          }

          // Şemayı SUNUCU da doğruluyor; buradaki kontrol kullanıcıya
          // anında geri bildirim için, güvenlik sınırı değil.
          editor.chain().focus().setLink({ href: address.trim() }).run();
        }}
      >
        🔗
      </Button>

      <select
        aria-label="Hizalama"
        title="Hizalama"
        value={
          ALIGNS.find((h) => editor.isActive({ textAlign: h.value }))?.value ||
          ""
        }
        onChange={(e) =>
          e.target.value
            ? editor.chain().focus().setTextAlign(e.target.value).run()
            : editor.chain().focus().unsetTextAlign().run()
        }
        className={BOX + " w-[4.6rem]"}
      >
        <option value="">Hiza</option>
        {ALIGNS.map((h) => (
          <option key={h.value} value={h.value}>
            {h.name}
          </option>
        ))}
      </select>

      <Ayirici />

      <Button tag="Biçimi temizle" onPress={komut((c) => c.unsetAllMarks())}>
        ⌫
      </Button>
      <Button
        tag="Geri al"
        onPress={komut((c) => c.undo())}
        pasif={!editor.can().undo()}
      >
        ↶
      </Button>
      <Button
        tag="Yinele"
        onPress={komut((c) => c.redo())}
        pasif={!editor.can().redo()}
      >
        ↷
      </Button>
    </div>
  );
}

const BOX =
  "h-7 rounded-lg border border-line bg-white px-1 text-xs text-muted";

function Ayirici() {
  return <span aria-hidden="true" className="mx-0.5 h-5 w-px bg-line" />;
}

function Button({ tag, aktif, pasif, onPress, children }) {
  return (
    <button
      type="button"
      aria-label={tag}
      aria-pressed={aktif === undefined ? undefined : aktif}
      title={tag}
      disabled={pasif}
      // onMouseDown, onClick DEĞİL: tıklama odağı editörden alırsa seçim
      // kaybolur ve araç uygulanacak bir şey bulamaz.
      onMouseDown={onPress}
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
