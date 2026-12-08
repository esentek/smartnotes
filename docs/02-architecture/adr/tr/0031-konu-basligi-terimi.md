# ADR-0031 — Konu başlığı / Topic terimi

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-08
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** dil / terim
- **İlgili:** [ADR-0011](0011-dokuman-sinirlari.md), [ADR-0022](0022-api-sozlesmesi.md), [ADR-0024](0024-kod-ve-belge-dili.md)

## Neyi değiştiriyor, neyi değiştirmiyor

**DEĞİŞEN —** yalnız **ad**. Türkçe "dizin" yerine **konu başlığı**, İngilizce
`Heading` yerine **`Topic`**.

**DEĞİŞMEYEN —** hiçbir karar. [ADR-0011](0011-dokuman-sinirlari.md)'in
materialized path modeli, [ADR-0012](0012-kayit-sahipligi.md)'nin kayıt
sahipliği kuralı, [ADR-0022](0022-api-sozlesmesi.md)'nin sözleşme biçimi —
hepsi aynen yürürlükte. Değişen yalnızca aynı şeye verilen ad.

Bu ADR'den önceki belgelerde "dizin" ve `Heading` geçer. İkisi de bu
belgedeki **konu başlığı** / `Topic` ile aynı şeydir. Eski ADR'ler yerinde
düzeltilmiyor; tarihî kayıt oldukları gibi duruyor.

## Bağlam

Kullanıcı ağacı tarayıcıda kullanırken takıldı: "dizin" kelimesi işletim
sistemi çağrışımı yapıyor. Uygulamanın yaptığı iş bir dosya sistemi değil;
kullanıcı okuma notlarını **konulara** göre düzenliyor.

Belgeler bunu baştan beri biliyormuş. Sözlükteki tanım şuydu:

```
dizin | Heading | KONU AĞACINDAKİ DÜĞÜM. İç içe olabilir
```

Kodun yorumlarında da aynısı geçiyor: "kullanıcı kendi **konularını**
görüyor". Yani belgeler "konu ağacı" diyor, arayüz "dizin" diyor, kod
`Heading` diyor. Üç ad, tek şey.

## Karar

Tek ad: **konu başlığı** (Türkçe) / **`Topic`** (İngilizce).

Bileşik hâllerinde kısa biçim kullanılır — cümlede "konu" zaten geçtiği için
ikinci kez söylenmiyor:

| Yer | Metin |
|---|---|
| Tek başına | konu başlığı |
| Üst öğe | üst başlık |
| Alt öğe | alt başlık |
| Ağacın tamamı | konu ağacı |

Kodda tip `Topic`, dosya `topic.go`, uç `/api/v1/topics`, hata kodu
`topic.not_empty`, Mongo koleksiyonu `topics`.

## Seçenekler

**Dizin (eski).** Dosya sistemi çağrışımı. Kullanıcının zihnindeki şey klasör
değil konu. Elendi.

**Çalışma alanı.** İç içe geçmiyor — "çalışma alanı içinde çalışma alanı"
tuhaf; çalışma alanı genelde en dış kabı anlatır. On üç harf; kenar çubuğu dar
ve girinti her seviyede yer yiyor. Elendi.

**Konu başlığı.** İç içe geçiyor ("konu başlığı altında alt başlık"), belgelerde
zaten kullanılıyor, dosya sistemi çağrışımı yok. Seçildi.

**İngilizce tarafta `Heading` kalsın mı?** `Heading` = başlık; "konu" kısmını
taşımıyor ve asıl anlatılan şey konu. `Topic` doğru karşılık. Yeniden
adlandırmanın bedeli bin küsur geçiş ama mekanik; uçları kullanan dış istemci
yok, spec henüz ana spec'lere geçmedi ve veritabanında tek test hesabı var.
Not fazından sonra yapılsaydı iki kat büyük olurdu.

## Sonuçları

**İyi:** Belge, arayüz ve kod tek ad kullanıyor. Sözlük artık birebir eşleşiyor.

**Kötü:** Bu ADR'den önceki ADR'ler ve geliştirme aşaması kayıtları "dizin" /
`Heading` diyor. Okuyan kişi eşlemeyi bu ADR'den öğreniyor.

**Taşınma:** Mongo'daki `headings` koleksiyonu `topics` olarak yeniden
adlandırılıyor. Veri dönüşümü yok, yalnız ad değişiyor.
