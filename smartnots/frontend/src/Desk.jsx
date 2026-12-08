// ROL:     DRIVING ADAPTER
//          Ana sayfa: defter ağacı, not ekranı ve etiket sütunu. Kimlik
//          kısmı buradan KALKTI — o iş artık auth/ ve pages/ altında
//          (ADR-0029).
// KALIP:   -

import { useEffect, useMemo, useState } from "react";

import { topics as topicsApi } from "./api/topics.js";
import { api } from "./api/notes.js";
import { useAuth } from "./auth/useAuth.js";
import { AddTopicDialog } from "./topics/AddTopicDialog.jsx";
import { AddNoteDialog } from "./topics/AddNoteDialog.jsx";
import { TopicsPanel } from "./topics/TopicsPanel.jsx";
import { pickerRows } from "./topics/tree.js";
import { Rich } from "./rich.jsx";
import { ResizeHandle } from "./ui/ResizeHandle.jsx";
import { readWidth, writeWidth } from "./ui/sidebarWidth.js";
import { btn, field, ghost } from "./ui.js";

// NBSP, kırılmayan boşluk.
//
// Yalnız <select> içinde gerekiyor: native açılır liste iç içe çizilemiyor,
// bu yüzden derinlik boşlukla veriliyor. Sıradan boşluk kullanılsaydı
// tarayıcı onu kırpardı.
const NBSP = String.fromCharCode(160);

// Dört okuma statüsü BURADA SABİT DEĞİL: sunucudan geliyor
// (/api/v1/reading-statuses). İki yerde yazılsaydı iki doğruluk kaynağı
// olurdu ve biri değişince diğeri sessizce bozulurdu.

