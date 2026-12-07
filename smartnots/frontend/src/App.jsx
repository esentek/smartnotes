import { useEffect, useMemo, useState } from "react";
import { api, getToken, setToken } from "./api.js";

const STATUSES = [
  { id: "tekrar-okunacaklar", label: "Tekrar Okunacaklar" },
  { id: "okunacaklar", label: "Okunacaklar" },
  { id: "okunanlar", label: "Okunanlar" },
  { id: "okunmayacaklar", label: "Okunmayacaklar" },
];

const field =
  "w-full rounded-2xl border border-stone-200 bg-white px-3 py-2.5 text-sm outline-none focus:border-accent";
const btn =
  "rounded-2xl bg-ink text-white px-4 py-2.5 text-sm hover:opacity-90 disabled:opacity-40";
const ghost =
  "rounded-2xl px-3 py-2 text-sm text-stone-600 hover:bg-mist";

export default function App() {
  const [user, setUser] = useState(null);
  const [booting, setBooting] = useState(true);

  useEffect(() => {
    if (!getToken()) {
      setBooting(false);
      return;
    }
    api
      .me()
      .then(setUser)
      .catch(() => setToken(""))
      .finally(() => setBooting(false));
  }, []);

  if (booting) return <p className="p-8 text-stone-500">Yükleniyor…</p>;
  if (!user) return <Auth onLogin={setUser} />;
  return <Desk user={user} onLogout={() => { setToken(""); setUser(null); }} />;
}

function Auth({ onLogin }) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [mode, setMode] = useState("giris");
  const [err, setErr] = useState("");

  async function submit(e) {
    e.preventDefault();
    setErr("");
    const fd = new FormData(e.target);
    const mail = String(fd.get("email") || email);
    const pass = String(fd.get("password") || password);
    try {
      if (mode === "kayit") await api.register(mail, pass);
      const data = await api.login(mail, pass);
      setToken(data.token);
      onLogin({ id: data.id, email: data.email });
    } catch (ex) {
      setErr(ex.message);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center p-6">
      <form onSubmit={submit} className="w-full max-w-sm rounded-2xl border border-stone-200 bg-white/90 p-8 shadow-sm space-y-4">
        <div>
          <h1 className="text-2xl font-medium tracking-tight">SmartNots</h1>
          <p className="text-sm text-stone-500 mt-1">Kişisel açıklamalı okuma defteri</p>
        </div>
        <input name="email" className={field} placeholder="E-posta" value={email} onChange={(e) => setEmail(e.target.value)} />
        <input name="password" className={field} type="password" placeholder="Parola (en az 6)" value={password} onChange={(e) => setPassword(e.target.value)} />
        {err && <p className="text-red-700 text-sm">{err}</p>}
        <button type="submit" className={btn + " w-full"}>{mode === "giris" ? "Giriş" : "Kayıt ol"}</button>
        <button type="button" className="w-full text-sm text-accent" onClick={() => setMode(mode === "giris" ? "kayit" : "giris")}>
          {mode === "giris" ? "Hesabım yok, kayıt ol" : "Hesabım var, giriş yap"}
        </button>
      </form>
    </div>
  );
}

