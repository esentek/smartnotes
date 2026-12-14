# Sözlük

Türkçe iş terimi kodda hangi İngilizce adla duruyor. Kod ve veritabanı İngilizce,
anlatım Türkçe ([ADR-0024](../../02-architecture/adr/tr/0024-kod-ve-belge-dili.md)).

**Kural:** bir iş terimi kodda tek başına seçilmez. Önce buraya yazılır, sonra
kullanılır. Buraya yazılmamış bir terim koda girmez.

## Önce şu karışıklık: "başlık" neyin başlığı

Türkçede birden çok şeye "başlık" deniyor. Kodda hepsi ayrı terimdir ve
karıştırılması ilk sürümde gerçek bir hataya yol açtı.

| Türkçe | Kod | Nedir |
|---|---|---|
konu başlığı, başlık | `Topic` | Konu ağacındaki düğüm — "Yazılım", "DDD" |
not adı | `Note.Title` | Notun görünen adı — "Aggregate nedir" |
*(kullanılmıyor)* | — | Web sayfasının HTML `<title>` etiketi |
ara başlık | gövdedeki `heading` düğümü | Bir bölümün gövdesindeki başlık — "Sınırlar" |

Üçüncüsü **artık yok**: sistem kaynak adresine istek atmıyor, dolayısıyla
sayfa başlığı diye bir kavram kalmadı
([ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)).
Burada listelenmesinin sebebi, eski kodda bulunması ve bir daha
getirilmemesi gerektiği.

**Ayırıcı kural:** ayrım **bileşik hâlde** yaşıyor, kökte değil.

| Bileşik | Neyin | Nerede |
|---|---|---|
üst başlık, alt başlık | konu ağacı | [ADR-0031](../../02-architecture/adr/tr/0031-konu-basligi-terimi.md) |
ara başlık | bir bölümün gövdesi | [ADR-0036](../../02-architecture/adr/tr/0036-not-bolumleri.md) |
not adı, bölüm adı | notun ve bölümün kendi adı | ADR-0031, ADR-0036 |

Bir notun görünen adına hiçbir zaman "başlık" denmez, **not adı** denir;
bölümünkine **bölüm adı**. "Bölüm başlığı" bileşik hâli kodda ve belgede
kullanılmaz — konuşmada geçse de yazıya "bölüm" ya da "bölüm adı" olarak geçer.

Eski belgelerde aynı şeye **"dizin"**, kodda `Heading` deniyordu. İkisi de
konu başlığı / `Topic` demektir.

## Yapı taşları

| Türkçe | Kod | Açıklama |
|---|---|---|
konu başlığı | `Topic` | Konu ağacındaki düğüm. İç içe olabilir (ADR-0031) |
üst başlık | `ParentID` | Bir konu başlığının bağlı olduğu başlık. Boşsa kök |
ata zinciri | `Path` | Kökten o başlığa kadarki başlık kimlikleri. Alt ağaç sorgusu için |
kök | *(boş `ParentID`)* | Ayrı bir tip değil; üst başlığı olmayan konu başlığı |
not | `Note` | Bir konu başlığı altında duran kayıt |
not adı | `Note.Title` | Kullanıcının yazdığı ad |
kaynak linki | `Note.Sources` | Yalnızca künye, içeriği çekilmez. **Liste**: bir notun birden çok kaynağı olabiliyor. Tek alanlı eski `sourceUrl` okuma yolunda hâlâ tanınıyor, ilk yazmada listeye çevriliyor |
gövde | `Note.Body` | Kullanıcının yapıştırdığı **biçimli belge** (ADR-0032) |
bölüm | `Section` | Notun ayrı bir sayfası. Kendi gövdesi var, iç içe geçmez (ADR-0036) |
bölüm adı | `Section.Title` | Kullanıcının yazdığı ad |
bölüm gövdesi | `Section.Body` | Not gövdesiyle **aynı** belge tipi, aynı beyaz liste (ADR-0032) |
sayfa | — | Ayrı bir tip değil; notun kendisi birinci sayfa, her bölüm bir sonraki sayfa (ADR-0036) |
ara başlık | gövdedeki `heading` düğümü | Bir gövdenin içindeki başlık. Türetilir, ayrıca saklanmaz (ADR-0036) |
biçim | `Mark` | Metin parçasına takılan kalın, renk, boyut gibi nitelik |
beyaz liste | — | Sunucunun tanıdığı düğüm ve biçim tipleri. Dışındakiler atılır |
okuma statüsü | `ReadingStatus` | Dört sabit değerden biri |
açıklama | `Annotation` | Gövdedeki bir seçime bağlı kayıt |
seçim | editörün işareti | Gövdede boyanan metin. Metne **yapışık** yaşıyor; karakter aralığı olarak saklanmıyor (ADR-0032) |
halka | `Turn` | İpliği oluşturan tek kayıt |
iplik | `Annotation.Turns` | Halkaların sıralı listesi |
parça | `ThreadPart` | İplik kutusunun üç ana kısmından biri: Etiketler, Açıklamalar, Dil notu |
parça sırası | `Annotation.PartOrder` | Parçaların kullanıcının verdiği sırası. Parça **adıyla** saklanır, konumla değil |
etiket | `Tag` | Açıklamaya takılan ad. Ayrı koleksiyon yok, gömülü |
paylaşım | `NoteShare` | Bir notun bir hesaba salt okunur verilmesi. **Sürüm 1'de yok**; terim tasarım için duruyor |
sahip | `OwnerID` | Notu oluşturan hesap. **Kodda yok** — paylaşımla birlikte gelecek |
alıcı | `RecipientID` | Paylaşımı alan hesap. **Kodda yok** — paylaşımla birlikte gelecek |

