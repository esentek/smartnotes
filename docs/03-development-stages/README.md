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
  05-yuzey/          change: 05-note-surface
  06-rich-text/   change: 06-rich-text
  07-inline-annotations/ change: 07-inline-annotations
  08-tag-index/         change: 08-tag-index
  09-arama-kutusu/   change: 09-note-search
  10-note-sections/  change: 10-note-sections
  11-skill-forms/ change: 11-skill-forms
  12-mail-and-account/ change: 12-mail-and-account
```

On iki change'in **hepsi** arşivde (`openspec/changes/archive/`) ve delta
spec'lerinin tamamı ana spec'e geçti. Açık change yok.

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
10 | [Notun bölümleri](10-not-bolumleri/10-not-bolumleri.md) | 2026-12-12 | Bölüm kendi kaydı ve kendi sayfası, notun kendisi birinci sayfa, sıra ve sayfa numarası, gövdeden türeyen ara başlık, konu ağacında notun sayfaları, bölümden bölüme referans ve silmede sökülmesi, bölüm gövdesine açıklama ve etiket, aramada her sayfanın kendi satırı |
11 | [Dil notu](11-skill-formlari/11-skill-formlari.md) | 2026-12-13 | Uygulamanın hazırladığı prompt, kullanıcının kendi dil modelinde çalıştırması, dönen JSON'un forma dönmesi, iki şema, soru-cevap kuyruğu ve gruplama, dil notuna ad verme, ipliğin üç parçası ve açılıp kapanması, iki seviyede sıralama, `skills/` klasörünün kalkması
12 | [Posta ve hesap](12-posta-ve-hesap/12-posta-ve-hesap.md) | 2026-12-13 | Doğrulama kodunun gerçek e-postayla gitmesi, `net/smtp` göndericisi ve açılışta bağlantı denemesi, doğrulama kodunun amacı, şifremi unuttum akışı, şifre değiştirme ve oturumların düşmesi, defter özeti, ayarlar menüsünde hesap girişi ve ayrı zeminde çıkış, sol menülü hesap sayfası

## Yetenekler nerede duruyor

On iki ürün yeteneğinden on biri çalışıyor. Kalan biri **sürüm 1'in dışında**.

| Yetenek | Durum | Aşama |
|---|---|---|
`user-auth` | çalışıyor | 02 |
`topic-tree` | çalışıyor | 03 |
`reading-notes` | çalışıyor | 04, 05, 06 |
`inline-annotations` | çalışıyor | 07 |
`tag-index` | çalışıyor | 08 |
`note-search` | çalışıyor | 09 |
`note-sections` | çalışıyor | 10 |
`section-navigation` | çalışıyor | 10 |
`section-references` | çalışıyor | 10 |
`skill-forms` | çalışıyor | 11 |
`account-management` | çalışıyor | 12 |
`note-sharing` | **sürüm 1 kapsamı dışında** | — |

## Sırada

**Sürüm 1 kapandı.** Tek kullanıcının kendi defterini tuttuğu uygulama bitti:
okuma, açıklama, etiket, arama, bölüm, dil notu ve hesap yönetimi çalışıyor.

**Not paylaşımı (`note-sharing`) bilinçli olarak dışarıda bırakıldı**, unutulmadı.
Gerekçe: paylaşım uygulamayı tek kullanıcılıktan çok kullanıcılıya geçiriyor ve
bu bir özellik eklemesi değil bir model değişikliği. Üç şeyi baştan düşünmeyi
gerektiriyor:

- **Alıcının kendi statüsü.** Sahibin "okundu"su alıcıyı bağlamıyor; statü notta
  değil paylaşım kaydında durmak zorunda.
- **Salt okunurluğun bir güvenlik sınırı olması.** Düğmeyi gizlemek yetmiyor;
  her yazma ucunun sunucuda reddetmesi gerekiyor —
  [ADR-0012](../02-architecture/adr/tr/0012-kayit-sahipligi.md)'nin "her sorgu
  kullanıcı kimliğiyle" kuralı "her sorgu kullanıcı kimliği VE erişim
  seviyesiyle" hâline geliyor.
- **Alıcının defterinde nerede duracağı.** Konu ağacı sahibin ağacı; paylaşılan
  not oraya girmiyor.

Ürün tarifi
[01-kullanici-akislari](../01-project-design/01-kullanici-akislari/01-kullanici-akislari.md)
içinde duruyor; yapılmamış olan spec ve koddur.
