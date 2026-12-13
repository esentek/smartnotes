// Bir konu başlığının belirli statüdeki notlarının listesi. Orta
// kolonda çiziliyor, ağacın içinde değil.

import { useState } from "react";

import { numarala, sections as sectionsApi } from "../api/sections.js";
import { column, measure } from "../ui.js";
import { topicPath } from "../topics/tree.js";
import { SectionBox, SectionList } from "./SectionBox.jsx";
import { domainOf } from "./source.js";

// NoteList, seçilen başlık ve statünün notlarını listeler.
//
// Liste AĞACIN İÇİNDE DEĞİL. Kenar çubuğu dar ve girinti her seviyede yer
// yiyor; yirmi notlu bir statü ağacı okunamaz hâle getirirdi
// (04 design → kullanıcı kararı).
//
// Sıra SUNUCUDAN geliyor: en son dokunulan başta. İstemci yeniden
// sıralamıyor, yoksa iki sıralama kuralı olurdu ve biri sessizce
// diğerini ezerdi.
//
// Hiza BURADAN GELMİYOR: genişlik ve sol yerleşim Desk.jsx'teki tek
// sarmalayıcıda (05 design → karar 7).
export function NoteList({
  flat,
  topicId,
  statusLabel,
  notes,
  selectedId,
  onOpen,
  onAdd,
  onOpenSection,
}) {
  const path = topicPath(flat, topicId);
  const list = notes || [];

  return (
    // Yatay boşluk DIŞTA, okuma ölçüsü İÇTE. Not sayfası da aynı
    // sırayla kuruyor; ikisi aynı sabitleri aynı yerde kullanmadığı an
    // hizaları birbirinden ayrılır.
    <div className={column + " py-10"}>
      <div className={measure}>
        <div className="mb-6">
          {/* Yol ÜSTTE ve küçük: hangi başlıkta olduğun bağlam, okunan şey
            değil. Statü adı altında ve içerik yazı tipinde — sayfanın
            başlığı o. */}
          <p className="text-xs uppercase tracking-wider text-muted">{path}</p>
          <div className="mt-1 flex items-center gap-2.5">
            <h2 className="font-content text-3xl tracking-tight">
              {statusLabel}
            </h2>
            {/* Sayı bir etiket içinde: düz metin olarak statü adının
              yanında dururken ikisi tek bir uzun başlık gibi okunuyordu. */}
            <span className="rounded-full bg-accentSoft px-2.5 py-0.5 text-xs font-medium text-accent">
              {list.length} not
            </span>
          </div>
        </div>

        {list.length === 0 ? (
          <div className="text-sm text-muted leading-6">
            <p>Bu statüde not yok.</p>
            <button className="mt-2 text-accent underline" onClick={onAdd}>
              Bu Başlığa Not Ekle
            </button>
          </div>
        ) : (
          <>
            {/* Not ekleme NOTLARIN ÜSTÜNDE: listenin altındayken yirmi
              notlu bir statüde ekranın dışına düşüyordu. Statü başlığı
              ile "Notlar" arasında duruyor — o aralık sayfanın işlem
              yeri, liste ise okunan yer. */}
            <button
              className="mb-5 block text-sm text-accent underline"
              onClick={onAdd}
            >
              Bu Başlığa Not Ekle
            </button>

            <h3 className="mb-3 border-b border-line pb-2 text-sm font-medium text-muted">
              Notlar
            </h3>

            {/* list-none: tarayıcının kendi madde işareti düğmenin DIŞINA
              düşüyor, zeminsiz ve çerçevenin ötesinde kalıyordu. İşaret
              düğmenin içinde çiziliyor (05 design → karar 5).

              ul/li yapısı korunuyor: görsel işaret kalkıyor, liste
              olduğu bilgisi ekran okuyucuda kalıyor. */}
            <ul className="list-none space-y-1.5">
              {list.map((n) => (
                <NoteRow
                  key={n.id}
                  note={n}
                  selected={selectedId === n.id}
                  onOpen={onOpen}
                  onOpenSection={onOpenSection}
                />
              ))}
            </ul>
          </>
        )}
      </div>
    </div>
  );
}

