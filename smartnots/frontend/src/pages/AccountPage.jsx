// Hesap sayfası: kullanıcının kim olduğu, defterinin büyüklüğü ve
// şifresini değiştirmesi (`account-management` spec'i).
//
// AYRI SAYFA, defterin üstünde açılan bir katman DEĞİL. Etiket ve arama
// katmanları defterin içinde bir yere götürüyor, bu sayfa götürmüyor:
// kapsamı defter değil HESAP. Katman olsaydı arkasında duran notun bir
// anlamı olmazdı.

import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";

import { auth } from "../api/auth.js";
import { notes as notesApi } from "../api/notes.js";
import { useAuth } from "../auth/useAuth.js";
import { PasswordField } from "../ui/PasswordField.jsx";
import { btn, btnSoft, field } from "../ui.js";

// Şifre sınırları sunucudakiyle aynı. İstemci doğrulaması bir GÜVENLİK
// SINIRI DEĞİL — sunucu her şeyi yeniden doğruluyor. Amacı kullanıcıyı
// boşuna sunucuya gidip gelmekten kurtarmak.
const MIN_PASSWORD = 10;
const MAX_PASSWORD = 72;

// Ad sınırları da sunucudakiyle aynı (domain.ValidateDisplayName).
const MIN_NAME = 2;
const MAX_NAME = 50;

// GORUNUMLER, sol menünün satırları.
//
// Dizi olarak duruyor, iki ayrı düğme olarak değil: menü satırı eklemek
// bir satır veri eklemek olsun, iki yerde kod çoğaltmak değil.
const VIEWS = [
  { anahtar: "bilgiler", name: "Kullanıcı bilgileri" },
  { anahtar: "ozet", name: "Defter özeti" },
];

export function AccountPage() {
  const { user } = useAuth();
  const navigate = useNavigate();

  // AÇILIŞTA KULLANICI BİLGİLERİ. Özet bir istek atıyor; açılışta o
  // gelseydi sayfa her açıldığında bir bekleme yaşanırdı, oysa kimlik
  // bilgisi zaten elimizde.
  const [gorunum, setGorunum] = useState("bilgiler");

  return (
    <div className="min-h-screen bg-paper">
      <header className="flex items-center gap-3 border-b border-line bg-white px-5 py-3">
        {/* DEFTERE DÖN sayfanın İÇİNDE, tarayıcının geri düğmesine
            bırakılmadı: hesap sayfasına menüden gelindiğinde geri
            düğmesi çalışıyor ama adresi doğrudan açan kullanıcının
            geri gideceği bir yer yok. */}
        <button type="button" onClick={() => navigate("/")} className={btnSoft}>
          ← Deftere dön
        </button>
        <h1 className="text-lg tracking-tight">Hesap ayarları</h1>
      </header>

      <div className="mx-auto flex max-w-4xl flex-col gap-4 p-4 sm:flex-row">
        {/* SOL MENÜ. Dar ekranda üste geçiyor (`flex-col`): yan yana
            kalsaydı iki kolon da okunmayacak kadar daralırdı. */}
        <nav aria-label="Hesap bölümleri" className="shrink-0 sm:w-56">
          <ul className="flex gap-1 sm:flex-col">
            {VIEWS.map((g) => (
              <li key={g.anahtar} className="flex-1">
                <button
                  type="button"
                  aria-current={gorunum === g.anahtar ? "page" : undefined}
                  onClick={() => setGorunum(g.anahtar)}
                  className={
                    "w-full rounded-2xl px-3 py-2 text-left text-sm " +
                    (gorunum === g.anahtar
                      ? "bg-accentSoft text-accent"
                      : "text-muted hover:bg-mist")
                  }
                >
                  {g.name}
                </button>
              </li>
            ))}
          </ul>
        </nav>

        <main className="min-w-0 flex-1">
          {gorunum === "bilgiler" ? <Bilgiler user={user} /> : <Summary />}
        </main>
      </div>
    </div>
  );
}

// Bilgiler, kullanıcı bilgileri görünümü: ad, e-posta ve şifre
// değiştirme.
function Bilgiler({ user }) {
  return (
    <div className="space-y-4">
      <section className="rounded-2xl border border-line bg-white p-5">
        <h2 className="mb-3 text-sm font-medium text-ink">
          Kullanıcı bilgileri
        </h2>

        <NameRow user={user} />

        <div className="mt-4">
          <p className="text-xs text-muted">E-posta</p>
          <p className="text-ink">{user?.email || "—"}</p>

          {/* E-POSTA DEĞİŞTİRME YOK ve bu bir eksiklik değil, bir karar.
              Adres hesabın kimliği: doğrulama kodu oraya gidiyor, şifre
              sıfırlama oradan yürüyor. Değiştirilebilseydi yeni adresin
              de doğrulanması, eskisine haber verilmesi ve iki adres
              arasında bir geçiş penceresi tutulması gerekirdi — şifre
              değiştirmekten büyük bir iş.

              AD İSE DEĞİŞEBİLİYOR, çünkü ad bir kimlik doğrulama bilgisi
              değil: hiçbir akış ona dayanmıyor, yalnız ekranda görünen
              bir etiket. */}
          <p className="mt-1 text-xs text-muted">
            E-posta adresi hesabın kimliği ve id sayfadan değiştirilemez.
          </p>
        </div>
      </section>

      <PasswordChange />
    </div>
  );
}

