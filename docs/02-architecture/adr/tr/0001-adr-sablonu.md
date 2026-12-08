# ADR-0001 — ADR şablonu ve disiplini

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0024](0024-kod-ve-belge-dili.md)

## Bağlam

Projenin ilk sürümü mimari karar yazmadan yazıldı. Sonuç: klasör yerleşimi iki
kez değişti (`adapter` kalktı, `api`/`infra` geldi), hiçbir değişikliğin
gerekçesi bir yerde durmuyor ve aynı tartışmayı tekrar açmanın önünde hiçbir şey
yok.

Daha kötüsü: proposal'da olmayan bir davranış spec'e girdi ("sistem sayfa
başlığını almayı dener"), kimse niçin diye sormadı, kod yazıldı ve bir güvenlik
açığı doğdu ([ADR-0020](0020-disa-ag-cagrisi-yasagi.md)). Kararın yazılı olmaması
yalnızca unutmaya değil, hiç verilmemiş kararların koda girmesine yol açıyor.

## Karar

Her mimari karar bu klasörde bir dosya olarak yaşar. Biçim **Nygard ADR**
biçimidir: bağlam, karar, elenen seçenekler, sonuçlar.

Dosya adı: `NNNN-slug.md`. `NNNN` dört haneli, kronolojik, boşluk bırakmadan
artar. Numara hiçbir zaman yeniden kullanılmaz.

**Yaşamış bir karar silinmez ve yerinde düzeltilmez.** Değişirse yeni ADR
yazılır:

- Kararın **tamamı** düşüyorsa eski ADR'nin başına `Superseded by NNNN` eklenir.
  Gövdeye dokunulmaz.
- Kararın **bir maddesi** düşüyorsa eski ADR'nin başına hangi maddenin hangi
  ADR'ye taşındığı yazılır, gövdesine dokunulmaz. Yeni ADR neyi değiştirip neyi
  yürürlükte bıraktığını açıkça yazar.

**Ölçüt: karar yaşadı mı?** Tek soru — **o maddeye dayanan** bir kod, commit ya
da tamamlanmış change var mı? Ölçülen şey dosyanın commit edilmiş olması değil,
maddenin bir şeyi yönetmiş olması. Madde ile düzeltmesi aynı commit'te geldiyse
o madde hiçbir şeyi yönetmemiştir.

| Durum | Ne yapılır |
|---|---|
Madde yaşadı, sonra değişti | Yeni ADR. Eskisi kalır, başına not düşülür |
Madde hiç yaşamadı (aynı yazım turunda düzeltiliyor) | ADR'nin kendisi yeniden yazılır; ayrı ADR açılmaz |

İkinci satırın gerekçesi: henüz hiçbir şeyin dayanmadığı bir maddeyi düzeltmek
için ayrı ADR açmak tarih tutmak değil, defter tutmak olur. Okuyan kişi ADR'yi
okuyup "tamam" diyor, sonra ikinci dosyayı görüp iki maddeyi zihninde siliyor.
Böyle bir yama, kararın kendisinden önce okunması gereken bir ek hâline geliyor.

Yaşamış bir kararda ise durum tersine dönüyor: eski gerekçe tam olarak aranan
şeydir. Elenmiş bir seçeneğin niçin elendiğini bilmeden aynı seçenek yeniden
önerilir.

Her ADR'nin `Neden diğerleri değil` bölümü **zorunludur**. Elenen seçenek
yazılmazsa karar değil, tercih kaydedilmiş olur; altı ay sonra o tercihin niçin
yapıldığı anlaşılmaz.

ADR'ler OpenSpec change'i **dışında** yazılır. Bunlar kararın kendisidir,
change'in girdisidir; change o kararları koda çevirir ve proposal'ında ilgili ADR
numaralarına atıf verir.

## Neden diğerleri değil

### Karar kaydı tutmamak

İlk sürümde yapılan buydu. İki ay sonra `internal/adapter` klasörünün niçin
açıldığı ve niçin kaldırıldığı hiçbir yerde yazılı değil — yalnızca CHANGELOG'da
"taşındı" cümlesi var, gerekçe yok.

### Kararı kod yorumuna yazmak

Yorum dosyayla birlikte yaşar ve dosya silinince kaybolur. Ayrıca bir karar
genelde tek dosyayı değil bütün ağacı bağlar; tek dosyanın başına yazılamaz.

### Tek büyük mimari belgesi

Her kararın tek dosyada toplanması. Değiştirmesi kolay görünür ama tam o yüzden
tehlikeli: eski karar yerinde düzeltilir ve neyin ne zaman değiştiği izlenemez.
Ayrıca belge büyüdükçe okunmaz hâle gelir.

### Wiki ya da dış araç

Kod ile birlikte sürümlenmiyor. Kodun eski bir sürümüne bakarken o günün
kararlarını göremezsin.

## Sonuçlar

**İyi yönü**

- Her kararın gerekçesi, elenen seçeneklerle birlikte, kodla aynı depoda duruyor.
- Karar değiştiğinde eski gerekçe kayıt olarak kalıyor; "biz niye böyle
  yapmıyorduk" sorusu cevaplanabilir oluyor.
- Yeni bir kod yazılmadan önce okunacak tek yer var.

**Bedeli**

- Her karar için ayrı dosya yazma emeği. Küçük kararlar için fazla gibi
  görünebilir; yine de yazılır, çünkü küçük sanılan kararlar sonra büyüyor.
- ADR sayısı arttıkça indeksin bakımı gerekiyor.

**Koda bırakılan**

- Yok.
