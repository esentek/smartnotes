# Proposal

## Why

Dört iş birikti ve hepsi aynı yere, not yüzeyine dokunuyor.

**1. Uygulamanın durumu adreste yok.** *(bitti)* Bütün uygulama tek bir
yolda yaşıyordu; hangi başlığın, hangi statünün, hangi notun açık olduğu
yalnız React durumunda duruyordu.

```
sayfa yenilenince    ana ekrana donuyor, bastan gezinmek gerekiyor
geri dugmesi         bir adim geri gitmiyor, UYGULAMADAN CIKIYOR
baglanti paylasma    herkesin adresi ayni, hangi not oldugunu tasimiyor
```

**2. Açıklama yok.** Ürünün çekirdeği bu: gövdede bir parça seçilip
altına açıklama bağlanması (`01-kullanici-akislari` → 5). Not uygulaması
olmaktan çıkıp bu ürün olmasını sağlayan şey.

**3. Etiket yok.** *(bu change'den ÇIKTI → `08-etiket`)* Açıklamaya
takılan ad ve o adla alt ağacı tarayıp bütün eşleşmeleri bir sayfada
görmek (`01-kullanici-akislari` → 7).

**4. Not görsel ve video taşıyamıyor.** Yapıştırılan makalenin resimleri
gelmiyor ve kullanıcı resmi elle de ekleyemiyor.

## Change açık kalır ve gruplar sırayla eklenir

Dördü tek change'te toplandı çünkü hepsi not sayfasını değiştiriyor ve
ayrı ayrı açmak aynı dosyaları dört kere elden geçirmek olurdu.

**Gruplar hazır oldukça ekleniyor.** Bir grubun artefaktları ancak o
grubun tasarım konuşması yapıldıktan sonra yazılıyor.

Sıra:

```
  grup 1   adres durumu          BITTI
  grup 2   aciklama              BITTI
  grup 3   gorsel ve video       tasarim konusmasi BEKLIYOR
  grup 4   skill formu           tasarim konusmasi BEKLIYOR

  etiket -> 08-etiket            bu change'den cikti
```

**Etiket ayrı bir change oldu.** Tasarımı açıklamayla birlikte
konuşulmuştu ve veri modeli tek — etiket açıklamanın içinde yaşıyor —
ama ekran tarafı hiç konuşulmadı. Bu change görsel ve video için açık
kalıyor; etiket o beklemeye takılırsa spec'i ana spec'e hiç geçemezdi.
Kuralların kendisi (`NormalizeTag`, sınırlar) 07'de yazıldı ve yerinde
duruyor: `08-etiket` onların üstüne biniyor.

## What Changes

### 1. Adres durumu — bitti

- Not yüzeyinin durumu adrese taşındı:

```
/                        bos ekran
/t/<baslikId>/<statu>    o basligin o statusundeki not listesi
/n/<notId>               not sayfasi
```

- Sayfa yenilendiğinde aynı yerde kalınıyor.
- Tarayıcının geri düğmesi uygulama içinde bir adım geri gidiyor.
- Bir notun adresi kopyalanıp doğrudan açılabiliyor.
- Var olmayan ya da başka hesaba ait kimlik taşıyan adres boş ekrana
  düşüyor; hata ekranı yok, kaydın varlığı sızmıyor.

### 2. Açıklama — bu turda

- Gövdede seçilen parçaya açıklama bağlanır. İşaret **metnin altına
  alt çizgi ve sonunda (i) ikonu**; zemin boyanmaz, çünkü zemin
  06'dan beri vurgunun.
- Açıklama bir **iplik**: halkalar hâlinde büyür. Yeni halka alta
  eklenir, her halka tek tek değiştirilip silinebilir.
- Tıklanınca iplik seçimin hemen altında, paragraf akışının içinde
  açılır; tekrar tıklanınca kapanır ve işaret kalır.
- Üst üste binen iki seçim kabul edilmez.
- Açıklamalı metin silinmeden önce onay istenir.
- Açıklamalı metin kopyalanınca işaret düşer, metin gelir.
- Aralık tabanlı saklama ve `Realign` YOK — işaretler metne yapışık
  yaşıyor (ADR-0032).

### 3. Görsel ve video — sonraki grup

- Dosya deposu kurulur: yükleme ucu, boyut ve tip sınırı, sahiplik,
  servis etme.
- Depo sunucunun diskinde, **konteynerin içinde değil** — konteyner her
  derlemede siliniyor.
- Sayfa kopyasından resim GELMEZ; kullanıcı resmi ayrıca yapıştırır.
- **BREAKING:** ürün tanımındaki *"Video ve resim yüklenmez"* maddesi
  düşer; yeni ADR gerekir.

### 5. Skill formu — sonraki grup

- Etiketli skill çıktısı (`[ceviri]`, `[anlatim]`, `[kelimeler]`)
  tanınır ve form halkası olarak çizilir.
- Grup 2 ve 3'te bütün halkalar **serbest halka**.

## Kapsam dışı

- **Paylaşım.** Ayrı yetenek, ayrı faz.
- **Uygulama içinden dil modeli çağrısı.** Hiçbir grupta yok; skill
  çıktısını kullanıcı kendi aracından yapıştırıyor (ADR-0020).
- **Halka içinde video dosyası.** Video link olarak gömülüyor ve
  oynatıcıyı tarayıcı çiziyor; sunucu videoya dokunmuyor. Grup 4'ün
  dosya deposu notun GÖVDESİNDEKİ resimler için.

## Capabilities

### New Capabilities

- `inline-annotations`: seçime bağlı açıklama ipliği, işaret, açılır
  görünüm, halka ekleme/düzenleme/silme (grup 2).


### Modified Capabilities

- `reading-notes`: not yüzeyinin **adreste yaşaması** eklendi —
  yenilemede aynı yerde kalma, geri düğmesinin uygulama içinde
  çalışması, notun adresinin doğrudan açılabilmesi ve tanınmayan
  kimliğin kaydın varlığını sızdırmaması (grup 1, bitti).

## Impact

**Grup 1 (bitti) — yalnız istemci**

| Dosya | Ne oldu |
|---|---|
`frontend/src/routes.jsx` | üç yol |
`frontend/src/Desk.jsx` | durum adresten okunuyor |
`frontend/src/ui/BosEkran.jsx` | yeni; iki durumun paylaştığı boş ekran |
`frontend/src/notes/NotePage.jsx` | 404 boş ekrana düşüyor |

**Grup 2 — istemci ve sunucu**

| Dosya | Ne oluyor |
|---|---|
`backend/.../domain/document.go` | beyaz listeye `annotation` işareti |
`backend/.../domain/annotation.go` | yeni; açıklama ve halka kuralları |
`backend/.../infrastructure/note_repository.go` | gömülü dizi işlemleri |
`backend/.../api/server.go` | açıklama ve halka uçları |
`frontend/src/notes/editorSchema.js` | `annotation` işareti, alt çizgi |
`frontend/src/notes/*` | balona düğme, iplik görünümü, silme onayı |

Yeni paket yok. Açıklama ve halka notun kaydının İÇİNDE yaşıyor
(ADR-0011) — yeni koleksiyon yok, `JOIN` yok, not silinince açıklamalar
kendiliğinden gidiyor.
