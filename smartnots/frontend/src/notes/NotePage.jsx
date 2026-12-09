// ROL:     DRIVING ADAPTER
//          Not sayfası: ad, kaynak linki, gövde ve üç işlem (statü,
//          taşı, sil).
// KALIP:   -

import { useEffect, useState } from "react";

import { notes as notesApi } from "../api/notes.js";
import { ParentPicker } from "../topics/ParentPicker.jsx";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, btnSoft, field, ghost } from "../ui.js";
import { MAX_BODY } from "./limits.js";

// NotePage, bir notu gösterir ve düzenletir.
//
// Bu sayfa ilk sürümden kalan `NotePage`'in YERİNE sıfırdan yazıldı. Eskisi
// açıklama, etiket ve paylaşım kodunu taşıyordu ve var olmayan uçları
// çağırıyordu; düzeltmek yeniden yazmak olurdu zaten (04 design → karar 8).
//
// Açıklama, etiket ve paylaşım bölümleri BURADA YOK. Üçü de ayrı yetenek
// ve ayrı faz; o fazlar bu iskelete kendi bölümlerini ekleyecek.
//
// Notu kendisi çekiyor: Desk'in her not için ayrı durum tutması
// gerekmiyor ve sayfa açıldığında güncel hâli geliyor.
export function NotePage({ noteId, flat, statuses, onChanged }) {
  const [note, setNote] = useState(null);
  const [err, setErr] = useState("");
  const [draft, setDraft] = useState("");
  const [editing, setEditing] = useState(false);
  const [dialog, setDialog] = useState(null);

  useEffect(() => {
    let iptal = false;

    setNote(null);
    setErr("");
    setEditing(false);

    notesApi
      .get(noteId)
      .then((n) => {
        if (iptal) return;
        setNote(n);
        setDraft(n?.body || "");
      })
      .catch((ex) => {
        if (!iptal) setErr(ex.message);
      });

    // Not değişirken eski istek dönerse yeni notun üstüne yazmasın.
    return () => {
      iptal = true;
    };
  }, [noteId]);

  async function kaydetGovde() {
    setErr("");
    try {
      const n = await notesApi.updateBody(noteId, draft);
      setNote(n);
      setEditing(false);
      await onChanged();
    } catch (ex) {
      setErr(ex.message);
    }
  }

  async function statuDegistir(value) {
    setErr("");
    try {
      const n = await notesApi.setStatus(noteId, value);
      setNote(n);
      await onChanged();
    } catch (ex) {
      setErr(ex.message);
    }
  }

  if (err && !note) {
    return (
      <div className="mx-auto max-w-[42rem] px-5 py-8">
        <p className="text-red-700 text-sm leading-6">{err}</p>
      </div>
    );
  }
  if (!note) {
    return <p className="p-8 text-stone-400">Yükleniyor…</p>;
  }

  return (
    <div className="mx-auto max-w-[42rem] px-5 py-8 space-y-4">
      <div>
        <h1 className="text-xl font-medium tracking-tight">{note.title}</h1>
        {note.sourceUrl && (
          // rel="noopener": bu olmadan açılan sayfa window.opener
          // üzerinden bizi başka bir adrese yönlendirebilir.
          <a
            className="text-sm text-accent underline break-all"
            href={note.sourceUrl}
            target="_blank"
            rel="noopener noreferrer"
          >
            {note.sourceUrl}
          </a>
        )}
      </div>

      <div className="flex flex-wrap gap-2 items-center text-sm">
        <select
          className="rounded-2xl border border-stone-200 px-2 py-1"
          value={note.status}
          onChange={(e) => statuDegistir(e.target.value)}
          aria-label="Okuma statüsü"
        >
          {(statuses || []).map((s) => (
            <option key={s.value} value={s.value}>
              {s.label}
            </option>
          ))}
        </select>

        <button className={ghost} onClick={() => setDialog("rename")}>
          Yeniden adlandır
        </button>
        <button className={ghost} onClick={() => setDialog("move")}>
          Taşı
        </button>
        <button
          className={ghost + " text-red-700"}
          onClick={() => setDialog("delete")}
        >
          Sil
        </button>
      </div>

      {err && <p className="text-red-700 text-sm leading-6">{err}</p>}

      {editing ? (
        <div className="space-y-2">
          <textarea
            className={field + " min-h-[320px] leading-8"}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            aria-label="Gövde"
          />
          {/* Sayaç kaydetmeden ÖNCE görünüyor: sınıra çarpınca
              kullanıcı neyin olduğunu sonradan değil o anda anlıyor. */}
          <p
            className={
              "text-xs " +
              (draft.length > MAX_BODY ? "text-red-700" : "text-stone-400")
            }
          >
            {draft.length.toLocaleString("tr")} / {MAX_BODY.toLocaleString("tr")}{" "}
            karakter
          </p>
          <div className="flex gap-2">
            <button className={btn} onClick={kaydetGovde}>
              Kaydet
            </button>
            <button
              className={ghost}
              onClick={() => {
                setDraft(note.body || "");
                setEditing(false);
              }}
            >
              Vazgeç
            </button>
          </div>
        </div>
      ) : (
        <div className="space-y-2">
          {note.body ? (
            // Gövde DÜZ METİN: işaretleme yorumlanmıyor. React metni
            // kaçırarak yazıyor ve ham HTML basan API-ler yasak
            // (ADR-0021).
            <p className="whitespace-pre-wrap leading-8">{note.body}</p>
          ) : (
            <p className="text-stone-400">
              Gövde boş. Makaleyi kopyalayıp buraya yapıştır.
            </p>
          )}
          <button className={btnSoft} onClick={() => setEditing(true)}>
            Metni düzenle
          </button>
        </div>
      )}

      {dialog === "rename" && (
        <RenameNoteDialog
          note={note}
          onClose={() => setDialog(null)}
          onDone={async (n) => {
            setNote(n);
            setDialog(null);
            await onChanged();
          }}
        />
      )}

      {dialog === "move" && (
        <MoveNoteDialog
          flat={flat}
          note={note}
          onClose={() => setDialog(null)}
          onDone={async (n) => {
            setNote(n);
            setDialog(null);
            await onChanged();
          }}
        />
      )}

      {dialog === "delete" && (
        <DeleteNoteDialog
          note={note}
          onClose={() => setDialog(null)}
          onDone={async () => {
            setDialog(null);
            await onChanged(true);
          }}
        />
      )}
    </div>
  );
}

