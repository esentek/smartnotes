// Bölüm Ekle penceresi: adı ve SIRAYI soruyor (ADR-0036).

import { useState } from "react";

import { withNumbers, sections as sectionsApi } from "../api/sections.js";
import { Sheet } from "../ui/Sheet.jsx";
import { btn, field, ghost } from "../ui.js";

// AddSectionDialog, nota bölüm ekler.
//
// SIRA SORULUYOR ama varsayılanı SONA eklemek.
//
// Önce hiç sorulmuyordu: sunucu her zaman sona ekliyordu ve kullanıcı
// araya bölüm koymak için önce ekleyip sonra taşımak zorundaydı. Şimdi
// pencere soruyor; seçim yapılmazsa davranış aynı kalıyor.
//
// SUNUCU HÂLÂ SONA EKLİYOR: araya ekleme, ekledikten SONRA taşıyarak
// yapılıyor. Sunucuya "şu sıraya ekle" demek yeni bir uç ve yeni bir
// yarış demekti — var olan iki uçla aynı sonuç alınıyor.
//
// PENCERE İKİ ŞEYİ SORMUYOR:
//
//   govde      bolum bos govdeyle aciliyor; metin sayfada yaziliyor.
//   ust bolum  bolumler duz, ic ice gecmiyor (ADR-0036 madde 3).
//              Derinlik sayfa icinde ara baslikla saglaniyor.
export function AddSectionDialog({ noteId, sections, onClose, onDone }) {
  const current = sections || [];

  const [title, setTitle] = useState("");

  // hedef, yeni bölümün kaçıncı BÖLÜM olacağı (0 tabanlı). Varsayılan
  // sona eklemek.
  const [target, setTarget] = useState(current.length);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e) {
    e.preventDefault();
    setErr("");

    // İstemci doğrulaması güvenlik sınırı DEĞİL — sunucu da aynı
    // kontrolleri yapıyor (ADR-0027 kural 21). Amaç gereksiz ağ turu
    // önlemek ve hatayı kullanıcının yanında göstermek.
    if (!title.trim()) {
      setErr("Bölüm adı yaz");
      return;
    }

    setBusy(true);
    try {
      const added = await sectionsApi.create(noteId, title.trim());

      // ARAYA EKLEME: sunucu sona ekledi, şimdi hedefe taşınıyor.
      // Sona ekleniyorsa taşıma HİÇ YAPILMIYOR — gereksiz bir tur
      // olurdu.
      if (target < current.length && added?.id) {
        await sectionsApi.reorder(noteId, added.id, target);
      }

      await onDone();
    } catch (ex) {
      // Pencere KAPANMIYOR: kapanırsa kullanıcı yazdığını kaybeder ve
      // neyin yanlış olduğunu okuyamaz. Bölüm sayısı sınırı da bu
      // yoldan geliyor ve sebebi burada okunuyor.
      setErr(ex.message);
    } finally {
      setBusy(false);
    }
  }

  // numbered, "kaçıncı sayfa olsun" listesi.
  //
  // SAYFA numarasıyla yazılıyor, bölüm sırasıyla değil: kullanıcı sol
  // rayda ve sayfa başlığında sayfa numarası görüyor (not birinci
  // sayfa, ADR-0036 madde 2) ve burada başka bir sayı görmesi kafa
  // karıştırırdı.
  const numbered = withNumbers(current);
  const options = numbered.map((s) => ({
    value: s.number - 2, // 0 tabanlı bölüm sırası
    tag: `${s.number}. sayfa — şu an: ${s.title}`,
  }));
  options.push({
    value: current.length,
    tag:
      current.length === 0
        ? "2. sayfa (notun ilk bölümü)"
        : `${current.length + 2}. sayfa (sona)`,
  });

  return (
    <Sheet title="Bölüm Ekle" onClose={onClose}>
      <form onSubmit={submit} className="space-y-3">
        <p className="text-sm leading-6 text-muted">
          Bölüm notun ayrı bir sayfası olur. Metnini sayfanın kendisinde
          yazarsın.
        </p>

        <input
          className={field}
          placeholder="Bölüm adı"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          aria-label="Bölüm adı"
          // Sunucudaki sınırın istemci karşılığı: not adıyla aynı
          // (domain → MaxSectionTitleRunes). Kural sunucuda; bu yalnız
          // kutuyu sınırlamak için.
          maxLength={200}
          autoFocus
        />

        <div>
          <p className="mb-1 text-xs text-muted">Sıra</p>
          <select
            className={field}
            value={target}
            onChange={(ev) => setTarget(Number(ev.target.value))}
            aria-label="Sıra"
          >
            {options.map((s) => (
              <option key={s.value} value={s.value}>
                {s.tag}
              </option>
            ))}
          </select>
        </div>

        {err && <p className="text-sm text-red-700">{err}</p>}

        <div className="flex justify-end gap-2 pt-1">
          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
          <button className={btn} disabled={busy}>
            Ekle
          </button>
        </div>
      </form>
    </Sheet>
  );
}
