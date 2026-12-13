// Dil notunun düzen düzenleyicisi: kutu sırası ve kayıt grupları.

import { useState } from "react";

import { btnSoft, field, ghost } from "../ui.js";
import { move } from "./ThreadPart.jsx";

const FIELD_NAMES = {
  text: "İngilizce",
  translation: "Türkçe",
  meaning: "Açıklama",
  sentence: "Cümle",
  sentenceTranslation: "Cümlenin Türkçesi",
  sense: "Anlamı",
  otherSenses: "Diğer anlamları",
  examples: "Örnekler",
  words: "Sözcükler",
  combined: "Birleşince",
};

// DilNotuDuzeni, kutu sırasını ve grupları düzenler.
//
// İKİSİ TEK YERDE ve TEK İSTEKTE yazılıyor: sunucuda da tek uç var
// ("formun düzeni"). Ayrı ayrı yazılsaydı birini kaydeden istek
// diğerini okumadan göndermek zorunda kalırdı.
//
// GRUP İÇİNDE KAYIT SIRALAMA YOK. Kullanıcının kendi gözlemi: anlama
// sırayla birikiyor, akışı okumak gerekiyor. Kayıtları tek tek dizmek
// o akışı bozardı; gruplama karışıklığı başlıklarla topluyor, sıra grup
// içinde korunuyor (11 design → karar 11).
export function LanguageNoteLayout({ form, onKaydet, onClose }) {
  const [name, setAd] = useState(form.label || "");
  const [order, setSira] = useState(form.fieldOrder || []);
  const [gruplar, setGruplar] = useState(() =>
    (form.groups || []).map((g) => ({
      title: g.title,
      questions: [...(g.questions || [])],
    })),
  );
  const [yeniGrup, setYeniGrup] = useState("");
  const [err, setHata] = useState("");
  const [calisiyor, setCalisiyor] = useState(false);

  const entries = form.entries || [];

  // grubuBul, bir kaydın hangi grupta olduğunu döner; yoksa -1.
  function findGroup(question) {
    return gruplar.findIndex((g) => g.questions.includes(question));
  }

  // kaydiTasi, kaydı bir gruba alır ya da gruptan çıkarır.
  //
  // BİR KAYIT EN FAZLA BİR GRUPTA: önce bütün gruplardan çıkarılıyor,
  // sonra hedefe ekleniyor. Sunucu da aynı kuralı uyguluyor.
  function moveEntry(question, hedef) {
    setGruplar((previous) => {
      const temiz = previous.map((g) => ({
        ...g,
        questions: g.questions.filter((s) => s !== question),
      }));
      if (hedef >= 0 && hedef < temiz.length) {
        temiz[hedef] = {
          ...temiz[hedef],
          questions: [...temiz[hedef].questions, question],
        };
      }
      return temiz;
    });
  }

  function grupEkle() {
    const name = yeniGrup.trim();
    if (!name) return;
    setGruplar((previous) => [...previous, { title: name, questions: [] }]);
    setYeniGrup("");
  }

  async function kaydet() {
    setHata("");
    setCalisiyor(true);
    try {
      // BOŞ GRUP GÖNDERİLMİYOR: sunucu zaten atıyor ama burada da
      // ayıklamak, kullanıcının gözünde kaybolan bir grup bırakmıyor.
      const dolu = gruplar.filter((g) => g.questions.length > 0);
      await onKaydet(name, order, dolu);
      onClose();
    } catch (ex) {
      setHata(ex.message);
    } finally {
      setCalisiyor(false);
    }
  }

  return (
    <div className="space-y-3 rounded-xl border border-mark/30 bg-mist/40 px-3.5 py-3">
      {/* NE OLDUĞUNU YAZIYORUZ.
          "Kutu sırası" ve "Grup aç" başlıkları tek başına hiçbir şey
          anlatmıyordu: kullanıcı kutuyu açıp "bu ne" diye soruyor. İki
          cümle, neyi neden değiştirdiğini söylüyor. */}
      <div className="border-b border-mark/20 pb-2.5">
        <p className="font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-mark">
          Düzen
        </p>
        <p className="mt-1 text-xs leading-5 text-muted">
          Burada <b>içerik değişmiyor</b>, yalnız nasıl dizildiği değişiyor.
          Kutuların sırasını kendi okuma sırana göre değiştirebilir,
          question-cevapları başlık altında toplayabilirsin. Verdiğin düzen
          saklanıyor ve next cevap yapıştırdığında korunuyor.
        </p>
      </div>

      <div>
        <p className="mb-1 font-label text-[0.6875rem] font-semibold uppercase tracking-[0.11em] text-muted">
          Adı
        </p>
        <p className="mb-1.5 text-xs leading-5 text-muted">
          Parça başlığında görünür. Boş bırakırsan şema ve kaç soru sorduğun
          yazar.
        </p>
        <input
          className={field}
          value={name}
          placeholder='örnek: "cluster of" kalıbı'
          maxLength={80}
          aria-label="Dil notunun adı"
          onChange={(e) => setAd(e.target.value)}
        />
      </div>

      <div className="border-t border-mark/20 pt-3">
        <p className="mb-1 font-label text-[0.6875rem] font-semibold uppercase tracking-[0.11em] text-muted">
          Kutu sırası
        </p>
        <p className="mb-1.5 text-xs leading-5 text-muted">
          Dil notunun üst kısmındaki kutular. Hangisine önce bakmak istiyorsan
          onu yukarı taşı.
        </p>
        <ul className="space-y-1">
          {order.map((field, i) => (
            <li key={field} className="flex items-center gap-1.5">
              <span className="flex-1 text-sm text-ink">
                {FIELD_NAMES[field] || field}
              </span>
              <button
                type="button"
                onClick={() => setSira(move(order, i, -1))}
                disabled={i === 0}
                aria-label={
                  (FIELD_NAMES[field] || field) + " kutusunu yukarı taşı"
                }
                className="rounded-lg px-1.5 py-0.5 text-xs text-muted hover:bg-mist hover:text-mark disabled:cursor-not-allowed disabled:opacity-30"
              >
                ↑
              </button>
              <button
                type="button"
                onClick={() => setSira(move(order, i, 1))}
                disabled={i === order.length - 1}
                aria-label={
                  (FIELD_NAMES[field] || field) + " kutusunu aşağı taşı"
                }
                className="rounded-lg px-1.5 py-0.5 text-xs text-muted hover:bg-mist hover:text-mark disabled:cursor-not-allowed disabled:opacity-30"
              >
                ↓
              </button>
            </li>
          ))}
        </ul>
      </div>

      {entries.length > 0 && (
        <div className="border-t border-threadLine pt-3">
          <p className="mb-1 font-label text-[0.6875rem] font-semibold uppercase tracking-[0.11em] text-muted">
            Kayıt grupları
          </p>
          <p className="mb-2 text-xs leading-5 text-muted">
            Art arda soru sordukça liste karışıyor: bir gramer, bir çeviri, bir
            anlam sorusu. <b>Grup aç</b> deyip bir başlık yazıyorsun (örnek:
            "Gramer"), sonra aşağıdaki listeden hangi soruların o başlığın
            altına gireceğini seçiyorsun. Grupların sırasını değiştirebilirsin;
            grup İÇİNDEKİ sıra kronolojik kalıyor, çünkü anlama sırayla
            birikiyor.
          </p>

          {gruplar.length > 0 && (
            <ul className="mb-2 space-y-1">
              {gruplar.map((g, i) => (
                <li key={i} className="flex items-center gap-1.5">
                  <span className="flex-1 text-sm font-medium text-mark">
                    {g.title}
                    <span className="font-normal text-muted">
                      {" "}
                      ({g.questions.length})
                    </span>
                  </span>
                  <button
                    type="button"
                    onClick={() => setGruplar(move(gruplar, i, -1))}
                    disabled={i === 0}
                    aria-label={g.title + " grubunu yukarı taşı"}
                    className="rounded-lg px-1.5 py-0.5 text-xs text-muted hover:bg-mist hover:text-mark disabled:cursor-not-allowed disabled:opacity-30"
                  >
                    ↑
                  </button>
                  <button
                    type="button"
                    onClick={() => setGruplar(move(gruplar, i, 1))}
                    disabled={i === gruplar.length - 1}
                    aria-label={g.title + " grubunu aşağı taşı"}
                    className="rounded-lg px-1.5 py-0.5 text-xs text-muted hover:bg-mist hover:text-mark disabled:cursor-not-allowed disabled:opacity-30"
                  >
                    ↓
                  </button>
                  {/* GRUBU KALDIRMAK KAYIT SİLMİYOR: kayıtlar
                      gruplanmamış listeye dönüyor. */}
                  <button
                    type="button"
                    onClick={() =>
                      setGruplar(gruplar.filter((_, j) => j !== i))
                    }
                    aria-label={g.title + " grubunu kaldır"}
                    title="Grubu kaldır — kayıtlar silinmez"
                    className="rounded-lg px-1.5 py-0.5 text-xs text-muted hover:bg-red-50 hover:text-red-700"
                  >
                    ✕
                  </button>
                </li>
              ))}
            </ul>
          )}

          <div className="mb-2.5 flex items-center gap-1.5">
            <input
              className={field + " flex-1"}
              value={yeniGrup}
              placeholder="Yeni grup başlığı — örnek: Gramer"
              onChange={(e) => setYeniGrup(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  grupEkle();
                }
              }}
            />
            <button type="button" className={btnSoft} onClick={grupEkle}>
              Grup aç
            </button>
          </div>

          <p className="mb-1 text-xs font-medium text-ink">
            Hangi question hangi grupta
          </p>
          <ul className="space-y-1.5">
            {entries.map((k, i) => (
              <li key={i} className="flex items-center gap-2">
                <span className="flex-1 truncate text-sm text-ink">
                  {k.title || k.question}
                </span>
                <select
                  className="rounded-lg border border-stone-200 bg-white px-2 py-1 text-xs text-ink"
                  value={findGroup(k.question)}
                  aria-label={(k.title || k.question) + " kaydının grubu"}
                  onChange={(e) =>
                    moveEntry(k.question, Number(e.target.value))
                  }
                >
                  <option value={-1}>Gruplanmamış</option>
                  {gruplar.map((g, j) => (
                    <option key={j} value={j}>
                      {g.title}
                    </option>
                  ))}
                </select>
              </li>
            ))}
          </ul>
        </div>
      )}

      {err && <p className="text-xs leading-5 text-red-700">{err}</p>}

      <div className="flex items-center gap-2 border-t border-threadLine pt-2.5">
        <button
          type="button"
          className={btnSoft}
          onClick={kaydet}
          disabled={calisiyor}
        >
          {calisiyor ? "Kaydediliyor…" : "Kaydet"}
        </button>
        <button type="button" className={ghost} onClick={onClose}>
          Vazgeç
        </button>
      </div>
    </div>
  );
}
