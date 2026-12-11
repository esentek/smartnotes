# Ürün tanımı

## Çözdüğü sorun

Okunan teknik yazı tarayıcıda kaybolur. Beğenilen makale bir yer imine atılır ve
bir daha açılmaz. Anlaşılmayan cümle o anda bir yere not edilmez; edilirse notla
cümle arasındaki bağ kopar. Aynı konudaki parçalar farklı yazılara dağılır ve bir
araya getirilemez.

Mevcut araçlar bu işi parçalayarak yapıyor:

| Araç | Yaptığı | Eksiği |
|---|---|---|
Yer imi | adresi saklar | metni saklamaz, not tutmaz |
Not uygulaması | metni saklar | notu cümleye bağlamaz |
Vurgulama eklentisi | cümleyi işaretler | işaretin altına uzun açıklama yazılmaz |
Etiket sistemi | belgeyi etiketler | **cümleyi** etiketlemez |

SmartNots dördünü tek yerde toplar ve bağı cümle düzeyinde kurar.

## Ne yapar

Kullanıcı okuduğu metni kendi defterine **kopyalar**. Metnin içinde anlamadığı
ya da üzerinde durmak istediği parçayı seçer; o parçaya bir açıklama bağlar.
Açıklamaya etiket takar. Sonra bir konuyu seçtiğinde o konu altındaki bütün
notlardan gelen etiketleri görür ve bir etikete tıkladığında o etiketi taşıyan
bütün cümleleri tek sayfada okur.

Dört temel yapı taşı:

```
  KONU BAŞLIĞI  Konuları iç içe düzenler.       "Yazılım / Mimari / DDD"
  NOT           Bir konu başlığı altında durur. metin + kaynak linki
  AÇIKLAMA      Notun bir parçasına bağlı.      iplik halinde büyür
  ETİKET        Açıklamaya takılır.             konu bazında toplanır
```

Her notun bir **okuma statüsü** var ve dört tanedir, kullanıcı bunları
değiştiremez: Tekrar Okunacaklar, Okunacaklar, Okunanlar, Okunmayacaklar.

## Kime

Teknik metin okuyan, okuduğunu unutmak istemeyen tek kişi. Kendi defterini kendi
tutar. İsterse tek bir notu başka bir hesaba **salt okunur** verebilir.

Ekip aracı değildir. Birlikte düzenleme, yorum, bildirim, çalışma alanı yoktur.

## Ne değildir

Bunlar bilinçli olarak dışarıda:

| Değildir | Neden |
|---|---|
**Web kazıyıcı** | Kullanıcının verdiği adrese istek atmaz. Link yalnızca kaynak künyesidir; metni kullanıcı kopyalar ([ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)) |
**Yapay zekâ asistanı** | Uygulama içinden dil modeli çağırmaz. Skill çıktısını kullanıcı kendi aracında üretir ve yapıştırır |
**Birlikte düzenleme aracı** | Paylaşım salt okunurdur. Aynı notu iki kişi düzenlemez |
**Halka açık yayın platformu** | Defter gizlidir. Tek yol hesaba hesap paylaşımıdır |
**Kelime kartı / Anki** | Tekrar algoritması, sınav, puan yok |
**Dosya deposu** | Video yüklenmez, yalnızca link olarak gömülür. Resim yüklenir ama yalnız notun içine: dosya yöneticisi, klasör ağacı, dosya paylaşımı yok ([ADR-0033](../../02-architecture/adr/tr/0033-resim-deposu.md)) |
**Tarayıcı eklentisi** | Şu sürümde yok. Metin elle kopyalanır |

## Metin nereden gelir

Bu nokta sık yanlış anlaşıldığı için ayrıca yazılıyor.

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

Sunucu hiçbir adımda internete çıkmaz. Kaynak linki saklanır ve not sayfasında
tıklanabilir biçimde gösterilir; içeriği çekilmez.

## Erişim

| Yüzey | Durum |
|---|---|
Web (React) | Çalışıyor |
Masaüstü | Yok. Teknoloji seçilmedi |
Mobil | Yok. Teknoloji seçilmedi |

Üçü de aynı arka uca konuşur ([ADR-0025](../../02-architecture/adr/tr/0025-istemci-agaclari.md)).

## Kurulum modeli

Tek kurulum, tek veritabanı, çok hesap. Her hesabın defteri diğerlerinden
yalıtılmıştır ve bu yalıtım veritabanı sorgusu düzeyinde zorlanır
([ADR-0012](../../02-architecture/adr/tr/0012-kayit-sahipligi.md)).
