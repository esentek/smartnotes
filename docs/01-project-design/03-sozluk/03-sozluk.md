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
kaynak linki | `Note.SourceURL` | Yalnızca künye. İçeriği çekilmez |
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
seçim | editörün işareti | Gövdede boyanan parça. Metne **yapışık** yaşıyor; karakter aralığı olarak saklanmıyor (ADR-0032) |
halka | `Turn` | Açıklama ipliğinin bir parçası |
iplik | `Annotation.Turns` | Halkaların sıralı listesi |
etiket | `Tag` | Açıklamaya takılan ad. Ayrı koleksiyon yok, gömülü |
paylaşım | `NoteShare` | Bir notun bir hesaba salt okunur verilmesi |
sahip | `OwnerID` | Notu oluşturan hesap |
alıcı | `RecipientID` | Paylaşımı alan hesap |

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
serbest halka | `TurnKindFree` | Kullanıcının düz yazısı |
form halkası | `TurnKindForm` | Tanınmış skill çıktısı |

## Skill şemaları

| Türkçe | Kod | Alanları |
|---|---|---|
serbest açıklama | `SchemaFree` | tek metin alanı |
dil anlatımı | `SchemaLanguage` | çeviri, anlatım, kelimeler |

Çıktıdaki etiketler kullanıcının gördüğü hâliyle Türkçe kalır (`[ceviri]`,
`[anlatim]`, `[kelimeler]`) — bunlar kullanıcı arayüzünün parçası, kod adı değil.
Ayrıştırıcı bu etiketleri tanır ve İngilizce alan adlarına yazar.

## Kimlik

| Türkçe | Kod | Açıklama |
|---|---|---|
hesap, kullanıcı | `User` | E-posta + şifre özütü |
şifre özütü | `PasswordHash` | bcrypt çıktısı. Şifrenin kendisi saklanmaz |
oturum | `Session` | Jeton + kullanıcı + son kullanma |
jeton | `Token` | Rastgele değer. İstemci her istekte gönderir |

## Kullanılmayan terimler

Bu kelimeler kodda **geçmez**; geçiyorsa yanlıştır:

| Geçmez | Neden | Yerine |
|---|---|---|
`Folder`, `Category` | Dizin ağacı `Heading` | `Heading` |
`Bookmark` | Not yer imi değil, metin taşır | `Note` |
`Highlight` | Vurgulama değil, açıklama taşır | `Annotation` |
`Comment` | Yorum ekip aracı çağrısı yapıyor | `Turn` |
`Aggregate`, `ValueObject`, `DomainEvent` | DDD-lite; bu yapılar yok | — |
`port`, `adapter` *(dosya/klasör adında)* | Hexagonal yalnız yorumda | — |
`FetchedTitle`, `TitleFetcher` | Dışa ağ çağrısı kaldırıldı | — |
`Service` | `service.go` yazılmaz | `<UseCase>Handler` |