## Okuma statüleri

Dört ad sabittir. Kullanıcı silip değiştiremez.

| Türkçe (arayüz) | Kod sabiti | Saklanan değer |
|---|---|---|
Tekrar Okunacaklar | `StatusToReread` | `to-reread` |
Okunacaklar | `StatusToRead` | `to-read` |
Okunanlar | `StatusRead` | `read` |
Okunmayacaklar | `StatusWontRead` | `wont-read` |

Saklanan değerler İngilizce ve kısa çizgili. Eski sürümde Türkçe
(`okunacaklar`) saklanıyordu; dil kuralı gereği değişti.

## Halka türleri

| Türkçe | Kod | Nedir |
|---|---|---|
serbest halka | `TurnKindFree` | Kullanıcının kendi yazdığı biçimli metin |
dil notu | `TurnKindForm` | Yapıştırılan skill çıktısından tanınan halka |

**"Dil notu" kullanıcının gördüğü ad, `Form` ise kod adı.** İkisi ayrı çünkü
halkanın *türü* genel (şema taşıyan bir halka), bugünkü *kullanımı* ise dil
çalışması. İlk tasarımda Türkçesi de "form halkası"ydı; kullanıcı arayüzünde bu ad
hiçbir şey anlatmıyordu.

Bir açıklamada en fazla bir dil notu bulunur. Yeniden yapıştırma onu tazeler,
yenisini eklemez.

## Skill şemaları

Şemaları **ürün tanımlar**; kullanıcı kendi şemasını yazamaz. İki tane var ve
ikisi de bir **baş** ile bir **kuyruk** taşır.

| Türkçe | Kod | Nedir |
|---|---|---|
cümle şeması | `SchemaSentence` | Anlaşılmayan bir cümlenin çözümlenmesi |
kelime şeması | `SchemaWord` | Bir kelimenin ya da deyimin çözümlenmesi |
baş | — | Şemaya özel alanlar. Bir kez yazılır, takip cevaplarında tekrarlanmaz |
kuyruk | — | Soru-cevap kayıtlarının listesi. İki şemada da **aynı** |

Cümle şemasının başı:

| Türkçe | Kod | Nedir |
|---|---|---|
İngilizce metin | `Text` | Cümlenin kendisi, olduğu gibi |
Türkçe çeviri | `Translation` | Birebir çeviri |
açıklama | `Meaning` | Cümlenin ne anlattığı |

Kelime şemasının başı:

| Türkçe | Kod | Nedir |
|---|---|---|
cümle | `Sentence` | Kelimenin geçtiği İngilizce cümle |
cümlenin Türkçesi | `SentenceTranslation` | O cümlenin çevirisi |
anlam | `Sense` | Kelimenin bu bağlamdaki anlamı |
diğer anlamlar | `OtherSenses` | Sık kullanılan başka anlamları |
örnekler | `Examples` | Kelimenin geçtiği örnek cümleler |
sözcükler | `Words` | Çok sözcüklü deyimde her sözcüğün tek başına anlamı |
birleşik anlam | `Combined` | Sözcükler birleşince çıkan anlam |

Kuyruk, iki şemada da aynı:

| Türkçe | Kod | Nedir |
|---|---|---|
kayıt | `Entry` | Tek bir soru-cevap: kullanıcının sorusu, modelin cevabı, kısa başlık |
grup | `EntryGroup` | Kullanıcının açtığı başlık ve altına topladığı kayıtlar |
alan sırası | `Turn.FieldOrder` | Baş kutularının kullanıcının verdiği sırası. **Alan adıyla** saklanır |
dil notunun adı | `Form.Label` | Kullanıcının dil notuna verdiği ad. Boşsa başlıkta şema ve soru sayısı görünür |