function Desk({ user, onLogout }) {
  const [tree, setTree] = useState([]);
  const [shared, setShared] = useState({ notes: [], shares: [] });
  const [selHeading, setSelHeading] = useState(null);
  const [noteId, setNoteId] = useState(null);
  const [sheet, setSheet] = useState(null);
  const [tagHits, setTagHits] = useState(null);
  const [tags, setTags] = useState([]);
  const [drawer, setDrawer] = useState(null);

  async function reload() {
    const [t, s] = await Promise.all([api.tree(), api.shared()]);
    setTree(t || []);
    setShared(s || { notes: [], shares: [] });
  }

  useEffect(() => {
    reload().catch(console.error);
  }, []);

  useEffect(() => {
    if (!selHeading) {
      setTags([]);
      return;
    }
    api.headingTags(selHeading).then(setTags).catch(() => setTags([]));
  }, [selHeading]);

  function pickHeading(id) {
    setSelHeading(id);
    setTagHits(null);
    setDrawer(null);
  }
  function pickNote(id) {
    setNoteId(id);
    setTagHits(null);
    setDrawer(null);
  }

  const sideProps = {
    tree,
    shared,
    selHeading,
    noteId,
    onHeading: pickHeading,
    onNote: pickNote,
    onReload: reload,
    onOpenCreate: setSheet,
  };
  async function pickTag(name) {
    const hits = await api.tagResults(selHeading, name);
    setTagHits({ name, hits: hits || [] });
    setDrawer(null);
  }

  return (
    <div className="h-screen flex flex-col bg-paper">
      <header className="flex items-center gap-2 px-3 py-2.5 border-b border-stone-200/80 bg-white/70 backdrop-blur">
        <button className={ghost + " lg:hidden"} onClick={() => setDrawer("tree")}>Ağaç</button>
        <strong className="tracking-tight">SmartNots</strong>
        <div className="ml-auto flex gap-2 items-center text-sm text-stone-600">
          <button className={ghost + " lg:hidden"} onClick={() => setDrawer("tags")}>Etiket</button>
          <span className="hidden sm:inline">{user.email}</span>
          <button className={ghost} onClick={async () => { await api.logout(); onLogout(); }}>Çıkış</button>
        </div>
      </header>

      <div className="flex flex-1 min-h-0">
        <aside className="hidden lg:flex w-60 shrink-0 flex-col border-r border-stone-200/80 bg-white/60 p-3 overflow-auto">
          <Sidebar {...sideProps} />
        </aside>
        <main className="flex-1 min-w-0 overflow-auto">
          {tagHits ? (
            <div className="mx-auto max-w-[42rem] px-5 py-8">
              <TagPage hits={tagHits} onOpen={(id) => { setNoteId(id); setTagHits(null); }} />
            </div>
          ) : noteId ? (
            <NotePage noteId={noteId} tree={tree} onReload={reload} />
          ) : (
            <div className="mx-auto max-w-[42rem] px-5 py-16 text-stone-500 leading-8">
              Soldan bir not seç veya Dizin / Not ekle.
            </div>
          )}
        </main>
        <aside className="hidden lg:block w-[220px] shrink-0 border-l border-stone-200/80 bg-white/60 p-3 overflow-auto">
          <TagColumn selHeading={selHeading} tags={tags} onPick={pickTag} />
        </aside>
      </div>

      {drawer && (
        <div className="lg:hidden fixed inset-0 z-40">
          <button className="absolute inset-0 bg-ink/20" onClick={() => setDrawer(null)} aria-label="Kapat" />
          <div className={"absolute top-0 bottom-0 w-[min(20rem,86vw)] bg-white p-4 overflow-auto shadow-xl " + (drawer === "tree" ? "left-0 rounded-r-2xl" : "right-0 rounded-l-2xl")}>
            {drawer === "tree" ? <Sidebar {...sideProps} /> : <TagColumn selHeading={selHeading} tags={tags} onPick={pickTag} />}
          </div>
        </div>
      )}

      {sheet === "dizin" && (
        <AddDirSheet tree={tree} onClose={() => setSheet(null)} onDone={async () => { await reload(); setSheet(null); }} />
      )}
      {sheet === "not" && (
        <AddNoteSheet
          tree={tree}
          onClose={() => setSheet(null)}
          onNeedDir={() => setSheet("dizin")}
          onCreated={async (id) => { await reload(); setNoteId(id); setSheet(null); setDrawer(null); }}
        />
      )}
    </div>
  );
}

