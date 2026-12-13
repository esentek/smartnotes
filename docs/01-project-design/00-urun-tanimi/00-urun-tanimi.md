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

Altı yapı taşı:

```
  KONU BASLIGI  Konulari ic ice duzenler.        "Yazilim / Mimari / DDD"
  NOT           Bir konu basligi altinda durur.  metin + kaynak linki
  BOLUM         Uzun notun ayri bir sayfasi.     kendi govdesi, kendi adresi
  ACIKLAMA      Notun bir parcasina bagli.       iplik halinde buyuyor
  ETIKET        Aciklamaya takiliyor.            defter capinda toplaniyor
  DIL NOTU      Aciklamanin icinde bir form.     yabanci dil cozumlemesi
```

İlk dördü notun iskeleti. **Bölüm**, bir notun tek sayfaya sığmadığı
durumda devreye giriyor: her bölüm kendi adresi olan ayrı bir sayfa, ama
aynı notun parçası. **Dil notu** ise yabancı dilde okurken anlaşılmayan
bir cümleyi çözümlemek için: uygulama bir soru metni hazırlıyor, kullanıcı
onu kendi yapay zekâ aracında çalıştırıyor, dönen cevabı yapıştırıyor ve
uygulama onu okunabilir bir forma çeviriyor.

Her notun bir **okuma statüsü** var ve dört tanedir, kullanıcı bunları
değiştiremez: Tekrar Okunacaklar, Okunacaklar, Okunanlar, Okunmayacaklar.

Defter büyüdükçe iki şey devreye giriyor:

- **Arama.** Not adında, gövdede ya da açıklamalarda arıyor. Sonuç hem
  açılır listede hem kendi adresi olan tam sayfada duruyor.
- **Etiket sayfası.** Bir etikete tıklandığında o etiketi taşıyan bütün
  cümleler, hangi nottan geldikleriyle birlikte tek sayfada toplanıyor.

Gövdeye resim de yapıştırılıyor; resim notun içinde yaşıyor, ayrı bir
dosya yöneticisi yok.

## Hesap

Kayıt e-posta ile ve **iki adımlı**: adrese bir kod gidiyor, kullanıcı onu
geri yazıyor. Doğrulanmamış adresle hesap açılmıyor — şifre sıfırlamanın
tek dayanağı o adres.

Şifresini unutan kullanıcı posta kutusuna gelen kodla yenisini belirliyor.
Hesap sayfasından adını değiştirebiliyor, şifresini değiştirebiliyor ve
defterinin büyüklüğünü (not, konu başlığı, açıklama, etiket sayısı)
görebiliyor. E-posta adresi değişmiyor: adres hesabın kimliği.

## Kime

Teknik metin okuyan, okuduğunu unutmak istemeyen tek kişi. Kendi defterini kendi
tutar.

Ekip aracı değildir. Birlikte düzenleme, yorum, bildirim, çalışma alanı yoktur.
Not paylaşımı da **sürüm 1'de yok**: tasarlandı, yazılmadı. Gerekçesi
[geliştirme aşamaları](../../03-development-stages/README.md) içinde.

## Ne değildir

Bunlar bilinçli olarak dışarıda:

| Değildir | Neden |
|---|---|
**Web kazıyıcı** | Kullanıcının verdiği adrese istek atmaz. Link yalnızca kaynak künyesidir; metni kullanıcı kopyalar ([ADR-0020](../../02-architecture/adr/tr/0020-disa-ag-cagrisi-yasagi.md)) |
**Yapay zekâ asistanı** | Uygulama içinden dil modeli çağırmaz. Skill çıktısını kullanıcı kendi aracında üretir ve yapıştırır |
**Birlikte düzenleme aracı** | Aynı notu iki kişi düzenlemez. Paylaşım tasarlandığında da salt okunur olacak |
**Halka açık yayın platformu** | Defter gizlidir. Dışarıya açılan bir adres yok |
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

**Sunucu kullanıcının verdiği adrese hiçbir adımda istek atmaz.** Kaynak linki
saklanıyor ve not sayfasında tıklanabilir duruyor; içeriği çekilmiyor.

Sunucunun dışarıya çıktığı **tek** yer var: yapılandırmada yazan posta
sunucusu. Doğrulama kodu ve şifre sıfırlama kodu oradan gidiyor
([ADR-0037](../../02-architecture/adr/tr/0037-posta-gonderimi.md)). Adres
yapılandırmadan geliyor, kullanıcıdan değil.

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
