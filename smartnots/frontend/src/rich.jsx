// ROL:     DRIVING ADAPTER
//          Kullanıcı metnini biçimli olarak çizen bileşen. HTML METNİ
//          ÜRETMİYOR: metni React elemanlarına AYRIŞTIRIYOR
//          (ADR-0021, ADR-0027 kural 16-17).
// KALIP:   Interpreter (GoF, davranışsal)

// Neden böyle yazıldı: ilk sürümde bu bileşen metni HTML metnine çevirip
// React'in ham HTML basma kapısından geçiriyordu. Kullanıcının yazdığı
// <img onerror=...> gibi bir şey o yoldan tarayıcıda ÇALIŞIYORDU ve
// paylaşım yoluyla başka hesaplara geçiyordu — gerçek bir depolanmış XSS
// açığıydı.
//
// Buradaki ayrıştırıcı hiçbir noktada HTML metni üretmiyor. React, metin
// düğümlerini otomatik olarak kaçırıyor (escape), dolayısıyla kullanıcının
// yazdığı etiket etiket olarak değil METİN olarak görünüyor.

// Satır içi desenler. Sıra önemli: bağlantı kalın yazıdan önce bakılıyor
// ki bağlantı metnindeki yıldızlar bağlantıyı bölmesin.
const BAGLANTI = /\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g;
const KALIN = /\*\*(.+?)\*\*/g;

export function Rich({ text }) {
  const govde = String(text || "");
  const video = youtube(govde) || vimeo(govde);

  return (
    <div>
      {govde.split("\n").map((satir, i) => (
        <p key={i} className="whitespace-pre-wrap">
          {satirCiz(satir)}
        </p>
      ))}
      {video && (
        <iframe
          className="mt-2 w-full aspect-video rounded-2xl"
          src={video}
          title="video"
          allowFullScreen
        />
      )}
    </div>
  );
}

// satirCiz, tek bir satırı React elemanlarına çevirir.
function satirCiz(satir) {
  // Liste işareti: "- " ile başlayan satır madde olarak gösteriliyor.
  let metin = satir;
  let onek = null;
  if (metin.startsWith("- ")) {
    onek = "• ";
    metin = metin.slice(2);
  }

  const parcalar = [];
  if (onek) parcalar.push(onek);

  let konum = 0;
  BAGLANTI.lastIndex = 0;

  let eslesme;
  while ((eslesme = BAGLANTI.exec(metin)) !== null) {
    if (eslesme.index > konum) {
      parcalar.push(...kalinCiz(metin.slice(konum, eslesme.index), parcalar.length));
    }
    const [tam, etiket, adres] = eslesme;

    // ŞEMA DENETİMİ: yalnız http ve https. javascript: ve data: adresleri
    // reddediliyor — "javascript:" taşıyan bir bağlantıya tıklamak kod
    // çalıştırmak demek (ADR-0027 kural 18).
    if (guvenliAdres(adres)) {
      parcalar.push(
        <a
          key={`b${eslesme.index}`}
          className="text-accent"
          href={adres}
          target="_blank"
          // noopener: açılan sayfa window.opener üzerinden bu sayfayı
          // yönlendiremesin. noreferrer: hangi sayfadan gelindiği
          // sızmasın (ADR-0027 kural 19).
          rel="noopener noreferrer"
        >
          {etiket}
        </a>
      );
    } else {
      // Güvensiz şema: bağlantı DEĞİL, düz metin olarak gösteriliyor.
      parcalar.push(tam);
    }
    konum = eslesme.index + tam.length;
  }

  if (konum < metin.length) {
    parcalar.push(...kalinCiz(metin.slice(konum), parcalar.length));
  }

  return parcalar;
}

// kalinCiz, **...** desenini <strong> elemanına çevirir.
function kalinCiz(metin, offset) {
  const out = [];
  let konum = 0;
  KALIN.lastIndex = 0;

  let eslesme;
  while ((eslesme = KALIN.exec(metin)) !== null) {
    if (eslesme.index > konum) out.push(metin.slice(konum, eslesme.index));
    out.push(<strong key={`k${offset}-${eslesme.index}`}>{eslesme[1]}</strong>);
    konum = eslesme.index + eslesme[0].length;
  }
  if (konum < metin.length) out.push(metin.slice(konum));
  return out;
}

// guvenliAdres, bağlantı şemasının kabul edilebilir olduğunu söyler.
function guvenliAdres(adres) {
  const s = String(adres).trim().toLowerCase();
  return s.startsWith("http://") || s.startsWith("https://");
}

// youtube ve vimeo, TANINAN DESENDEN kimlik çıkarıp sabit şablona
// yerleştiriyor. Kullanıcı metni iframe adresine doğrudan GEÇMİYOR:
// geçseydi istediği sayfayı sayfamızın içine gömebilirdi
// (ADR-0027 kural 20).
export function youtube(text) {
  const m = String(text).match(
    /(?:youtube\.com\/watch\?v=|youtu\.be\/)([A-Za-z0-9_-]{1,20})/
  );
  return m ? "https://www.youtube.com/embed/" + m[1] : null;
}

export function vimeo(text) {
  const m = String(text).match(/vimeo\.com\/(\d{1,20})/);
  return m ? "https://player.vimeo.com/video/" + m[1] : null;
}
