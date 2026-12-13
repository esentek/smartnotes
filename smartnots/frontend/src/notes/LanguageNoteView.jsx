// Dil notunun çizimi: baş kutuları, kayıtlar ve gruplar.

// ALAN_ADLARI, şema alanının kullanıcıya görünen adı.
//
// Türkçe adlar BURADA, kod adları sunucuda. Sözlük ikisini eşliyor:
// saklanan alan adları İngilizce (ADR-0024), kullanıcının gördüğü ad
// Türkçe.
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

// DilNotuGorunumu, bir dil notunu çizer.
//
// HİÇBİR YERDE HTML ÇİZİLMİYOR. İçerik güvenilmeyen kaynaktan geliyor
// (kullanıcının dil modeli) ve alanlar düz metin; React metni zaten
// kaçırarak basıyor, satır sonları `whitespace-pre-wrap` ile korunuyor
// (ADR-0021).
export function LanguageNoteView({ form }) {
  if (!form) return null;

  const order =
    form.fieldOrder && form.fieldOrder.length > 0 ? form.fieldOrder : [];

  return (
    <div className="space-y-2.5">
      {order.map((field) => (
        <FieldBox key={field} field={field} form={form} />
      ))}

      <Kuyruk form={form} />
    </div>
  );
}

// AlanKutusu, tek bir baş alanını kendi kutusunda çizer.
//
// BOŞ ALAN HİÇ ÇİZİLMİYOR: eksik alan için boş kutu göstermek,
// kullanıcıya "burada bir şey olmalıydı" dedirtirdi. Yapıştırılan çıktı
// dil modelinden geliyor ve her alanı taşımayabilir.
function FieldBox({ field, form }) {
  const body = fieldBody(field, form);
  if (!body) return null;

  return (
    <div className="rounded-xl border border-threadLine bg-white px-3.5 py-2.5">
      {/* ALAN ADI ARA BAŞLIK GİBİ: altı çizili ve iki nokta ile bitiyor.
          Önce küçük, büyük harfli, soluk bir etiketti; o hâlde kutunun
          başlığı mı yoksa içeriğin bir parçası mı olduğu okunmuyordu.
          Altı çizgi ve iki nokta "bundan sonrası bunun karşılığı"
          diyor. */}
      <p className="mb-1.5 font-label text-[0.875rem] font-semibold text-mark underline decoration-mark/40 decoration-2 underline-offset-4">
        {FIELD_NAMES[field] || field}:
      </p>
      {body}
    </div>
  );
}

// alanGovdesi, alanın türüne göre gövdesini üretir; boşsa null.
function fieldBody(field, form) {
  switch (field) {
    case "otherSenses":
      return list(form.otherSenses);

    case "examples":
      return ornekler(form.examples);

    case "words":
      return words(form.words);

    default: {
      const value = form[field];
      if (!value || !String(value).trim()) return null;
      return <Text>{value}</Text>;
    }
  }
}

function list(values) {
  if (!values || values.length === 0) return null;
  return (
    <ul className="space-y-0.5">
      {values.map((d, i) => (
        <li key={i} className="font-content text-[0.9375rem] leading-[1.6]">
          {d}
        </li>
      ))}
    </ul>
  );
}

function ornekler(values) {
  if (!values || values.length === 0) return null;
  return (
    <ul className="space-y-1.5">
      {values.map((o, i) => (
        <li key={i}>
          <p className="font-content text-[0.9375rem] leading-[1.6] text-ink">
            {o.text}
          </p>
          {o.translation && (
            <p className="font-content text-[0.875rem] leading-[1.55] text-muted">
              {o.translation}
            </p>
          )}
        </li>
      ))}
    </ul>
  );
}

function words(values) {
  if (!values || values.length === 0) return null;
  return (
    <ul className="space-y-0.5">
      {values.map((s, i) => (
        <li key={i} className="font-content text-[0.9375rem] leading-[1.6]">
          <span className="font-medium text-mark">{s.word}</span>
          {s.sense && <span className="text-muted"> — {s.sense}</span>}
        </li>
      ))}
    </ul>
  );
}

// Kuyruk, soru-cevap kayıtlarını gruplarıyla birlikte çizer.
//
// GRUPLAR ÖNCE, gruplanmamışlar sonra. Grup içindeki kayıtlar
// KRONOLOJİK sırada kalıyor: anlama sırayla biriktiği için grup içinde
// sıra bozulmuyor (11 design → karar 11).
function Kuyruk({ form }) {
  const entries = form.entries || [];
  if (entries.length === 0) return null;

  const gruplar = form.groups || [];
  const gruplanan = new Set();
  for (const g of gruplar) {
    for (const s of g.questions || []) gruplanan.add(s);
  }
  const remaining = entries.filter((k) => !gruplanan.has(k.question));

  return (
    <div className="space-y-3 pt-0.5">
      {gruplar.map((g, i) => (
        <div key={i}>
          <p className="mb-1.5 font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-mark">
            {g.title}
          </p>
          <div className="space-y-2">
            {(g.questions || [])
              .map((s) => entries.find((k) => k.question === s))
              .filter(Boolean)
              .map((k, j) => (
                <Entry key={j} entry={k} />
              ))}
          </div>
        </div>
      ))}

      {remaining.length > 0 && (
        <div className="space-y-2">
          {gruplar.length > 0 && (
            <p className="font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-muted">
              Gruplanmamış
            </p>
          )}
          {remaining.map((k, i) => (
            <Entry key={i} entry={k} />
          ))}
        </div>
      )}
    </div>
  );
}

// Kayit, tek bir soru-cevap kaydı.
//
// SORU DA GÖRÜNÜYOR. Cevap tek başına çizilseydi kullanıcı üç ay sonra
// ipliği okuduğunda cevabın NEYE cevap olduğunu bilemezdi.
function Entry({ entry }) {
  return (
    <div className="rounded-xl border border-threadLine bg-white px-3.5 py-2.5">
      {entry.title && (
        <p className="mb-1 font-label text-[0.875rem] font-semibold text-mark underline decoration-mark/40 decoration-2 underline-offset-4">
          {entry.title}
        </p>
      )}
      <p className="mb-1.5 font-content text-[0.875rem] italic leading-[1.55] text-muted">
        {entry.question}
      </p>
      <Text>{entry.answer}</Text>
    </div>
  );
}

// Metin, düz metni satır sonlarını koruyarak basar.
function Text({ children }) {
  return (
    <p className="whitespace-pre-wrap font-content text-[0.9375rem] leading-[1.65] text-ink">
      {children}
    </p>
  );
}
