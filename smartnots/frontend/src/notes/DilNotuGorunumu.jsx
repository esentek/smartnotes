// Dil notunun çizimi: baş kutuları, kayıtlar ve gruplar.

// ALAN_ADLARI, şema alanının kullanıcıya görünen adı.
//
// Türkçe adlar BURADA, kod adları sunucuda. Sözlük ikisini eşliyor:
// saklanan alan adları İngilizce (ADR-0024), kullanıcının gördüğü ad
// Türkçe.
const ALAN_ADLARI = {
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
export function DilNotuGorunumu({ form }) {
  if (!form) return null;

  const sira =
    form.fieldOrder && form.fieldOrder.length > 0 ? form.fieldOrder : [];

  return (
    <div className="space-y-2.5">
      {sira.map((alan) => (
        <AlanKutusu key={alan} alan={alan} form={form} />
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
function AlanKutusu({ alan, form }) {
  const govde = alanGovdesi(alan, form);
  if (!govde) return null;

  return (
    <div className="rounded-xl border border-threadLine bg-white px-3.5 py-2.5">
      {/* ALAN ADI ARA BAŞLIK GİBİ: altı çizili ve iki nokta ile bitiyor.
          Önce küçük, büyük harfli, soluk bir etiketti; o hâlde kutunun
          başlığı mı yoksa içeriğin bir parçası mı olduğu okunmuyordu.
          Altı çizgi ve iki nokta "bundan sonrası bunun karşılığı"
          diyor. */}
      <p className="mb-1.5 font-label text-[0.875rem] font-semibold text-mark underline decoration-mark/40 decoration-2 underline-offset-4">
        {ALAN_ADLARI[alan] || alan}:
      </p>
      {govde}
    </div>
  );
}

// alanGovdesi, alanın türüne göre gövdesini üretir; boşsa null.
function alanGovdesi(alan, form) {
  switch (alan) {
    case "otherSenses":
      return liste(form.otherSenses);

    case "examples":
      return ornekler(form.examples);

    case "words":
      return sozcukler(form.words);

    default: {
      const deger = form[alan];
      if (!deger || !String(deger).trim()) return null;
      return <Metin>{deger}</Metin>;
    }
  }
}

function liste(degerler) {
  if (!degerler || degerler.length === 0) return null;
  return (
    <ul className="space-y-0.5">
      {degerler.map((d, i) => (
        <li key={i} className="font-content text-[0.9375rem] leading-[1.6]">
          {d}
        </li>
      ))}
    </ul>
  );
}

function ornekler(degerler) {
  if (!degerler || degerler.length === 0) return null;
  return (
    <ul className="space-y-1.5">
      {degerler.map((o, i) => (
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

function sozcukler(degerler) {
  if (!degerler || degerler.length === 0) return null;
  return (
    <ul className="space-y-0.5">
      {degerler.map((s, i) => (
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
  const kayitlar = form.entries || [];
  if (kayitlar.length === 0) return null;

  const gruplar = form.groups || [];
  const gruplanan = new Set();
  for (const g of gruplar) {
    for (const s of g.questions || []) gruplanan.add(s);
  }
  const kalanlar = kayitlar.filter((k) => !gruplanan.has(k.question));

  return (
    <div className="space-y-3 pt-0.5">
      {gruplar.map((g, i) => (
        <div key={i}>
          <p className="mb-1.5 font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-mark">
            {g.title}
          </p>
          <div className="space-y-2">
            {(g.questions || [])
              .map((s) => kayitlar.find((k) => k.question === s))
              .filter(Boolean)
              .map((k, j) => (
                <Kayit key={j} kayit={k} />
              ))}
          </div>
        </div>
      ))}

      {kalanlar.length > 0 && (
        <div className="space-y-2">
          {gruplar.length > 0 && (
            <p className="font-label text-[0.75rem] font-semibold uppercase tracking-[0.11em] text-muted">
              Gruplanmamış
            </p>
          )}
          {kalanlar.map((k, i) => (
            <Kayit key={i} kayit={k} />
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
function Kayit({ kayit }) {
  return (
    <div className="rounded-xl border border-threadLine bg-white px-3.5 py-2.5">
      {kayit.title && (
        <p className="mb-1 font-label text-[0.875rem] font-semibold text-mark underline decoration-mark/40 decoration-2 underline-offset-4">
          {kayit.title}
        </p>
      )}
      <p className="mb-1.5 font-content text-[0.875rem] italic leading-[1.55] text-muted">
        {kayit.question}
      </p>
      <Metin>{kayit.answer}</Metin>
    </div>
  );
}

// Metin, düz metni satır sonlarını koruyarak basar.
function Metin({ children }) {
  return (
    <p className="whitespace-pre-wrap font-content text-[0.9375rem] leading-[1.65] text-ink">
      {children}
    </p>
  );
}
