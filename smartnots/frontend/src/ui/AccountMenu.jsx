// Şeridin sağ ucu: profil dairesi, kullanıcı adı ve ayarlar menüsü.
//
// Önce burada çıplak bir e-posta adresi ve bir "Çıkış" düğmesi
// duruyordu. İkisi de her ekranda görünüyordu ve şeridin sağını
// kullanıcının en seyrek ihtiyaç duyduğu iki şey dolduruyordu.
//
// Şimdi görünen şey KİM OLDUĞU; geri kalanı menünün içinde.

import { useEffect, useRef, useState } from "react";

import { THEMES, applyTheme, saveTheme, readTheme } from "./theme.js";

// initials, profil dairesinde görünen harfler.
//
// Gerçek bir profil resmi YOK: yükleme uçları yok ve bir avatar için
// resim deposu açmak bu işin on katı. Ad yoksa e-postanın ilk harfi
// kullanılıyor — daire hiçbir zaman boş kalmıyor.
export function initials(name, email) {
  const source = (name || "").trim();

  if (source) {
    const parts = source.split(/\s+/).filter(Boolean);
    const first = parts[0]?.[0] || "";
    const last = parts.length > 1 ? parts[parts.length - 1][0] : "";
    return (first + last).toLocaleUpperCase("tr");
  }

  return ((email || "?")[0] || "?").toLocaleUpperCase("tr");
}

