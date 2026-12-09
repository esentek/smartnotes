// Ana sayfa: konu ağacı, not listesi ve not ekranı. Kimlik kısmı
// buradan KALKTI — o iş auth/ ve pages/ altında (ADR-0029).

import { useEffect, useState } from "react";

import { notes as notesApi } from "./api/notes.js";
import { topics as topicsApi } from "./api/topics.js";
import { useAuth } from "./auth/useAuth.js";
import { countIndex } from "./notes/counts.js";
import { NoteList } from "./notes/NoteList.jsx";
import { NotePage } from "./notes/NotePage.jsx";
import { AddNoteDialog } from "./notes/AddNoteDialog.jsx";
import { AddTopicDialog } from "./topics/AddTopicDialog.jsx";
import { TopicsPanel } from "./topics/TopicsPanel.jsx";
import { RailToggle } from "./ui/RailToggle.jsx";
import { ResizeHandle } from "./ui/ResizeHandle.jsx";
import {
  AGAC,
  readCollapsed,
  readWidth,
  writeCollapsed,
  writeWidth,
} from "./ui/sidebarWidth.js";
import { btn, ghost, kolon } from "./ui.js";

// ETİKET VE PAYLAŞIM BÖLÜMLERİ BURADA YOK. İlk sürümden kalan etiket
// sütunu, etiket sonuç sayfası, açıklama bileşenleri ve "Bana
// paylaşılanlar" listesi kaldırıldı: hepsi var olmayan uçları çağırıyordu.
// Üçü de ayrı yetenek (tag-index, inline-annotations, note-sharing) ve
// kendi fazlarında sıfırdan yazılacak.

