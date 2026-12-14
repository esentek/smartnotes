# ADR-0033 — Resim deposu: diskte dosya, belgede yalnız adres

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-10
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0010](0010-veritabani.md) ·
  [ADR-0011](0011-dokuman-sinirlari.md) ·
  [ADR-0020](0020-disa-ag-cagrisi-yasagi.md) ·
  [ADR-0027](0027-guvenlik-tabani.md) ·
  [ADR-0032](0032-zengin-metin-govde.md)

## Bağlam

Not gövdesi 06'dan beri biçimli bir belge ama **resim taşıyamıyor**.
Makale yapıştıran kullanıcının şemaları, ekran görüntüleri ve grafikleri
gelmiyor; elle de ekleyemiyor.

Ürün tanımı *"Video ve resim yüklenmez"* diyordu. O madde resim için
düşüyor, video için ayakta kalıyor (aşağıda).

Üç kısıt seçenekleri daraltıyor:

```
1  OTO-KAYIT belgenin TAMAMINI gonderiyor, 1,2 saniyede bir
2  DISARIYA ISTEK YASAK                     (ADR-0020)
3  HER SORGU KULLANICI KIMLIGIYLE           (ADR-0027 kural: kayit sahipligi)
```

## Karar

**Resim dosya olarak diskte saklanır; gövde yalnız adresini taşır.**

```
depo        <kok>/<kullaniciId>/<dosyaId>.<uzanti>
kayit       files koleksiyonu: sahip, not, tip, boyut, olusturma
govde       <img src="/api/v1/files/<dosyaId>">
```

Beş alt karar:

1. **Dosya yolu kullanıcı yazısından ÜRETİLMEZ.** Hem klasör hem dosya
   adı sunucunun ürettiği kimliklerden gelir. Kullanıcının yazdığı
   hiçbir dize yola girmez.

2. **Depo konteynerin İÇİNDE DEĞİLDİR.** Bind mount ile dışarı bağlanır;
   konteyner her derlemede siliniyor.

3. **Dosya ucu oturum ister ve sahiplik kontrol eder.** `/api/v1` öneki
   zaten korumalı. Sahibi olmayan kayıt için 404 döner, 403 değil
   (ADR-0012).

4. **Sınır:** tek dosya en fazla 10 MB; yalnız `image/png`,
   `image/jpeg`, `image/gif`, `image/webp`. Tip dosyanın **içeriğinden**
   okunur, istemcinin söylediğinden değil.

5. **Video yüklenmez, bağlantı gömülür.** Ürün tanımındaki madde video
   için yürürlükte kalıyor.

## Neden diğerleri değil

### Resmi belgeye gömmek (base64)

Oto-kayıt belgenin tamamını gönderiyor. İçinde 5 MB'lik bir resim varsa
her kayıtta 5 MB yukarı gider ve Mongo'nun 16 MB'lik belge sınırı iki üç
resimde dolar. Saklama biçimi de %33 şişiriyor.

### Hotlink — resmi kaynak siteden çekmek

Her not açılışında o siteye istek gider. "Gizli defter" iddiası çöker:
kaynak site kullanıcının o notu ne zaman açtığını görür. ADR-0020'nin
yasakladığı şeyin tarayıcı tarafındaki karşılığı.

Ayrıca kaynak resmi siler ya da adresini değiştirirse not bozulur.

### Resmi Mongo'ya (GridFS) koymak

Veritabanını dosya sunucusu olarak kullanmak demek. Yedekleme, boyut ve
bellek davranışı değişir; ADR-0010 Mongo'yu belge deposu olarak seçti,
blob deposu olarak değil.

### Not başlığını klasör adı yapmak

Klasik yol aşımı (path traversal) kapısı: başlık değişiyor, içinde `/`
ve `..` olabiliyor, aynı ad iki kere konabiliyor. Kullanıcı girdisinden
dosya yolu üretmek güvenlik tabanının açıkça yasakladığı şey.

### Videoyu da yüklemek

Başka bir iştir, resim yüklemenin büyüğü değil: parça parça indirme
(range request), disk doluluğu, oynatıcı, kodek. 200 MB'lık bir dosya
yukarıdaki üç kısıtın hiçbirine sığmıyor. İhtiyaç belirirse ayrı bir ADR.

## Sonuçlar

**İyi yönü**

- Oto-kayıt hafif kalıyor: gövde her kayıtta yalnız metin ve adres
  taşıyor.
- Dışarıya hiç istek gitmiyor; resim de uygulamanın kendi sunucusundan
  iniyor.
- Yol aşımı imkânsız: yola kullanıcı girdisi girmiyor.
- Resim gizli kalıyor: adres tahmin edilse bile oturumsuz açılmıyor.

**Bedeli**

- Uygulamanın artık **iki** saklama yeri var: Mongo ve disk. Yedekleme
  ikisini birden kapsamak zorunda.
- Öksüz dosya mümkün: gövdeden silinen resmin dosyası diskte kalır.
  Temizliği ayrı bir iş (aşağıda).
- Kurulum bir adım uzadı: bind mount ayarlanmadan resim yüklenemiyor.

**Koda bırakılan**

- Öksüz dosyaların temizliği: gövde kaydında "bu nota ait ama gövdede
  geçmeyen dosyalar" işaretlenip sonra silinecek mi, yoksa diskte mi
  bırakılacak. İlk sürümde **bırakılıyor** — silme, geri alınamayan
  tek yönlü bir iş ve gövde kaydı yarıda kalabiliyor.

  **Kod bırakmayı seçti ve kapsam öngörülenden geniş çıktı.**
  `FileRepository` arayüzünde **hiç silme metodu yok**: `NewID`, `Create`,
  `FindByID`. `FileStore.Remove` var ama yalnız **başarısız yükleme**
  yolunda çağrılıyor (`upload_image_handler.go`) — yarıda kalan bir yüklemenin
  geçici dosyasını siliyor.

  Sonucu: gövdeden silinen resim diskte kalıyor (ADR bunu öngörmüştü) **ve
  ayrıca notun kendisi silindiğinde de resimleri kalıyor** (ADR bunu
  öngörmemişti). `delete_note_handler.go` `notes`, `search` ve `sections`
  koleksiyonlarına dokunuyor, `files`'a dokunmuyor
  ([ADR-0011](0011-dokuman-sinirlari.md)).

  **Bu madde hâlâ açık ve ağırlığı arttı.** Notu silmek kullanıcının
  "bu gitsin" dediği an; resmin kalması o beklentiyi karşılamıyor. Bir resim
  silme yolu yazıldığında en doğal yeri `delete_note_handler.go`.

- Depo kökünün yapılandırma adı ve varsayılanı.

  **Kod şöyle bağladı.** `files.root`, varsayılanı `/var/lib/smartnots/files` —
  **konteynerin içindeki** yol. `docker-compose.yml` onu bind mount ile
  makinenin diskine bağlıyor. Boş bırakılabiliyor: uygulama yine açılıyor ama
  yükleme ucu `KindUnavailable` dönüyor
  ([ADR-0014](0014-hata-yonetimi.md)) — yani resim olmadan da defter
  çalışıyor. Boyut sınırı ayrı bir anahtar: `files.max_bytes`.