// `kompakt`, şerit kapalıyken geçerli: ad gizleniyor ve daire ile
// dişli küçülüyor. Şeridin kapalı hâli ~36 piksel ve normal ölçüler
// oraya sığmıyor — ad zaten menünün içinde duruyor.
// onHesapAyarlari, hesap sayfasına götüren geri çağırma.
//
// BURADA <Link> YOK ve bu bilinçli: AccountMenu bir ui/ bileşeni, yani
// yönlendirmeyi bilmiyor. Link konsaydı bileşen bir Router'ın İÇİNDE
// olmak zorunda kalırdı ve tek başına çizilen testleri kırılırdı.
// Nereye gidileceğini çağıran taraf (Desk) biliyor.
export function AccountMenu({ user, onLogout, onAccountSettings, compact }) {
  const [open, setOpen] = useState(false);

  // temaAcik, tema listesinin açık olup olmadığı. Menü açılınca HER
  // ZAMAN kapalı başlıyor: menünün ilk hâli üç satır, tema isteyen
  // onu açıyor.
  const [themeOpen, setThemeOpen] = useState(false);

  // İKİ AYRI TEMA DURUMU.
  //
  //   kayitli    saklanmış olan — menü kapandığında geri dönülen yer
  //   onizleme   ekranda şu an duran — bir temaya tıklayınca değişiyor
  //
  // Tek durum olsaydı "denemek" ile "seçmek" aynı şey olurdu:
  // kullanıcı üçünü gezip vazgeçtiğinde en son tıkladığıyla kalırdı.
  const [saved, setSaved] = useState(() => readTheme());
  const [preview, setPreview] = useState(() => readTheme());

  const box = useRef(null);

  useEffect(() => {
    if (!open) return;

    function clickOutside(e) {
      if (box.current && !box.current.contains(e.target)) close();
    }
    function pressKey(e) {
      if (e.key === "Escape") close();
    }

    document.addEventListener("mousedown", clickOutside);
    document.addEventListener("keydown", pressKey);
    return () => {
      document.removeEventListener("mousedown", clickOutside);
      document.removeEventListener("keydown", pressKey);
    };
  }, [open]);

  // close, menüyü kapatır ve DENENEN TEMAYI GERİ ALIR.
  //
  // Uygulanmamış bir deneme ekranda kalsaydı kullanıcı sayfayı
  // yenileyene kadar seçmediği bir temaya bakardı.
  function close() {
    applyTheme(saved);
    setPreview(saved);
    setOpen(false);
    setThemeOpen(false);
  }

  // tryTheme, temayı yalnız ekrana uygular. Saklamıyor: menü açık
  // kalıyor ve kullanıcı üçünü arka arkaya görebiliyor.
  function tryTheme(value) {
    setPreview(applyTheme(value));
  }

  // confirmTheme, denenen temayı kalıcı yapar ve menüyü kapatır.
  function confirmTheme() {
    setSaved(saveTheme(preview));
    setOpen(false);
    setThemeOpen(false);
  }

  const name = (user?.displayName || "").trim();
  const email = user?.email || "";

  return (
    <div className="relative shrink-0" ref={box}>
      <div className="flex items-center gap-2">
        {/* PROFİL DAİRESİ VE AD TEK DÜĞMEDE DEĞİL: daire ve ad kimlik
            bilgisi, menüyü açan şey dişli. İkisi aynı düğme olsaydı
            adın üstüne gelen imleç "buraya tıklanır" derdi ve
            tıklanınca ne olacağı belirsizdi. */}
        <span
          aria-hidden="true"
          className={
            "flex shrink-0 items-center justify-center rounded-full " +
            "bg-accentSoft font-label font-bold tracking-[0.02em] text-accent " +
            (compact ? "h-6 w-6 text-[0.625rem]" : "h-8 w-8 text-[0.6875rem]")
          }
        >
          {initials(name, email)}
        </span>

        {/* Ad DAR EKRANDA ve ŞERİT KAPALIYKEN GİZLİ: ortadaki arama
            kutusu daralmasın, kapalı şerit de şişmesin. Kim olduğu
            daireden ve menüden okunuyor. */}
        {!compact && (
          <span className="hidden max-w-[10rem] truncate text-sm text-ink sm:inline">
            {name || email}
          </span>
        )}

        <button
          type="button"
          aria-label="Ayarlar"
          aria-expanded={open}
          aria-haspopup="menu"
          onClick={() => (open ? close() : setOpen(true))}
          className={
            "flex shrink-0 items-center justify-center rounded-xl " +
            "border border-line text-muted " +
            (compact ? "h-6 w-6" : "h-8 w-8") +
            " " +
            (open ? "bg-card" : "bg-white hover:bg-card")
          }
        >
          {/* Dişli INLINE SVG: ikon yazı tipi yok ve emoji yazı
              tipinden yazı tipine değişiyor.

              DİŞLERİ OLAN BİR ÇARK. Önce ortada bir daire ve çevresine
              ışınlar çizilmişti — dişli değil AMPUL ya da GÜNEŞ gibi
              duruyordu, yani "aydınlatma" ya da "karanlık tema" diyen
              bir ikon. Dişlinin okunması için dışının düz değil loblu
              olması gerekiyor. */}
          <svg
            width={compact ? 13 : 16}
            height={compact ? 13 : 16}
            viewBox="0 0 24 24"
            aria-hidden="true"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
            <circle cx="12" cy="12" r="3" />
          </svg>
        </button>
      </div>

      {open && (
        <div
          role="menu"
          // SAĞA hizalı: düğme şeridin sağ ucunda, sola hizalı açılsa
          // menü ekranın dışına taşardı.
          className="absolute right-0 z-20 mt-1.5 w-64 rounded-2xl border border-line bg-white py-2 shadow-xl"
        >
          {/* E-POSTA EN ÜSTTE VE TIKLANAMAZ: bir eylem değil, "hangi
              hesaptasın" sorusunun cevabı. Düğme gibi çizilseydi
              tıklanınca bir şey olmasını beklerdi. */}
          <div className="px-3 pb-2">
            {name && <p className="truncate text-sm text-ink">{name}</p>}
            <p className="truncate text-xs text-muted">{email}</p>
          </div>

          <div className="my-1 h-px bg-line" />

          {/* HESAP AYARLARI TEMADAN ÖNCE: menüdeki sıra ihtiyaç
              sıklığına göre değil KAPSAMA göre — hesabın kendisi
              görünümünden önce gelir. */}
          <button
            type="button"
            role="menuitem"
            onClick={() => {
              close();
              onAccountSettings?.();
            }}
            className="flex w-full items-center px-3 py-2 text-left text-sm hover:bg-card"
          >
            Hesap ayarları
          </button>

          <button
            type="button"
            role="menuitem"
            aria-expanded={themeOpen}
            onClick={() => setThemeOpen((v) => !v)}
            className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm hover:bg-card"
          >
            <span className="flex-1">Tema ayarları</span>
            <span aria-hidden="true" className="text-xs text-muted">
              {themeOpen ? "▾" : "▸"}
            </span>
          </button>

          {themeOpen && (
            <div role="group" aria-label="Tema">
              {THEMES.map((t) => {
                const viewed = t.value === preview;
                return (
                  <button
                    key={t.value}
                    type="button"
                    role="menuitemradio"
                    aria-checked={viewed}
                    onClick={() => tryTheme(t.value)}
                    className={
                      "flex w-full items-start gap-2 py-1.5 pl-3 pr-3 text-left hover:bg-card " +
                      (viewed ? "text-accent" : "")
                    }
                  >
                    <span aria-hidden="true" className="w-4 shrink-0 text-sm">
                      {viewed ? "✓" : ""}
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block text-sm">
                        {t.name}
                        {t.value === saved && (
                          <span className="ml-1.5 text-xs text-muted">
                            (şu anki)
                          </span>
                        )}
                      </span>
                      {/* İpucu: ad tek başına hangi palet olduğunu
                          söylemiyor. */}
                      <span className="block text-xs text-muted">{t.hint}</span>
                    </span>
                  </button>
                );
              })}

              {/* UYGULA, tema listesinin ALTINDA.
                  Yukarıdaki tıklamalar temayı yalnız DENİYOR; kalıcı
                  yapan şey bu düğme. Menü denemeden kapanırsa önceki
                  temaya dönülüyor.

                  Denenen tema zaten kayıtlıysa düğme KAPALI: basacak
                  bir şey yok ve açık durması "henüz uygulanmadı"
                  izlenimi verirdi. */}
              <div className="px-3 pb-1 pt-2">
                <button
                  type="button"
                  onClick={confirmTheme}
                  disabled={preview === saved}
                  className={
                    "w-full rounded-xl bg-accent px-3 py-2 text-sm text-white " +
                    "hover:opacity-90 disabled:opacity-40"
                  }
                >
                  Uygula
                </button>
              </div>
            </div>
          )}

          <div className="my-1 h-px bg-line" />

          <button
            type="button"
            role="menuitem"
            onClick={() => {
              close();
              onLogout();
            }}
            // ÇIKIŞ AYRI ZEMİNDE. Öteki girişler hesabın içinde bir
            // yere götürüyor; bu uygulamadan ÇIKARIYOR ve geri dönmek
            // yeniden giriş yapmayı gerektiriyor. Aynı beyaz zeminde
            // dursaydı yanlışlıkla tıklanan bir satır olurdu.
            //
            // Renk kırmızı ailesinden ama "hata" tonundan daha açık:
            // çıkış bir hata değil, geri alınması pahalı bir eylem.
            className={
              "flex w-full items-center px-3 py-2 text-left text-sm " +
              "bg-red-50 text-red-700 hover:bg-red-100"
            }
          >
            Çıkış
          </button>
        </div>
      )}
    </div>
  );
}
