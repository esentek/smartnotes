// Gövdenin biçim araçları.

import { ColorPicker } from "./ColorPicker.jsx";
import {
  HEADINGS,
  SIZES,
  ALIGNS,
  COLORS,
  HIGHLIGHTS,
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

  function command(fn) {
    return (e) => {
      e.preventDefault();
      fn(editor.chain().focus()).run();
    };
  }

  const style = editor.getAttributes("textStyle");

  return (
    <div
      data-field="arac-cubugu"
      className="inline-flex flex-wrap items-center gap-0.5 rounded-xl border border-line bg-card/50 p-1"
    >
      <Button
        tag="Kalın"
        active={editor.isActive("bold")}
        onPress={command((c) => c.toggleBold())}
      >
        <span className="font-bold">B</span>
      </Button>
      <Button
        tag="İtalik"
        active={editor.isActive("italic")}
        onPress={command((c) => c.toggleItalic())}
      >
        <span className="font-serif italic">I</span>
      </Button>
      <Button
        tag="Altı çizili"
        active={editor.isActive("underline")}
        onPress={command((c) => c.toggleUnderline())}
      >
        <span className="underline">U</span>
      </Button>
      <Button
        tag="Üstü çizili"
        active={editor.isActive("strike")}
        onPress={command((c) => c.toggleStrike())}
      >
        <span className="line-through">S</span>
      </Button>

      <Divider />

      <ColorPicker
        tag="Yazı rengi"
        colors={COLORS}
        value={style.color || null}
        onPick={(v) =>
          v
            ? editor.chain().focus().setColor(v).run()
            : editor.chain().focus().unsetColor().run()
        }
      >
        <span className="font-bold leading-none">A</span>
      </ColorPicker>

      <ColorPicker
        tag="Vurgu rengi"
        colors={HIGHLIGHTS}
        value={editor.getAttributes("highlight").color || null}
        onPick={(v) =>
          v
            ? editor.chain().focus().setHighlight({ color: v }).run()
            : editor.chain().focus().unsetHighlight().run()
        }
      >
        <span className="leading-none">▨</span>
      </ColorPicker>

      <Divider />

      {/* Yazı tipleri GRUPLU: on beş ad düz bir liste hâlinde okunmuyor.
          Her seçenek kendi yazı tipiyle çiziliyor, yani seçmeden önce
          nasıl göründüğü belli. */}
      <select
        aria-label="Yazı tipi"
        title="Yazı tipi"
        value={style.fontFamily || ""}
        onChange={(e) =>
          e.target.value
            ? editor.chain().focus().setFontFamily(e.target.value).run()
            : editor.chain().focus().unsetFontFamily().run()
        }
        className={BOX + " w-[6.5rem]"}
      >
        <option value="">Yazı tipi</option>
        {[...new Set(FONT_FAMILIES.map((y) => y.group))].map((group) => (
          <optgroup key={group} label={group}>
            {FONT_FAMILIES.filter((y) => y.group === group).map((y) => (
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
        value={style.fontSize || ""}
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

      <Divider />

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

      <Divider />

      <Button
        tag="Noktalı liste"
        active={editor.isActive("bulletList")}
        onPress={command((c) => c.toggleBulletList())}
      >
        ≔
      </Button>
      <Button
        tag="Numaralı liste"
        active={editor.isActive("orderedList")}
        onPress={command((c) => c.toggleOrderedList())}
      >
        1.
      </Button>

      <Button
        tag="Yapılacaklar listesi"
        active={editor.isActive("taskList")}
        onPress={command((c) => c.toggleTaskList())}
      >
        ☑
      </Button>

      <Divider />

      <Button
        tag="Alıntı"
        active={editor.isActive("blockquote")}
        onPress={command((c) => c.toggleBlockquote())}
      >
        ❝
      </Button>
      <Button
        tag="Satır içi kod"
        active={editor.isActive("code")}
        onPress={command((c) => c.toggleCode())}
      >
        <span className="font-mono">{"<>"}</span>
      </Button>
      <Button
        tag="Kod bloğu"
        active={editor.isActive("codeBlock")}
        onPress={command((c) => c.toggleCodeBlock())}
      >
        <span className="font-mono">{"{}"}</span>
      </Button>

      <Divider />

      {/* BAĞLANTI. Spec'te yazılıydı ama düğmesi yoktu: yapıştırılan
          linkler çalışıyor, elle link eklenemiyordu.

          Adres `prompt` ile soruluyor. Ayrı bir pencere yazmak da
          olurdu; araç çubuğunda on sekiz denetim varken on dokuzuncu
          olarak bir pencere açmak, kazancından çok yer kaplıyor. */}
      <Button
        tag="Bağlantı"
        active={editor.isActive("link")}
        onPress={(e) => {
          e.preventDefault();

          if (editor.isActive("link")) {
            editor.chain().focus().unsetLink().run();
            return;
          }

          const current = editor.getAttributes("link").href || "";
          const address = window.prompt(
            "Bağlantı adresi (http:// ya da https://)",
            current,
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

      <Divider />

      <Button tag="Biçimi temizle" onPress={command((c) => c.unsetAllMarks())}>
        ⌫
      </Button>
      <Button
        tag="Geri al"
        onPress={command((c) => c.undo())}
        inactive={!editor.can().undo()}
      >
        ↶
      </Button>
      <Button
        tag="Yinele"
        onPress={command((c) => c.redo())}
        inactive={!editor.can().redo()}
      >
        ↷
      </Button>
    </div>
  );
}

const BOX =
  "h-7 rounded-lg border border-line bg-white px-1 text-xs text-muted";

function Divider() {
  return <span aria-hidden="true" className="mx-0.5 h-5 w-px bg-line" />;
}

function Button({ tag, active, inactive, onPress, children }) {
  return (
    <button
      type="button"
      aria-label={tag}
      aria-pressed={active === undefined ? undefined : active}
      title={tag}
      disabled={inactive}
      // onMouseDown, onClick DEĞİL: tıklama odağı editörden alırsa seçim
      // kaybolur ve araç uygulanacak bir şey bulamaz.
      onMouseDown={onPress}
      className={
        "h-7 min-w-[1.75rem] rounded-lg px-1.5 text-xs transition-colors " +
        "disabled:opacity-35 " +
        (active ? "bg-accentSoft text-accent" : "text-muted hover:bg-card")
      }
    >
      {children}
    </button>
  );
}
