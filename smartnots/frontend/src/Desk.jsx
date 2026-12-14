// Ana sayfa: konu ağacı, not listesi ve not ekranı. Kimlik kısmı
// buradan KALKTI — o iş auth/ ve pages/ altında (ADR-0029).

import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";

import { notes as notesApi } from "./api/notes.js";
import { topics as topicsApi } from "./api/topics.js";
import { useAuth } from "./auth/useAuth.js";
import { countIndex } from "./notes/counts.js";
import { NoteList } from "./notes/NoteList.jsx";
import { SearchBox } from "./notes/SearchBox.jsx";
import { SearchPage } from "./notes/SearchPage.jsx";
import { modeValid } from "./notes/searchModes.js";
import { TagResult } from "./notes/TagResult.jsx";
import { NotePage } from "./notes/NotePage.jsx";
import { SectionPage } from "./notes/SectionPage.jsx";
import { AddNoteDialog } from "./notes/AddNoteDialog.jsx";
import { AddTopicDialog } from "./topics/AddTopicDialog.jsx";
import { TopicsPanel } from "./topics/TopicsPanel.jsx";
import { AccountMenu } from "./ui/AccountMenu.jsx";
import { EmptyScreen } from "./ui/EmptyScreen.jsx";
import { RailToggle } from "./ui/RailToggle.jsx";
import { ResizeHandle } from "./ui/ResizeHandle.jsx";
import {
  TREE,
  BAND,
  readCollapsed,
  readWidth,
  writeCollapsed,
  writeWidth,
} from "./ui/sidebarWidth.js";
import { btn, ghost } from "./ui.js";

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

  // DURUM ADRESTEN GELİYOR, `useState`'ten değil.
  //
  // Adres ve durum birlikte tutulsaydı iki kaynak olurdu ve biri
  // eskidiğinde hangisinin doğru olduğu belirsiz kalırdı. Seçim adresi
  // değiştiriyor, ekran adresi okuyor — tek yön (07 design → karar 2).
  const params = useParams();
  const navigate = useNavigate();

  const noteId = params.noteId || null;

  // sectionId, açık olan bölüm sayfası. ADRESTEN okunuyor (ADR-0036):
  // bölüm bir sayfa ve adreste olmayan sayfa yenilenince kayboluyor.
  //
  // Not kimliği olmadan bölüm kimliği ANLAMSIZ: rota tablosunda bölüm
  // yolu notun altında ve burada da öyle okunuyor.
  const sectionId = noteId ? params.sectionId || null : null;

  // tag, açık olan etiket sonucunun adı. ADRESTEN okunuyor:
  // katman bir durum ve adreste olmayan durum sayfa yenilenince
  // kayboluyor (08 design → karar 8).
  const tag = params.tag ? decodeURIComponent(params.tag) : null;

  // search, açık olan tam sayfa sonucun kapsamı ve sözü. ADRESTEN
  // okunuyor; mode DOĞRULANIYOR, adresten olduğu gibi alınmıyor —
  // uydurma bir mode yazıldığında ekran boş kalmak yerine düşüyor
  // (etiket ve statü de böyle doğrulanıyor).
  const search =
    params.mode && params.query && modeValid(params.mode)
      ? { mode: params.mode, query: decodeURIComponent(params.query) }
      : null;

  // statusValid, orta kolonda hangi listenin açık olduğu. null ise liste yok.
  //
  // İKİ parça da DOĞRULANIYOR, adresten olduğu gibi alınmıyor:
  //
  //   statü   ağaçtan gelen statü listesinde ADIYLA aranıyor
  //   başlık  kullanıcının kendi başlık listesinde aranıyor
  //
  // Doğrulanmazsa uydurma bir başlık kimliği "Bu statüde not yok" diye
  // bir liste ekranı çizdirir — yani adrese yazılan her kimlik için
  // uygulama bir sayfa açar. Geçersizi boş ekrana düşürmek hem doğru hem
  // de kaydın varlığı hakkında bir şey söylemiyor (ADR-0012).
  //
  // `flat` gelene kadar burası null: açılışta bir an boş ekran görünüyor,
  // ağaç gelince liste beliriyor.
  const statusValid =
    !!params.status && statuses.some((s) => s.value === params.status);
  const titleValid =
    !!params.topicId && flat.some((t) => t.id === params.topicId);
  const selection =
    titleValid && statusValid
      ? {
          topicId: params.topicId,
          status: params.status,
          label: statuses.find((s) => s.value === params.status).label,
        }
      : null;

  const [list, setList] = useState([]);

  // selTopic, ağaçta seçili başlık. Bir GEZİNME DEĞİL, görsel işaret —
  // o yüzden adreste yok ve durumda kalıyor.
  //
  // Adres değişince de güncelleniyor: liste yolunda doğrudan adresten,
  // NOT yolunda notun kendisinden, yani not yüklendikten sonra. Yarış
  // değil: not gelene kadar ağaçta seçim değişmiyor (design → karar 4).
  const [selTopic, setSelTopic] = useState(null);

  const [sheet, setSheet] = useState(null);
  const [drawer, setDrawer] = useState(null);

  // Kenar çubuğu genişliği: kullanıcı sürükleyerek değiştiriyor ve
  // seçimi tarayıcıda saklanıyor (03-topic-tree design → karar 18).
  const [sidebarW, setSidebarW] = useState(() => readWidth(TREE));

  // Ağacın katlanmışlığı: genişlikle aynı cinsten bir tercih, aynı yerde
  // saklanıyor.
  const [treeCollapsed, setTreeCollapsed] = useState(() => readCollapsed(TREE));

  // Şeridin katlanmışlığı. Okunan sayfaya yer açmanın üçüncü yolu:
  // sol ray, sağ etiket rayı ve şerit. Üçü de katlanınca ekranda
  // yalnız not kalıyor.
  const [bandCollapsed, setBandCollapsed] = useState(() => readCollapsed(BAND));

  // odakIstegi, şerit Ctrl+K ile açıldığında arama kutusuna odak
  // verilmesini ister. Ada tıklayarak açmakta verilmiyor: orada niyet
  // şeridi görmek, aramak değil.
  const [focusRequest, setFocusRequest] = useState(false);

  // acikSayfa, ağacın açık notun sayfalarını çizmek için bildiği her
  // şey: notun adı, konu başlığı, statüsü, bölüm listesi ve AÇIK
  // SAYFANIN ara başlıkları.
  //
  // DESK ÇEKMİYOR, SAYFA BİLDİRİYOR. Desk de çekebilirdi ama o zaman
  // aynı not iki kere okunurdu: bir Desk için, bir sayfa için. Üstelik
  // ara başlıklar gövdeden türüyor ve gövde sayfanın elinde — oto-kayıt
  // sırasında değişen taslak da orada.
  //
  // Sayfa değişince NULL'a dönüyor (aşağıdaki effect): yoksa yeni
  // sayfanın bilgisi gelene kadar ağaç eskisini gösterir ve kullanıcı
  // bir an yanlış sayfayı açık görür.
  const [openPage, setOpenPage] = useState(null);

  function collapseTree() {
    const next = !treeCollapsed;
    setTreeCollapsed(next);
    writeCollapsed(TREE, next);
  }

  // openBand, şeridi açar ya da kapatır. `odak`, açarken arama
  // kutusuna odaklanılsın mı.
  function openBand(shouldOpen, focus) {
    setBandCollapsed(!shouldOpen);
    writeCollapsed(BAND, !shouldOpen);
    setFocusRequest(Boolean(shouldOpen && focus));
  }

  // KAPALI ŞERİTTE Ctrl+K ŞERİDİ AÇIYOR.
  //
  // Kısayolun kendisi SearchBox'ın içinde ve şerit kapalıyken o
  // bileşen hiç çizilmiyor — yani kısayol da yok oluyordu. Aramanın
  // klavye yolu, şeridi katladığı için kullanıcıdan alınmamalı.
  useEffect(() => {
    if (!bandCollapsed) return;

    function handleKey(e) {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        openBand(true, true);
      }
    }

    window.addEventListener("keydown", handleKey);
    return () => window.removeEventListener("keydown", handleKey);
  }, [bandCollapsed]);

  // refresh, ağacı ve sayıları yeniden çeker.
  //
  // Üç uç AYRI ama birlikte isteniyor: üçü de ağacı çizmek için gerekli
  // ve sıralı istek atmak açılışı üç ağ turu uzatırdı.
  async function refresh() {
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
    refresh().catch(console.error);
  }, []);

  // Açık liste, seçim değişince ya da bir not değişince yeniden çekiliyor.
  async function fetchList(se) {
    if (!se) {
      setList([]);
      return;
    }
    try {
      const r = await notesApi.list(se.topicId, se.status);
      setList(r?.notes || []);
    } catch {
      setList([]);
    }
  }

  useEffect(() => {
    setOpenPage(null);
  }, [noteId, sectionId]);

  // readPath, kullanıcının O AN okuduğu sayfanın adresi.
  //
  // Katman kapatmaları buraya dönüyor. Üç yerde tekrarlanıyordu
  // (`etiketKapat`, `aramaKapat`, silme sonrası) ve bölüm eklenince
  // üçünün de bölümü taşıması gerekti — tek yerde durmasının sebebi
  // bu: biri güncellenip öteki unutulursa katman kapatma kullanıcıyı
  // okuduğu bölümden notun birinci sayfasına atardı.
  function readPath() {
    if (!noteId) return "/";

    const note = "/n/" + encodeURIComponent(noteId);
    if (!sectionId) return note;
    return note + "/b/" + encodeURIComponent(sectionId);
  }

  // Seçimler ADRESE yazıyor. Durum oradan türüyor, burada tutulmuyor.
  function pickStatus(topicId, status) {
    setDrawer(null);
    navigate(
      "/t/" + encodeURIComponent(topicId) + "/" + encodeURIComponent(status),
    );
  }

  // openTag, etiket sonucunu açar.
  //
  // Adres notun ALTINA yazılıyor: katmanın arkasında o not duruyor
  // ve kapatınca kullanıcı okuduğu yere dönüyor.
  function openTag(name) {
    const queue = "/e/" + encodeURIComponent(name);
    const path = noteId ? readPath() + queue : queue;

    setDrawer(null);
    navigate(path);
  }

  // closeTag, geldiği yere döndürüyor — bölüm sayfasındaysa o
  // bölüme, notun birinci sayfasına değil.
  function closeTag() {
    navigate(readPath());
  }

  // openSearch, tam sayfa sonucu açıyor. Etiket katmanıyla aynı kalıp:
  // adres notun ALTINA yazılıyor, kapatınca kullanıcı okuduğu yere
  // dönüyor.
  function openSearch(mode, query) {
    const queue = "/ara/" + mode + "/" + encodeURIComponent(query);
    const path = noteId ? readPath() + queue : queue;

    setDrawer(null);
    navigate(path);
  }

  function closeSearch() {
    navigate(readPath());
  }

  function pickNote(id) {
    setDrawer(null);
    navigate("/n/" + encodeURIComponent(id));
  }

  // selectSubheading, bulunulan sayfayı o ara başlığa kaydırır.
  //
  // SAYFA DEĞİŞTİRMİYOR (ADR-0036 madde 4). Kaydırma DOM'dan yapılıyor:
  // ara başlık saklanmıyor, yani tutunacak bir kimlik yok — gövdedeki
  // SIRASI kullanılıyor ve liste gövdeyle aynı anda çizildiği için sıra
  // ikisinde de aynı.
  //
  // Seçici gövde alanının içinde arıyor: sayfanın başka yerlerinde de
  // başlık elemanları var (not adı bir `h1`) ve belgedeki sıra onlarla
  // karışırsa kaydırma yanlış yere gider.
  function selectSubheading(order) {
    setDrawer(null);

    const field = document.querySelector("[data-field='govde']");
    if (!field) return;

    const topics = field.querySelectorAll("h1, h2, h3");
    const target = topics[order];
    if (!target) return;

    target.scrollIntoView({ behavior: "smooth", block: "start" });
  }

  // selectSection, bir bölümün sayfasına gider.
  //
  // SAYFA DEĞİŞTİRİYOR, kaydırma yapmıyor: bölüm bir sayfa
  // (ADR-0036). Ara başlığa tıklamak ise sayfayı kaydırıyor ve o
  // başka bir yol (grup 9).
  function selectSection(nId, sId) {
    setDrawer(null);
    navigate("/n/" + encodeURIComponent(nId) + "/b/" + encodeURIComponent(sId));
  }

  // Açık liste adres değişince çekiliyor.
  //
  // `secim` artık bir durum değil, adresten türeyen bir değer; bu yüzden
  // listeyi çekme işi seçim fonksiyonundan buraya taşındı.
  useEffect(() => {
    if (!selection) {
      setList([]);
      return;
    }
    fetchList(selection).catch(console.error);
    // Adresten türeyen iki alanı izliyoruz; `secim` her çizimde yeni bir
    // nesne olduğu için onu izlemek sonsuz döngü olurdu.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [selection?.topicId, selection?.status]);

  // LİSTE yolunda seçili başlık doğrudan adreste.
  useEffect(() => {
    if (params.topicId) setSelTopic(params.topicId);
  }, [params.topicId]);

  // NOT yolunda adres başlığı taşımıyor, notun kendisi taşıyor. Bu yüzden
  // notu bir kere çekip `topicId`'sini okuyoruz.
  //
  // `iptal`: adres hızlı iki kere değişirse ÖNCEKİ isteğin geç gelen
  // yanıtı yenisinin üstüne yazmasın.
  useEffect(() => {
    if (!noteId) return;

    let cancel = false;
    notesApi
      .get(noteId)
      .then((n) => {
        if (!cancel && n?.topicId) setSelTopic(n.topicId);
      })
      .catch(() => {
        // Geçersiz ya da başka hesaba ait kimlik: ağaçtaki seçim
        // DEĞİŞMİYOR. Hata gösterilmiyor — kaydın var olup olmadığını
        // sızdırırdı (ADR-0012).
      });

    return () => {
      cancel = true;
    };
  }, [noteId]);

  // noteChanged, bir not eklendikten, değiştikten ya da silindikten sonra
  // ağacı, sayıları ve açık listeyi tazeler.
  //
  // `silindi` ise açık not kapatılıyor: silinen notu göstermeye devam
  // etmek kullanıcıya var olmayan bir şeyi gösterirdi.
  async function noteChanged(deleted) {
    // Silinen notun adresinde kalmak, var olmayan bir şeyi göstermek
    // olurdu. Ana sayfaya dönülüyor; notun hangi statüde olduğu burada
    // bilinmiyor, o yüzden listeye değil boş ekrana.
    //
    // `replace`: adres geçmişe YAZILMIYOR, üzerine yazılıyor — yoksa
    // geri düğmesi silinmiş notun adresine dönerdi.
    if (deleted) navigate("/", { replace: true });

    await refresh();
    await fetchList(selection);
  }

  const sideProps = {
    flat,
    statuses,
    counts,
    selectedId: selTopic,
    noteSelection: selection,
    // Ağaçta bir başlığa tıklamak YOL DEĞİŞTİRMİYOR: başlığın altında
    // dört statü var, hangisinin listesinin açılacağı belli değil. Liste
    // statü satırından açılıyor; buradaki tıklama yalnız ağacı açıp
    // kapatıyor ve seçimi işaretliyor.
    onSelect: (id) => {
      setSelTopic(id);
      setDrawer(null);
    },
    onPickStatus: pickStatus,
    onReload: noteChanged,
    onNeedTopic: () => setSheet("topic"),
    onOpenCreate: setSheet,

    // Ağacın açık notun sayfalarını çizmesi için gerekenler.
    openPage,
    onNote: pickNote,
    onSection: (sId) => selectSection(noteId, sId),
    onSubheading: selectSubheading,
  };

  return (
    <div className="h-screen flex flex-col bg-paper">
      {/* ŞERİT `relative z-30`. Arama kutusunun açılır listesi şeridin
          DIŞINA taşıyor ve not yüzeyinin üstünden geçiyor. Şeridin
          kendi `z-index`'i olmayınca not yüzeyi listenin önüne
          geçiyordu — yazılar iç içe giriyordu.

          Listenin kendi `z-50`'si YETMEZ: `backdrop-blur` şeritte yeni
          bir yığın bağlamı açıyor, içerideki sayı dışarıyla
          karşılaştırılmıyor. Yükseltilmesi gereken şeridin kendisi.

          30 seçildi çünkü not yüzeyinin üstünde ama mobil çekmecenin
          (z-40) ve tam sayfa katmanlarının (z-50) altında kalmalı. */}
      <header
        className={
          "relative z-30 flex items-center gap-2 border-b border-line/60 " +
          "bg-gradient-to-r from-white via-white to-card/70 backdrop-blur " +
          (bandCollapsed ? "px-3 py-1" : "px-3 py-2.5")
        }
      >
        {!bandCollapsed && (
          <button
            className={ghost + " lg:hidden"}
            onClick={() => setDrawer("tree")}
          >
            Ağaç
          </button>
        )}

        {/* IZGARA VE AD TEK DÜĞME. İkisi ayrı olsaydı aynı işin iki
            yeri olurdu; ızgara da adın yanında dururken ne işe
            yaradığını söylemezdi. Şimdi ızgara "bu bir anahtar" diyor,
            ad da neyin anahtarı olduğunu.

            Rayların ızgara düğmesiyle aynı dil: üç çizgi, aynı iş. */}
        <button
          type="button"
          onClick={() => openBand(bandCollapsed, false)}
          aria-expanded={!bandCollapsed}
          aria-label={
            bandCollapsed ? "Arama şeridini aç" : "Arama şeridini kapat"
          }
          title={bandCollapsed ? "Arama şeridini aç" : "Arama şeridini kapat"}
          className={
            "flex shrink-0 items-center rounded-xl text-ink transition-colors " +
            "hover:bg-card focus:outline-none focus-visible:ring-2 focus-visible:ring-accent/40 " +
            (bandCollapsed ? "gap-1 px-1.5 py-0.5" : "gap-1.5 px-2 py-1")
          }
        >
          <svg
            width={bandCollapsed ? 13 : 16}
            height={bandCollapsed ? 13 : 16}
            viewBox="0 0 18 18"
            aria-hidden="true"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
            className="text-muted"
          >
            <path d="M3 5h12M3 9h12M3 13h12" />
          </svg>
          <strong
            className={
              "tracking-tight " + (bandCollapsed ? "text-[0.8125rem]" : "")
            }
          >
            SmartNots
          </strong>
        </button>

        {/* ARAMA ORTADA. Ad solda, hesap sağda; iki yanındaki `flex-1`
            boşluk kapsülü ortalıyor.

            Çipler kapsülün altında olduğu için şerit ~48 pikselden
            ~76 piksele çıkıyor — bilinçli bir takas (09 design →
            karar 12). ŞERİT KAPANABİLİR olmasının sebebi de bu: okuma
            sırasında o 76 piksel sayfadan çalınmış yer.

            Kapalıyken BİLEŞEN HİÇ ÇİZİLMİYOR, gizlenmiyor: gizlense
            yerini korur ve kapatmanın bir anlamı kalmazdı. */}
        {!bandCollapsed && (
          <div className="flex min-w-0 flex-1 justify-center px-2">
            <SearchBox
              onGoToNote={pickNote}
              onTagPick={openTag}
              onSeeAll={openSearch}
              autoFocus={focusRequest}
            />
          </div>
        )}

        {bandCollapsed && <div className="flex-1" />}

        {/* Hesap ve ayarlar TEK BİLEŞENDE. Önce burada çıplak bir
            e-posta ve bir "Çıkış" düğmesi duruyordu: şeridin sağını
            en seyrek kullanılan iki şey dolduruyordu. */}
        <AccountMenu
          user={user}
          onLogout={logout}
          onAccountSettings={() => navigate("/hesap")}
          compact={bandCollapsed}
        />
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
            (treeCollapsed ? "p-1.5" : "p-3")
          }
          style={{ width: (treeCollapsed ? 52 : sidebarW) + "px" }}
        >
          {treeCollapsed ? (
            <RailToggle
              closed
              onToggle={collapseTree}
              label="Konu ağacını göster"
            />
          ) : (
            <div className="flex min-h-0 flex-1 flex-col overflow-auto">
              <Sidebar {...sideProps} onFold={collapseTree} />
            </div>
          )}
        </aside>

        {!treeCollapsed && (
          <div className="hidden lg:flex">
            <ResizeHandle
              width={sidebarW}
              onChange={setSidebarW}
              settings={TREE}
              label="Konu ağacı genişliği"
              onCommit={(w) => writeWidth(TREE, w)}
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
          {/* ÜÇ HÂL, SIRA ÖNEMLİ: bölüm sayfası nottan ÖNCE sorulyor.
              `sectionId` yalnız `noteId` varken dolu olabiliyor (yukarı
              bak), yani ikisi birden doluysa kullanıcı bir bölümün
              sayfasında — notun birinci sayfasında değil. */}
          {sectionId ? (
            <SectionPage
              noteId={noteId}
              sectionId={sectionId}
              onChanged={noteChanged}
              onTag={openTag}
              onPage={setOpenPage}
              onSelectSection={(sId) => selectSection(noteId, sId)}
              // Bölüm silinince NOTUN BİRİNCİ SAYFASINA dönülüyor.
              //
              // `replace`: silinen bölümün adresi geçmişe YAZILMIYOR,
              // üzerine yazılıyor — yoksa geri düğmesi kullanıcıyı
              // silinmiş bir sayfaya döndürürdü. Not silmede de aynı
              // tercih yapıldı.
              onDeleted={() =>
                navigate("/n/" + encodeURIComponent(noteId), {
                  replace: true,
                })
              }
            />
          ) : noteId ? (
            <NotePage
              noteId={noteId}
              flat={flat}
              statuses={statuses}
              onChanged={noteChanged}
              onTag={openTag}
              onPage={setOpenPage}
              onSelectSection={(sId) => selectSection(noteId, sId)}
            />
          ) : selection ? (
            <NoteList
              flat={flat}
              topicId={selection.topicId}
              statusLabel={selection.label}
              notes={list}
              selectedId={noteId}
              onOpen={pickNote}
              onOpenSection={selectSection}
              onAdd={() =>
                setSheet({ kind: "note", topicId: selection.topicId })
              }
            />
          ) : (
            <EmptyScreen />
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
            await refresh();
            setSheet(null);
          }}
        />
      )}

      {sheet === "note" && (
        <AddNoteDialog
          flat={flat}
          // Statü adları SUNUCUDAN geliyor, istemcide sabit
          // yazılmıyor — ağaçtaki statü satırları da aynı listeden
          // çiziliyor.
          statuses={statuses}
          onClose={() => setSheet(null)}
          onNeedTopic={() => setSheet("topic")}
          onDone={async (id) => {
            setSheet(null);
            await refresh();
            if (id) pickNote(id);
          }}
        />
      )}

      {sheet?.kind === "note" && (
        <AddNoteDialog
          flat={flat}
          statuses={statuses}
          fixedTopicId={sheet.topicId}
          onClose={() => setSheet(null)}
          onNeedTopic={() => setSheet("topic")}
          onDone={async (id) => {
            setSheet(null);
            await noteChanged();
            if (id) pickNote(id);
          }}
        />
      )}
      {/* ETİKET SONUCU EN DIŞTA: ekranın tamamını örtüyor ve
          arkasındaki not olduğu gibi duruyor. */}
      {tag && (
        <TagResult
          tag={tag}
          onClose={closeTag}
          onGoToNote={(id) => navigate("/n/" + encodeURIComponent(id))}
        />
      )}

      {/* ARAMA SONUCU da en dışta ve etiket katmanıyla aynı seviyede.
          İkisi birlikte açık olamıyor: adresler ayrı. */}
      {search && (
        <SearchPage
          mode={search.mode}
          query={search.query}
          onClose={closeSearch}
          onGoToNote={(id) => navigate("/n/" + encodeURIComponent(id))}
          onTagPick={openTag}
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
  onFold,

  // Açık notun sayfaları (ADR-0036). DÖRDÜ DE BURADAN GEÇİYOR ve
  // bu satırlar olmadan ağaç onları hiç görmüyordu: Desk `sideProps`
  // içinde veriyor ama bu bileşen sabit bir liste yazıyor, yani
  // yazılmayan her prop sessizce DÜŞÜYOR.
  //
  // Hata tam buydu: bölüm satırları hiç çizilmiyordu ve hiçbir test
  // kırmızıya düşmüyordu, çünkü testler TopicTree'yi doğrudan
  // çiziyordu — zinciri değil.
  openPage,
  onNote,
  onSection,
  onSubheading,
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

        {onFold && (
          <RailToggle
            closed={false}
            onToggle={onFold}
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
        openPage={openPage}
        onNote={onNote}
        onSection={onSection}
        onSubheading={onSubheading}
      />
    </>
  );
}
