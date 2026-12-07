# Proje tasarımı

Bu klasör **ürünün ne olduğunu** anlatır. Nasıl kurulduğunu değil — o
[../02-architecture/](../02-architecture/adr/tr/README.md) altındadır.

Burada kapsamlı bir domain-driven design çalışması yoktur. SmartNots alan
karmaşıklığı düşük bir uygulamadır: event storming, bounded context haritası,
aggregate tasarımı gerektirmez. Mimari çaba yapının temizliğine harcanır, alanın
modellenmesine değil ([ADR-0002](../02-architecture/adr/tr/0002-mimari-yaklasim.md)).

## Dosyalar

| Dosya | Hangi soruya cevap verir |
|---|---|
| [00-urun-tanimi](00-urun-tanimi/00-urun-tanimi.md) | Bu uygulama nedir, kime, neden? Ne **değildir**? |
| [01-kullanici-akislari](01-kullanici-akislari/01-kullanici-akislari.md) | Kullanıcı adım adım ne yapıyor? |
| [02-yetenekler](02-yetenekler/02-yetenekler.md) | Hangi yetenekler var, aralarındaki bağ ne? |
| [03-sozluk](03-sozluk/03-sozluk.md) | Türkçe iş terimi kodda hangi İngilizce adla duruyor? |

## Yetenek spec'leri burada değil

Davranışın `MUST` düzeyinde tanımı OpenSpec altındadır:
`openspec/specs/<yetenek>/spec.md`.

Bu klasör o spec'lerin **bağlamıdır**: hangi ihtiyaçtan doğdular, hangi
kullanıcı akışına hizmet ediyorlar. İkisi aynı şeyi iki kez anlatmaz —
`02-yetenekler` yetenekleri sayar ve birbirine bağlar, spec her yeteneğin
senaryolarını yazar.