// AdSatiri, görünen adı gösterir ve düzenlemeye açar.
//
// İKİ HÂLİ VAR: okuma ve düzenleme. Kutu hep açık dursaydı sayfa bir
// forma dönerdi ve kullanıcı "bir şey değiştirmem mi gerekiyor" diye
// düşünürdü. Okuma hâlinde sayfa bilgi veriyor, düzenleme kullanıcının
// istediği an açtığı bir şey.
function NameRow({ user }) {
  const { changeDisplayName } = useAuth();

  const [duzenleniyor, setDuzenleniyor] = useState(false);
  const [name, setAd] = useState("");
  const [err, setHata] = useState("");
  const [notice, setBildirim] = useState("");
  const [calisiyor, setCalisiyor] = useState(false);

  function ac() {
    // Kutu MEVCUT adla doluyor: boş açılsaydı kullanıcı küçük bir
    // düzeltme için adını baştan yazmak zorunda kalırdı.
    setAd(user?.displayName || "");
    setHata("");
    setBildirim("");
    setDuzenleniyor(true);
  }

  function vazgec() {
    setDuzenleniyor(false);
    setHata("");
  }

  async function kaydet(e) {
    e.preventDefault();
    setHata("");

    const temiz = name.trim();
    if (temiz.length < MIN_NAME || temiz.length > MAX_NAME) {
      setHata(`Ad en az ${MIN_NAME}, en çok ${MAX_NAME} karakter olmalı.`);
      return;
    }

    setCalisiyor(true);
    try {
      await changeDisplayName(temiz);
      setDuzenleniyor(false);
      setBildirim("Adın değişti.");
    } catch (ex) {
      // FORM AÇIK KALIYOR: kullanıcı yazdığını düzeltip tekrar denemeli.
      setHata(ex.message || "Ad değiştirilemedi.");
    } finally {
      setCalisiyor(false);
    }
  }

  if (!duzenleniyor) {
    return (
      <div>
        <p className="text-xs text-muted">Ad</p>
        <div className="flex items-center gap-2">
          <p className="min-w-0 flex-1 truncate text-ink">
            {user?.displayName || "—"}
          </p>
          <button
            type="button"
            onClick={ac}
            className="rounded-xl px-2 py-1 text-xs text-accent hover:bg-mist"
          >
            Değiştir
          </button>
        </div>
        {notice && (
          <p role="status" className="mt-1 text-xs text-muted">
            {notice}
          </p>
        )}
      </div>
    );
  }

  return (
    <form onSubmit={kaydet}>
      <label className="block space-y-1">
        <span className="text-xs text-muted">Ad</span>
        <input
          className={field}
          value={name}
          onChange={(e) => setAd(e.target.value)}
          autoFocus
        />
      </label>

      {err && (
        <p role="alert" className="mt-1 text-sm text-red-700">
          {err}
        </p>
      )}

      <div className="mt-2 flex gap-2">
        <button type="submit" className={btn} disabled={calisiyor}>
          {calisiyor ? "Kaydediliyor…" : "Kaydet"}
        </button>
        <button type="button" className={btnSoft} onClick={vazgec}>
          Vazgeç
        </button>
      </div>
    </form>
  );
}

