# Design

## Context

Mevcut kabuk `web/src/App.jsx` + Tailwind: `accent #b45309` (turuncu), `rounded` az, üç `aside` dar ekranda birbirinin üstüne biniyor. Sol üst tek "Not Ekle" modalı dizin oluşturma ile notu karıştırıyor. API (heading/note POST) yeterli. Davranış sözleşmesi `proposal.md` ve `specs/`. Referans: Notion (224px yan menü, tam satır tıklama, 8px ızgara), Bear (tipografi ve boşluk), Linear (düşük gürültü, hizalama).

## Goals / Non-Goals

**Goals:**

- Token’larla turuncuyu ve kare kutu hissini kaldırmak
- `md`/`lg` kırılımlarında ağaç ve etiketi çekmeceye almak
- Dizin Ekle ve Not Ekle’yi iki ayrı panel yapmak; ikisinde de üst dizin ağacı

**Non-Goals:**

- Tema değiştirici / çoklu skin
- Yeni backend uçları
- Açıklama, etiket, paylaşım iş kurallarını değiştirmek

## Decisions

### 1. Palet: kâğıt + mürekkep, vurgu slate-mavi

Turuncu (`#b45309`) kalkar. Zemin `#f7f6f3`, yazı `#1a1a1a`, vurgu `#3f5b74` (doygun değil). Seçili satır çok açık mavi-gri. Sarı highlight açıklamada kalabilir (okuma işareti, marka rengi değil).

Alternatif siyah-beyaz Linear: okuma defteri için fazla soğuk. Alternatif yeşil Bear: sonra tema işi.

### 2. Şekil: 12–16px yarıçap, ince çizgi, az gölge

Düğme ve paneller `rounded-2xl`, 1px `stone-200` sınır, gölge yalnızca yüzen panelde. Tam genişlik kara kutular yok. Ağaç satırı tam genişlik tıklanır (Notion).

### 3. Responsive kırılım

- `lg+` (≥1024): sol 240px ağaç, orta esnek yazı (max 42rem), sağ 220px etiket; `shrink-0`.
- Altında: üst bar + yazı. Ağaç ve etiket `overlay` (soldan/sağdan kayan panel, yarı saydam perde). Üstte "Ağaç" / "Etiket" ikon düğmeleri.

### 4. Dizin / Not ekle

Üstte split kontrol: etiket **Dizin / Not ekle**, tıklayınca iki satırlık menü. Seçim tam ekran daraltılmış **sheet** (ortada kart, mobilde alttan).

Dizin Ekle: ad (tek input) + üst dizin ağacı (radyo: "En üst" veya mevcut başlık). Kaydet → `POST /api/headings`.

Not Ekle: önce aynı üst dizin ağacı (zorunlu), sonra başlık ve isteğe bağlı link. Dizin yoksa metin: "Önce Dizin Ekle". `POST /api/notes` mevcut `headingId` ile.

Ağaçtaki `+` alt başlık kısayolu kalabilir; asıl yol menüdür.

### 5. Yazı yüzeyi

Not gövdesi Bear gibi: geniş satır aralığı, dar sütun, chrome sade. Giriş kartı aynı yarıçap ve palet.

## Risks / Trade-offs

- [Dar ekranda üç sütun özlemi] → çekmece; yazı öncelikli
- [Eski Not Ekle alışkanlığı] → menü iki açık fiil
- [Palet beğenilmez] → token’lar tek dosyada; tema motoru sonra

## Migration Plan

Sadece frontend. Token değişince turuncu kaybolur. Geri alma: önceki `App.jsx` / `tailwind.config.js`.

## Open Questions

- Koyu tema (sonraki tema işi; spec’i değiştirmez)
- Ağaç `+` kısayolunun menüyle yarışması: kısayol kalır, varsayılan
