# Ürün ve hedef

- **Tarih:** 2026-12-07
- **Çıktısı:** belge, kod değil
- **OpenSpec change:** yok (kod yazımından önceki aşama)

## Ne istendi

Uygulamanın ne olduğunun, kime hizmet ettiğinin ve neyi **yapmayacağının**
yazılı olması. Kod yazımı başlamadan önce.

Sebep: bu proje bir kez yazıldı ve çalıştı, ama ne olduğu yazılı olmadığı için
her yeni özellik kapsamı biraz daha genişletti. "Metni biz çekelim" (web
kazıyıcı), "açıklamayı dil modeli yazsın" (yapay zekâ asistanı) gibi fikirler
ürünün sınırını bulanıklaştırdı. Sınır yazılı olmadığında reddedilemiyor.

## Uygulama ne işe yarar

Okunan teknik yazı tarayıcıda kaybolur. Beğenilen makale bir yer imine atılır ve
bir daha açılmaz. Anlaşılmayan cümle o anda not edilmez; edilirse notla cümle
arasındaki bağ kopar.

SmartNots, okunan metni kullanıcının kendi defterine aldığı ve **cümle
düzeyinde** üzerine not yazdığı bir okuma defteri.

Mevcut araçların her biri işin bir parçasını yapıyor:

| Araç | Yaptığı | Eksiği |
|---|---|---|
Yer imi | adresi saklar | metni saklamaz, not tutmaz |
Not uygulaması | metni saklar | notu cümleye bağlamaz |
Vurgulama eklentisi | cümleyi işaretler | altına uzun açıklama yazılmaz |
Etiket sistemi | belgeyi etiketler | **cümleyi** etiketlemez |

Dördünü tek yerde toplamak ve bağı cümle düzeyinde kurmak hedef.

## Neyi hedefliyor

Dört yapı taşı var ve birbirine bağlı:

```
  KONU BAŞLIĞI  Konuları iç içe düzenler.       "Yazılım / Mimari / DDD"
      |
      v
  NOT           Bir konu başlığı altında durur. metin + kaynak linki
      |
      v
  AÇIKLAMA      Notun bir parçasına bağlı.      iplik halinde büyür
      |
      v
  ETİKET        Açıklamaya takılır.             konu bazında toplanır
```

Asıl hedef en alttaki bağ: bir konuyu seçtiğinde o konu altındaki **bütün**
notlardan gelen etiketler toplanır, bir etikete tıklandığında o etiketi taşıyan
bütün cümleler tek sayfada okunur. Parçalar farklı yazılara dağılmış olsa bile
bir araya gelir.

Her notun bir okuma statüsü var ve dört tanedir, kullanıcı değiştiremez:
Tekrar Okunacaklar · Okunacaklar · Okunanlar · Okunmayacaklar.

## Kime

Teknik metin okuyan, okuduğunu unutmak istemeyen **tek kişi**. Kendi defterini
kendi tutar. İsterse tek bir notu başka bir hesaba salt okunur verebilir.

Ekip aracı değil. Birlikte düzenleme, yorum, bildirim, çalışma alanı yok.

## Ne değildir

Bu liste aşamanın asıl çıktısı. Sınır burada çiziliyor:

| Değildir | Neden |
|---|---|
**Web kazıyıcı** | Sunucu kullanıcının verdiği adrese istek atmaz. Link yalnızca kaynak künyesi; metni kullanıcı kopyalar |
**Yapay zekâ asistanı** | Uygulama içinden dil modeli çağrılmaz |
**Birlikte düzenleme aracı** | Paylaşım salt okunur. Aynı notu iki kişi düzenlemez |
**Halka açık yayın platformu** | Defter gizli. Tek yol hesaba hesap paylaşımı |
**Kelime kartı / Anki** | Tekrar algoritması, sınav, puan yok |
**Dosya deposu** | Video ve resim yüklenmez; video yalnız link olarak gömülür |
**Tarayıcı eklentisi** | Bu sürümde yok. Metin elle kopyalanır |

İlk satır bir güvenlik kararına dönüştü: ilk sürümde sayfa başlığını çekmek için
sunucu kullanıcının verdiği adrese gidiyordu ve bu bir SSRF açığıydı. Özellik
kaldırıldı, yasak [ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)
ile karar oldu ve `modules/arch_test.go` içindeki import testiyle zorlanıyor.

## Metin nereden gelir

Sık yanlış anlaşıldığı için ayrıca yazıldı:

```
  1. Kullanıcı makaleyi tarayıcıda okur
            |
            v
  2. Not Ekle:  konu başlığı seçer
                not adını KENDİSİ yazar
                kaynak linkini yapıştırır   <-- yalnızca künye; okunmaz
            |
            v
  3. Gövdeyi KENDİSİ kopyala-yapıştır yapar
            |
            v
  4. Okurken cümle seçer, altına açıklama ekler
```

Sunucu hiçbir adımda internete çıkmaz.

## Kurulum modeli

Tek kurulum, tek veritabanı, çok hesap. Her hesabın defteri diğerlerinden
yalıtılmış ve bu yalıtım veritabanı sorgusu düzeyinde zorlanıyor
([ADR-0012](../../02-architecture/adr/tr/0012-kayit-sahipligi.md)).

## Ne yapıldı

`docs/01-project-design/` yazıldı — dört belge:

| Belge | Cevapladığı soru |
|---|---|
[00-urun-tanimi](../../01-project-design/00-urun-tanimi/00-urun-tanimi.md) | Ürün nedir, ne değildir? |
[01-kullanici-akislari](../../01-project-design/01-kullanici-akislari/01-kullanici-akislari.md) | Kullanıcı ekranda ne yapıyor? |
[02-yetenekler](../../01-project-design/02-yetenekler/02-yetenekler.md) | Hangi yetenekler var, hangisi hangisine dayanıyor? |
[03-sozluk](../../01-project-design/03-sozluk/03-sozluk.md) | İş terimlerinin İngilizce karşılığı ne? |

Sözlük ayrı bir belge çünkü terim kodda tek başına seçilmiyor: `topic` mi
`directory` mi, `annotation` mı `comment` mı — bir kez karar verilip yazılıyor,
sonra kod ona uyuyor.

## Yetenek bağımlılığı

Yapılış sırasını bu zincir belirliyor:

```
                    user-auth
                        |
             her yetenek userId ile çalışır
                        |
                        v
                   topic-tree
                        |
              not bir konu başlığına bağlıdır
                        |
                        v
                   reading-notes
                     /      \
                    v        v
         inline-annotations   note-sharing
            /        \
           v          v
    skill-forms     tag-index
```

`user-auth` tabandır; diğerleri onsuz çalışmaz. Bu yüzden kimlik ilk yazılan
ürün yeteneği oldu (02. aşama).

## Sırada ne var

Mimari kararların yazılması — [01-mimari-kararlar](01-mimari-kararlar.md).