// Desk, girişli kullanıcının ana sayfası.
//
// Kullanıcıyı ve çıkış işlevini PROP OLARAK ALMIYOR, useAuth ile okuyor:
// oturum durumunun tek kaynağı AuthProvider.
export default function Desk() {
  const { user, logout } = useAuth();

  // flat, sunucudan gelen DÜZ konu başlığı listesi. Ağaç istemcide
  // kuruluyor (topics/tree.js).
  const [flat, setFlat] = useState([]);
  const [statuses, setStatuses] = useState([]);

  // counts, "başlık + statü -> sayı" haritası. Ağaçtaki statü
  // satırlarının yanındaki sayı buradan geliyor.
  const [counts, setCounts] = useState(() => countIndex([]));

  const [selTopic, setSelTopic] = useState(null);

  // secim, orta kolonda hangi listenin açık olduğu. null ise liste yok.
  const [secim, setSecim] = useState(null);
  const [liste, setListe] = useState([]);

  const [noteId, setNoteId] = useState(null);
  const [sheet, setSheet] = useState(null);
  const [drawer, setDrawer] = useState(null);

  // Kenar çubuğu genişliği: kullanıcı sürükleyerek değiştiriyor ve
  // seçimi tarayıcıda saklanıyor (03-topic-tree design → karar 18).
  const [sidebarW, setSidebarW] = useState(() => readWidth(AGAC));

  // Ağacın katlanmışlığı: genişlikle aynı cinsten bir tercih, aynı yerde
  // saklanıyor.
  const [agacKapali, setAgacKapali] = useState(() => readCollapsed(AGAC));

  function agaciKatla() {
    const yeni = !agacKapali;
    setAgacKapali(yeni);
    writeCollapsed(AGAC, yeni);
  }

  // yenile, ağacı ve sayıları yeniden çeker.
  //
  // Üç uç AYRI ama birlikte isteniyor: üçü de ağacı çizmek için gerekli
  // ve sıralı istek atmak açılışı üç ağ turu uzatırdı.
  async function yenile() {
    const [t, s, c] = await Promise.all([
      topicsApi.list(),
      topicsApi.statuses(),
      notesApi.counts(),
    ]);
    setFlat(t?.topics || []);
    setStatuses(s?.statuses || []);
    setCounts(countIndex(c?.counts));
  }

  useEffect(() => {
    yenile().catch(console.error);
  }, []);

  // Açık liste, seçim değişince ya da bir not değişince yeniden çekiliyor.
  async function listeyiCek(se) {
    if (!se) {
      setListe([]);
      return;
    }
    try {
      const r = await notesApi.list(se.topicId, se.status);
      setListe(r?.notes || []);
    } catch {
      setListe([]);
    }
  }

  function statuSec(topicId, status, label) {
    const se = { topicId, status, label };
    setSecim(se);
    setNoteId(null);
    setDrawer(null);
    listeyiCek(se).catch(console.error);
  }

  function notSec(id) {
    setNoteId(id);
    setDrawer(null);
  }

  // notDegisti, bir not eklendikten, değiştikten ya da silindikten sonra
  // ağacı, sayıları ve açık listeyi tazeler.
  //
  // `silindi` ise açık not kapatılıyor: silinen notu göstermeye devam
  // etmek kullanıcıya var olmayan bir şeyi gösterirdi.
  async function notDegisti(silindi) {
    if (silindi) setNoteId(null);
    await yenile();
    await listeyiCek(secim);
  }

  const sideProps = {
    flat,
    statuses,
    counts,
    selectedId: selTopic,
    noteSelection: secim,
    onSelect: (id) => {
      setSelTopic(id);
      setDrawer(null);
    },
    onPickStatus: statuSec,
    onReload: notDegisti,
    onNeedTopic: () => setSheet("topic"),
    onOpenCreate: setSheet,
  };

  return (
    <div className="h-screen flex flex-col bg-paper">
      <header className="flex items-center gap-2 px-3 py-2.5 border-b border-line/60 bg-gradient-to-r from-white via-white to-card/70 backdrop-blur">
        <button
          className={ghost + " lg:hidden"}
          onClick={() => setDrawer("tree")}
        >
          Ağaç
        </button>
        <strong className="tracking-tight">SmartNots</strong>
        <div className="ml-auto flex gap-2 items-center text-sm text-muted">
          <span className="hidden sm:inline">{user.email}</span>
          <button className={ghost} onClick={logout}>
            Çıkış
          </button>
        </div>
      </header>

      {/* YÜZEN KARTLAR. Önce her yüzey kenardan kenara bir dikdörtgendi
          ve aralarını sert 1 piksellik çizgiler ayırıyordu — sert ve
          durağan duruyordu.

          Şimdi ağaç ve not yüzeyi `paper` üstünde duran iki yuvarlak
          kart. Ayıran şey çizgi değil aradaki boşluk ve kartın kendi
          gölgesi; göz çizgi saymak yerine yüzey görüyor. */}
      <div className="flex min-h-0 flex-1 gap-2 p-2 lg:gap-2.5 lg:p-3">
        {/* Genişlik sabit değil: konu adları uzun olabiliyor ve girinti
            her seviyede yer yiyor (03-topic-tree design → karar 18).

            KAPALIYKEN kart ince bir şeride iniyor ve ızgara düğmesi
            orada kalıyor. Tamamen kaybolsaydı ağacı geri açmanın yolu
            başka bir yere taşınırdı — aynı işin iki ayrı yeri olurdu.

            Kart UNMOUNT EDİLMİYOR, yalnız genişliği değişiyor: ayrı
            elemanlar arasında geçiş yapılsaydı genişlik animasyonu
            çalışmaz, kart birden zıplardı. İçerik yine de değişiyor,
            yani kapalı rayda ağaç çizilmiyor. */}
        <aside
          className={
            "hidden shrink-0 flex-col overflow-hidden rounded-2xl bg-rail " +
            "transition-[width] duration-200 ease-out lg:flex " +
            (agacKapali ? "p-1.5" : "p-3")
          }
          style={{ width: (agacKapali ? 52 : sidebarW) + "px" }}
        >
          {agacKapali ? (
            <RailToggle
              kapali
              onToggle={agaciKatla}
              label="Konu ağacını göster"
            />
          ) : (
            <div className="flex min-h-0 flex-1 flex-col overflow-auto">
              <Sidebar {...sideProps} onKatla={agaciKatla} />
            </div>
          )}
        </aside>

        {!agacKapali && (
          <div className="hidden lg:flex">
            <ResizeHandle
              width={sidebarW}
              onChange={setSidebarW}
              ayar={AGAC}
              label="Konu ağacı genişliği"
              onCommit={(w) => writeWidth(AGAC, w)}
            />
          </div>
        )}

        {/* Not yüzeyi BEYAZ. Sayfa zemini (`paper`) artık yalnız raylda
            ve kenarlarda görünüyor; okunan alan kâğıt gibi duruyor.

            Yatay boşluk ve okuma ölçüsü BURADA DEĞİL: not sayfasının
            künye çizgisi boşluğun dışına taşıyor, tek bir sarmalayıcı onu
            kenarlardan kırpardı. İki sayfa `ui.js`'teki `kolon` ve `olcu`
            sabitlerini paylaşıyor (05-not-yuzeyi design → karar 7). */}
        <main className="min-w-0 flex-1 overflow-auto rounded-2xl bg-white shadow-sm ring-1 ring-line/50">
          {noteId ? (
            <NotePage
              noteId={noteId}
              flat={flat}
              statuses={statuses}
              onChanged={notDegisti}
            />
          ) : secim ? (
            <NoteList
              flat={flat}
              topicId={secim.topicId}
              statusLabel={secim.label}
              notes={liste}
              selectedId={noteId}
              onOpen={notSec}
              onAdd={() => setSheet({ kind: "note", topicId: secim.topicId })}
            />
          ) : (
            <p className={kolon + " py-10 text-muted leading-8"}>
              Soldan bir statü seç ya da Başlık / Not ekle.
            </p>
          )}
        </main>
      </div>

      {drawer && (
        <div className="lg:hidden fixed inset-0 z-40">
          <button
            className="absolute inset-0 bg-ink/20"
            onClick={() => setDrawer(null)}
            aria-label="Kapat"
          />
          <div className="absolute top-0 bottom-0 left-0 w-[min(20rem,86vw)] bg-white p-4 overflow-auto shadow-xl rounded-r-2xl">
            <Sidebar {...sideProps} />
          </div>
        </div>
      )}

      {/* Kenar çubuğunun üstündeki düğmeden gelen ekleme BAĞLAMSIZ:
          hangi başlığın altına eklendiği belli değil, o yüzden pencere
          üst başlığı ağaç seçicisiyle soruyor (03-topic-tree → karar 11). */}
      {sheet === "topic" && (
        <AddTopicDialog
          flat={flat}
          onClose={() => setSheet(null)}
          onDone={async () => {
            await yenile();
            setSheet(null);
          }}
        />
      )}

      {sheet === "note" && (
        <AddNoteDialog
          flat={flat}
          onClose={() => setSheet(null)}
          onNeedTopic={() => setSheet("topic")}
          onDone={async (id) => {
            setSheet(null);
            await yenile();
            if (id) notSec(id);
          }}
        />
      )}

      {sheet?.kind === "note" && (
        <AddNoteDialog
          flat={flat}
          fixedTopicId={sheet.topicId}
          onClose={() => setSheet(null)}
          onNeedTopic={() => setSheet("topic")}
          onDone={async (id) => {
            setSheet(null);
            await notDegisti();
            if (id) notSec(id);
          }}
        />
      )}
    </div>
  );
}