// SifreDegistirme, mevcut şifreyle yeni şifreyi alan form.
function PasswordChange() {
  const [current, setMevcut] = useState("");
  const [next, setYeni] = useState("");
  const [tekrar, setTekrar] = useState("");

  const [notice, setBildirim] = useState("");
  const [err, setHata] = useState("");
  const [calisiyor, setCalisiyor] = useState(false);

  async function gonder(e) {
    e.preventDefault();
    setHata("");
    setBildirim("");

    if (!current) {
      setHata("Mevcut şifrenizi girin.");
      return;
    }
    if (next.length < MIN_PASSWORD || next.length > MAX_PASSWORD) {
      setHata(
        `Şifre en az ${MIN_PASSWORD}, en çok ${MAX_PASSWORD} karakter olmalı.`,
      );
      return;
    }

    // ŞİFRE TEKRARI SUNUCUYA GİTMİYOR: eşitlik bir istemci doğrulaması.
    if (next !== tekrar) {
      setHata("Yeni şifreler eşleşmiyor.");
      return;
    }

    setCalisiyor(true);
    try {
      await auth.changePassword({
        currentPassword: current,
        newPassword: next,
      });

      // FORM TEMİZLENİYOR: dolu kalsaydı ekranda üç şifre kutusu
      // dolu dururdu ve kullanıcı işlemin olup olmadığını anlamazdı.
      setMevcut("");
      setYeni("");
      setTekrar("");
      setBildirim(
        "Şifreniz değişti. Diğer cihazlardaki oturumlarınız kapatıldı.",
      );
    } catch (ex) {
      // FORM AÇIK KALIYOR: kullanıcı yanlış girdiği alanı düzeltip
      // tekrar deneyebilmeli (spec → "form açık kalır").
      setHata(ex.message || "Şifre değiştirilemedi.");
    } finally {
      setCalisiyor(false);
    }
  }

  return (
    <section className="rounded-2xl border border-line bg-white p-5">
      <h2 className="mb-1 text-sm font-medium text-ink">Şifre değiştir</h2>
      <p className="mb-3 text-xs leading-5 text-muted">
        Şifre değişince id tarayıcı açık kalır; diğer cihazlardaki oturumlarınız
        kapanır.
      </p>

      {/* KURALLAR FORMUN BAŞINDA, hata mesajında değil.
          Önce yalnız reddedildikten sonra söyleniyordu: kullanıcı şifresini
          yazıyor, gönderiyor, "en az 10 karakter" uyarısını görüyor ve
          baştan yazıyordu. Kural baştan görünürse o tur hiç yaşanmıyor. */}
      <div
        role="note"
        className="mb-3 rounded-2xl bg-amber-50 px-3 py-2.5 text-xs leading-5 text-amber-900"
      >
        <p className="font-medium">Yeni şifre kuralları</p>
        <ul className="mt-1 list-disc space-y-0.5 pl-4">
          <li>
            En az {MIN_PASSWORD}, en çok {MAX_PASSWORD} karakter
          </li>
          <li>Harf, rakam ve işaret serbest — zorunlu bir karışım yok</li>
          <li>İki şifre alanı birbiriyle aynı olmalı</li>
        </ul>
      </div>

      <form onSubmit={gonder} className="space-y-3">
        <PasswordField
          tag="Mevcut şifre"
          name="currentPassword"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setMevcut(e.target.value)}
        />

        <PasswordField
          tag="Yeni şifre"
          name="password"
          autoComplete="new-password"
          value={next}
          onChange={(e) => setYeni(e.target.value)}
        />

        <PasswordField
          tag="Yeni şifre tekrar"
          name="passwordRepeat"
          autoComplete="new-password"
          value={tekrar}
          onChange={(e) => setTekrar(e.target.value)}
        />

        {notice && (
          <p role="status" className="text-sm leading-6 text-ink">
            {notice}
          </p>
        )}
        {err && (
          <p role="alert" className="text-sm leading-6 text-red-700">
            {err}
          </p>
        )}

        <button type="submit" className={btn} disabled={calisiyor}>
          {calisiyor ? "Değiştiriliyor…" : "Şifremi değiştir"}
        </button>
      </form>
    </section>
  );
}

// SAYILAR, özet görünümünün satırları. Sıra sabit ve veriden geliyor;
// dört ayrı kutu elle yazılsaydı biri eklendiğinde dört yer değişirdi.
const COUNTS = [
  { anahtar: "notes", name: "Not" },
  { anahtar: "topics", name: "Konu başlığı" },
  { anahtar: "annotations", name: "Açıklama" },
  { anahtar: "tags", name: "Etiket" },
];

// Ozet, defter özeti görünümü.
function Summary() {
  const [sayilar, setSayilar] = useState(null);
  const [err, setHata] = useState("");

  useEffect(() => {
    let iptal = false;

    notesApi
      .summary()
      .then((d) => {
        if (!iptal) setSayilar(d);
      })
      .catch((ex) => {
        // HATA GÖSTERİLİYOR, sıfır değil: sıfır göstermek kullanıcıya
        // defterinin boşaldığını söylerdi.
        if (!iptal) setHata(ex.message || "Özet alınamadı.");
      });

    // Görünüm değişince istek karşılıksız kalıyor; iptal bayrağı
    // ayrılmış bileşene durum yazılmasını engelliyor.
    return () => {
      iptal = true;
    };
  }, []);

  return (
    <section className="rounded-2xl border border-line bg-white p-5">
      <h2 className="mb-1 text-sm font-medium text-ink">Defter özeti</h2>
      <p className="mb-4 text-xs leading-5 text-muted">
        Sayılar defterin tamamını kapsar; ekranda açık olan konu başlığıyla
        sınırlı değildir.
      </p>

      {err && (
        <p role="alert" className="text-sm text-red-700">
          {err}
        </p>
      )}

      {!err && !sayilar && <p className="text-sm text-muted">Yükleniyor…</p>}

      {sayilar && (
        <dl className="grid grid-cols-2 gap-3">
          {COUNTS.map((s) => (
            <div key={s.anahtar} className="rounded-2xl bg-mist px-4 py-3">
              <dt className="text-xs text-muted">{s.name}</dt>
              <dd className="text-2xl tracking-tight text-ink">
                {sayilar[s.anahtar] ?? 0}
              </dd>
            </div>
          ))}
        </dl>
      )}
    </section>
  );
}
