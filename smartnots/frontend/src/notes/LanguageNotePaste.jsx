// Dil notu yapıştırma alanı: açıklama kutusunun içinde durur.

import { useState } from "react";

import { btnSoft, field, ghost } from "../ui.js";
import { SCHEMAS, SCHEMA_SENTENCE } from "./languagePrompt.js";

// LanguageNotePaste, dil modelinden dönen cevabı alır.
//
// PROMPT KUTUSUNDA DEĞİL, BURADA. İki iş aynı anda olmuyor: promptu
// alıp uygulamadan çıkıyorsun, cevap dakikalar — bazen günler — sonra
// geliyor. Aynı kutuda durmaları, hiçbir zaman birlikte kullanılmayan
// iki alanı yan yana koymak demekti (11 design → karar 3).
//
// ŞEMA BURADA DA SORULUYOR. Ayrıştırmayı yapan sunucu hangi şemayı
// beklediğini bilmek zorunda ve prompt kutusu kapandıktan sonra o bilgi
// elimizde durmuyor. Var olan dil notu varsa onun şemasıyla
// başlıyor — kullanıcı aynı iplikte devam ediyor.
export function LanguageNotePaste({
  currentSchema,
  entryCount = 0,
  onAdd,
  onClose,
}) {
  const [schema, setSchema] = useState(currentSchema || SCHEMA_SENTENCE);
  const [text, setText] = useState("");
  const [err, setError] = useState("");
  const [running, setRunning] = useState(false);

  async function add() {
    setError("");
    if (!text.trim()) {
      setError("Dil modelinin verdiği cevabı yapıştır");
      return;
    }

    setRunning(true);
    try {
      await onAdd(schema, text);
      setText("");
      onClose();
    } catch (ex) {
      // Alan KAPANMIYOR: kapanırsa kullanıcı yapıştırdığını kaybeder.
      // Tanınmayan yapıştırmanın sebebi de bu yoldan okunuyor.
      setError(ex.message);
    } finally {
      setRunning(false);
    }
  }

  return (
    <div className="space-y-2 rounded-xl border border-threadLine bg-white/70 px-3.5 py-3">
      <p className="text-sm font-medium text-ink">
        Dil modelinin verdiği cevabı buraya yapıştır
      </p>

      {/* KÜMÜLATİF DAVRANIŞI YAZIYORUZ.
          Kullanıcı "ikinci cevabı yapıştırınca birincisi gider mi" diye
          soruyor — haklı bir soru, çünkü yapıştırma EKLEMİYOR, dil
          notunun tamamını yeniden yazıyor. Cevap şu: dil modeli her
          turda bütün kayıtları yeniden verdiği için yeni JSON eskileri
          de taşıyor. Bunu ekranın söylemesi gerekiyor. */}
      <p className="text-xs leading-5 text-muted">
        {entryCount > 0
          ? `Sohbette art arda soru sorduysan, en SON cevabı yapıştır — ` +
            `o cevap önceki ${entryCount} soruyu da taşıyor ve hepsi burada ` +
            `görünmeye devam eder. Tek bir cevabı yapıştırırsan öncekiler yerini ona bırakır.`
          : "Sohbette art arda soru sorarsan her seferinde en son cevabı " +
            "yapıştır; o cevap önceki soruları da taşıyor ve hepsi burada birikir."}
      </p>

      <div className="flex flex-wrap items-center gap-2">
        <span className="text-xs text-muted">Şema:</span>
        {SCHEMAS.map((s) => (
          <button
            key={s.id}
            type="button"
            onClick={() => setSchema(s.id)}
            aria-pressed={schema === s.id}
            className={
              schema === s.id
                ? "rounded-lg border border-mark bg-mist px-2.5 py-1 text-xs font-medium text-mark"
                : "rounded-lg border border-stone-200 bg-white px-2.5 py-1 text-xs text-muted hover:border-mark"
            }
          >
            {s.name}
          </button>
        ))}
      </div>

      <textarea
        className={field + " h-28 font-mono text-xs"}
        value={text}
        placeholder="Cevabın tamamını yapıştır — JSON bloğu dahil"
        onChange={(e) => setText(e.target.value)}
      />
      <p className="text-xs leading-5 text-muted">
        Cevabın tamamını yapıştırabilirsin — Türkçe anlatımıyla birlikte.
        Uygulama içindeki JSON bloğunu kendisi buluyor.
      </p>

      {err && <p className="text-xs leading-5 text-red-700">{err}</p>}

      <div className="flex items-center gap-2">
        <button
          type="button"
          className={btnSoft}
          onClick={add}
          disabled={running}
        >
          {running ? "Ekleniyor…" : "Ekle"}
        </button>
        <button type="button" className={ghost} onClick={onClose}>
          Vazgeç
        </button>
      </div>
    </div>
  );
}