function Sidebar({ tree, shared, selHeading, noteId, onHeading, onNote, onReload, onOpenCreate }) {
  const [menu, setMenu] = useState(false);
  return (
    <>
      <div className="relative mb-3">
        <button className={btn + " w-full"} onClick={() => setMenu(!menu)}>
          Dizin / Not ekle
        </button>
        {menu && (
          <div className="absolute z-20 mt-1 w-full rounded-2xl border border-stone-200 bg-white shadow-sm py-1">
            <button className="w-full text-left px-4 py-2.5 text-sm hover:bg-mist" onClick={() => { setMenu(false); onOpenCreate("dizin"); }}>
              Dizin Ekle
            </button>
            <button className="w-full text-left px-4 py-2.5 text-sm hover:bg-mist" onClick={() => { setMenu(false); onOpenCreate("not"); }}>
              Not Ekle
            </button>
          </div>
        )}
      </div>
      <Tree nodes={tree} selHeading={selHeading} noteId={noteId} onHeading={onHeading} onNote={onNote} onReload={onReload} />
      <div className="mt-4 pt-3 border-t border-stone-200">
        <h3 className="text-xs uppercase tracking-wide text-stone-400 mb-1">Bana paylaşılanlar</h3>
        {(shared.notes || []).length === 0 && <p className="text-xs text-stone-400">Boş</p>}
        {(shared.notes || []).map((n) => (
          <button key={n.ID} className={"block w-full text-left text-sm rounded-xl px-2 py-1.5 " + (noteId === n.ID ? "bg-mist font-medium" : "hover:bg-mist/70")} onClick={() => onNote(n.ID)}>
            {n.Title}
          </button>
        ))}
      </div>
    </>
  );
}

function TagColumn({ selHeading, tags, onPick }) {
  return (
    <div>
      <h3 className="text-xs uppercase tracking-wide text-stone-400 mb-2">Etiketler</h3>
      {!selHeading && <p className="text-xs text-stone-400">Bir başlık seç</p>}
      {(tags || []).map((name) => (
        <button key={name} className="block w-full text-left text-sm rounded-xl px-2 py-1.5 hover:bg-mist text-accent" onClick={() => onPick(name)}>
          {name}
        </button>
      ))}
    </div>
  );
}

function Tree({ nodes, selHeading, noteId, onHeading, onNote, onReload }) {
  return (
    <ul className="text-sm space-y-0.5">
      {(nodes || []).map((n) => (
        <TreeNode key={n.Heading.ID} node={n} selHeading={selHeading} noteId={noteId} onHeading={onHeading} onNote={onNote} onReload={onReload} />
      ))}
    </ul>
  );
}

function TreeNode({ node, selHeading, noteId, onHeading, onNote, onReload }) {
  const [open, setOpen] = useState(true);
  const h = node.Heading;
  return (
    <li>
      <div className={"flex items-center gap-1 rounded-xl " + (selHeading === h.ID ? "bg-mist" : "hover:bg-mist/70")}>
        <button className="px-1 text-stone-400" onClick={() => setOpen(!open)}>{open ? "▾" : "▸"}</button>
        <button className="flex-1 text-left py-1 pr-1" onClick={() => onHeading(h.ID)}>{h.Name}</button>
        <button className="text-xs px-2 text-stone-400" title="Alt başlık" onClick={async () => {
          const name = prompt("Alt başlık adı");
          if (!name) return;
          await api.createHeading(name, h.ID);
          onReload();
        }}>+</button>
      </div>
      {open && (
        <div className="pl-3">
          {STATUSES.map((st) => (
            <div key={st.id} className="mt-1">
              <div className="text-[11px] uppercase tracking-wide text-stone-400">{st.label}</div>
              {(node.NotesByStatus?.[st.id] || []).map((note) => (
                <button key={note.ID} className={"block w-full text-left rounded-xl px-2 py-1 " + (noteId === note.ID ? "bg-mist font-medium" : "hover:bg-mist/70")} onClick={() => onNote(note.ID)}>
                  {note.Title}
                </button>
              ))}
            </div>
          ))}
          <Tree nodes={node.Children} selHeading={selHeading} noteId={noteId} onHeading={onHeading} onNote={onNote} onReload={onReload} />
        </div>
      )}
    </li>
  );
}

