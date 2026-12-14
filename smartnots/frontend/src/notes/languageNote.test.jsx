// Dil notu arayüzünün testleri.
//
// Sınanan şey DAVRANIŞ: hangi uç çağrılıyor, adres ne taşıyor, ekranda
// ne görünüyor. Konum ve çizim jsdom'da ölçülemiyor (bak test/setup.js);
// o kontroller insanda.

import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { installFetch, ok } from "../test/fetchMock.js";
import { noteGate } from "./annotationGate.js";
import { LanguageNoteView } from "./LanguageNoteView.jsx";
import { ThreadView } from "./ThreadView.jsx";
import { SCHEMA_SENTENCE, SCHEMA_WORD, buildPrompt } from "./languagePrompt.js";

const A1 = "6512a1b2c3d4e5f6a7b8c9d0";

// SENTENCE_FORM, sunucudan dönen dil notunun gerçekçi hâli.
const SENTENCE_FORM = {
  schemaId: SCHEMA_SENTENCE,
  text: "aggregate is a cluster of domain objects",
  translation: "aggregate, alan nesnelerinin bir kümesidir",
  meaning: "Bir sınır içinde birlikte tutulan nesneler bütünü.",
  fieldOrder: ["text", "translation", "meaning"],
  entries: [
    { title: "of edatı", question: "neden of alıyor", answer: "ilgi kurar" },
  ],
};

const ENTRY = (extra = {}) => ({
  id: A1,
  selectedText: "aggregate is a cluster",
  turns: [],
  tags: [],
  ...extra,
});

// languageNoteTurn, iplikteki dil notu halkası.
const languageNoteTurn = (form = SENTENCE_FORM) => ({
  id: "t-form",
  seq: 1,
  kind: "form",
  form,
});

const freeTurn = (id = "t1") => ({
  id,
  seq: 2,
  kind: "free",
  payload: null,
});

function renderThread(extra = {}, props = {}) {
  return render(
    <ThreadView
      annotation={ENTRY(extra)}
      gate={noteGate("n1")}
      onClose={vi.fn()}
      onDrop={vi.fn()}
      onChanged={vi.fn()}
      {...props}
    />,
  );
}

let toClipboard = null;

// PANO TAKLİDİ userEvent.setup()'TAN SONRA kuruluyor.
//
// `userEvent.setup()` kendi pano taklidini `navigator.clipboard` üzerine
// yazıyor; önce kurulan taklit sessizce eziliyor ve test "kopyalanmadı"
// diyor. Sıra bu yönde olmak zorunda.
function stubClipboard(user) {
  toClipboard = vi.fn(async () => {});
  Object.defineProperty(navigator, "clipboard", {
    value: { ...navigator.clipboard, writeText: toClipboard },
    configurable: true,
  });
  return user;
}

beforeEach(() => {
  toClipboard = null;
});

afterEach(() => {
  vi.restoreAllMocks();
});

// --- Prompt üretimi (şablonun kendisi) ---

describe("prompt üretimi", () => {
  it("METİN BOŞKEN prompt üretilmiyor", () => {
    expect(buildPrompt(SCHEMA_SENTENCE, "", "sorum")).toBe("");
    expect(buildPrompt(SCHEMA_SENTENCE, "   ", "sorum")).toBe("");
  });

  it("CÜMLE ŞEMASI JSON biçimini ve kümülatif kuralı söylüyor", () => {
    const p = buildPrompt(
      SCHEMA_SENTENCE,
      "aggregate is a cluster",
      "ne demek",
    );

    expect(p).toContain('"schemaId": "sentence"');
    expect(p).toContain('"translation"');
    expect(p).toContain('"entries"');
    // Tazelemenin can damarı: eski kayıtlar kısaltılmamalı.
    expect(p).toMatch(/birebir kopyala/);
    expect(p).toContain("aggregate is a cluster");
    expect(p).toContain("ne demek");
  });

  it("KELİME ŞEMASI çok sözcüklü deyimi ayrıca soruyor", () => {
    const p = buildPrompt(SCHEMA_WORD, "cluster of", "");

    expect(p).toContain('"schemaId": "word"');
    expect(p).toContain('"words"');
    expect(p).toContain('"combined"');
    expect(p).toMatch(/TEK BAŞINA/);
  });

  it("PROMPT kalıcı talimat taşıyor — ayrı takip promptu gerekmiyor", () => {
    // Takip sorusu için ayrı bir prompt ÜRETİLMİYOR. Problemi bu satır
    // zaten çözüyor ve kullanıcı ikinci soruyu sohbet penceresinde
    // yazıyor, uygulamaya dönmüyor.
    const p = buildPrompt(SCHEMA_SENTENCE, "aggregate", "ne demek");

    expect(p).toMatch(/BÜTÜN cevaplarında bu biçimi kullan/);
    expect(p).toMatch(/Takip sorusu/);
  });
});

