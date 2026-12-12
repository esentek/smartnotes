// Not satırının BAŞINDA duran bölüm kutusu: bölüm ekleme ve bölümleri
// görme (ADR-0036).

import { useState } from "react";

import { AddSectionDialog } from "./AddSectionDialog.jsx";

// SectionBox, not kartının SOLUNDA duran ayrı kutu.
//
// NEDEN AYRI KUTU, kartın içinde değil: kartın kendisi tıklanabilir bir
// düğme ve içine ikinci bir düğme koymak iç içe düğme demek olurdu —
// tarayıcı onu geçersiz sayıyor ve tıklama hangisine gittiği
// belirsizleşiyor.
//
// NEDEN SOLDA: satır soldan okunuyor ve bu kutu notun ÜZERİNDE yapılan
// bir iş. Sağda dururken satırın sonuna, yani okuma yönünün dışına
// düşüyordu.
//
// YÜKSEKLİK KARTLA AYNI: `self-stretch` ile satırın yüksekliğini
// alıyor. Sabit yükseklik verilseydi kart iki satırlık bir ada sahip
// olduğunda ikisi ayrı boyda durur ve satır eğri görünürdü.
//
// ZEMİN `accentSoft`, kart `card`. Renk paletten geliyor ve bir iş
// anlatıyor: `accentSoft` eylem alanlarının rengi (araç çubuğu,
// vurgulu düğmeler) — bu kutu da notun ÜZERİNDE yapılan bir işin yeri.
// `mist` denendi ve kartla aynı aileden olduğu için ikisi tek kutu
// gibi okunuyordu.
//
// LİSTEYİ BU BİLEŞEN ÇİZMİYOR. Bölümler kartın ALTINDA listeleniyor,
// bu küçük kutunun altında değil — kutu dar ve liste orada okunmuyordu.
// Açık/kapalı durumu da bu yüzden yukarıda (`NoteRow`).
export function SectionBox({
  noteId,
  acik,
  liste,
  onListeGerek,
  onAcKapat,
  onEklendi,
}) {
  const [ekleAcik, setEkleAcik] = useState(false);

  // ekleyiAc, pencereyi açmadan ÖNCE listeyi hazırlıyor.
  //
  // Pencere "kaçıncı sayfa olsun" diye soruyor ve o soruyu var olan
  // bölümleri bilmeden soramaz. Liste açılmamışsa henüz çekilmemiş
  // olabiliyor — o durumda seçici tek seçenek gösterirdi ve araya
  // ekleme hiç yapılamazdı.
  async function ekleyiAc() {
    if (!liste) await onListeGerek();
    setEkleAcik(true);
  }

  return (
    <div className="flex shrink-0 flex-col justify-center gap-0.5 self-stretch rounded-xl bg-accentSoft px-2 py-1.5">
      {/* İKİ SATIR DA BİR İKONLA BAŞLIYOR ve ikonlar aynı genişlikte:
          yazılar aynı hizadan başlıyor. Önce yalnız "Bölümler"in oku
          vardı ve "Bölüm ekle" bir karakter sola kayık duruyordu. */}
      <button
        type="button"
        onClick={ekleyiAc}
        className="flex items-center gap-1.5 rounded-lg px-1.5 py-0.5 text-left text-xs text-accent hover:bg-white/60"
      >
        <span aria-hidden="true" className="inline-block w-3 text-center">
          +
        </span>
        Bölüm ekle
      </button>

      <button
        type="button"
        onClick={onAcKapat}
        aria-expanded={acik}
        className="flex items-center gap-1.5 rounded-lg px-1.5 py-0.5 text-left text-xs text-muted hover:bg-white/60"
      >
        <span aria-hidden="true" className="inline-block w-3 text-center">
          {acik ? "▾" : "▸"}
        </span>
        Bölümler
      </button>

      {ekleAcik && (
        <AddSectionDialog
          noteId={noteId}
          bolumler={liste}
          onClose={() => setEkleAcik(false)}
          onDone={async () => {
            setEkleAcik(false);
            await onEklendi();
          }}
        />
      )}
    </div>
  );
}

// SectionList, not kartının ALTINDA açılan liste.
//
// Aynı ekranda açılıyor, ayrı bir sayfaya gitmiyor: kullanıcı notların
// listesindeyken hangi notun hangi bölümleri var diye bakıyor, o
// bağlamdan çıkmak istemiyor. Bir bölüme tıklamak ise SAYFA
// DEĞİŞTİRİYOR.
//
// KARTTAN DAHA KISA ve daha koyu zeminli: kartın altında ona ait bir
// şey olduğu, girintiden ve zeminden okunuyor.
export function SectionList({ liste, yukleniyor, hata, onOpenSection }) {
  if (yukleniyor) {
    return <SatirKutusu>Yükleniyor…</SatirKutusu>;
  }
  if (hata) {
    return <SatirKutusu kirmizi>{hata}</SatirKutusu>;
  }

  const bolumler = liste || [];
  if (bolumler.length === 0) {
    // "Hata" dili KULLANILMIYOR: bölümsüz not tek sayfalı bir nottur,
    // eksik bir şey değil (ADR-0036 madde 2).
    return <SatirKutusu>Bölüm yok.</SatirKutusu>;
  }

  return (
    <ul className="mt-1 list-none space-y-0.5 rounded-xl bg-mist/70 px-2 py-1.5">
      {bolumler.map((s) => (
        <li key={s.id}>
          <button
            type="button"
            onClick={() => onOpenSection(s.id)}
            className="block w-full truncate rounded-lg px-2 py-1 text-left text-xs text-ink hover:bg-white/70"
          >
            {/* NUMARA SUNUCUDAN GELMİYOR, sıradan hesaplanıyor
                (ADR-0036 madde 6). Hesap `api/sections.js` →
                `numarala`'da: üç yer aynı numarayı gösteriyor ve üç
                ayrı hesap biri değiştiğinde ötekileri ayrı
                düşürürdü. */}
            <span aria-hidden="true" className="mr-1.5 text-muted">
              {s.numara}.
            </span>
            {s.title}
          </button>
        </li>
      ))}
    </ul>
  );
}

// SatirKutusu, listenin boş/yükleniyor/hata hâllerinin ortak kabı.
//
// Aynı zemin ve aynı girinti: üç hâlde de kutunun yeri ve boyu
// değişmiyor, yani liste açılıp kapanırken satır zıplamıyor.
function SatirKutusu({ kirmizi, children }) {
  return (
    <p
      className={
        "mt-1 rounded-xl bg-mist/70 px-3.5 py-1.5 text-xs " +
        (kirmizi ? "text-red-700" : "text-muted")
      }
    >
      {children}
    </p>
  );
}