function Sheet({ title, children, onClose }) {
  return (
    <div className="fixed inset-0 z-50 flex items-end lg:items-center justify-center p-0 lg:p-6">
      <button className="absolute inset-0 bg-ink/25" onClick={onClose} aria-label="Kapat" />
      <div className="relative w-full max-w-md rounded-t-3xl lg:rounded-2xl border border-stone-200 bg-white shadow-lg p-6 space-y-3 mb-0">
        <h2 className="text-lg font-medium tracking-tight">{title}</h2>
        {children}
      </div>
    </div>
  );
}

function ParentPicker({ tree, value, onChange, allowRoot }) {
  const options = flatten(tree);
  return (
    <div className="max-h-48 overflow-auto rounded-2xl border border-stone-200 divide-y divide-stone-100">
      {allowRoot && (
        <label className="flex items-center gap-2 px-3 py-2.5 text-sm cursor-pointer hover:bg-mist">
          <input type="radio" name="parent" checked={value === ""} onChange={() => onChange("")} />
          En üst (kök dizin)
        </label>
      )}
      {options.map((o) => (
        <label key={o.id} className="flex items-center gap-2 px-3 py-2.5 text-sm cursor-pointer hover:bg-mist">
          <input type="radio" name="parent" checked={value === o.id} onChange={() => onChange(o.id)} />
          {o.path}
        </label>
      ))}
      {options.length === 0 && !allowRoot && (
        <p className="px-3 py-3 text-sm text-stone-500">Henüz dizin yok.</p>
      )}
    </div>
  );
}

function AddDirSheet({ tree, onClose, onDone }) {
  const [name, setName] = useState("");
  const [parentId, setParentId] = useState("");
  const [err, setErr] = useState("");

  async function submit(e) {
    e.preventDefault();
    setErr("");
    if (!name.trim()) {
      setErr("Dizin adı yaz");
      return;
    }
    try {
      await api.createHeading(name.trim(), parentId);
      onDone();
    } catch (ex) {
      setErr(ex.message);
    }
  }

  return (
    <Sheet title="Dizin Ekle" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <input className={field} placeholder="Dizin adı" value={name} onChange={(e) => setName(e.target.value)} autoFocus />
        <p className="text-xs text-stone-500">Üst dizin</p>
        <ParentPicker tree={tree} value={parentId} onChange={setParentId} allowRoot />
        {err && <p className="text-red-700 text-sm">{err}</p>}
        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>Vazgeç</button>
          <button className={btn}>Kaydet</button>
        </div>
      </form>
    </Sheet>
  );
}

function AddNoteSheet({ tree, onClose, onCreated, onNeedDir }) {
  const [headingId, setHeadingId] = useState("");
  const [url, setUrl] = useState("");
  const [title, setTitle] = useState("");
  const [err, setErr] = useState("");
  const hasDirs = flatten(tree).length > 0;

  async function submit(e) {
    e.preventDefault();
    setErr("");
    if (!headingId) {
      setErr("Bir dizin seç");
      return;
    }
    try {
      let t = title;
      if (!t && url) {
        const f = await api.fetchTitle(url);
        t = f.title || "";
      }
      const n = await api.createNote({ headingId, title: t, sourceURL: url, body: "" });
      onCreated(n.ID);
    } catch (ex) {
      setErr(ex.message);
    }
  }

  return (
    <Sheet title="Not Ekle" onClose={onClose}>
      {!hasDirs ? (
        <div className="space-y-3">
          <p className="text-sm text-stone-600">Önce bir dizin ekle. Not, bir dizine bağlı durur.</p>
          <button className={btn} onClick={onNeedDir}>Dizin Ekle</button>
        </div>
      ) : (
        <form onSubmit={submit} className="space-y-3">
          <p className="text-xs text-stone-500">Üst / alt dizin</p>
          <ParentPicker tree={tree} value={headingId} onChange={setHeadingId} allowRoot={false} />
          <input className={field} placeholder="Başlık (boşsa linkten alınır)" value={title} onChange={(e) => setTitle(e.target.value)} />
          <input className={field} placeholder="Kaynak linki (isteğe bağlı)" value={url} onChange={(e) => setUrl(e.target.value)} />
          {err && <p className="text-red-700 text-sm">{err}</p>}
          <div className="flex justify-end gap-2 pt-1">
            <button type="button" className={ghost} onClick={onClose}>Vazgeç</button>
            <button className={btn}>Kaydet</button>
          </div>
        </form>
      )}
    </Sheet>
  );
}