// --- Giriş noktası ---

describe("giriş noktası", () => {
  it("DİL NOTU EKLE ipliğin üst bandında, etiket eklenin yanında", () => {
    renderThread();

    expect(screen.getByText("Dil notu ekle")).toBeTruthy();
    expect(screen.getByText("Etiket ekle")).toBeTruthy();
  });

  it("DİL NOTU VARSA düğme YENİ PROMPT diyor", () => {
    renderThread({ turns: [languageNoteTurn()] });

    expect(screen.getByText("Yeni dil promptu")).toBeTruthy();
    expect(screen.queryByText("Dil notu ekle")).toBeNull();
  });

  it("ÖNCE UYARI çıkıyor, kutu değil", async () => {
    const user = userEvent.setup();
    renderThread();

    await user.click(screen.getByText("Dil notu ekle"));

    // Uyarı promptun neden gerektiğini söylüyor.
    expect(screen.getByText(/hiçbir dil modeline bağlanmıyor/)).toBeTruthy();
    expect(screen.getByText("Promptu hazırla")).toBeTruthy();
    // Kutunun alanları henüz yok.
    expect(screen.queryByText("Üretilen prompt")).toBeNull();
  });

  it("UYARIDAN VAZGEÇİLİNCE iplikte hiçbir şey oluşmuyor", async () => {
    const user = userEvent.setup();
    const onChanged = vi.fn();
    renderThread({}, { onChanged });

    await user.click(screen.getByText("Dil notu ekle"));
    await user.click(screen.getByText("Vazgeç"));

    expect(screen.queryByText("Promptu hazırla")).toBeNull();
    expect(onChanged).not.toHaveBeenCalled();
  });
});

// --- Prompt kutusu ---

