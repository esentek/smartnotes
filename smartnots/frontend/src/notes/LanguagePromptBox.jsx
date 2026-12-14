// Dil promptu kutusu: promptu üretir ve kopyalatır. Başka iş yapmaz.

import { useMemo, useState } from "react";

import { Sheet } from "../ui/Sheet.jsx";
import { btn, btnSoft, field, ghost } from "../ui.js";
import { SCHEMAS, buildPrompt, findSchema } from "./languagePrompt.js";

// LanguagePromptBox, dil notu için promptu kurar.
//
// YALNIZ PROMPT ÜRETİR. Cevap buraya değil, açıklama kutusundaki Dil
// notu parçasına yapıştırılıyor (11 design → karar 3).
//
// Önce ikisi aynı kutudaydı. Yanlış çıktı: promptu alıp uygulamadan
// çıkıyorsun, cevap dakikalar sonra geliyor — iki alan hiçbir zaman
// birlikte kullanılmıyordu. Dahası kutu ne iş yaptığını söyleyemiyordu;
// içinde hem "kopyala" hem "yapıştır" olunca hangisinin sırası olduğu
// okunmuyordu.
//
// ŞİMDİ TEK İŞLEM VAR: kopyala. Yanında bundan sonra ne yapılacağı
// yazıyor.
//
// İKİ ADIM:
//
//   uyari   dil notunun ne olduğunu ve prompt gerektiğini söyler
//   kutu    şema seçimi, iki alan, üretilen prompt, kopyala
//
// Uyarı adımı var çünkü dil notu, uygulamanın DIŞINDA bir adım
// gerektiren tek özellik. Diğer bütün kutular kendi içinde
// tamamlanıyor; bu tamamlanmıyor ve bunu ekranın söylemesi gerekiyor
// (11 design → karar 2).
export function LanguagePromptBox({
  selectedText,
  onClose,
  onCopied,
  onAnswerReady,
}) {
  const [step, setStep] = useState("uyari");
  const [schema, setSchema] = useState("");
  const [text, setText] = useState(selectedText || "");
  const [question, setQuestion] = useState("");
  const [copied, setCopied] = useState(false);
  const [err, setError] = useState("");

  const selected = findSchema(schema);

  const prompt = useMemo(
    () => buildPrompt(schema, text, question),
    [schema, text, question],
  );

  async function copy() {
    setError("");
    try {
      await navigator.clipboard.writeText(prompt);
      setCopied(true);
      onCopied();
    } catch {
      // Pano izni yoksa kullanıcı metni elle seçebilsin diye kutu
      // SEÇİLEBİLİR kalıyor; sessizce başarısız olmak, kopyalandı
      // sanıp aracına boş yapıştırmasına yol açardı.
      setError("Panoya kopyalanamadı. Metni elle seçip kopyalayabilirsin.");
    }
  }

  if (step === "uyari") {
    return (
      <Sheet title="Dil notu ekle" onClose={onClose}>
        <p className="text-sm leading-6 text-ink">
          Dil notu, bu cümleyi kendi yapay zeka sohbet aracında çözümletip
          sonucu buraya almanı sağlıyor. Uygulama hiçbir dil modeline
          bağlanmıyor.
        </p>
        <p className="text-sm leading-6 text-muted">
          Üç adım: burada bir <b>prompt</b> hazırlanıyor, sen onu kendi aracına
          yapıştırıyorsun, dönen cevabı da açıklama kutusundaki <b>Dil notu</b>{" "}
          bölümüne yapıştırıyorsun.
        </p>

        <div className="flex flex-wrap items-center gap-2 pt-1">
          <button type="button" className={btn} onClick={() => setStep("kutu")}>
            Promptu hazırla
          </button>

          {/* PROMPT ÜRETMEDEN YAPIŞTIRMA YOLU.
              Cevap günler önce alınmış olabilir; o durumda kullanıcıyı
              ihtiyacı olmayan bir prompt üretmeye zorlamak olmaz. */}
          <button type="button" className={btnSoft} onClick={onAnswerReady}>
            Cevabım hazır, yapıştıracağım
          </button>

          <button type="button" className={ghost} onClick={onClose}>
            Vazgeç
          </button>
        </div>
      </Sheet>
    );
  }

  return (
    <Sheet title="Dil promptu" onClose={onClose} wide>
      {/* ŞEMA SEÇİMİ EN ÜSTTE: alanların etiketleri ona göre değişiyor. */}
      <div>
        <p className="mb-1.5 font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-muted">
          Ne çözümleyeceksin
        </p>
        <div className="flex flex-wrap gap-2">
          {SCHEMAS.map((s) => (
            <button
              key={s.id}
              type="button"
              onClick={() => setSchema(s.id)}
              aria-pressed={schema === s.id}
              title={s.annotation}
              className={
                schema === s.id
                  ? "rounded-xl border border-mark bg-mist px-3 py-1.5 text-sm font-medium text-mark"
                  : "rounded-xl border border-stone-200 bg-white px-3 py-1.5 text-sm text-muted hover:border-mark"
              }
            >
              {s.name}
            </button>
          ))}
        </div>
      </div>

      {selected && (
        <>
          <div>
            <p className="mb-1 text-sm font-medium text-ink">
              {selected.textLabel}
            </p>
            <textarea
              className={field + " h-20"}
              value={text}
              placeholder={selected.textPlaceholder}
              onChange={(e) => setText(e.target.value)}
            />
          </div>

          <div>
            <p className="mb-1 text-sm font-medium text-ink">
              Sorun{" "}
              <span className="font-normal text-muted">
                — neyi anlamadığını yaz
              </span>
            </p>
            <textarea
              className={field + " h-16"}
              value={question}
              placeholder="burada ne demek istiyor?"
              onChange={(e) => setQuestion(e.target.value)}
            />
          </div>

          {prompt && (
            <div>
              <p className="mb-1 text-sm font-medium text-ink">
                Üretilen prompt
              </p>

              {/* SALT OKUNUR ve uyarılı: promptun gövdesi değiştirilirse
                  dönen çıktı tanınmayabilir. Seçilebilir kalıyor ki pano
                  izni olmayan tarayıcıda elle kopyalanabilsin. */}
              <textarea
                className={field + " h-40 font-mono text-xs"}
                value={prompt}
                readOnly
                aria-label="Üretilen prompt"
              />
              <p className="mt-1 text-xs leading-5 text-muted">
                Bu metni değiştirme — uygulama dönen cevabı tanımayabilir. Kendi
                cümleni yalnız <b>Sorun</b> kutusuna write.
              </p>
            </div>
          )}
        </>
      )}

      {err && <p className="text-sm leading-6 text-red-700">{err}</p>}

      {/* TEK İŞLEM, EN ALTTA. Yanında sıradaki adım yazılı: kutu
          kapandıktan sonra ne yapılacağını kullanıcının hatırlamasına
          bırakmıyoruz. */}
      <div className="space-y-2 border-t border-stone-200 pt-3">
        <div className="flex items-center gap-2">
          <button
            type="button"
            className={btn}
            onClick={copy}
            disabled={!prompt}
          >
            {copied ? "Kopyalandı" : "Promptu kopyala"}
          </button>
          <button type="button" className={ghost} onClick={onClose}>
            {copied ? "Kapat" : "Vazgeç"}
          </button>
        </div>

        <p className="text-xs leading-5 text-muted">
          {copied
            ? "Şimdi promptu kendi aracına yapıştır. Dönen cevabı buraya değil, açıklama kutusundaki Dil notu bölümüne yapıştıracaksın — kutuyu kapatınca orası açık gelecek."
            : "Kopyaladıktan sonra promptu kendi aracına vereceksin; dönen cevap açıklama kutusundaki Dil notu bölümüne yapıştırılıyor."}
        </p>
      </div>
    </Sheet>
  );
}