function flatten(nodes, prefix = "") {
  let out = [];
  for (const n of nodes || []) {
    const path = prefix ? prefix + " / " + n.Heading.Name : n.Heading.Name;
    out.push({ id: n.Heading.ID, path });
    out = out.concat(flatten(n.Children, path));
  }
  return out;
}

function NotePage({ noteId, tree, onReload }) {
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
      try { setShares(await api.shares(noteId)); } catch { setShares([]); }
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
        <input disabled={ro} className="text-2xl font-medium tracking-tight bg-transparent flex-1 outline-none" value={n.Title} onChange={(e) => setPack({ ...pack, note: { ...n, Title: e.target.value } })} onBlur={() => !ro && saveMeta({ title: pack.note.Title })} />
        {!ro && (
          <select value={n.Status} onChange={(e) => saveMeta({ status: e.target.value })} className="rounded-2xl border border-stone-200 bg-white px-3 py-1.5 text-sm">
            {STATUSES.map((s) => <option key={s.id} value={s.id}>{s.label}</option>)}
          </select>
        )}
        {ro && <span className="text-sm text-stone-500">Salt okunur</span>}
      </div>
      {n.SourceURL && (
        <a className="text-accent text-sm" href={n.SourceURL} target="_blank" rel="noreferrer">
          {n.SourceURL} — Sayfayı aç
        </a>
      )}
      {!ro && (
        <div className="flex flex-wrap gap-2 text-sm">
          <button className={ghost} onClick={() => setEditBody(!editBody)}>{editBody ? "Okuma görünümü" : "Metni düzenle"}</button>
          <select className="rounded-2xl border border-stone-200 px-2 py-1" onChange={(e) => { if (e.target.value) saveMeta({ headingId: e.target.value }); }} defaultValue="">
            <option value="">Başka başlığa taşı</option>
            {flatten(tree).map((o) => <option key={o.id} value={o.id}>{o.path}</option>)}
          </select>
          <button className="text-red-700 text-sm px-2" onClick={async () => { if (confirm("Not silinsin mi?")) { await api.deleteNote(noteId); onReload(); } }}>Sil</button>
        </div>
      )}
      {editBody && !ro ? (
        <div>
          <textarea className={field + " min-h-[240px] leading-8"} value={draft} onChange={(e) => setDraft(e.target.value)} />
          <button className={btn + " mt-3"} onClick={async () => {
            try {
              await api.patchNote(noteId, { body: draft });
              setEditBody(false);
              await load();
            } catch (ex) {
              if (ex.status === 409) {
                if (confirm("Boyalı metin silinecek, açıklamalar da gider. Onaylıyor musun?")) {
                  await api.patchNote(noteId, { body: draft, confirmSpanDelete: true });
                  setEditBody(false);
                  await load();
                }
              } else alert(ex.message);
            }
          }}>Kaydet</button>
        </div>
      ) : (
        <AnnotatedBody body={n.Body} anns={anns} openAnn={openAnn} setOpenAnn={setOpenAnn} readOnly={ro} onSelect={setSel} onReload={load} />
      )}
      {sel && !ro && (
        <AddExplain selected={sel} noteId={noteId} onDone={() => { setSel(null); load(); }} />
      )}
      {!ro && (
        <div className="pt-4 border-t border-stone-200 text-sm space-y-2">
          <h3 className="font-medium">Paylaş</h3>
          <div className="flex gap-2">
            <input className={field} placeholder="alıcı e-posta" value={shareEmail} onChange={(e) => setShareEmail(e.target.value)} />
            <button className={btn + " shrink-0"} onClick={async () => { await api.share(noteId, shareEmail); setShareEmail(""); await load(); }}>Gönder</button>
          </div>
          {(shares || []).map((s) => (
            <div key={s.ID} className="flex justify-between rounded-2xl px-2 py-1">
              <span>{s.RecipientEmail}</span>
              <button className="text-red-700" onClick={async () => { await api.unshare(s.ID); load(); }}>Kes</button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function AnnotatedBody({ body, anns, openAnn, setOpenAnn, readOnly, onSelect, onReload }) {
  const sorted = useMemo(() => [...(anns || [])].sort((a, b) => a.Start - b.Start), [anns]);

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
    if (a.Start > cursor) parts.push({ t: "text", v: body.slice(cursor, a.Start) });
    parts.push({ t: "ann", a, v: body.slice(a.Start, a.Start + a.Length) });
    cursor = a.Start + a.Length;
  }
  if (cursor < body.length) parts.push({ t: "text", v: body.slice(cursor) });

  return (
    <div id="note-body" className="leading-8 whitespace-pre-wrap text-[1.05rem]" onMouseUp={onMouseUp}>
      {body === "" && <p className="text-stone-400">Gövde boş. Metni düzenle ile yapıştır.</p>}
      {parts.map((p, i) =>
        p.t === "text" ? (
          <span key={i}>{p.v}</span>
        ) : (
          <span key={p.a.ID}>
            <mark className="ann" onClick={() => setOpenAnn(openAnn === p.a.ID ? null : p.a.ID)}>{p.v}</mark>
            {openAnn === p.a.ID && <Thread ann={p.a} readOnly={readOnly} onReload={onReload} />}
          </span>
        )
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
          <form className="inline ml-2" onSubmit={async (e) => { e.preventDefault(); await api.addTag(ann.ID, tag); setTag(""); onReload(); }}>
            <input className="rounded-xl border border-stone-200 px-2 py-0.5" placeholder="etiket ekle" value={tag} onChange={(e) => setTag(e.target.value)} />
          </form>
        )}
      </div>
      {(ann.Turns || []).map((t) => (
        <TurnView key={t.ID} turn={t} annId={ann.ID} readOnly={readOnly} onReload={onReload} />
      ))}
      {!readOnly && (
        <div className="mt-2">
          <textarea className={field} rows={4} placeholder="Açıklama yaz veya skill çıktısını yapıştır" value={paste} onChange={(e) => setPaste(e.target.value)} />
          <button className={btn + " mt-2"} onClick={async () => { await api.addTurn(ann.ID, paste); setPaste(""); onReload(); }}>Devam ekle</button>
        </div>
      )}
    </div>
  );
}

function TurnView({ turn, annId, readOnly, onReload }) {
  const [editing, setEditing] = useState(false);
  const [val, setVal] = useState(turn.Kind === "form" ? formToPaste(turn.Payload) : (turn.Payload?.text || ""));
  return (
    <div className="mb-3">
      {editing && !readOnly ? (
        <div>
          <textarea className={field} value={val} onChange={(e) => setVal(e.target.value)} />
          <button className="text-sm mt-1" onClick={async () => { await api.addTurn(annId, val, turn.ID); setEditing(false); onReload(); }}>Kaydet</button>
        </div>
      ) : turn.Kind === "form" ? (
        <div className="space-y-2">
          {turn.Payload?.ceviri && <section><h4 className="text-xs uppercase tracking-wide text-stone-400">Çeviri</h4><p>{turn.Payload.ceviri}</p></section>}
          {turn.Payload?.anlatim && <section><h4 className="text-xs uppercase tracking-wide text-stone-400">Anlatım</h4><Rich text={turn.Payload.anlatim} /></section>}
          {turn.Payload?.kelimeler && <section><h4 className="text-xs uppercase tracking-wide text-stone-400">Kelimeler</h4><pre className="text-sm whitespace-pre-wrap">{turn.Payload.kelimeler}</pre></section>}
        </div>
      ) : (
        <Rich text={turn.Payload?.text || ""} />
      )}
      {!readOnly && (
        <div className="text-xs flex gap-3 mt-1 text-stone-500">
          <button onClick={() => setEditing(true)}>Değiştir</button>
          <button onClick={async () => { await api.delTurn(annId, turn.ID); onReload(); }}>Sil</button>
        </div>
      )}
    </div>
  );
}

function formToPaste(p) {
  return `[ceviri]\n${p.ceviri || ""}\n[anlatim]\n${p.anlatim || ""}\n[kelimeler]\n${p.kelimeler || ""}`;
}

function Rich({ text }) {
  const video = youtube(text) || vimeo(text);
  const html = text
    .replace(/\*\*(.+?)\*\*/g, "<strong>$1</strong>")
    .replace(/^- (.+)$/gm, "• $1")
    .replace(/\[(.+?)\]\((https?:\/\/.+?)\)/g, '<a class="text-accent" href="$2" target="_blank">$1</a>');
  return (
    <div>
      <div dangerouslySetInnerHTML={{ __html: html.replace(/\n/g, "<br/>") }} />
      {video && <iframe className="mt-2 w-full aspect-video rounded-2xl" src={video} title="video" allowFullScreen />}
    </div>
  );
}

function youtube(text) {
  const m = text.match(/(?:youtube\.com\/watch\?v=|youtu\.be\/)([A-Za-z0-9_-]+)/);
  return m ? "https://www.youtube.com/embed/" + m[1] : null;
}
function vimeo(text) {
  const m = text.match(/vimeo\.com\/(\d+)/);
  return m ? "https://player.vimeo.com/video/" + m[1] : null;
}

function AddExplain({ selected, noteId, onDone }) {
  const [paste, setPaste] = useState("");
  const [schema, setSchema] = useState("serbest");
  return (
    <div className="rounded-2xl border border-stone-200 bg-white p-4 space-y-2 shadow-sm">
      <p className="text-sm">Seçim: “{selected.selected}”</p>
      <label className="text-sm">
        Şablon
        <select className="ml-2 rounded-2xl border border-stone-200 px-2 py-1" value={schema} onChange={(e) => setSchema(e.target.value)}>
          <option value="serbest">Serbest açıklama (varsayılan)</option>
          <option value="dil-anlatim">Dil anlatımı</option>
        </select>
      </label>
      <textarea className={field} rows={5} placeholder={schema === "dil-anlatim" ? "[ceviri]\n...\n[anlatim]\n...\n[kelimeler]\n..." : "Açıklamanı yaz"} value={paste} onChange={(e) => setPaste(e.target.value)} />
      <div className="flex gap-2">
        <button className={btn} onClick={async () => {
          const a = await api.addAnn(noteId, selected);
          if (paste) await api.addTurn(a.ID, paste);
          onDone();
        }}>Kaydet</button>
        <button className={ghost} onClick={onDone}>Vazgeç</button>
      </div>
    </div>
  );
}

function TagPage({ hits, onOpen }) {
  return (
    <div className="space-y-8 leading-8">
      <h2 className="text-xl font-medium">Etiket: {hits.name}</h2>
      {(hits.hits || []).map((h) => (
        <article key={h.AnnotationID} className="border-b border-stone-200 pb-6">
          <p className="italic">“{h.SelectedText}”</p>
          {(h.Turns || []).map((t) => (
            <div key={t.ID} className="thread-block">
              {t.Kind === "form" ? (
                <>
                  {t.Payload?.ceviri && <p>{t.Payload.ceviri}</p>}
                  {t.Payload?.anlatim && <p>{t.Payload.anlatim}</p>}
                  {t.Payload?.kelimeler && <pre className="text-sm">{t.Payload.kelimeler}</pre>}
                </>
              ) : (
                <Rich text={t.Payload?.text || ""} />
              )}
            </div>
          ))}
          <button className="text-accent text-sm" onClick={() => onOpen(h.NoteID)}>Makale: {h.NoteTitle}</button>
        </article>
      ))}
    </div>
  );
}
