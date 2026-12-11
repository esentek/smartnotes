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
    super(message || "istek başarısız");
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

async function send(path, options = {}) {
  // DOSYA GÖNDERİLİRKEN `Content-Type` ELLE YAZILMIYOR.
  //
  // `multipart/form-data` başlığının içinde bir SINIR (boundary)
  // dizesi var ve onu tarayıcı üretiyor. Başlık elle yazılırsa sınır
  // eksik kalıyor ve sunucu gövdeyi hiç çözemiyor — hata da
  // "istekte dosya yok" diye görünüyor, yani sebebi göstermiyor.
  const dosyaMi = typeof FormData !== "undefined" && options.body instanceof FormData;

  const init = {
    ...options,
    // Çerezin isteğe eklenmesini sağlayan tek satır. Olmazsa tarayıcı
    // oturum çerezini göndermez ve her istek 401 alır.
    credentials: "include",
    headers: {
      ...(dosyaMi ? {} : { "Content-Type": "application/json" }),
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
  let res = await send(path, options);

  if (res.status === 401 && retry && path !== "/auth/refresh") {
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