// Desk, girişli kullanıcının ana sayfası.
//
// Kullanıcıyı ve çıkış işlevini PROP OLARAK ALMIYOR, useAuth ile okuyor:
// oturum durumunun tek kaynağı AuthProvider ve onu ara bileşenlerden
// geçirmek, bir yerde unutulup eski bilgiyle çizilmeye açık olurdu.
export default function Desk() {
  const { user, logout } = useAuth();

  // flat, sunucudan gelen DÜZ konu başlığı listesi. Ağaç istemcide kuruluyor
  // (topics/tree.js); sunucu iç içe JSON döndürmüyor.
  const [flat, setFlat] = useState([]);
  const [statuses, setStatuses] = useState([]);
  const [shared, setShared] = useState({ notes: [], shares: [] });
  const [selTopic, setSelTopic] = useState(null);
  const [noteId, setNoteId] = useState(null);
  const [sheet, setSheet] = useState(null);
  // Kenar çubuğu genişliği: kullanıcı sürükleyerek değiştiriyor ve seçimi
  // tarayıcıda saklanıyor (design → karar 18).
  const [sidebarW, setSidebarW] = useState(readWidth);
  const [tagHits, setTagHits] = useState(null);
  const [tags, setTags] = useState([]);
  const [drawer, setDrawer] = useState(null);

  // reload, konu ağacını yeniden çeker.
  //
  // Konu başlıkları ve statüler AYRI uçlardan geliyor ama birlikte isteniyor:
  // ikisi de ağacı çizmek için gerekli ve sıralı istek atmak açılışı
  // iki ağ turu uzatırdı.
  //
  // Paylaşılan notlar hâlâ eski uçtan çağrılıyor ve 404 alıyor — not
  // fazı yazılmadı. Hata yakalanıyor ve boş listeyle devam ediliyor,
  // çünkü konu ağacının onsuz da çalışması gerekiyor.
  async function reload() {
    const [h, s] = await Promise.all([
      topicsApi.list(),
      topicsApi.statuses(),
    ]);
    setFlat(h?.topics || []);
    setStatuses(s?.statuses || []);

    try {
      const sh = await api.shared();
      setShared(sh || { notes: [], shares: [] });
    } catch {
      setShared({ notes: [], shares: [] });
    }
  }

  useEffect(() => {
    reload().catch(console.error);
  }, []);

  useEffect(() => {
    if (!selTopic) {
      setTags([]);
      return;
    }
    api
      .topicTags(selTopic)
      .then(setTags)
      .catch(() => setTags([]));
  }, [selTopic]);

  function pickTopic(id) {
    setSelTopic(id);
    setTagHits(null);
    setDrawer(null);
  }
  function pickNote(id) {
    setNoteId(id);
    setTagHits(null);
    setDrawer(null);
  }

  const sideProps = {
    flat,
    statuses,
    shared,
    selTopic,
    noteId,
    onTopic: pickTopic,
    onNote: pickNote,
    onReload: reload,
    onOpenCreate: setSheet,
  };
  async function pickTag(name) {
    const hits = await api.tagResults(selTopic, name);
    setTagHits({ name, hits: hits || [] });
    setDrawer(null);
  }

  return (
    <div className="h-screen flex flex-col bg-paper">
      <header className="flex items-center gap-2 px-3 py-2.5 border-b border-stone-200/80 bg-white/70 backdrop-blur">
        <button
          className={ghost + " lg:hidden"}
          onClick={() => setDrawer("tree")}
        >
          Ağaç
        </button>
        <strong className="tracking-tight">SmartNots</strong>
        <div className="ml-auto flex gap-2 items-center text-sm text-stone-600">
          <button
            className={ghost + " lg:hidden"}
            onClick={() => setDrawer("tags")}
          >
            Etiket
          </button>
          <span className="hidden sm:inline">{user.email}</span>
          <button className={ghost} onClick={logout}>
            Çıkış
          </button>
        </div>
      </header>

      <div className="flex flex-1 min-h-0">
        {/* Genişlik sabit değil: konu adları uzun olabiliyor ve girinti
            her seviyede yer yiyor (design → karar 18). */}
        <aside
          className="hidden lg:flex shrink-0 flex-col border-r border-stone-200/80 bg-white/60 p-3 overflow-auto"
          style={{ width: sidebarW + "px" }}
        >
          <Sidebar {...sideProps} />
        </aside>
        <div className="hidden lg:flex">
          <ResizeHandle
            width={sidebarW}
            onChange={setSidebarW}
            onCommit={writeWidth}
          />
        </div>
        <main className="flex-1 min-w-0 overflow-auto">
          {tagHits ? (
            <div className="mx-auto max-w-[42rem] px-5 py-8">
              <TagPage
                hits={tagHits}
                onOpen={(id) => {
                  setNoteId(id);
                  setTagHits(null);
                }}
              />
            </div>
          ) : noteId ? (
            <NotePage
              noteId={noteId}
              flat={flat}
              statuses={statuses}
              onReload={reload}
            />
          ) : (
            <div className="mx-auto max-w-[42rem] px-5 py-16 text-stone-500 leading-8">
              Soldan bir not seç veya Başlık / Not ekle.
            </div>
          )}
        </main>
        <aside className="hidden lg:block w-[220px] shrink-0 border-l border-stone-200/80 bg-white/60 p-3 overflow-auto">
          <TagColumn selTopic={selTopic} tags={tags} onPick={pickTag} />
        </aside>
      </div>

      {drawer && (
        <div className="lg:hidden fixed inset-0 z-40">
          <button
            className="absolute inset-0 bg-ink/20"
            onClick={() => setDrawer(null)}
            aria-label="Kapat"
          />
          <div
            className={
              "absolute top-0 bottom-0 w-[min(20rem,86vw)] bg-white p-4 overflow-auto shadow-xl " +
              (drawer === "tree"
                ? "left-0 rounded-r-2xl"
                : "right-0 rounded-l-2xl")
            }
          >
            {drawer === "tree" ? (
              <Sidebar {...sideProps} />
            ) : (
              <TagColumn selTopic={selTopic} tags={tags} onPick={pickTag} />
            )}
          </div>
        </div>
      )}
      {/* Kenar çubuğunun üstündeki düğmeden gelen ekleme BAĞLAMSIZ:
          hangi konu başlığının altına eklendiği belli değil, o yüzden pencere üst
          konu başlığını ağaç seçicisiyle soruyor (design → karar 11). */}
      {sheet === "topic" && (
        <AddTopicDialog
          flat={flat}
          onClose={() => setSheet(null)}
          onDone={async () => {
            await reload();
            setSheet(null);
          }}
        />
      )}
      {sheet === "note" && (
        <AddNoteDialog flat={flat} onClose={() => setSheet(null)} />
      )}
    </div>
  );
}