describe("prompt kutusu", () => {
  const openBox = async (user, extra = {}) => {
    renderThread(extra);
    await user.click(
      screen.getByText(extra.turns ? "Yeni dil promptu" : "Dil notu ekle"),
    );
    await user.click(screen.getByText("Promptu hazırla"));
  };

  it("ŞEMA SEÇİLMEDEN alanlar çıkmıyor", async () => {
    const user = userEvent.setup();
    await openBox(user);

    expect(screen.getByText("Cümle")).toBeTruthy();
    expect(screen.getByText("Kelime / deyim")).toBeTruthy();
    expect(screen.queryByText("Anlamadığın cümle")).toBeNull();
  });

  it("ŞEMA SEÇİLİNCE o şemanın alanları açılıyor", async () => {
    const user = userEvent.setup();
    await openBox(user);

    await user.click(screen.getByText("Cümle"));
    expect(screen.getByText("Anlamadığın cümle")).toBeTruthy();

    await user.click(screen.getByText("Kelime / deyim"));
    expect(screen.getByText("Anlamadığın kelime ya da deyim")).toBeTruthy();
  });

  it("SEÇİLEN METİN kutuya hazır geliyor", async () => {
    const user = userEvent.setup();
    await openBox(user);
    await user.click(screen.getByText("Cümle"));

    const field = screen.getByPlaceholderText(
      "aggregate is a cluster of domain objects",
    );
    expect(field.value).toBe("aggregate is a cluster");
  });

  it("METİN BOŞKEN prompt gösterilmiyor", async () => {
    const user = userEvent.setup();
    await openBox(user);
    await user.click(screen.getByText("Cümle"));

    // Seçilen metin hazır geldiği için ÖNCE TEMİZLENİYOR.
    await user.clear(
      screen.getByPlaceholderText("aggregate is a cluster of domain objects"),
    );

    expect(screen.queryByText("Üretilen prompt")).toBeNull();
  });

  it("METİN YAZILINCA prompt beliriyor ve SALT OKUNUR", async () => {
    const user = userEvent.setup();
    await openBox(user);
    await user.click(screen.getByText("Cümle"));

    await user.type(
      screen.getByPlaceholderText("aggregate is a cluster of domain objects"),
      "hello world",
    );

    const box = screen.getByLabelText("Üretilen prompt");
    expect(box.readOnly).toBe(true);
    expect(box.value).toContain("hello world");
    expect(screen.getByText(/Bu metni değiştirme/)).toBeTruthy();
  });

  it("KOPYALA promptun tamamını panoya alıyor", async () => {
    const user = stubClipboard(userEvent.setup());
    await openBox(user);
    await user.click(screen.getByText("Cümle"));
    await user.type(
      screen.getByPlaceholderText("aggregate is a cluster of domain objects"),
      "hello",
    );

    await user.click(screen.getByText("Promptu kopyala"));

    expect(toClipboard).toHaveBeenCalledTimes(1);
    expect(toClipboard.mock.calls[0][0]).toContain("hello");
    expect(screen.getByText("Kopyalandı")).toBeTruthy();
  });

  it("PROMPT KUTUSUNDA yapıştırma alanı YOK", async () => {
    // Prompt üretmek ile cevabı almak iki ayrı iş; kutunun tek işlemi
    // kopyalamak (11 design → karar 3).
    const user = userEvent.setup();
    await openBox(user);
    await user.click(screen.getByText("Cümle"));
    await user.type(
      screen.getByPlaceholderText("aggregate is a cluster of domain objects"),
      "hello",
    );

    expect(screen.queryByPlaceholderText(/JSON bloğu dahil/)).toBeNull();
    expect(screen.queryByText("Ekle")).toBeNull();
  });

  it("KUTU SONRAKİ ADIMI yazıyor", async () => {
    const user = userEvent.setup();
    await openBox(user);

    expect(screen.getByText(/Dil notu bölümüne yapıştırıl/)).toBeTruthy();
  });
});

// --- Yapıştırma ---