// Sidebar, kenar çubuğunun içeriği: ekleme menüsü ve konu ağacı.
function Sidebar({
  flat,
  statuses,
  counts,
  selectedId,
  noteSelection,
  onSelect,
  onPickStatus,
  onReload,
  onNeedTopic,
  onOpenCreate,
  onKatla,
}) {
  const [menu, setMenu] = useState(false);

  return (
    <>
      {/* Izgara düğmesi ekleme düğmesinin YANINDA, kenar çubuğunun en
          üstünde. `onKatla` verilmediğinde çizilmiyor: çekmece
          görünümünde katlamanın anlamı yok, orası zaten kapanıyor. */}
      <div className="mb-3 flex items-center gap-2">
        <div className="relative min-w-0 flex-1">
          <button className={btn + " w-full"} onClick={() => setMenu(!menu)}>
            Başlık / Not ekle
          </button>
          {menu && (
            <div className="absolute z-20 mt-1 w-full rounded-2xl border border-line bg-white shadow-lg py-1">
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

        {onKatla && (
          <RailToggle
            kapali={false}
            onToggle={onKatla}
            label="Konu ağacını gizle"
          />
        )}
      </div>

      <TopicsPanel
        flat={flat}
        statuses={statuses}
        counts={counts}
        selectedId={selectedId}
        noteSelection={noteSelection}
        onSelect={onSelect}
        onPickStatus={onPickStatus}
        onReload={onReload}
        onNeedTopic={onNeedTopic}
      />
    </>
  );
}
