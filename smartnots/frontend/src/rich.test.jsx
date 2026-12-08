// ROL:     DRIVING ADAPTER
//          rich.jsx testleri. Depolanmış XSS açığının nöbetçisi
//          (ADR-0021, ADR-0027 kural 16-20).
// KALIP:   -

import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { Rich } from "./rich.jsx";

describe("kullanıcı metni HTML olarak çizilmez", () => {
  it("etiketler metin olarak görünür, çalışmaz", () => {
    // İlk sürümde bu bileşen metni HTML'e çevirip basıyordu. Kullanıcının
    // yazdığı <img onerror=...> o yoldan tarayıcıda ÇALIŞIYORDU ve
    // paylaşım yoluyla başka hesaplara geçiyordu.
    const kotu = '<img src=x onerror="alert(1)">';
    const { container } = render(<Rich text={kotu} />);

    // Etiket METİN olarak görünüyor.
    expect(screen.getByText(kotu)).toBeTruthy();
    // DOM'da gerçek bir img elemanı YOK.
    expect(container.querySelector("img")).toBeNull();
  });

  it("script etiketi çalışmaz", () => {
    const { container } = render(<Rich text="<script>alert(1)</script>" />);

    expect(container.querySelector("script")).toBeNull();
    expect(container.textContent).toContain("<script>");
  });

});

describe("biçimlendirme", () => {
  it("kalın yazıyı strong elemanına çevirir", () => {
    const { container } = render(<Rich text="bu **önemli** bir not" />);

    const strong = container.querySelector("strong");
    expect(strong).toBeTruthy();
    expect(strong.textContent).toBe("önemli");
  });

  it("satırları ayrı paragraflara böler", () => {
    const { container } = render(<Rich text={"birinci\nikinci\nüçüncü"} />);

    expect(container.querySelectorAll("p")).toHaveLength(3);
  });

  it("madde işaretini çizer", () => {
    const { container } = render(<Rich text="- bir madde" />);

    expect(container.textContent).toContain("• bir madde");
  });
});

describe("bağlantılar", () => {
  it("http ve https bağlantıları çizilir ve rel taşır", () => {
    // noopener: açılan sayfa window.opener üzerinden bu sayfayı
    // yönlendiremesin. noreferrer: hangi sayfadan gelindiği sızmasın
    // (ADR-0027 kural 19).
    const { container } = render(
      <Rich text="bak [şuraya](https://example.com/sayfa) lütfen" />
    );

    const a = container.querySelector("a");
    expect(a).toBeTruthy();
    expect(a.getAttribute("href")).toBe("https://example.com/sayfa");
    expect(a.getAttribute("rel")).toBe("noopener noreferrer");
    expect(a.textContent).toBe("şuraya");
  });

  it("javascript: şeması bağlantı olarak çizilmez", () => {
    // "javascript:" taşıyan bir bağlantıya tıklamak kod çalıştırmak
    // demek (ADR-0027 kural 18).
    const { container } = render(
      <Rich text="[tıkla](javascript:alert(1))" />
    );

    expect(container.querySelector("a")).toBeNull();
    expect(container.textContent).toContain("javascript:");
  });

  it("data: şeması bağlantı olarak çizilmez", () => {
    const { container } = render(
      <Rich text="[tıkla](data:text/html,<script>alert(1)</script>)" />
    );

    expect(container.querySelector("a")).toBeNull();
  });
});

describe("gömülü video", () => {
  it("tanınan desenden kimlik çıkarıp sabit şablona yerleştirir", () => {
    // Kullanıcı metni iframe adresine DOĞRUDAN geçmiyor: geçseydi
    // istediği sayfayı sayfamızın içine gömebilirdi
    // (ADR-0027 kural 20).
    const { container } = render(
      <Rich text="https://www.youtube.com/watch?v=dQw4w9WgXcQ" />
    );

    const iframe = container.querySelector("iframe");
    expect(iframe).toBeTruthy();
    expect(iframe.getAttribute("src")).toBe(
      "https://www.youtube.com/embed/dQw4w9WgXcQ"
    );
  });

  it("uydurma bir adres iframe'e geçmez", () => {
    const { container } = render(
      <Rich text="https://kotu-site.example/calistir" />
    );

    expect(container.querySelector("iframe")).toBeNull();
  });

  it("vimeo adresinde yalnız sayı kabul edilir", () => {
    const { container } = render(<Rich text="https://vimeo.com/123456" />);

    expect(container.querySelector("iframe").getAttribute("src")).toBe(
      "https://player.vimeo.com/video/123456"
    );
  });
});
