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

// VIEWS, sol menünün satırları.
//
// Dizi olarak duruyor, iki ayrı düğme olarak değil: menü satırı eklemek
// bir satır veri eklemek olsun, iki yerde kod çoğaltmak değil.
const VIEWS = [
  { tabKey: "bilgiler", name: "Kullanıcı bilgileri" },
  { tabKey: "ozet", name: "Defter özeti" },
];

export function AccountPage() {
  const { user } = useAuth();
  const navigate = useNavigate();

  // AÇILIŞTA KULLANICI BİLGİLERİ. Özet bir istek atıyor; açılışta o
  // gelseydi sayfa her açıldığında bir bekleme yaşanırdı, oysa kimlik
  // bilgisi zaten elimizde.
  const [view, setView] = useState("bilgiler");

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
              <li key={g.tabKey} className="flex-1">
                <button
                  type="button"
                  aria-current={view === g.tabKey ? "page" : undefined}
                  onClick={() => setView(g.tabKey)}
                  className={
                    "w-full rounded-2xl px-3 py-2 text-left text-sm " +
                    (view === g.tabKey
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
          {view === "bilgiler" ? <Details user={user} /> : <Summary />}
        </main>
      </div>
    </div>
  );
}

// Details, kullanıcı bilgileri görünümü: ad, e-posta ve şifre
// değiştirme.
function Details({ user }) {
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

// NameRow, görünen adı gösterir ve düzenlemeye açar.
//
// İKİ HÂLİ VAR: okuma ve düzenleme. Kutu hep açık dursaydı sayfa bir
// forma dönerdi ve kullanıcı "bir şey değiştirmem mi gerekiyor" diye
// düşünürdü. Okuma hâlinde sayfa bilgi veriyor, düzenleme kullanıcının
// istediği an açtığı bir şey.
function NameRow({ user }) {
  const { changeDisplayName } = useAuth();

  const [editing, setEditing] = useState(false);
  const [name, setName] = useState("");
  const [err, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [running, setRunning] = useState(false);

  function open() {
    // Kutu MEVCUT adla doluyor: boş açılsaydı kullanıcı küçük bir
    // düzeltme için adını baştan yazmak zorunda kalırdı.
    setName(user?.displayName || "");
    setError("");
    setNotice("");
    setEditing(true);
  }

  function dismiss() {
    setEditing(false);
    setError("");
  }

  async function save(e) {
    e.preventDefault();
    setError("");

    const clean = name.trim();
    if (clean.length < MIN_NAME || clean.length > MAX_NAME) {
      setError(`Ad en az ${MIN_NAME}, en çok ${MAX_NAME} karakter olmalı.`);
      return;
    }

    setRunning(true);
    try {
      await changeDisplayName(clean);
      setEditing(false);
      setNotice("Adın değişti.");
    } catch (ex) {
      // FORM AÇIK KALIYOR: kullanıcı yazdığını düzeltip tekrar denemeli.
      setError(ex.message || "Ad değiştirilemedi.");
    } finally {
      setRunning(false);
    }
  }

  if (!editing) {
    return (
      <div>
        <p className="text-xs text-muted">Ad</p>
        <div className="flex items-center gap-2">
          <p className="min-w-0 flex-1 truncate text-ink">
            {user?.displayName || "—"}
          </p>
          <button
            type="button"
            onClick={open}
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
    <form onSubmit={save}>
      <label className="block space-y-1">
        <span className="text-xs text-muted">Ad</span>
        <input
          className={field}
          value={name}
          onChange={(e) => setName(e.target.value)}
          autoFocus
        />
      </label>

      {err && (
        <p role="alert" className="mt-1 text-sm text-red-700">
          {err}
        </p>
      )}

      <div className="mt-2 flex gap-2">
        <button type="submit" className={btn} disabled={running}>
          {running ? "Kaydediliyor…" : "Kaydet"}
        </button>
        <button type="button" className={btnSoft} onClick={dismiss}>
          Vazgeç
        </button>
      </div>
    </form>
  );
}

// PasswordChange, mevcut şifreyle yeni şifreyi alan form.
function PasswordChange() {
  const [current, setExisting] = useState("");
  const [next, setNew] = useState("");
  const [again, setAgain] = useState("");

  const [notice, setNotice] = useState("");
  const [err, setError] = useState("");
  const [running, setRunning] = useState(false);

  async function send(e) {
    e.preventDefault();
    setError("");
    setNotice("");

    if (!current) {
      setError("Mevcut şifrenizi girin.");
      return;
    }
    if (next.length < MIN_PASSWORD || next.length > MAX_PASSWORD) {
      setError(
        `Şifre en az ${MIN_PASSWORD}, en çok ${MAX_PASSWORD} karakter olmalı.`,
      );
      return;
    }

    // ŞİFRE TEKRARI SUNUCUYA GİTMİYOR: eşitlik bir istemci doğrulaması.
    if (next !== again) {
      setError("Yeni şifreler eşleşmiyor.");
      return;
    }

    setRunning(true);
    try {
      await auth.changePassword({
        currentPassword: current,
        newPassword: next,
      });

      // FORM TEMİZLENİYOR: dolu kalsaydı ekranda üç şifre kutusu
      // dolu dururdu ve kullanıcı işlemin olup olmadığını anlamazdı.
      setExisting("");
      setNew("");
      setAgain("");
      setNotice(
        "Şifreniz değişti. Diğer cihazlardaki oturumlarınız kapatıldı.",
      );
    } catch (ex) {
      // FORM AÇIK KALIYOR: kullanıcı yanlış girdiği alanı düzeltip
      // tekrar deneyebilmeli (spec → "form açık kalır").
      setError(ex.message || "Şifre değiştirilemedi.");
    } finally {
      setRunning(false);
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

      <form onSubmit={send} className="space-y-3">
        <PasswordField
          tag="Mevcut şifre"
          name="currentPassword"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setExisting(e.target.value)}
        />

        <PasswordField
          tag="Yeni şifre"
          name="password"
          autoComplete="new-password"
          value={next}
          onChange={(e) => setNew(e.target.value)}
        />

        <PasswordField
          tag="Yeni şifre tekrar"
          name="passwordRepeat"
          autoComplete="new-password"
          value={again}
          onChange={(e) => setAgain(e.target.value)}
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

        <button type="submit" className={btn} disabled={running}>
          {running ? "Değiştiriliyor…" : "Şifremi değiştir"}
        </button>
      </form>
    </section>
  );
}

// COUNTS, özet görünümünün satırları. Sıra sabit ve veriden geliyor;
// dört ayrı kutu elle yazılsaydı biri eklendiğinde dört yer değişirdi.
const COUNTS = [
  { tabKey: "notes", name: "Not" },
  { tabKey: "topics", name: "Konu başlığı" },
  { tabKey: "annotations", name: "Açıklama" },
  { tabKey: "tags", name: "Etiket" },
];

// Summary, defter özeti görünümü.
function Summary() {
  const [counts, setCounts] = useState(null);
  const [err, setError] = useState("");

  useEffect(() => {
    let cancel = false;

    notesApi
      .summary()
      .then((d) => {
        if (!cancel) setCounts(d);
      })
      .catch((ex) => {
        // HATA GÖSTERİLİYOR, sıfır değil: sıfır göstermek kullanıcıya
        // defterinin boşaldığını söylerdi.
        if (!cancel) setError(ex.message || "Özet alınamadı.");
      });

    // Görünüm değişince istek karşılıksız kalıyor; iptal bayrağı
    // ayrılmış bileşene durum yazılmasını engelliyor.
    return () => {
      cancel = true;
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

      {!err && !counts && <p className="text-sm text-muted">Yükleniyor…</p>}

      {counts && (
        <dl className="grid grid-cols-2 gap-3">
          {COUNTS.map((s) => (
            <div key={s.tabKey} className="rounded-2xl bg-mist px-4 py-3">
              <dt className="text-xs text-muted">{s.name}</dt>
              <dd className="text-2xl tracking-tight text-ink">
                {counts[s.tabKey] ?? 0}
              </dd>
            </div>
          ))}
        </dl>
      )}
    </section>
  );
}
