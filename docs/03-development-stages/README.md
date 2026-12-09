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

## Sırada

05 — açıklama (`inline-annotations`). Gövdedeki bir seçime bağlanan açıklama
ipliği: akışın kalbi. Tasarımı `docs/01-project-design/01-kullanici-akislari`
bölüm 5'te yazılı.
