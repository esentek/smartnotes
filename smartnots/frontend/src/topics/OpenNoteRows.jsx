// Konu ağacında açık olan notun sayfaları (ADR-0036).

import { baslikNumarasi } from "../notes/araBasliklar.js";
// GIRINTI ağacın kendi ölçüsünden geliyor, burada
// tekrarlanmıyor: ayrı düşerse bölüm satırları konu başlığı
// satırlarıyla hizalanmaz.
import { GIRINTI } from "./TopicTree.jsx";

// OpenNoteRows, açık olan notun adını, bölümlerini ve açık sayfanın ara
// başlıklarını çizer.
//
// YALNIZ AÇIK OLAN NOT için çiziliyor (`section-navigation` spec'i).
// Bütün notların sayfaları listelenseydi yirmi notlu bir statüde ağaç
// okunamaz hâle gelirdi — notların ağaç İÇİNDE listelenmemesinin
// sebebi de bu (04 design → kullanıcı kararı).
//
// İKİ SATIR TÜRÜ, İKİ DAVRANIŞ:
//
//   bolum satiri      -> SAYFA DEGISTIRIYOR
//   ara baslik satiri -> SAYFAYI KAYDIRIYOR
//
// İkisi aynı ağaçta durduğu için görsel olarak ayrılıyorlar: bölüm
// `ink`, ara başlık `muted` ve bir kademe daha girintili.
export function OpenNoteRows({
  depth,
  acikNot,
  bolumler,
  acikBolumId,
  araBasliklar,
  onNot,
  onBolum,
  onAraBaslik,
}) {
  if (!acikNot) return null;

  const sayfalar = bolumler || [];

  // Birinci sayfanın numarası 1; bölümler ondan sonra başlıyor
  // (ADR-0036 madde 2: notun kendisi birinci sayfa).
  const birinciSayfadayiz = !acikBolumId;

  return (
    <ul style={{ paddingLeft: depth * GIRINTI + 28 + "px" }}>
      {/* NOTUN ADI = BİRİNCİ SAYFANIN ADI (ADR-0036 madde 2). Ayrı bir
          "birinci sayfa" satırı çizilmiyor; notun kendisi o sayfa. */}
      <li>
        <SatirDugmesi
          secili={birinciSayfadayiz}
          vurgulu
          onClick={() => onNot(acikNot.id)}
        >
          <span aria-hidden="true" className="mr-1 text-muted">
            1.
          </span>
          {acikNot.title}
        </SatirDugmesi>

        {/* Birinci sayfadaysak ara başlıklar NOTUN altında. */}
        {birinciSayfadayiz && (
          <AraBaslikSatirlari
            depth={depth + 1}
            sayfaNumarasi={1}
            basliklar={araBasliklar}
            onAraBaslik={onAraBaslik}
          />
        )}
      </li>

      {sayfalar.map((s) => {
        // NUMARA LİSTEDEN GELİYOR, burada hesaplanmıyor:
        // `api/sections.js` → `numarala` onu veriyor. Burada ayrıca
        // hesaplansaydı iki yer aynı sayıyı iki ayrı yoldan üretirdi
        // — düzeltilen hata tam olarak buydu.
        const numara = s.numara;
        const acikMi = s.id === acikBolumId;

        return (
          <li key={s.id}>
            <SatirDugmesi secili={acikMi} onClick={() => onBolum(s.id)}>
              <span aria-hidden="true" className="mr-1 text-muted">
                {numara}.
              </span>
              {s.title}
            </SatirDugmesi>

            {/* ARA BAŞLIKLAR YALNIZ AÇIK SAYFANIN ALTINDA.
                Bütün bölümlerin ara başlıkları listelenseydi hepsinin
                gövdesini çekmek gerekirdi — liste gövdesiz olmasının
                anlamı kalmazdı (10 design → karar 4). */}
            {acikMi && (
              <AraBaslikSatirlari
                depth={depth + 1}
                sayfaNumarasi={numara}
                basliklar={araBasliklar}
                onAraBaslik={onAraBaslik}
              />
            )}
          </li>
        );
      })}
    </ul>
  );
}

// AraBaslikSatirlari, bir sayfanın ara başlıkları.
function AraBaslikSatirlari({ depth, sayfaNumarasi, basliklar, onAraBaslik }) {
  const liste = basliklar || [];

  // BAŞLIK YOKSA HİÇBİR ŞEY ÇİZİLMİYOR, "başlık yok" da yazılmıyor:
  // ağaç bir gezinme aracı ve her sayfanın altına bir boş satır
  // koymak onu okunmaz yapardı. Boş durum "Bölümler" kutusunda
  // yazılıyor, orada kullanıcı o soruyu soruyor.
  if (liste.length === 0) return null;

  return (
    <ul style={{ paddingLeft: depth * GIRINTI + "px" }}>
      {liste.map((h) => (
        <li key={h.sira}>
          <button
            type="button"
            onClick={() => onAraBaslik(h.sira)}
            // SEVİYE GİRİNTİYE ÇEVRİLİYOR: h2 h1'den bir kademe
            // içeride duruyor. Yapıştırılan makalede seviyeler
            // tutarsız olabiliyor, o yüzden girinti bir ipucu —
            // numaraya girmiyor.
            style={{ paddingLeft: (h.level - 1) * 10 + 8 + "px" }}
            className="flex w-full items-center gap-2 rounded-xl py-0.5 pr-2 text-left text-xs text-muted hover:bg-mist"
          >
            <span aria-hidden="true" className="shrink-0">
              {baslikNumarasi(sayfaNumarasi, h.sira)}
            </span>
            <span className="min-w-0 flex-1 truncate">{h.text}</span>
          </button>
        </li>
      ))}
    </ul>
  );
}

// SatirDugmesi, bölüm ve not satırlarının ortak düğmesi.
//
// KONU BAŞLIĞI SATIRINDAN AYIRT EDİLİYOR (`section-navigation`
// spec'i): konu başlığı satırları `stone-700`, bu satırlar `ink` ve
// açık olan `accent`. Ayrıca bu satırlarda konu başlığı işlem
// düğmeleri (taşıma, alt başlık ekleme, silme) HİÇ YOK — onlar konu
// başlığına ait.
function SatirDugmesi({ secili, vurgulu, onClick, children }) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-current={secili ? "true" : undefined}
      className={
        "flex w-full items-center gap-2 rounded-xl px-2 py-1 text-left text-sm " +
        (secili ? "bg-mist font-medium text-accent " : "hover:bg-mist ") +
        (vurgulu ? "font-content " : "")
      }
    >
      <span className="min-w-0 flex-1 truncate">{children}</span>
    </button>
  );
}