**Kayıt türe ayrılmaz.** `gramer`, `çeviri`, `anlam` diye ayrı alanlar yoktur;
kullanıcı hepsini sorabildiği için her soru aynı kayıt biçimine girer.

**Gruplama soru metnine bağlanır**, sıra numarasına değil. Dil notu yeniden
yapıştırıldığında soru metni eşleşen kayıt grubunda kalır; eşleşmeyen gruplanmamış
listeye düşer ve yanlış grupta görünmez.

## Prompt

| Türkçe | Kod | Nedir |
|---|---|---|
prompt | — | Uygulamanın ürettiği, kullanıcının kendi dil modeline vereceği metin |
takip promptu | — | İkinci ve sonraki sorular için üretilen kısa hatırlatıcı |

Uygulama dil modeline **hiç çıkmaz**
([ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)). Promptu
kullanıcı kopyalar, kendi aracında çalıştırır, dönen cevabı yapıştırır.

Dil modelinin cevabı **kümülatiftir**: her turda bütün kayıt listesini yeniden
üretir. Kullanıcı tatmin olduğunda bir kez yapıştırır.

Yapıştırılan metin önce JSON bloğu, bulunamazsa etiketli metin olarak denenir.
İkisi de tanınmazsa yapıştırma reddedilir — o kutu yalnız dil notu içindir, serbest
yazının kendi yolu vardır.

## Kimlik

| Türkçe | Kod | Açıklama |
|---|---|---|
hesap, kullanıcı | `User` | E-posta + şifre özütü |
şifre özütü | `PasswordHash` | bcrypt çıktısı. Şifrenin kendisi saklanmaz |
oturum | `Session` | Yenileme jetonunun **özütü** + kullanıcı + aile kimliği + son kullanma (ADR-0029) |
erişim jetonu | *(JWT; ayrı tip yok)* | 15 dakikalık imzalı jeton. `HttpOnly` çerezde taşınıyor, her istekte veritabanına sorulmuyor (ADR-0029) |
yenileme jetonu | `Session._id` | `crypto/rand` ile 32 bayt. Veritabanında açık değil, **SHA-256 özütü** duruyor; her kullanımda dönüyor (ADR-0029) |
jeton ailesi | `FamilyID` | Aynı girişten türeyen yenileme zinciri. Kullanılmış bir jeton ikinci kez gelirse o ailenin tamamı iptal oluyor |
doğrulama kodu | `Verification` | Posta kutusuna giden kod. Özütü saklanır, kendisi değil |
kodun amacı | `Purpose` | `register` ya da `password-reset`. İkisi ayrı kayıt |
hesap sayfası | `AccountPage` *(istemci bileşeni)* | Kullanıcı bilgileri ve defter özeti. Sunucuda tek bir karşılığı yok: `/me`, `/account/*` uçları ve `DeskSummary` |
defter özeti | `DeskSummary` | Dört sayı: not, konu başlığı, açıklama, etiket |

**"Defter" neden `Desk`:** arayüzde kullanıcının bütün kayıtlarının toplamına
"defter" deniyor ve ekranın kabuğu zaten `Desk`. `Notebook` denseydi `Note` ile
karışırdı — bir not ile notların toplamı aynı kökten iki tip olurdu.

## Kullanılmayan terimler

Bu kelimeler kodda **geçmez**; geçiyorsa yanlıştır:

| Geçmez | Neden | Yerine |
|---|---|---|
`Folder`, `Category` | Konu ağacındaki düğüm `Topic` (ADR-0031) | `Topic` |
`Bookmark` | Not yer imi değil, metin taşır | `Note` |
`Highlight` | Vurgulama değil, açıklama taşır | `Annotation` |
`Comment` | Yorum ekip aracı çağrısı yapıyor | `Turn` |
`Aggregate`, `ValueObject`, `DomainEvent` | DDD-lite; bu yapılar yok | — |
`port`, `adapter` *(dosya/klasör adında)* | Hexagonal yalnız yorumda | — |
`FetchedTitle`, `TitleFetcher` | Dışa ağ çağrısı kaldırıldı | — |
`Heading` *(konu ağacı anlamında)* | ADR-0031 ile `Topic` oldu. Kodda kalan tek `Heading`, zengin metnin h1–h6 **ara başlık** düğümü | `Topic` |
`Service` | `service.go` yazılmaz | `<UseCase>Handler` |
