# Mobil istemci

Bu yüzey **henüz yok.** Teknoloji seçilmedi.

## Niçin boş

Klasör ağaçta yerini tutuyor
([ADR-0025](../../docs/02-architecture/adr/tr/0025-istemci-agaclari.md)).

Mobilde asıl soru teknoloji değil, hangi işin yapılacağı: bu uygulamanın ana
akışı uzun metin okumak ve cümlelere açıklama yazmak. Telefonda metin seçmek ve
uzun açıklama yazmak masaüstünden farklı bir deneyim; mobil istemci web
arayüzünün küçültülmüş hâli olarak tasarlanamaz.

Bu tasarım kararı verilmeden teknoloji seçmenin anlamı yok.

## Seçildiğinde ne olacak

1. Mobilde hangi akışın desteklendiği `docs/01-project-design/` altına yazılır.
2. Gerekçe ve seçilen teknoloji bir ADR olarak yazılır.
3. Kod bu klasöre gelir ve aynı `/api/v1` sözleşmesini kullanır
   ([ADR-0022](../../docs/02-architecture/adr/tr/0022-api-sozlesmesi.md)).

Şu an çalışan tek istemci [../frontend/](../frontend/).
