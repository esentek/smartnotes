# Sözlük

Türkçe iş terimi kodda hangi İngilizce adla duruyor. Kod ve veritabanı İngilizce,
anlatım Türkçe ([ADR-0024](../../02-architecture/adr/tr/0024-kod-ve-belge-dili.md)).

**Kural:** bir iş terimi kodda tek başına seçilmez. Önce buraya yazılır, sonra
kullanılır. Buraya yazılmamış bir terim koda girmez.

## Önce şu karışıklık: üç ayrı "başlık"

Türkçede üç farklı şeye "başlık" deniyor. Kodda üçü ayrı terimdir ve
karıştırılması ilk sürümde gerçek bir hataya yol açtı.

| Türkçe | Kod | Nedir |
|---|---|---|
dizin, konu | `Heading` | Ağaçtaki düğüm — "Yazılım", "DDD" |
not adı | `Note.Title` | Notun görünen adı — "Aggregate nedir" |
*(kullanılmıyor)* | — | Web sayfasının HTML `<title>` etiketi |

Üçüncüsü **artık yok**: sistem kaynak adresine istek atmıyor, dolayısıyla
sayfa başlığı diye bir kavram kalmadı
([ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)).
Burada listelenmesinin sebebi, eski kodda bulunması ve bir daha
getirilmemesi gerektiği.

Arayüzde `Heading` için **"dizin"** kelimesi kullanılır, "başlık" değil. "Başlık"
yalnızca notun adı için kullanılır.

## Yapı taşları

| Türkçe | Kod | Açıklama |
|---|---|---|
dizin | `Heading` | Konu ağacındaki düğüm. İç içe olabilir |
üst dizin | `ParentID` | Bir dizinin bağlı olduğu dizin. Boşsa kök |
ata zinciri | `Path` | Kökten o dizine kadarki dizin kimlikleri. Alt ağaç sorgusu için |
kök | *(boş `ParentID`)* | Ayrı bir tip değil; üst dizini olmayan dizin |
not | `Note` | Bir dizin altında duran kayıt |
not adı | `Note.Title` | Kullanıcının yazdığı ad |
kaynak linki | `Note.SourceURL` | Yalnızca künye. İçeriği çekilmez |
gövde | `Note.Body` | Kullanıcının yapıştırdığı düz metin |
okuma statüsü | `ReadingStatus` | Dört sabit değerden biri |
açıklama | `Annotation` | Gövdedeki bir aralığa bağlı kayıt |
seçim | `Annotation.Start` + `Length` | Gövdedeki karakter aralığı |
seçilen metin | `SelectedText` | Aralığın o anki metni. Hizalama için saklanır |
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