function Sidebar({
  flat,
  statuses,
  shared,
  selTopic,
  noteId,
  onTopic,
  onNote,
  onReload,
  onOpenCreate,
}) {
  const [menu, setMenu] = useState(false);
  return (
    <>
      <div className="relative mb-3">
        <button className={btn + " w-full"} onClick={() => setMenu(!menu)}>
          Başlık / Not ekle
        </button>
        {menu && (
          <div className="absolute z-20 mt-1 w-full rounded-2xl border border-stone-200 bg-white shadow-sm py-1">
            <button
              className="w-full text-left px-4 py-2.5 text-sm hover:bg-mist"
              onClick={() => {
                setMenu(false);
                onOpenCreate("topic");
              }}
            >
              Konu Başlığı Ekle
            </button>
            <button
              className="w-full text-left px-4 py-2.5 text-sm hover:bg-mist"
              onClick={() => {
                setMenu(false);
                onOpenCreate("note");
              }}
            >
              Not Ekle
            </button>
          </div>
        )}
      </div>
      <TopicsPanel
        flat={flat}
        statuses={statuses}
        selectedId={selTopic}
        onSelect={onTopic}
        onReload={onReload}
      />
      <div className="mt-4 pt-3 border-t border-stone-200">
        <h3 className="text-xs uppercase tracking-wide text-stone-400 mb-1">
          Bana paylaşılanlar
        </h3>
        {(shared.notes || []).length === 0 && (
          <p className="text-xs text-stone-400">Boş</p>
        )}
        {(shared.notes || []).map((n) => (
          <button
            key={n.ID}
            className={
              "block w-full text-left text-sm rounded-xl px-2 py-1.5 " +
              (noteId === n.ID ? "bg-mist font-medium" : "hover:bg-mist/70")
            }
            onClick={() => onNote(n.ID)}
          >
            {n.Title}
          </button>
        ))}
      </div>
    </>
  );
}

function TagColumn({ selTopic, tags, onPick }) {
  return (
    <div>
      <h3 className="text-xs uppercase tracking-wide text-stone-400 mb-2">
        Etiketler
      </h3>
      {!selTopic && <p className="text-xs text-stone-400">Bir başlık seç</p>}
      {(tags || []).map((name) => (
        <button
          key={name}
          className="block w-full text-left text-sm rounded-xl px-2 py-1.5 hover:bg-mist text-accent"
          onClick={() => onPick(name)}
        >
          {name}
        </button>
      ))}
    </div>
  );
}

