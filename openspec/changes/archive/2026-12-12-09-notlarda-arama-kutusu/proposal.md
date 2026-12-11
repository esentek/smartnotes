# Proposal

## Why

Defterde arama yok — ne bir uç, ne bir ekran. Etiket yalnız bilerek
işaretlenmiş cümlelere ulaşıyor; yapıştırılan makalenin gövdesi hiçbir
yoldan aranamıyor. Ürünün vaadi "okuduğunu kaybetme" olduğu için en büyük
boşluk bu, ve değeri her yeni notla birlikte büyüyor.

İkinci sebep: gövde bir belge (iç içe düğümler), düz yazı değil. Biçim
değişen her yerde cümle parçalara bölünüyor, bu yüzden veritabanı bugün
gövdenin içine bakıp bir söz dizisini arayamıyor. Arama eklenmedikçe bu
boşluk kendi kendine kapanmıyor.

## What Changes

**Yüzey**

- Header'ın ortasına arama kapsülü geliyor; `SmartNots` solda, hesap ve
  `Çıkış` sağda kalıyor.
- Kapsülün hemen altında dört çip duruyor: **Not · Başlık · Açıklama ·
  Etiket**. Hep görünür, seçili olan dolu zeminde. Başlangıç: **Not**.
- Kutudaki soluk yazı seçili çipe göre değişiyor ("Notların içinde
  ara...", "Not adında ara...", ...), yani çipin ne demek olduğunu kutunun
  kendisi söylüyor.
- Arama Enter ya da ara düğmesiyle başlıyor. **Yazarken aranmıyor.**
- Sonuç kapsülün altından inen bir listede, en çok sekiz satır; altında
  "tümünü gör" satırı.
- "Tümünü gör" `/ara/<mod>/<sorgu>` adresinde tam sayfa sonuç açıyor.
- Çip değiştirmek, kutuda yazı varken aramayı yeniliyor.

**Dört mod, dört ayrı sonuç biçimi**

| Mod | Nerede arar | Ne döner |
|---|---|---|
Not | gövdenin metni | not + gövdede bulunan parça |
Başlık | notun adı | not listesi |
Açıklama | açıklama halkaları ve işaretli cümleler | işaretli cümle + açıklama + kaynak not |
Etiket | etiket adları | etiket + eşleşme sayısı, var olan sonuç sayfasına gider |

**Arka uç**

- Yeni uç: `GET /notes/search`, sorgu ve mod parametresiyle.
- Notun kaydında **aramaya hazır düz metin alanı**: gövdenin düz hâli,
  gövdeyle **aynı güncelleme** içinde yazılıyor. İkisinin ayrı düşmesi
  yapısal olarak imkânsız.
- O alana ve not adına **Türkçe metin dizini** (`default_language:
  "turkish"`). Arama bütün notları okumuyor, dizine bakıyor.
- "Etiket ara" var olan `GET /tags` ucunu ve `/e/<etiket>` sonuç sayfasını
  kullanıyor — bu mod için yeni arka uç yok.

**Yeni mimari karar**

- ADR-0035: arama karşılaştırmasında harf katlaması **metin dizininin
  dilinden** geliyor. `collation` arama yolunda sessizce yok sayılıyor —
  hata vermiyor, uygulamıyor da. ADR-0034'ün kuralı ayakta kalıyor
  (katlamayı veritabanı yapıyor), yalnız mekanizması ekleniyor.

**Kapsam dışı**

- Mobil yerleşim. Bu aşamada tasarlanmıyor.
- Kelime ortası arama ("mim" → "mimari"). Dizin kelime tutuyor.
- Kaynak linklerinde ve konu başlığı adlarında arama.
- Sonuçları sıralama seçeneği, tarih süzgeci, kayıtlı aramalar.

## Capabilities

### New Capabilities

- `note-search`: Defterin tamamında arama — dört kapsam (gövde, not adı,
  açıklama, etiket adı), sonucun biçimi, adresi, ve Türkçe harf
  karşılaştırmasının kuralı.

### Modified Capabilities

Yok. Dört modun hiçbiri var olan bir yeteneğin kuralını değiştirmiyor:
"Etiket ara" `tag-index`'in var olan listeleme ve sonuç uçlarını olduğu
gibi okuyor, gövdenin düz metni ise `reading-notes`'un dışarıya görünen
hiçbir davranışını değiştirmiyor.

## Impact

**Arka uç** — `smartnots/backend/modules/notes`

- `internal/application/query/` — yeni arama handler'ı.
- `internal/application/note_repository.go` — yeni outbound port metodu.
- `internal/infrastructure/note_repository.go` — düz metin alanının
  yazıldığı iki yer (`Create`, `UpdateBody`), metin dizini `Indexes`
  listesine, arama sorgusu.
- `internal/domain/document.go` — `PlainText`'in "saklanmıyor" diyen
  yorumu artık doğru değil; sebebi yazılarak düzeltiliyor.
- `internal/api/server.go` — yeni rota. Oturum koruması otomatik:
  `/api/v1` altındaki her şey `/auth` dışında jeton istiyor.
- `openapi.yaml` — yeni ucun tanımı.

**Ön yüz** — `smartnots/frontend/src`

- Yeni: arama kapsülü, çipler, açılır sonuç listesi, tam sayfa sonuç.
- `Desk.jsx` — header'a kapsül; header yüksekliği ~48px'den ~76px'e
  çıkıyor.
- `routes.jsx` — `/ara/<mod>/<sorgu>` adresi.
- `api/` — yeni ucun istemcisi.

**Veri**

- Var olan notlarda düz metin alanı yok; bir kereye mahsus dolduran bir
  geçiş gerekiyor, yoksa eski notlar aramada görünmez.

**Belge**

- ADR-0035 yazılıyor, ADR indeksine satır ekleniyor.
- `CLAUDE.md`'deki dil kuralı arama mekanizmasını da gösterecek şekilde
  genişliyor.
