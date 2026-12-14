// Bölüm referansı seçicisi: seçili metni aynı notun bir bölümüne
// bağlar (ADR-0036).

import { useEffect, useState } from "react";

import { withNumbers, sections as sectionsApi } from "../api/sections.js";
import { SECTION_REF } from "./editorSchema.js";

// SectionRefPicker, hedef bölümü seçtiren küçük liste.
//
// BALONUN İÇİNDE açılıyor, ayrı bir pencerede değil: seçim duruyorken
// bir pencere açmak seçimi bozuyor ve referans sarılacak metni
// kaybediyor.
//
// LİSTE SEÇİCİ AÇILDIĞINDA ÇEKİLİYOR, balon her göründüğünde değil:
// kullanıcı her seçimde referans vermiyor ve her seçimde bir istek
// atmak gereksiz.
export function SectionRefPicker({ editor, noteId, sectionId, onClose }) {
  const [list, setList] = useState(null);
  const [err, setError] = useState("");

  useEffect(() => {
    let cancel = false;

    sectionsApi
      .list(noteId)
      .then((y) => {
        if (cancel) return;
        setList(withNumbers(y?.sections));
      })
      .catch((ex) => {
        if (!cancel) setError(ex?.message || "Bölümler okunamadı.");
      });

    return () => {
      cancel = true;
    };
  }, [noteId]);

  // SEÇENEKLER: bu notun bölümleri, BULUNULAN SAYFA HARİÇ.
  //
  // Kendine referans vermek anlamsız: tıklayınca aynı sayfada
  // kalınırdı. `sectionId` boşsa birinci sayfadayız ve bütün bölümler
  // seçenek.
  //
  // BAŞKA NOTUN BÖLÜMÜ HİÇ GELMİYOR: liste zaten `noteId` ile
  // sorulduğu için sunucu yalnız bu notun bölümlerini döndürüyor
  // (`section-references` spec'i).
  const options = (list || []).filter((s) => s.id !== sectionId);

  function bind(targetId) {
    // İŞARET EDİTÖR ÜZERİNDEN KONUYOR, belgeye elle yazılarak değil:
    // ProseMirror seçimin tam aralığını biliyor ve işareti oraya
    // koyuyor. Elle yazmak seçimin sınırlarını yeniden hesaplamak
    // olurdu.
    editor.chain().focus().setMark(SECTION_REF, { sectionId: targetId }).run();

    onClose();
  }

  if (err) {
    return <p className="mt-1 leading-5 text-red-700">{err}</p>;
  }
  if (list === null) {
    return <p className="mt-1 leading-5 text-muted">Yükleniyor…</p>;
  }

  if (options.length === 0) {
    // BOŞ OLDUĞU YAZILIYOR ve referans eklenmiyor
    // (`section-references` spec'i). Bölümsüz bir notta bağlanacak
    // hedef yok; bu bir hata değil.
    return (
      <p className="mt-1 leading-5 text-muted">
        Bu notun başka bölümü yok. Önce bölüm ekle.
      </p>
    );
  }

  return (
    <ul className="mt-1 max-h-40 list-none overflow-auto">
      {options.map((s) => (
        <li key={s.id}>
          <button
            type="button"
            onClick={() => bind(s.id)}
            className="block w-full truncate rounded-lg px-1.5 py-1 text-left text-xs text-ink hover:bg-mist"
          >
            <span aria-hidden="true" className="mr-1 text-muted">
              {s.number}.
            </span>
            {s.title}
          </button>
        </li>
      ))}
    </ul>
  );
}
