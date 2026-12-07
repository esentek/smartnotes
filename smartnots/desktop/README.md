# Masaüstü istemci

Bu yüzey **henüz yok.** Teknoloji seçilmedi.

## Niçin boş

Klasör ağaçta yerini tutuyor
([ADR-0025](../../docs/02-architecture/adr/tr/0025-istemci-agaclari.md)), ama
masaüstü istemcinin niçin gerekli olduğu henüz belli değil: çevrimdışı çalışma
mı, yerel dosya erişimi mi, yoksa yalnızca ayrı bir pencere mi?

Gerekçe belli olmadan teknoloji seçmek, gerekçeyi teknolojiye uydurmak demek.

## Seçildiğinde ne olacak

1. Gerekçe ve seçilen teknoloji bir ADR olarak yazılır.
2. Kod bu klasöre gelir.
3. Aynı arka uca, aynı `/api/v1` sözleşmesiyle konuşur
   ([ADR-0022](../../docs/02-architecture/adr/tr/0022-api-sozlesmesi.md)).
4. Hiçbir iş kuralı taşımaz; doğrulama sunucuda
   ([ADR-0015](../../docs/02-architecture/adr/tr/0015-dogrulama-yerlesimi.md)).

Şu an çalışan tek istemci [../frontend/](../frontend/).
