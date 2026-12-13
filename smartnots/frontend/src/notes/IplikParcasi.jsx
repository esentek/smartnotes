// İpliğin bir parçası: açılıp kapanan başlık ve taşıma okları.

// PARCA_YUZEYI, parçanın zemini ve solundaki şerit.
//
// ÜÇÜ DE AYRI ZEMİN. Önce üçü de aynı açık griydi ve iplik tek bir uzun
// gri blok gibi okunuyordu — hangi yazının kime ait olduğu ayırt
// edilmiyordu. Zemin bunu söylüyor:
//
//   Etiketler    vurgu tonu    cümleye takılan adlar
//   Açıklamalar  BEYAZ         senin kendi yazın — temiz kâğıt
//   Dil notu     işaret tonu   DIŞARIDAN gelen içerik
//
// Tonlar paletten geliyor (`accentSoft`, `markSoft`), elle seçilmiş
// renk değil: üç temada da ayrı duruyorlar.
const PARCA_YUZEYI = {
  tags: "bg-accentSoft/60 border-l-accent",
  free: "bg-white border-l-line",
  form: "bg-markSoft border-l-mark",
};

// PARCA_YAZISI, parça başlığının rengi. Zeminle aynı aileden.
const PARCA_YAZISI = {
  tags: "text-accent",
  free: "text-muted",
  form: "text-mark",
};

// PARCA_CIZGISI, başlığın altındaki ortak çizginin rengi.
const PARCA_CIZGISI = {
  tags: "border-accent/30",
  free: "border-line",
  form: "border-mark/30",
};

// PARCA_ADLARI, parçanın kullanıcıya görünen adı.
export const PARCA_ADLARI = {
  tags: "Etiketler",
  free: "Açıklamalar",
  form: "Dil notu",
};

