// Sunucuya giden her isteğin tek geçtiği yer. Oturum sönmesini
// karşılayan dal burada (ADR-0029, design → karar 12).

// Bu dosya JETONA HİÇ DOKUNMUYOR ve dokunamaz: jeton HttpOnly çerezde,
// JavaScript onu okuyamıyor. Tek yaptığı isteğe `credentials: "include"`
// koymak — tarayıcı çerezi kendisi ekliyor (ADR-0027 kural 30).

const BASE = "/api/v1";

// onSessionLost, oturum tamamen düştüğünde çağrılan geri çağrı.
// AuthProvider kuruluyor; burada tutulmasının sebebi, 401 dalının tek
// merkezde olması (spec → "İstemci oturum sönmesini tek yerde karşılar").
let onSessionLost = () => {};

export function setSessionLostHandler(fn) {
  onSessionLost = typeof fn === "function" ? fn : () => {};
}

// refreshInFlight, DEVAM EDEN yenileme sözü (promise).
//
// TEK UÇUŞLU YENİLEME ZORUNLU. Sebebi mekanik: yenileme jetonu her
// kullanımda dönüyor, kullanılan kayıt "kullanıldı" diye işaretleniyor ve
// işaretli bir jeton ikinci kez gelirse sunucu bunu HIRSIZLIK sayıp o
// hesabın BÜTÜN oturumlarını düşürüyor.
//
// Aynı anda beş istek 401 alsa ve beşi birden yenileme gönderse, ilki
// jetonu işaretler, ikincisi işaretli jetonla gelir ve kullanıcı kendi
// kendini attırır. Yani önlem alınmazsa NORMAL KULLANIM oturumu düşürüyor
// (design → karar 12).
let refreshInFlight = null;