// NoteRow, tek bir not satırı.
//
// Üç hâl, üç AYRI işaret (05 design → karar 3):
//
//   dinlenme        zemin var    cerceve saydam   cubuk yok
//   imlec ustunde   zemin var    cerceve LINE     cubuk yok
//   acik olan not   zemin var    cerceve saydam   CUBUK accent
//
// Kuralı: çerçeve geçici olanı, çubuk kalıcı olanı anlatır. Zemin artık
// hâl anlatmıyor — her zaman dolu, çünkü satırın tıklanabilir olduğu
// imleç gelmeden anlaşılsın.
function NoteRow({ note, selected, onOpen, onOpenSection }) {
  // Satırda YALNIZ İLK kaynağın alan adı yazılıyor.
  //
  // Kaynak artık liste (07 design → karar 18) ama liste satırı bir
  // özet: üç alan adını yan yana yazmak satırı okunmaz yapardı.
  const field = domainOf((note.sources || [])[0]?.url);

  // BÖLÜM LİSTESİ BURADA, kutunun içinde değil: liste kartın ALTINDA
  // çiziliyor ve kutu onun kardeşi. Durum kutuda dursaydı listeyi
  // çizen taraf ona erişemezdi.
  const [open, setAcik] = useState(false);
  const [list, setListe] = useState(null);
  const [yukleniyor, setYukleniyor] = useState(false);
  const [err, setHata] = useState("");

  // bolumleriOku, listeyi sunucudan çeker.
  //
  // AÇILIŞTA ÇEKİLMİYOR, ilk açılışta çekiliyor: yirmi notlu bir
  // statüde her satır kendi listesini önceden çekseydi yirmi istek
  // olurdu ve kullanıcı onların on dokuzuna hiç bakmaz.
  async function readSections() {
    setYukleniyor(true);
    setHata("");
    try {
      const resp = await sectionsApi.list(note.id);
      setListe(numarala(resp?.sections));
    } catch (e) {
      setHata(e?.message || "Bölümler okunamadı.");
    } finally {
      setYukleniyor(false);
    }
  }

  async function acKapat() {
    const next = !open;
    setAcik(next);

    // HER AÇILIŞTA YENİDEN OKUNUYOR: kullanıcı başka sekmede bölüm
    // eklemiş olabilir ve bayat liste ona silinmiş bir sayfayı
    // gösterirdi.
    if (next) await readSections();
  }

  async function eklendi() {
    // Ekledikten sonra liste AÇILIYOR: kullanıcı eklediği şeyi
    // görmeden kapalı bir satıra bakıyor olmamalı.
    setAcik(true);
    await readSections();
  }

  return (
    <li>
      {/* SATIR İKİ KUTU: solda bölüm kutusu, sağda not kartı.
          `items-stretch`: kutu kartın yüksekliğini alıyor. */}
      <div className="flex items-stretch gap-2">
        <SectionBox
          noteId={note.id}
          open={open}
          list={list}
          onListNeeded={readSections}
          onToggle={acKapat}
          onEklendi={eklendi}
        />

        <button
          type="button"
          onClick={() => onOpen(note.id)}
          // aria-current: açık notu çubuk görsel olarak anlatıyor, bu
          // da ekran okuyucuya anlatıyor.
          aria-current={selected ? "true" : undefined}
          // ÇERÇEVE DİNLENMEDE DE VAR, yalnız saydam. İmleçle çerçeve
          // EKLENSE kutu iki piksel büyür ve içindeki yazı zıplar;
          // bütün liste titrer (05 design → karar 4).
          className={
            "relative min-w-0 flex-1 rounded-xl border bg-card px-3 py-2.5 text-left " +
            (selected
              ? "border-transparent"
              : "border-transparent hover:border-line")
          }
        >
          {selected && (
            // Çubuk AKIŞIN DIŞINDA (absolute): kutunun ölçüsünü ve
            // içeriğin yerini değiştirmiyor.
            <span
              aria-hidden="true"
              className="absolute inset-y-1.5 left-0 w-[3px] rounded-full bg-accent"
            />
          )}

          <span className="flex items-baseline gap-2">
            {/* Nokta: liste olduğu belli olsun. NUMARA DEĞİL — sıra
                sunucudan geliyor ve son dokunulana göre değişiyor. */}
            <span aria-hidden="true" className="text-muted">
              •
            </span>

            <span className="min-w-0 flex-1">
              <span className="block truncate font-content">{note.title}</span>

              {/* Kaynak TAM ADRESLE yazılmıyor: tam adres satırın
                  tamamını yiyor ve okunmuyor. Alan adı çıkmazsa
                  kaynak satırı HİÇ ÇİZİLMİYOR; boş bir satır
                  bırakmak satırları farklı yükseklikte gösterirdi. */}
              {field && (
                <span className="block truncate text-xs text-muted">
                  {field}
                </span>
              )}
            </span>
          </span>
        </button>
      </div>

      {/* LİSTE KARTIN ALTINDA ve kartla HİZALI: sol boşluk kutunun
          genişliği kadar, yani liste notun altında duruyor, kutunun
          değil. */}
      {open && (
        <div className="ml-[7.25rem]">
          <SectionList
            list={list}
            yukleniyor={yukleniyor}
            err={err}
            onOpenSection={(sectionId) => onOpenSection(note.id, sectionId)}
          />
        </div>
      )}
    </li>
  );
}
