# Geliştirme aşamaları

Bu klasör **insan için** tutulur. Bitmiş bir işin ne olduğunu, nasıl çalıştığını
ve nerede durduğunu anlatır. Başka hiçbir işte okunmaz: kod yazarken kaynak
değildir, spec değildir, karar değildir.

## Hangi soruya cevap verir

> "Şu özellik bitti. Ne yaptık, hangi dosyalar, nasıl çalışıyor?"

Bu soruyu ne ADR ne spec cevaplıyor:

| Belge | Hangi soru |
|---|---|
`docs/01-project-design/` | Ürün nedir? |
`docs/02-architecture/adr/` | Niçin böyle kurulu? |
`openspec/specs/` | Hangi davranış `MUST`? |
`openspec/changes/` | Şu an ne yapılıyor? |
**bu klasör** | **Ne bitti ve nasıl çalışıyor?** |

## Yerleşim

Her aşama numaralı bir klasör, kronolojik sırayla artıyor. Numara OpenSpec
change'inin numarasıyla eşleşir; kod üretmeyen aşamanın change'i yoktur.

```
docs/03-development-stages/
  00-tasarim/        kod yazımından önce — belge üretti
  01-temel/          change: 01-foundation
  02-identity/       change: 02-identity
  03-konu-agaci/     change: 03-topic-tree
  04-not/            change: 04-reading-notes
  05-yuzey/          change: 05-not-yuzeyi
  06-zengin-metin/   change: 06-zengin-metin   (henüz arşivlenmedi)
```

## Aşamalar

| # | Aşama | Tarih | Ne bitti |
|---|---|---|---|
00 | [Ürün ve hedef](00-tasarim/00-urun-ve-hedef.md) | 2026-12-07 | Ürünün ne olduğu ve **ne olmadığı** yazıldı |
00 | [Mimari kararlar](00-tasarim/01-mimari-kararlar.md) | 2026-12-07 | 30 karar kaydı |
01 | [Temel](01-temel/01-temel.md) | 2026-12-07 | Ağaç, paylaşılan paketler, katman kuralı testi, açılış/kapanış, sağlık uçları |
02 | [Kimlik](02-identity/02-identity.md) | 2026-12-08 | Kayıt, e-posta doğrulama, giriş, oturum yenileme, çıkış, korunan uçlar
03 | [Konu ağacı](03-konu-agaci/03-konu-agaci.md) | 2026-12-08 | İç içe konu başlıkları, taşıma, alt ağaç, dört statü, Notlar düğümü, terim değişikliği |
04 | [Not](04-not/04-not.md) | 2026-12-08 | Not kaydı, gövde, statü, taşıma, sayılar, not listesi ve not sayfası |
05 | [Not yüzeyi](05-yuzey/05-yuzey.md) | 2026-12-09 | Serin palet ve dört yüzey, içerik/arayüz yazı tipi ayrımı, satırın üç hâli, üç nokta menüsü, doğrudan yazılabilir gövde ve oto-kayıt, kaynak linki ucu |
06 | [Zengin metin](06-zengin-metin/06-zengin-metin.md) | 2026-12-09 | Gövde biçimli belgeye döndü, TipTap editörü, 19 araçlı çubuk, sunucuda beyaz liste, katlanabilir raylar, etiket rayı kabuğu |

## Sırada

**07 — açıklama** (`inline-annotations`). Gövdedeki bir seçime bağlanan
açıklama ipliği: akışın kalbi. Tasarımı
`docs/01-project-design/01-kullanici-akislari` bölüm 5'te yazılı.

Aralık tabanlı saklama ve `Realign` planı **düştü** (ADR-0032): editörde
işaretler metne yapışık yaşıyor ve gövde düzenlenince kendiliğinden
kayıyor. Geriye kalan tek kırılgan nokta, metni tamamen silinen
açıklamanın ne olacağı.

## Daha sonra — kararı verilmiş, sırası gelmemiş

**Görsel ve video ekleme.** Karar: **dosya deposu** kurulacak.

```
AKIS      metni yapistir  ->  ayrica resmi sag tik kopyala  ->  yapistir
          sayfa kopyasindan resim GELMEYECEK (Word de oyle)
SAKLAMA   sunucunun diskinde, konteynerin icinde DEGIL
          (konteyner her derlemede silinir -> bind mount)
DUZEN     rastgele degil, klasorlenmis
```

Reddedilen iki yol: **hotlink** (her not açılışında kaynak siteye istek
gider, gizli defter iddiası zayıflar) ve **belgeye gömme** (oto-kayıt
belgenin tamamını gönderiyor; içinde 5 MB resim varsa her kayıtta 5 MB
gider).

Açılırken tartışılacak: **not başlığını klasör adı yapmak tehlikeli** —
başlık değişiyor, içinde `/` ve `..` olabiliyor, aynı ad iki kere
konabiliyor. Kullanıcı girdisinden dosya yolu üretmek yol aşımı açığının
klasik kapısı. Bu, ürün tanımındaki *"Video ve resim yüklenmez"* maddesini
de değiştiriyor; yeni ADR gerekiyor.

**Notun bölümleri.** Uzun bir notun içinde bölüm listesi, tıklayınca o
bölüme gitme. Yarısı zaten var: başlık seviyeleri (H1–H3) 06'da eklendi,
bölüm listesi onlardan **türetilir** — ayrıca veri tutmaya gerek yok.

**Durum adreste yok.** Bütün uygulama tek bir yolda yaşıyor
(`Route path="/"` → `Desk`); hangi başlığın, hangi statünün, hangi notun
açık olduğu yalnız React durumunda duruyor. Üç belirtisi var:

```
sayfa yenilenince    ana ekrana donuyor, bastan gezinmek gerekiyor
geri dugmesi         bir adim geri gitmiyor, UYGULAMADAN CIKIYOR
baglanti paylasma    herkesin adresi ayni, hangi not oldugunu tasimiyor
```

Çözüm küçük ve arka uca dokunmuyor: `/t/<başlıkId>/<statü>` ve
`/n/<notId>` yolları açılır, `Desk`'teki üç durum adresten okunur.
`react-router-dom` zaten kurulu.
