// Oturum durumunun tek kaynağı. Üç değerli durum makinesi (spec →
// "İstemcide oturum durumu üç değerlidir").

import {
  createContext,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

import { auth } from "../api/auth.js";
import { setSessionLostHandler } from "../api/client.js";

// Durum makinesi:
//
//   checking  --/me 200-->  authenticated
//      |
//      +------/me 401-->  anonymous
//
// "Henüz bilmiyorum" AYRI bir durum. İki değerli bir bayrak, sunucudan
// yanıt gelmeden "girişsiz" kararı verir ve her sayfa yenilemesinde giriş
// ekranı bir an görünürdü.
export const AUTH_CHECKING = "checking";
export const AUTH_AUTHENTICATED = "authenticated";
export const AUTH_ANONYMOUS = "anonymous";

export const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [status, setStatus] = useState(AUTH_CHECKING);
  const [user, setUser] = useState(null);

  // expired, oturumun kendiliğinden sönüp sönmediğini söyler.
  //
  // Çıkış yapmakla oturumun sönmesi AYRI: birincisinde kullanıcı zaten
  // ne olduğunu biliyor, ikincisinde bilmiyor ve ona SÖYLENMESİ gerekiyor.
  // İstek sessizce düşmemeli (spec → "Yenileme de başarısız").
  const [expired, setExpired] = useState(false);

  // bootDone, ilk /me sorgusunun bitip bitmediğini tutar.
  //
  // Neden bir ref: açılış sorgusu da 401 alınca client.js yenileme deniyor
  // ve o da düşünce oturum kaybı bildiriyor. Ama hiç girmemiş bir
  // ziyaretçiye "oturumunuzun süresi doldu" demek yanlış — hiç oturum
  // açmamıştı. Bayrak, sönme uyarısını YALNIZCA açılıştan sonraki
  // kayıplara saklıyor.
  //
  // useRef, useState değil: değeri değişince yeniden çizime gerek yok ve
  // geri çağrının (callback) her zaman güncel değeri görmesi gerekiyor.
  const bootDone = useRef(false);

  const becomeAnonymous = useCallback((sessionExpired) => {
    setUser(null);
    setStatus(AUTH_ANONYMOUS);
    setExpired(Boolean(sessionExpired));
  }, []);

  // Açılışta kim olduğumuzu sunucuya soruyoruz.
  //
  // Kullanıcı bilgisi tarayıcıda SAKLANMIYOR: orada tutulan kopya yalan
  // söyleyebiliyor — oturum sunucuda silinmişse kopyada hâlâ "girişli"
  // yazıyor olur.
  //
  // Bu çağrı aynı zamanda sayfa yenilemesinden sonra oturumu KURTARIYOR:
  // erişim çerezi sönmüş olsa bile client.js bir kez yenileme deniyor ve
  // başarılı olursa kullanıcı giriş ekranını hiç görmüyor.
  useEffect(() => {
    let cancel = false;

    auth
      .me()
      .then((u) => {
        if (cancel) return;
        setUser(u);
        setStatus(AUTH_AUTHENTICATED);
      })
      .catch(() => {
        if (cancel) return;
        // Açılışta oturum yoksa bu bir "sönme" değil; uyarı gösterilmiyor.
        becomeAnonymous(false);
      })
      .finally(() => {
        bootDone.current = true;
      });

    return () => {
      cancel = true;
    };
  }, [becomeAnonymous]);

  // 401 dalı TEK MERKEZDE: client.js oturumu kurtaramadığında burayı
  // çağırıyor. Her bileşenin kendi 401 davranışını yazması, bir yerin
  // unutulması ve kullanıcının yazdığının sessizce kaybolması demekti.
  useEffect(() => {
    setSessionLostHandler(() => {
      // Açılış sorgusu sırasındaki kayıp "sönme" sayılmıyor: hiç girmemiş
      // ziyaretçiye süre dolduğunu söylemek yanlış olurdu.
      becomeAnonymous(bootDone.current);
    });
    return () => setSessionLostHandler(null);
  }, [becomeAnonymous]);

  const login = useCallback(async (email, password) => {
    const data = await auth.login(email, password);
    setUser(data.user);
    setStatus(AUTH_AUTHENTICATED);
    setExpired(false);
    return data.user;
  }, []);

  // register, kayıt tamamlanınca oturumu AÇIK bırakıyor: kullanıcı
  // yeniden giriş yapmak zorunda kalmıyor (spec → "Kayıttan sonra ana
  // sayfa").
  const register = useCallback(async (form) => {
    const data = await auth.register(form);
    setUser(data.user);
    setStatus(AUTH_AUTHENTICATED);
    setExpired(false);
    return data.user;
  }, []);

  const logout = useCallback(async () => {
    try {
      // SUNUCUYA gidiyor: yalnız tarayıcı durumunu temizlemek çıkış
      // değildir (ADR-0027 kural 11).
      await auth.logout();
    } finally {
      // Sunucu hata dönse bile yerel durum temizleniyor; kullanıcı
      // "çıkamadım" ekranında kalmasın.
      becomeAnonymous(false);
    }
  }, [becomeAnonymous]);

  const dismissExpired = useCallback(() => setExpired(false), []);

  // changeDisplayName, adı sunucuda değiştirip BURADAKİ kopyayı da
  // tazeler.
  //
  // Sağlayıcıda duruyor çünkü kullanıcı bilgisi burada yaşıyor ve şeridin
  // sağındaki ad da aynı kaynaktan besleniyor. Hesap sayfası kendi yerel
  // durumunu güncellese şeritteki ad eski kalır, kullanıcı sayfayı
  // yenileyene kadar iki farklı ad görürdü.
  const changeDisplayName = useCallback(async (displayName) => {
    const u = await auth.changeDisplayName(displayName);
    setUser(u);
    return u;
  }, []);

  const value = useMemo(
    () => ({
      status,
      user,
      expired,
      login,
      register,
      logout,
      dismissExpired,
      changeDisplayName,
    }),
    [
      status,
      user,
      expired,
      login,
      register,
      logout,
      dismissExpired,
      changeDisplayName,
    ],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