describe("yapıştırma", () => {
  // openPaste, promptu kopyalayıp iplikteki yapıştırma alanına
  // gelir — kullanıcının gerçek yolu.
  // DOĞRUDAN YOL: "Cevabım hazır" promptu hiç üretmeden yapıştırma
  // alanını açıyor. Testin panoya bağlı kalmaması için de bu yol
  // tercih ediliyor — pano taklidi tarayıcı ortamına göre değişiyor.
  const openPaste = async (user, extra = {}) => {
    renderThread(extra);
    await user.click(
      screen.getByText(extra.turns ? "Yeni dil promptu" : "Dil notu ekle"),
    );
    await user.click(screen.getByText("Cevabım hazır, yapıştıracağım"));
  };

  it("PROMPT ÜRETMEDEN yapıştırma alanı açılabiliyor", async () => {
    const user = userEvent.setup();
    await openPaste(user);

    // Cevap günler önce alınmış olabilir; prompt üretmeye zorlanmıyor.
    expect(screen.queryByLabelText("Üretilen prompt")).toBeNull();
    expect(screen.getByPlaceholderText(/JSON bloğu dahil/)).toBeTruthy();
  });

  it("KOPYALAYINCA iplikte yapıştırma alanı açık geliyor", async () => {
    const user = stubClipboard(userEvent.setup());
    renderThread();
    await user.click(screen.getByText("Dil notu ekle"));
    await user.click(screen.getByText("Promptu hazırla"));
    await user.click(screen.getByText("Cümle"));
    await user.click(screen.getByText("Promptu kopyala"));
    await user.click(screen.getByText("Kapat"));

    // Prompt kutusu kapandı, sıradaki adım gözün önünde.
    expect(screen.queryByLabelText("Üretilen prompt")).toBeNull();
    expect(screen.getByPlaceholderText(/JSON bloğu dahil/)).toBeTruthy();
  });

  it("İPLİKTEKİ ALANDAN yapıştırılıyor ve doğru uca gidiyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));
    const onChanged = vi.fn();

    renderThread({}, { onChanged });
    await user.click(screen.getByText("Dil notu ekle"));
    await user.click(screen.getByText("Cevabım hazır, yapıştıracağım"));

    // TYPE DEĞİL PASTE: `userEvent.type` süslü parantezi tuş tanımı
    // sanıyor ("{text}" gibi) ve JSON yazılamıyor. Yapıştırma zaten
    // kullanıcının gerçekte yaptığı şey.
    await user.click(screen.getByPlaceholderText(/JSON bloğu dahil/));
    await user.paste('{"text":"a"}');
    await user.click(screen.getByText("Ekle"));

    await waitFor(() => expect(onChanged).toHaveBeenCalled());

    const req = calls.at(-1);
    expect(req.path).toContain(`/notes/n1/annotations/${A1}/form`);
    // PUT: bir açıklamada en fazla bir dil notu var.
    expect(req.init.method).toBe("PUT");

    const body = JSON.parse(req.init.body);
    expect(body.schemaId).toBe(SCHEMA_SENTENCE);
    // HAM METİN gidiyor: ayrıştırma sunucuda.
    expect(body.pasted).toBe('{"text":"a"}');
  });

  it("BOŞ YAPIŞTIRMADA istek atılmıyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1" }));
    await openPaste(user);

    await user.click(screen.getByText("Ekle"));

    expect(calls.length).toBe(0);
    // TAM METİN: "cevabı yapıştır" artık açıklama satırlarında da geçiyor,
    // kalıp birden fazla eşleşiyordu.
    expect(
      screen.getByText("Dil modelinin verdiği cevabı yapıştır"),
    ).toBeTruthy();
  });

  it("SUNUCU REDDEDERSE alan kapanmıyor ve sebep görünüyor", async () => {
    const user = userEvent.setup();
    installFetch(() => ({
      status: 400,
      body: {
        code: "annotation.paste_unrecognized",
        message: "Yapıştırdığın metinde dil notu bulunamadı.",
      },
    }));
    await openPaste(user);

    await user.type(
      screen.getByPlaceholderText(/JSON bloğu dahil/),
      "düz yazı",
    );
    await user.click(screen.getByText("Ekle"));

    await waitFor(() =>
      expect(screen.getByText(/dil notu bulunamadı/)).toBeTruthy(),
    );
    // Alan AÇIK: kapanırsa kullanıcı yapıştırdığını kaybeder.
    expect(screen.getByPlaceholderText(/JSON bloğu dahil/)).toBeTruthy();
  });

  it("DİL NOTU VARKEN aynı alan tazeliyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));

    renderThread({ turns: [languageNoteTurn()] });
    await user.click(screen.getByText("Dil notu"));
    await user.click(screen.getByText("Cevabı yapıştır"));

    await user.click(screen.getByPlaceholderText(/JSON bloğu dahil/));
    await user.paste('{"text":"b"}');
    await user.click(screen.getByText("Ekle"));

    await waitFor(() => expect(calls.length).toBeGreaterThan(0));
    expect(calls.at(-1).path).toContain(`/annotations/${A1}/form`);
  });
});

// --- Formun çizimi ---

