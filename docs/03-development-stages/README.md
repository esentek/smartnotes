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
  06-zengin-metin/   change: 06-zengin-metin
  07-not-aciklamasi/ change: 07-not-aciklamasi
  08-etiket/         change: 08-etiket
  09-arama-kutusu/   change: 09-notlarda-arama-kutusu
```

İlk sekiz change arşivde (`openspec/changes/archive/`) ve spec'leri ana
spec'e geçti. `09-notlarda-arama-kutusu` AÇIK: kodu bitti, arşivlenmedi.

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
06 | [Zengin metin](06-zengin-metin/06-zengin-metin.md) | 2026-12-09 | Gövde biçimli belgeye döndü, TipTap editörü, biçim araçları çubuğu, sunucuda beyaz liste, katlanabilir raylar, etiket rayı kabuğu |
07 | [Not açıklaması](07-not-aciklamasi/07-not-aciklamasi.md) | 2026-12-10 | Üç adres yolu, cümleye bağlanan açıklama, akışta açılan iplik, zengin metin kutuları, silme onayları, okuma yazı tipleri, yapıştırmayla resim ve dosya deposu, çok kaynaklı not |
08 | [Etiket](08-etiket/08-etiket.md) | 2026-12-11 | Açıklamaya takılan ad, yalnız etiketli cümle, bütün etiketler listesi, kendi adresi olan sonuç sayfası, öneri listesi, silme onaylarının döküm sayması |
09 | [Arama kutusu](09-arama-kutusu/09-arama-kutusu.md) | 2026-12-11 | Header'da arama kapsülü ve dört kapsam çipi, açılır sonuç listesi, eşleşen sözün vurgulanması, kendi adresi olan tam sayfa sonuç, aranabilir düz metin koleksiyonu ve Türkçe metin dizini, yeniden kurma komutu |

## Yetenekler nerede duruyor

Sekiz yetenekten altısı çalışıyor. Kalan ikisi henüz hiç yazılmadı.

| Yetenek | Durum | Aşama |
|---|---|---|
`user-auth` | çalışıyor | 02 |
`topic-tree` | çalışıyor | 03 |
`reading-notes` | çalışıyor | 04, 05, 06 |
`inline-annotations` | çalışıyor | 07 |
`tag-index` | çalışıyor | 08 |
`note-search` | çalışıyor | 09 |
`skill-forms` | **yok** | — |
`note-sharing` | **yok** | — |

## Sırada

**10 — notun bölümleri.** Uzun bir notta nerede olduğunu görmek ve
başlıklar arasında atlamak. Yeni veri YOK: bölümler gövdedeki H1-H3
başlıklarından türetiliyor, yani kaydedilecek bir şey yok — türetme
istemcide, gövde zaten elde.

Arama (09) bittiği için bu aşama artık bir eksiği de kapatıyor: uzun bir
notta aranan sözü bulduktan sonra notun neresinde olduğunu anlamak
kolaylaşıyor.

Sonraki sıra şöyle planlandı:

```
10  notun bolumleri      H1-H3 basliklarindan TURETILIR, yeni veri yok
11  skill formu
12  disa aktarma
13  paylasim             en sona: ikinci kullanici butun sahiplik
                         kurallarini yeniden sorgulatir
```

Aramanın bıraktığı iki açık, sırası gelince ele alınacak: kelime ortası
arama ("aggre" → "aggregate") ve mobil yerleşim. İkisi de 09'un bilinen
sınırlarında yazılı.

## Daha sonra — kararı verilmiş, sırası gelmemiş

**Video yükleme.** Şu an video YÜKLENMİYOR, yalnız bağlantı olarak
gömülüyor (ADR-0033). Dosya olarak yüklemek başka bir iş: parça parça
indirme (range request), disk doluluğu, oynatıcı, kodek. İhtiyaç
belirirse ayrı bir ADR.

**Öksüz resim temizliği.** Gövdeden silinen resmin dosyası diskte
kalıyor. Tek kullanıcılı bir defterde büyüme hızı düşük; silme tek
yönlü ve gövde kaydı yarıda kalabildiği için ilk sürümde bilerek
bırakıldı (ADR-0033 → Koda bırakılan).

**Etiket yeniden adlandırma.** Yazım hatasını düzeltmenin tek yolu
etiketi kaldırıp yenisini takmak. İhtiyaç belirirse ayrı bir change
(08 → Bilinen sınırlar).
