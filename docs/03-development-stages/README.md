# Geliştirme aşamaları

Bu klasör **insan için** tutulur. Bitmiş bir işin ne olduğunu, nasıl çalıştığını
ve nerede durduğunu anlatır. Başka hiçbir işte okunmaz: kod yazarken kaynak
değildir, spec değildir, karar değildir.

## Hangi soruya cevap verir

> "Şu özellik bitti. Ne yaptık, hangi dosyalar, nasıl deniyorum?"

Bu soruyu ne ADR ne spec cevaplıyor:

| Belge | Hangi soru |
|---|---|
`docs/01-project-design/` | Ürün nedir? |
`docs/02-architecture/adr/` | Niçin böyle kurulu? |
`openspec/specs/` | Hangi davranış `MUST`? |
`openspec/changes/` | Şu an ne yapılıyor? |
**bu klasör** | **Ne bitti ve nasıl çalışıyor?** |

## Yerleşim

Her aşama numaralı bir klasördür ve kronolojik sırayla artar:

```
docs/03-development-stages/
  00-temel/
  01-identity/
  02-dizin-agaci/
  ...
```

Numara OpenSpec change'inin numarasıyla eşleşir. Bir change bitince karşılığı
burada bir klasör olur.

## Şu an boş

Henüz hiçbir aşama bitmedi. Mimari kararlar yazıldı
([docs/02-architecture/](../02-architecture/adr/tr/README.md)), kod yazımı
`openspec/changes/01-foundation` ile başlayacak.

İlk aşama kaydı o change bittiğinde buraya yazılır.