// ApiError, sunucudan dönen hatayı taşır.
//
// code makine okur (istemci ona göre davranır), message insan okur
// (kullanıcıya gösterilir) — ADR-0014.
export class ApiError extends Error {
  constructor(status, code, message) {
    super(message || defaultMessage(status));
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

// varsayilanMesaj, sunucu bir mesaj GÖNDEREMEDİĞİNDE gösterilecek yazı.
//
// Buraya düşmek, yanıtın bizim hata gövdemiz OLMADIĞI anlamına geliyor:
// uygulama yeniden başlıyor ve vekil sunucu 502 veriyordur, ya da araya
// giren bir katman kendi HTML hata sayfasını döndürmüştür.
//
// Önce tek bir "istek başarısız" yazıyordu ve bu yanlıştı: kullanıcı
// şifresini yanlış yazdığını mı yoksa sunucunun kapalı olduğunu mu
// anlayacağını bilemiyordu. İkisi FARKLI şeyler — birinde yazdığını
// düzeltmesi, ötekinde beklemesi gerekiyor.
function defaultMessage(status) {
  if (status === 0) {
    return "Sunucuya ulaşılamadı. Bağlantını kontrol edip tekrar dene.";
  }
  if (status >= 500) {
    return "Sunucu şu an yanıt veremiyor. Birazdan tekrar dene.";
  }
  if (status === 401 || status === 403) {
    return "Bu işlem için yetkin yok.";
  }
  return "İstek tamamlanamadı. Tekrar dene.";
}

// KIMLIK_UCLARI, 401'i "oturum söndü" DİYE OKUNMAYACAK uçlar.
//
// Bu uçlarda 401, kullanıcının yazdığı bilginin yanlış olduğunu söylüyor —
// oturumun öldüğünü değil. Zaten oturum açmak için çağrılıyorlar.
//
// Ayrım olmasaydı: başka bir sekmede oturumu açıkken giriş sayfasında
// şifresini yanlış yazan kullanıcı için istemci yenileme isteği atardı.
// Yenileme jetonu TEK KULLANIMLIK ve dönüyor; işaretli bir jeton ikinci kez
// gelirse sunucu bunu hırsızlık sayıp o hesabın BÜTÜN oturumlarını düşürüyor
// (ADR-0029). Yani bir yazım hatası, çalışan oturumu da düşürebilirdi.
//
// Üstelik yenileme başarısız olduğunda `onSessionLost()` çağrılıyor: hiç
// oturumu olmayan bir ziyaretçi, şifresini yanlış yazdığı için "oturumunuz
// doldu" uyarısı görüyordu.
const IDENTITY_PATHS = [
  "/auth/login",
  "/auth/register",
  "/auth/refresh",
  "/auth/password-reset",
  "/auth/password-reset-codes",
  "/auth/verification-codes",
];

function isIdentityPath(path) {
  return IDENTITY_PATHS.includes(path);
}

async function send(path, options = {}) {
  // DOSYA GÖNDERİLİRKEN `Content-Type` ELLE YAZILMIYOR.
  //
  // `multipart/form-data` başlığının içinde bir SINIR (boundary)
  // dizesi var ve onu tarayıcı üretiyor. Başlık elle yazılırsa sınır
  // eksik kalıyor ve sunucu gövdeyi hiç çözemiyor — hata da
  // "istekte dosya yok" diye görünüyor, yani sebebi göstermiyor.
  const isFile =
    typeof FormData !== "undefined" && options.body instanceof FormData;

  const init = {
    ...options,
    // Çerezin isteğe eklenmesini sağlayan tek satır. Olmazsa tarayıcı
    // oturum çerezini göndermez ve her istek 401 alır.
    credentials: "include",
    headers: {
      ...(isFile ? {} : { "Content-Type": "application/json" }),
      ...(options.headers || {}),
    },
  };
  return fetch(BASE + path, init);
}

async function parse(res) {
  if (res.status === 204) return null;
  const text = await res.text();
  if (!text) return null;
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

// refreshOnce, yenilemeyi tek uçuşlu olarak çalıştırır.
//
// Devam eden bir yenileme varsa yenisini BAŞLATMIYOR, var olanı
// bekletiyor. Biten söz temizleniyor ki sonraki sönme yeniden
// deneyebilsin.
function refreshOnce() {
  if (refreshInFlight) return refreshInFlight;

  refreshInFlight = send("/auth/refresh", { method: "POST" })
    .then((res) => res.ok)
    .catch(() => false)
    .finally(() => {
      refreshInFlight = null;
    });

  return refreshInFlight;
}

// request, bir isteği gönderir ve gerekirse oturumu bir kez yeniler.
//
// retry parametresi SONSUZ DÖNGÜ ENGELİ: yenileme isteğinin kendisi 401
// alırsa tekrar denenmiyor. Denenseydi sönmüş bir oturum sunucuya sonsuz
// yenileme isteği gönderirdi.
//
// HER 401 yenileme denemesi tetikliyor, yalnız "süresi doldu" kodu değil.
// Sebebi deneyle bulundu: erişim çerezi jetonla AYNI anda sönüyor ve
// söndüğü an tarayıcı onu HİÇ GÖNDERMİYOR. Sunucu o zaman "jeton geldi
// ama süresi dolmuş" değil, "hiç jeton yok" diyor — yani auth.no_session.
// Yenileme yalnız auth.session_expired koduna bağlansaydı tarayıcıda
// sessiz yenileme HİÇ çalışmaz, kullanıcı on beş dakikada bir giriş
// ekranına düşerdi.
//
// Bedeli: hiç girmemiş bir ziyaretçi için açılışta bir fazladan istek.
// Doğru çalışan bir oturumun yanında bu ucuz.
export async function request(path, options = {}, retry = true) {
  let res;
  try {
    res = await send(path, options);
  } catch {
    // fetch AĞA HİÇ ÇIKAMADIĞINDA fırlatıyor: sunucu kapalı, ağ yok ya da
    // isim çözülemedi. Durum kodu yok, bu yüzden 0 veriyoruz.
    //
    // Yakalanmasaydı kullanıcıya tarayıcının İngilizce "Failed to fetch"
    // yazısı görünürdü.
    throw new ApiError(0, "network.unreachable", "");
  }

  if (res.status === 401 && retry && !isIdentityPath(path)) {
    const yenilendi = await refreshOnce();
    if (yenilendi) {
      // İstek tekrarlanıyor; bu kez retry kapalı.
      res = await send(path, options);
    }
    if (res.status === 401) {
      onSessionLost();
    }
  }

  const data = await parse(res);
  if (!res.ok) {
    throw new ApiError(res.status, data?.code, data?.message);
  }
  return data;
}

// resetForTests, testlerin uçuştaki yenilemeyi temizlemesi için.
// Üretim kodundan çağrılmıyor.
export function resetForTests() {
  refreshInFlight = null;
  onSessionLost = () => {};
}