// IplikParcasi, tek bir parçayı başlığıyla ve taşıma oklarıyla çizer.
//
// TAŞIMA SÜRÜKLE-BIRAK DEĞİL, OK DÜĞMELERİ.
//
// Sürükle-bırak daha "doğal" görünüyor ama üç öğe için fazla: işaretçi
// olayları, dokunmatik desteği ve ekran okuyucu için ayrı bir klavye
// yolu gerektiriyor. Ok düğmesi `<button>`, yani klavyeyle ve ekran
// okuyucuyla kendiliğinden çalışıyor — ayrı bir erişilebilirlik yolu
// yazmaya gerek kalmıyor.
export function IplikParcasi({
  parca,
  sayi,
  ozet,
  acik,
  onAcKapa,
  ilkMi,
  sonMu,
  onYukari,
  onAsagi,
  children,
}) {
  const ad = PARCA_ADLARI[parca] || parca;

  // KAPANAMAYAN PARÇA: içinde hiç öğe yoksa kapanmanın anlamı yok ve
  // kapalı bir "Açıklamalar (0)" başlığı kullanıcıya içerik varmış gibi
  // görünürdü. Başlık yine duruyor — taşıma okları oradan geliyor.
  const kapanabilir = sayi > 0;
  const govdeAcik = !kapanabilir || acik;

  return (
    // PARÇALAR GÖRSEL OLARAK AYRI: her birinin kendi kutusu, kendi
    // zemini ve solunda renkli bir şerit var.
    //
    // Önce yalnız ince bir ayraç çizgisiyle ayrılıyorlardı ve üç parça
    // tek bir uzun liste gibi okunuyordu — özellikle dil notu ile
    // açıklamalar birbirine giriyordu. Şerit rengi parçayı tek bakışta
    // tanıtıyor.
    <section
      className={
        "rounded-xl border border-threadLine border-l-[4px] " +
        PARCA_YUZEYI[parca]
      }
    >
      <div className="flex items-center gap-1 px-2.5 py-1.5">
        {kapanabilir ? (
          <button
            type="button"
            onClick={onAcKapa}
            aria-expanded={acik}
            className={
              "flex items-center gap-1.5 rounded-lg px-1 py-0.5 font-label " +
              "text-[0.75rem] font-semibold uppercase tracking-[0.11em] " +
              "hover:opacity-80 " +
              PARCA_YAZISI[parca]
            }
          >
            <span aria-hidden="true" className="text-[0.625rem]">
              {acik ? "▼" : "▶"}
            </span>

            {/* TABAN HİZASI (`items-baseline`), ortalama DEĞİL.
                Parça adı 0.75rem, özet 0.9375rem olabiliyor; iki ayrı
                puntoyu ortadan hizalamak tabanlarını kaydırıyor ve ad
                bir tık aşağıda duruyordu. Taban hizası ikisini aynı
                çizgiye oturtuyor.

                ORTAK ALT ÇİZGİ ikisini tek başlık yapıyor: "DİL NOTU"
                ve ona verilen ad ayrı iki yazı gibi değil, bir arada
                okunuyor. */}
            <span
              className={
                "flex items-baseline gap-1.5 border-b-2 pb-[3px] " +
                PARCA_CIZGISI[parca]
              }
            >
              <span>{ad}</span>
              {/* ÖZET KAPALI BAŞLIKTA ZORUNLU: kapalı parçanın boş mu
                  dolu mu olduğu başka türlü anlaşılmıyor.
                  HAM SAYI DEĞİL, ANLAMLI METİN olabiliyor. Dil notunda
                  "(1)" yazmak hiçbir şey anlatmıyordu — bir açıklamada
                  zaten en fazla bir dil notu var. */}
              <span className="font-normal normal-case tracking-normal text-muted/90">
                {ozet || `(${sayi})`}
              </span>
            </span>
          </button>
        ) : (
          <p
            className={
              "px-1 py-0.5 font-label text-[0.75rem] font-semibold " +
              "uppercase tracking-[0.11em] " +
              PARCA_YAZISI[parca]
            }
          >
            <span
              className={
                "inline-flex items-baseline gap-1.5 border-b-2 pb-[3px] " +
                PARCA_CIZGISI[parca]
              }
            >
              <span>{ad}</span>
              {/* ÖZET BURADA DA: parça kapanamıyor diye bilgisiz
                  kalmamalı. Dil notu henüz yokken "— yapıştırma
                  bekliyor" tam burada yazıyor. */}
              {ozet && (
                <span className="font-normal normal-case tracking-normal text-muted/90">
                  {ozet}
                </span>
              )}
            </span>
          </p>
        )}

        <span className="flex-1" />

        <button
          type="button"
          onClick={onYukari}
          disabled={ilkMi}
          aria-label={ad + " parçasını yukarı taşı"}
          title="Yukarı taşı"
          className="rounded-lg px-1.5 py-0.5 text-xs text-muted hover:bg-white hover:text-mark disabled:cursor-not-allowed disabled:opacity-30"
        >
          ↑
        </button>
        <button
          type="button"
          onClick={onAsagi}
          disabled={sonMu}
          aria-label={ad + " parçasını aşağı taşı"}
          title="Aşağı taşı"
          className="rounded-lg px-1.5 py-0.5 text-xs text-muted hover:bg-white hover:text-mark disabled:cursor-not-allowed disabled:opacity-30"
        >
          ↓
        </button>
      </div>

      {govdeAcik && (
        <div className="border-t border-threadLine/70 px-3 py-2.5">
          {children}
        </div>
      )}
    </section>
  );
}

// tasi, bir diziyi verilen konumdan bir adım kaydırır.
export function tasi(dizi, konum, yon) {
  const hedef = konum + yon;
  if (konum < 0 || hedef < 0 || hedef >= dizi.length) return dizi;

  const kopya = [...dizi];
  [kopya[konum], kopya[hedef]] = [kopya[hedef], kopya[konum]];
  return kopya;
}