function NotePage({ noteId, flat, statuses, onReload }) {
  const [pack, setPack] = useState(null);
  const [anns, setAnns] = useState([]);
  const [editBody, setEditBody] = useState(false);
  const [draft, setDraft] = useState("");
  const [sel, setSel] = useState(null);
  const [openAnn, setOpenAnn] = useState(null);
  const [shareEmail, setShareEmail] = useState("");
  const [shares, setShares] = useState([]);

  async function load() {
    const p = await api.getNote(noteId);
    setPack(p);
    setDraft(p.note.Body);
    const a = await api.annotations(noteId);
    setAnns(a || []);
    if (!p.readOnly) {
      try {
        setShares(await api.shares(noteId));
      } catch {
        setShares([]);
      }
    }
  }

  useEffect(() => {
    load().catch(console.error);
  }, [noteId]);

  if (!pack) return <p className="p-8 text-stone-400">Yükleniyor…</p>;
  const n = pack.note;
  const ro = pack.readOnly;

  async function saveMeta(patch) {
    await api.patchNote(noteId, patch);
    await load();
    onReload();
  }

  return (
    <div className="mx-auto max-w-[42rem] px-5 py-10 space-y-5">
      <div className="flex flex-wrap gap-2 items-center">
        <input
          disabled={ro}
          className="text-2xl font-medium tracking-tight bg-transparent flex-1 outline-none"
          value={n.Title}
          onChange={(e) =>
            setPack({ ...pack, note: { ...n, Title: e.target.value } })
          }
          onBlur={() => !ro && saveMeta({ title: pack.note.Title })}
        />
        {!ro && (
          <select
            value={n.Status}
            onChange={(e) => saveMeta({ status: e.target.value })}
            className="rounded-2xl border border-stone-200 bg-white px-3 py-1.5 text-sm"
          >
            {(statuses || []).map((s) => (
              <option key={s.value} value={s.value}>
                {s.label}
              </option>
            ))}
          </select>
        )}
        {ro && <span className="text-sm text-stone-500">Salt okunur</span>}
      </div>
      {n.SourceURL && (
        <a
          className="text-accent text-sm"
          href={n.SourceURL}
          target="_blank"
          rel="noopener noreferrer"
        >
          {n.SourceURL} — Sayfayı aç
        </a>
      )}
      {!ro && (
        <div className="flex flex-wrap gap-2 text-sm">
          <button className={ghost} onClick={() => setEditBody(!editBody)}>
            {editBody ? "Okuma görünümü" : "Metni düzenle"}
          </button>
          <select
            className="rounded-2xl border border-stone-200 px-2 py-1"
            onChange={(e) => {
              if (e.target.value) saveMeta({ topicId: e.target.value });
            }}
            defaultValue=""
          >
            <option value="">Başka başlığa taşı</option>
            {pickerRows(flat).map((o) => (
              <option key={o.id} value={o.id}>
                {NBSP.repeat(o.depth * 2) + o.name}
              </option>
            ))}
          </select>
          <button
            className="text-red-700 text-sm px-2"
            onClick={async () => {
              if (confirm("Not silinsin mi?")) {
                await api.deleteNote(noteId);
                onReload();
              }
            }}
          >
            Sil
          </button>
        </div>
      )}
      {editBody && !ro ? (
        <div>
          <textarea
            className={field + " min-h-[240px] leading-8"}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
          />
          <button
            className={btn + " mt-3"}
            onClick={async () => {
              try {
                await api.patchNote(noteId, { body: draft });
                setEditBody(false);
                await load();
              } catch (ex) {
                if (ex.status === 409) {
                  if (
                    confirm(
                      "Boyalı metin silinecek, açıklamalar da gider. Onaylıyor musun?",
                    )
                  ) {
                    await api.patchNote(noteId, {
                      body: draft,
                      confirmSpanDelete: true,
                    });
                    setEditBody(false);
                    await load();
                  }
                } else alert(ex.message);
              }
            }}
          >
            Kaydet
          </button>
        </div>
      ) : (
        <AnnotatedBody
          body={n.Body}
          anns={anns}
          openAnn={openAnn}
          setOpenAnn={setOpenAnn}
          readOnly={ro}
          onSelect={setSel}
          onReload={load}
        />
      )}
      {sel && !ro && (
        <AddExplain
          selected={sel}
          noteId={noteId}
          onDone={() => {
            setSel(null);
            load();
          }}
        />
      )}
      {!ro && (
        <div className="pt-4 border-t border-stone-200 text-sm space-y-2">
          <h3 className="font-medium">Paylaş</h3>
          <div className="flex gap-2">
            <input
              className={field}
              placeholder="alıcı e-posta"
              value={shareEmail}
              onChange={(e) => setShareEmail(e.target.value)}
            />
            <button
              className={btn + " shrink-0"}
              onClick={async () => {
                await api.share(noteId, shareEmail);
                setShareEmail("");
                await load();
              }}
            >
              Gönder
            </button>
          </div>
          {(shares || []).map((s) => (
            <div
              key={s.ID}
              className="flex justify-between rounded-2xl px-2 py-1"
            >
              <span>{s.RecipientEmail}</span>
              <button
                className="text-red-700"
                onClick={async () => {
                  await api.unshare(s.ID);
                  load();
                }}
              >
                Kes
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function AnnotatedBody({
  body,
  anns,
  openAnn,
  setOpenAnn,
  readOnly,
  onSelect,
  onReload,
}) {
  const sorted = useMemo(
    () => [...(anns || [])].sort((a, b) => a.Start - b.Start),
    [anns],
  );

  function onMouseUp() {
    if (readOnly) return;
    const sel = window.getSelection();
    if (!sel || sel.isCollapsed) return;
    const root = document.getElementById("note-body");
    if (!root || !root.contains(sel.anchorNode)) return;
    const selected = sel.toString();
    if (!selected.trim()) return;
    const start = body.indexOf(selected);
    if (start < 0) return;
    onSelect({ start, length: selected.length, selected });
  }

  const parts = [];
  let cursor = 0;
  for (const a of sorted) {
    if (a.Start > cursor)
      parts.push({ t: "text", v: body.slice(cursor, a.Start) });
    parts.push({ t: "ann", a, v: body.slice(a.Start, a.Start + a.Length) });
    cursor = a.Start + a.Length;
  }
  if (cursor < body.length) parts.push({ t: "text", v: body.slice(cursor) });

  return (
    <div
      id="note-body"
      className="leading-8 whitespace-pre-wrap text-[1.05rem]"
      onMouseUp={onMouseUp}
    >
      {body === "" && (
        <p className="text-stone-400">Gövde boş. Metni düzenle ile yapıştır.</p>
      )}
      {parts.map((p, i) =>
        p.t === "text" ? (
          <span key={i}>{p.v}</span>
        ) : (
          <span key={p.a.ID}>
            <mark
              className="ann"
              onClick={() => setOpenAnn(openAnn === p.a.ID ? null : p.a.ID)}
            >
              {p.v}
            </mark>
            {openAnn === p.a.ID && (
              <Thread ann={p.a} readOnly={readOnly} onReload={onReload} />
            )}
          </span>
        ),
      )}
    </div>
  );
}

function Thread({ ann, readOnly, onReload }) {
  const [paste, setPaste] = useState("");
  const [tag, setTag] = useState("");
  return (
    <div className="thread-block">
      <div className="text-xs mb-1 text-stone-500">
        Etiketler: {(ann.TagNames || []).join(", ") || "—"}
        {!readOnly && (
          <form
            className="inline ml-2"
            onSubmit={async (e) => {
              e.preventDefault();
              await api.addTag(ann.ID, tag);
              setTag("");
              onReload();
            }}
          >
            <input
              className="rounded-xl border border-stone-200 px-2 py-0.5"
              placeholder="etiket ekle"
              value={tag}
              onChange={(e) => setTag(e.target.value)}
            />
          </form>
        )}
      </div>
      {(ann.Turns || []).map((t) => (
        <TurnView
          key={t.ID}
          turn={t}
          annId={ann.ID}
          readOnly={readOnly}
          onReload={onReload}
        />
      ))}
      {!readOnly && (
        <div className="mt-2">
          <textarea
            className={field}
            rows={4}
            placeholder="Açıklama yaz veya skill çıktısını yapıştır"
            value={paste}
            onChange={(e) => setPaste(e.target.value)}
          />
          <button
            className={btn + " mt-2"}
            onClick={async () => {
              await api.addTurn(ann.ID, paste);
              setPaste("");
              onReload();
            }}
          >
            Devam ekle
          </button>
        </div>
      )}
    </div>
  );
}

function TurnView({ turn, annId, readOnly, onReload }) {
  const [editing, setEditing] = useState(false);
  const [val, setVal] = useState(
    turn.Kind === "form" ? formToPaste(turn.Payload) : turn.Payload?.text || "",
  );
  return (
    <div className="mb-3">
      {editing && !readOnly ? (
        <div>
          <textarea
            className={field}
            value={val}
            onChange={(e) => setVal(e.target.value)}
          />
          <button
            className="text-sm mt-1"
            onClick={async () => {
              await api.addTurn(annId, val, turn.ID);
              setEditing(false);
              onReload();
            }}
          >
            Kaydet
          </button>
        </div>
      ) : turn.Kind === "form" ? (
        <div className="space-y-2">
          {turn.Payload?.ceviri && (
            <section>
              <h4 className="text-xs uppercase tracking-wide text-stone-400">
                Çeviri
              </h4>
              <p>{turn.Payload.ceviri}</p>
            </section>
          )}
          {turn.Payload?.anlatim && (
            <section>
              <h4 className="text-xs uppercase tracking-wide text-stone-400">
                Anlatım
              </h4>
              <Rich text={turn.Payload.anlatim} />
            </section>
          )}
          {turn.Payload?.kelimeler && (
            <section>
              <h4 className="text-xs uppercase tracking-wide text-stone-400">
                Kelimeler
              </h4>
              <pre className="text-sm whitespace-pre-wrap">
                {turn.Payload.kelimeler}
              </pre>
            </section>
          )}
        </div>
      ) : (
        <Rich text={turn.Payload?.text || ""} />
      )}
      {!readOnly && (
        <div className="text-xs flex gap-3 mt-1 text-stone-500">
          <button onClick={() => setEditing(true)}>Değiştir</button>
          <button
            onClick={async () => {
              await api.delTurn(annId, turn.ID);
              onReload();
            }}
          >
            Sil
          </button>
        </div>
      )}
    </div>
  );
}

function formToPaste(p) {
  return `[ceviri]\n${p.ceviri || ""}\n[anlatim]\n${p.anlatim || ""}\n[kelimeler]\n${p.kelimeler || ""}`;
}

function AddExplain({ selected, noteId, onDone }) {
  const [paste, setPaste] = useState("");
  const [schema, setSchema] = useState("serbest");
  return (
    <div className="rounded-2xl border border-stone-200 bg-white p-4 space-y-2 shadow-sm">
      <p className="text-sm">Seçim: “{selected.selected}”</p>
      <label className="text-sm">
        Şablon
        <select
          className="ml-2 rounded-2xl border border-stone-200 px-2 py-1"
          value={schema}
          onChange={(e) => setSchema(e.target.value)}
        >
          <option value="serbest">Serbest açıklama (varsayılan)</option>
          <option value="dil-anlatim">Dil anlatımı</option>
        </select>
      </label>
      <textarea
        className={field}
        rows={5}
        placeholder={
          schema === "dil-anlatim"
            ? "[ceviri]\n...\n[anlatim]\n...\n[kelimeler]\n..."
            : "Açıklamanı yaz"
        }
        value={paste}
        onChange={(e) => setPaste(e.target.value)}
      />
      <div className="flex gap-2">
        <button
          className={btn}
          onClick={async () => {
            const a = await api.addAnn(noteId, selected);
            if (paste) await api.addTurn(a.ID, paste);
            onDone();
          }}
        >
          Kaydet
        </button>
        <button className={ghost} onClick={onDone}>
          Vazgeç
        </button>
      </div>
    </div>
  );
}

function TagPage({ hits, onOpen }) {
  return (
    <div className="space-y-8 leading-8">
      <h2 className="text-xl font-medium">Etiket: {hits.name}</h2>
      {(hits.hits || []).map((h) => (
        <article
          key={h.AnnotationID}
          className="border-b border-stone-200 pb-6"
        >
          <p className="italic">“{h.SelectedText}”</p>
          {(h.Turns || []).map((t) => (
            <div key={t.ID} className="thread-block">
              {t.Kind === "form" ? (
                <>
                  {t.Payload?.ceviri && <p>{t.Payload.ceviri}</p>}
                  {t.Payload?.anlatim && <p>{t.Payload.anlatim}</p>}
                  {t.Payload?.kelimeler && (
                    <pre className="text-sm">{t.Payload.kelimeler}</pre>
                  )}
                </>
              ) : (
                <Rich text={t.Payload?.text || ""} />
              )}
            </div>
          ))}
          <button
            className="text-accent text-sm"
            onClick={() => onOpen(h.NoteID)}
          >
            Makale: {h.NoteTitle}
          </button>
        </article>
      ))}
    </div>
  );
}