// RenameNoteDialog, notun adını değiştirir.
function RenameNoteDialog({ note, onClose, onDone }) {
  const [value, setValue] = useState(note.title || "");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");

    if (!value.trim()) {
      setErr("Not adı yaz");
      return;
    }

    setBusy(true);
    try {
      await onDone(await notesApi.rename(note.id, value.trim()));
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Notu Yeniden Adlandır" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <input
          className={field}
          value={value}
          onChange={(e) => setValue(e.target.value)}
          aria-label="Not adı"
          maxLength={200}
          autoFocus
        />
        {err && <p className="text-red-700 text-sm">{err}</p>}
        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn} disabled={busy}>
            Kaydet
          </button>
        </div>
      </form>
    </Sheet>
  );
}

// MoveNoteDialog, notu başka bir konu başlığının altına taşır.
//
// Hedef AĞAÇTAN seçiliyor: yolu ayraçla yazan düz liste, atalarını her
// satırda tekrar ederdi (03-topic-tree, karar 12).
function MoveNoteDialog({ flat, note, onClose, onDone }) {
  const [topicId, setTopicId] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");

    if (!topicId) {
      setErr("Bir konu başlığı seç");
      return;
    }

    setBusy(true);
    try {
      await onDone(await notesApi.move(note.id, topicId));
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title={note.title + " — Taşı"} onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <p className="text-xs text-stone-500">
          Yeni konu başlığı. Notun okuma statüsü değişmez.
        </p>
        {/* allowRoot YOK: not köke bağlanamaz. */}
        <ParentPicker flat={flat} value={topicId} onChange={setTopicId} />
        {err && <p className="text-red-700 text-sm">{err}</p>}
        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn} disabled={busy}>
            Taşı
          </button>
        </div>
      </form>
    </Sheet>
  );
}

// DeleteNoteDialog, notu siler.
//
// Onay uygulama içi pencerede ve red aynı pencerede kalıyor — konu
// başlığı silmedeki kalıbın aynısı (03-topic-tree, karar 14).
function DeleteNoteDialog({ note, onClose, onDone }) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function sil() {
    setErr("");
    setBusy(true);
    try {
      await notesApi.remove(note.id);
      await onDone();
    } catch (ex) {
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Sheet title="Notu Sil" onClose={onClose}>
      <div className="space-y-4">
        {err ? (
          <div className="rounded-2xl border border-red-200 bg-red-50 p-4 space-y-1">
            <p className="text-sm font-medium text-red-800">
              “{note.title}” silinemez
            </p>
            <p className="text-sm text-red-700 leading-6">{err}</p>
          </div>
        ) : (
          <div className="space-y-1">
            <p className="text-sm text-stone-700 leading-6">
              <span className="font-medium">“{note.title}”</span> silinecek.
            </p>
            <p className="text-sm text-stone-500 leading-6">
              Bu işlem geri alınamaz: çöp kutusu yok.
            </p>
          </div>
        )}

        <div className="flex justify-end gap-2">
          {err ? (
            <button className={btnSoft} onClick={onClose}>
              Kapat
            </button>
          ) : (
            <>
              <button className={ghost} onClick={onClose}>
                Vazgeç
              </button>
              <button className={btn} onClick={sil} disabled={busy}>
                Sil
              </button>
            </>
          )}
        </div>
      </div>
    </Sheet>
  );
}