describe("dil notunun çizimi", () => {
  it("BAŞ ALANLARI kendi kutularında ve alan sırasında", () => {
    render(<LanguageNoteView form={SENTENCE_FORM} />);

    const ing = screen.getByText("İngilizce:");
    const tr = screen.getByText("Türkçe:");

    expect(
      ing.compareDocumentPosition(tr) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(screen.getByText(SENTENCE_FORM.text)).toBeTruthy();
    expect(screen.getByText(SENTENCE_FORM.meaning)).toBeTruthy();
  });

  it("ALAN SIRASI DEĞİŞİNCE kutular o sırada çiziliyor", () => {
    render(
      <LanguageNoteView
        form={{
          ...SENTENCE_FORM,
          fieldOrder: ["meaning", "text", "translation"],
        }}
      />,
    );

    const annotation = screen.getByText("Açıklama:");
    const ing = screen.getByText("İngilizce:");

    expect(
      annotation.compareDocumentPosition(ing) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it("EKSİK ALAN için boş kutu çizilmiyor", () => {
    render(<LanguageNoteView form={{ ...SENTENCE_FORM, meaning: "" }} />);

    expect(screen.queryByText("Açıklama:")).toBeNull();
    expect(screen.getByText("İngilizce:")).toBeTruthy();
  });

  it("KAYITTA soru, başlık ve cevap birlikte görünüyor", () => {
    render(<LanguageNoteView form={SENTENCE_FORM} />);

    expect(screen.getByText("of edatı")).toBeTruthy();
    // Soru da çiziliyor: cevap tek başına neye cevap olduğunu söylemiyor.
    expect(screen.getByText("neden of alıyor")).toBeTruthy();
    expect(screen.getByText("ilgi kurar")).toBeTruthy();
  });

  it("KAYITSIZ FORM yalnız başıyla çiziliyor", () => {
    render(<LanguageNoteView form={{ ...SENTENCE_FORM, entries: [] }} />);

    expect(screen.getByText("İngilizce:")).toBeTruthy();
    expect(screen.queryByText("of edatı")).toBeNull();
  });

  it("TEK SÖZCÜKLÜ kelimede sözcükler kutusu gösterilmiyor", () => {
    render(
      <LanguageNoteView
        form={{
          schemaId: SCHEMA_WORD,
          sentence: "it is a cluster",
          sense: "küme",
          fieldOrder: ["sentence", "sense", "words", "combined"],
        }}
      />,
    );

    expect(screen.getByText("Anlamı:")).toBeTruthy();
    expect(screen.queryByText("Sözcükler:")).toBeNull();
  });

  it("ÇOK SÖZCÜKLÜ deyimde her sözcük ve birleşik anlam görünüyor", () => {
    render(
      <LanguageNoteView
        form={{
          schemaId: SCHEMA_WORD,
          sentence: "it is a cluster of objects",
          sense: "bir şeyin kümesi",
          words: [
            { word: "cluster", sense: "küme" },
            { word: "of", sense: "-in" },
          ],
          combined: "bir şeyin kümesi anlamına gelir",
          fieldOrder: ["sentence", "sense", "words", "combined"],
        }}
      />,
    );

    expect(screen.getByText("cluster")).toBeTruthy();
    expect(screen.getByText("of")).toBeTruthy();
    expect(screen.getByText("Birleşince:")).toBeTruthy();
  });

  it("GRUPLAR önce, gruplanmamışlar sonra", () => {
    render(
      <LanguageNoteView
        form={{
          ...SENTENCE_FORM,
          entries: [
            { title: "gramer kaydı", question: "neden of alıyor", answer: "a" },
            {
              title: "serbest kayıt",
              question: "nasıl çevrilmiş",
              answer: "b",
            },
          ],
          groups: [{ title: "Gramer", questions: ["neden of alıyor"] }],
        }}
      />,
    );

    const group = screen.getByText("Gramer");
    const rest = screen.getByText("Gruplanmamış");

    expect(
      group.compareDocumentPosition(rest) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(screen.getByText("gramer kaydı")).toBeTruthy();
    expect(screen.getByText("serbest kayıt")).toBeTruthy();
  });

  it("İŞARETLEME GÖRÜNÜMLÜ metin düz yazı kalıyor", () => {
    // İçerik güvenilmeyen kaynaktan geliyor; HTML olarak çizilmemeli.
    const bad = '<img src=x onerror="alert(1)">';
    const { container } = render(
      <LanguageNoteView form={{ ...SENTENCE_FORM, meaning: bad }} />,
    );

    expect(screen.getByText(bad)).toBeTruthy();
    expect(container.querySelector("img")).toBeNull();
  });
});

// --- İpliğin parçaları ---

describe("ipliğin parçaları", () => {
  it("PARÇALAR KAPALI geliyor ve başlık kaç halka taşıdığını yazıyor", () => {
    renderThread({ turns: [languageNoteTurn(), freeTurn(), freeTurn("t2")] });

    const texts = screen.getByText("Açıklamalar");
    expect(within(texts.parentElement).getByText("(2)")).toBeTruthy();

    // Kapalı: halkalar çizilmemiş.
    expect(screen.queryByText("Açıklama 1")).toBeNull();
    expect(screen.queryByText("İngilizce:")).toBeNull();
  });

  it("BOŞ PARÇA hiç çizilmiyor", () => {
    renderThread({ turns: [freeTurn()] });

    expect(screen.queryByText("Dil notu")).toBeNull();
    expect(screen.queryByText("Etiketler")).toBeNull();
    expect(screen.getByText("Açıklamalar")).toBeTruthy();
  });

  it("PARÇA AÇILINCA içeriği görünüyor, kapanınca kayboluyor", async () => {
    const user = userEvent.setup();
    renderThread({ turns: [languageNoteTurn()] });

    await user.click(screen.getByText("Dil notu"));
    expect(screen.getByText("İngilizce:")).toBeTruthy();

    await user.click(screen.getByText("Dil notu"));
    expect(screen.queryByText("İngilizce:")).toBeNull();
  });

  it("NİYETLE AÇILAN parça açık geliyor", () => {
    renderThread({ turns: [freeTurn()] }, { start: "aciklama" });

    // Açıklama niyetiyle açıldı: var olan halka ve taslak kutusu
    // çizilmiş durumda. Yer tutucu TipTap eklentisinden geliyor, HTML
    // `placeholder` niteliği değil — o yüzden etiketten bakılıyor.
    expect(screen.getByLabelText("Açıklama 1")).toBeTruthy();
    expect(screen.getByLabelText("Açıklama 2")).toBeTruthy();
  });

  it("PARÇA SIRASI değiştirilebiliyor ve sunucuya yazılıyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));
    const onChanged = vi.fn();

    renderThread({ turns: [freeTurn()] }, { onChanged });

    await user.click(
      screen.getByLabelText("Açıklamalar parçasını yukarı taşı"),
    );

    await waitFor(() => expect(onChanged).toHaveBeenCalled());

    const req = calls.at(-1);
    expect(req.path).toContain(`/annotations/${A1}/part-order`);
    expect(JSON.parse(req.init.body).partOrder).toEqual([
      "free",
      "tags",
      "form",
    ]);
  });

  it("SAKLANAN SIRA çizime uyuluyor", () => {
    renderThread({
      turns: [languageNoteTurn(), freeTurn()],
      partOrder: ["form", "free", "tags"],
    });

    const lang = screen.getByText("Dil notu");
    const text2 = screen.getByText("Açıklamalar");

    expect(
      lang.compareDocumentPosition(text2) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it("TANINMAYAN SIRA varsayılana düşüyor", () => {
    renderThread({
      turns: [freeTurn()],
      tags: ["aggregate"],
      partOrder: ["bölüm", "uydurma"],
    });

    const tag = screen.getByText("Etiketler");
    const text2 = screen.getByText("Açıklamalar");

    expect(
      tag.compareDocumentPosition(text2) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });
});

// --- Formun düzeni ---

describe("formun düzeni", () => {
  const openLayout = async (user) => {
    renderThread({ turns: [languageNoteTurn()] });
    await user.click(screen.getByText("Dil notu"));
    await user.click(screen.getByText("Düzeni değiştir"));
  };

  it("KUTU SIRASI taşınıp kaydedilebiliyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));
    await openLayout(user);

    await user.click(screen.getByLabelText("Türkçe kutusunu yukarı taşı"));
    await user.click(screen.getByText("Kaydet"));

    await waitFor(() => expect(calls.length).toBeGreaterThan(0));

    const req = calls.at(-1);
    expect(req.path).toContain(`/turns/t-form/layout`);
    expect(req.init.method).toBe("PUT");
    expect(JSON.parse(req.init.body).fieldOrder).toEqual([
      "translation",
      "text",
      "meaning",
    ]);
  });

  it("GRUP AÇILIP kayıt o gruba alınabiliyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));
    await openLayout(user);

    await user.type(screen.getByPlaceholderText(/Yeni grup başlığı/), "Gramer");
    // DÜĞMEYE GÖRE: "Grup aç" açıklama metninde de geçiyor.
    await user.click(screen.getByRole("button", { name: "Grup aç" }));

    await user.selectOptions(
      screen.getByLabelText("of edatı kaydının grubu"),
      "0",
    );
    await user.click(screen.getByText("Kaydet"));

    await waitFor(() => expect(calls.length).toBeGreaterThan(0));

    const body = JSON.parse(calls.at(-1).init.body);
    expect(body.groups).toEqual([
      { title: "Gramer", questions: ["neden of alıyor"] },
    ]);
  });

  it("GRUP İÇİNDE kayıt sıralama yolu sunulmuyor", async () => {
    const user = userEvent.setup();
    await openLayout(user);

    // Kutu ve grup için ok var; kayıt için YOK.
    expect(screen.queryByLabelText(/kaydını yukarı taşı/)).toBeNull();
    expect(screen.getByLabelText("İngilizce kutusunu aşağı taşı")).toBeTruthy();
  });

  it("GRUP KALDIRMAK kaydı silmiyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));

    renderThread({
      turns: [
        languageNoteTurn({
          ...SENTENCE_FORM,
          groups: [{ title: "Gramer", questions: ["neden of alıyor"] }],
        }),
      ],
    });
    await user.click(screen.getByText("Dil notu"));
    await user.click(screen.getByText("Düzeni değiştir"));

    await user.click(screen.getByLabelText("Gramer grubunu kaldır"));
    await user.click(screen.getByText("Kaydet"));

    await waitFor(() => expect(calls.length).toBeGreaterThan(0));

    const body = JSON.parse(calls.at(-1).init.body);
    expect(body.groups).toEqual([]);
    // Kayıt duruyor; yalnız grubu gitti.
    expect(screen.getByText("of edatı")).toBeTruthy();
  });
});

// --- Dil notunun adı ---

describe("dil notunun adı", () => {
  it("AD VERİLMEMİŞSE başlıkta şema ve soru sayısı yazıyor", () => {
    renderThread({ turns: [languageNoteTurn()] });

    expect(screen.getByText("cümle · 1 soru")).toBeTruthy();
  });

  it("AD VERİLMİŞSE başlıkta o yazıyor", () => {
    renderThread({
      turns: [languageNoteTurn({ ...SENTENCE_FORM, label: "cluster kalıbı" })],
    });

    // Ad artık "—" öneki olmadan, BÜYÜK puntoda yazılıyor.
    expect(screen.getByText("cluster kalıbı")).toBeTruthy();
    expect(screen.queryByText("cümle · 1 soru")).toBeNull();
  });

  it("DİL NOTU YOKKEN başlık yapıştırma beklediğini yazıyor", async () => {
    const user = userEvent.setup();
    renderThread();
    await user.click(screen.getByText("Dil notu ekle"));
    await user.click(screen.getByText("Cevabım hazır, yapıştıracağım"));

    expect(screen.getByText("— yapıştırma bekliyor")).toBeTruthy();
  });

  it("AD düzen kutusundan yazılıp kaydediliyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));

    renderThread({ turns: [languageNoteTurn()] });
    await user.click(screen.getByText("Dil notu"));
    await user.click(screen.getByText("Düzeni değiştir"));

    await user.type(screen.getByLabelText("Dil notunun adı"), "cluster kalıbı");
    await user.click(screen.getByText("Kaydet"));

    await waitFor(() => expect(calls.length).toBeGreaterThan(0));

    const body = JSON.parse(calls.at(-1).init.body);
    expect(body.label).toBe("cluster kalıbı");
  });
});

// --- Klavye ---

describe("klavyeyle sıralama ve gruplama", () => {
  it("PARÇA KLAVYEYLE taşınıyor", async () => {
    // Taşıma sürükle-bırak değil OK DÜĞMESİ olduğu için klavye yolu
    // kendiliğinden çalışıyor: `<button>` odaklanabiliyor ve Enter onu
    // tetikliyor. Ayrı bir erişilebilirlik yolu yazmaya gerek kalmıyor.
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));
    const onChanged = vi.fn();

    renderThread({ turns: [freeTurn()] }, { onChanged });

    // `ok` DEĞİL `okDugmesi`: `ok` fetch taklidinin yardımcısı ve aynı
    // adı kullanmak onu bu blokta gölgeliyor — handler çağrıldığında
    // bir DOM elemanını fonksiyon gibi çağırmaya çalışıyor.
    const okButton = screen.getByLabelText("Açıklamalar parçasını yukarı taşı");
    okButton.focus();
    expect(document.activeElement).toBe(okButton);

    await user.keyboard("{Enter}");

    await waitFor(() => expect(onChanged).toHaveBeenCalled());
    expect(calls.at(-1).path).toContain("part-order");
  });

  it("GRUP KLAVYEYLE açılıyor", async () => {
    const user = userEvent.setup();
    installFetch(() => ok({ id: "n1", annotations: [] }));

    renderThread({ turns: [languageNoteTurn()] });
    await user.click(screen.getByText("Dil notu"));
    await user.click(screen.getByText("Düzeni değiştir"));

    const box = screen.getByPlaceholderText(/Yeni grup başlığı/);
    box.focus();
    await user.keyboard("Gramer{Enter}");

    // Enter grubu açıyor: formu göndermiyor, kutuyu kapatmıyor.
    expect(screen.getByLabelText("Gramer grubunu kaldır")).toBeTruthy();
    expect(box.value).toBe("");
  });
});

// --- Silme ---

describe("dil notunu silme", () => {
  it("AYRI UÇ YOK: var olan halka silme yolundan gidiyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));

    renderThread({ turns: [languageNoteTurn()] });
    await user.click(screen.getByText("Dil notu"));
    await user.click(screen.getByText("Sil"));

    // ÖNCE ONAY: dil notu yirmi kayıtlık bir birikim olabiliyor ve geri
    // getirmenin tek yolu bütün sohbeti yeniden yapıştırmak.
    expect(screen.getByText(/Bu dil notu silinecek/)).toBeTruthy();
    expect(calls.length).toBe(0);

    await user.click(screen.getByText("Evet, sil"));

    await waitFor(() => expect(calls.length).toBeGreaterThan(0));

    const req = calls.at(-1);
    expect(req.path).toContain(`/annotations/${A1}/turns/t-form`);
    expect(req.init.method).toBe("DELETE");
  });

  it("ONAYDAN VAZGEÇİLİNCE dil notu duruyor", async () => {
    const user = userEvent.setup();
    const { calls } = installFetch(() => ok({ id: "n1", annotations: [] }));

    renderThread({ turns: [languageNoteTurn()] });
    await user.click(screen.getByText("Dil notu"));
    await user.click(screen.getByText("Sil"));
    await user.click(screen.getByText("Hayır"));

    expect(calls.length).toBe(0);
    expect(screen.queryByText(/Bu dil notu silinecek/)).toBeNull();
    expect(screen.getByText("İngilizce:")).toBeTruthy();
  });

  it("KALDIRMA UYARISI dil notunu da sayıyor", async () => {
    const user = userEvent.setup();
    renderThread({ turns: [languageNoteTurn(), freeTurn()], tags: ["ddd"] });

    await user.click(screen.getByText("Kaldır"));

    expect(
      screen.getByText(/1 açıklama, dil notu ve 1 etiket var/),
    ).toBeTruthy();
  });
});
