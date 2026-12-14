# ADR-0039 — Dosya başlığının kapsamı: yalnız üretim dosyaları

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik tercih
- **İlgili:** [ADR-0005](0005-katmanlar.md), [ADR-0019](0019-test-stratejisi.md),
  [ADR-0023](0023-dosya-basligi-kurali.md), [ADR-0024](0024-kod-ve-belge-dili.md)

## Neyi değiştiriyor, neyi değiştirmiyor

**DEĞİŞEN —** [ADR-0023](0023-dosya-basligi-kurali.md)'ün tek bir maddesi:
başlığın **kapsamı**. "Her kod dosyasının başında" yerine "her **üretim**
dosyasının başında" geçiyor.

**DEĞİŞMEYEN —** ADR-0023'ün geri kalanı aynen yürürlükte:

- Başlığın biçimi: `ROL` ve `KALIP` satırları, `package`'tan önce.
- Altı `ROL` değeri ve hangi dosyaya hangisinin yazılacağı.
- Başlıktan sonra boş satır zorunluluğu ve teknik gerekçesi.
- Başlığın Türkçe yazılması, `ROL` / `KALIP` değerlerinin İngilizce kalması.
- Klasör ve dosya adlarının mimari terim taşımaması.

Yani bu ADR başlığı kaldırmıyor; **nereye yazılacağını** daraltıyor.

## Bağlam

ADR-0023 başlığı şöyle tanımladı:

```go
// ROL:     DRIVEN ADAPTER
//          application/note_repository.go'daki NoteRepository outbound
//          port'unu MongoDB ile karşılar.
// KALIP:   Adapter (GoF, yapısal)

package infrastructure
```

Var olma sebebi [ADR-0005](0005-katmanlar.md)'ten geliyor: klasör adları mimari
terim taşımıyor (`ports/`, `adapters/` diye klasör yok), dolayısıyla bir dosyayı
açtığında onun hexagonal şemadaki yerini **ad söylemiyor**. Başlık söylüyor.

`ROL` altı değerden biri:

```
  DRIVING ADAPTER · INBOUND PORT · OUTBOUND PORT
  DRIVEN ADAPTER  · DOMAIN       · COMPOSITION
```

**Sorun bu altı değerin hiçbirinin test dosyasına uymaması.**
`note_repository_test.go` ne driven adapter ne domain — o bir adapter'ın
*testi*. `topic_test.go` domain kodu değil, domain kodunun testi.

Başlık test dosyalarına da yazılmıştı ve sonuç şuydu: dosyanın gerçek rolü ile
yazan değer arasında bir ilişki yoktu. Bir test dosyası `DOMAIN` yazıyordu ama
`domain/` katmanının kuralları (hiçbir şey import etmez) onun için geçerli
değildi — testler `testing`, `testcontainers` ve sürücü import ediyor.

Yani başlık orada bilgi taşımıyor, **yanlış bilgi** taşıyordu: okuyan kişiye o
dosyanın katman kurallarına tabi olduğunu söylüyordu, oysa değildi.

Ayrıca ADR-0023'ün kendi yazdığı bir risk burada gerçekleşmiş oluyordu:

> Dosyanın rolü değişirse başlığın güncellenmesi gerekiyor; güncellenmezse
> yanıltıyor.

## Karar

**`ROL` / `KALIP` başlığı yalnız üretim dosyalarına yazılır.**
`*_test.go` dosyaları başlık taşımaz.

**Test dosyası bunun yerine düz bir açıklama yorumuyla başlar.** Yorum iki şeyi
söyler — neyin test edildiği ve hangi kararın karşılığı olduğu:

```go
// Not deposunun GERÇEK MongoDB'ye karşı testleri: sıralama,
// sahiplik filtresi, sayı gruplaması ve index'ler (ADR-0019).

package infrastructure_test
```

```go
// Ad biçimi, derinlik sınırı ve döngü yasağının testleri.

package domain_test
```

Bu yorum **ADR-0019'un ve ADR-0024'ün zaten istediği şey.** ADR-0024 şunu
yazmıştı: spec senaryosu ile test arasındaki eşleşme test **adından** değil,
testin üstündeki Türkçe yorumdaki atıftan okunur. Dosya başındaki yorum aynı
işin dosya düzeyindeki hâli.

**Başlığın olmaması bir eksiklik değil, doğru cevaptır.** Test dosyasının
hexagonal şemada bir yeri yok; olmayan bir şeyi yazmak başlığı süse çevirir ve
ADR-0023'ün amacını — dosyanın mimarideki yerini söylemek — bozar.

**Üretim tarafında kural aynen sıkı.** Bugün 118 üretim dosyasının 118'i başlık
taşıyor. Bu ADR o oranı düşürmüyor.

## Neden diğerleri değil

### Test dosyalarına da başlık yazmaya devam etmek (ADR-0023'ün hâli)

Kural tek cümle kalırdı: "her kod dosyası". İstisna yok, hatırlanacak bir şey
yok.

Elenme sebebi yukarıda ölçüldü: altı değerden hiçbiri uymuyor ve zorla seçilen
değer yanlış bilgi veriyor. 94 dosyada dört beş satır, toplam dört yüz satır
yorum — taşıdığı bilgi sıfır, taşıdığı yanlış bilgi gerçek.

### Yedinci bir `ROL` değeri eklemek: `TEST`

İlk bakışta en temiz çözüm. Kural "her kod dosyası" kalır, test dosyaları
`ROL: TEST` yazar.

Elenme sebebi: `TEST` diğer altısıyla aynı türden bir değer değil. Altısı
**mimarideki konumu** söylüyor (girişte mi, çıkışta mı, çekirdekte mi);
`TEST` ise **dosyanın türünü** söylüyor ve o bilgi zaten dosya adında yazıyor
(`_test.go`). Aynı kümeye iki farklı soruya cevap veren değer koymak, kümenin
anlamını bozuyor.

İkinci sebep: `KALIP` satırı da cevapsız kalıyor. Bir testin GoF kalıbı yok;
94 dosyada `KALIP: -` yazmak satırı tamamen boşa çıkarıyor.

### Testin hangi rolü test ettiğini yazmak (`ROL: DRIVEN ADAPTER testi`)

Bilgi taşır: dosya hangi katmanın testi olduğunu söyler.

Elenme sebebi: o bilgi zaten dosya adında ve klasöründe var.
`infrastructure/note_repository_test.go` hangi dosyayı test ettiğini adıyla
söylüyor. Başlık var olan bilgiyi tekrarlıyor; ADR-0023'ün var olma sebebi ise
**ad söylemiyor** olmasıydı.

### ADR-0023'ü yerinde düzeltip "her üretim dosyası" yazmak

En kısa yol: tek kelime değişir.

Elenme sebebi projenin kendi kuralı ([ADR-0001](0001-adr-sablonu.md)): yaşamış
bir karar yerinde düzeltilmez. ADR-0023'e dayanan 118 dosya var; madde bir
şeyi yönetmiş. Gövdesi değiştirilseydi test dosyalarına niçin başlık yazılıp
sonra niçin kaldırıldığı okunamaz hâle gelirdi.

### Kuralı olduğu gibi bırakıp ihlali görmezden gelmek

Başlıklar kaldırıldı, ADR "her kod dosyası" demeye devam etsin.

Elenme sebebi: bu, ADR disiplininin tam olarak önlemek için var olduğu durum.
Yazılı kural ile koddaki durum ayrıştığında ikisine de güvenilmez hâle geliyor
— bir sonraki dosyayı yazan kişi hangisine bakacağını bilemiyor.

## Sonuçlar

**İyi yönü**

- Başlık taşıdığı her yerde doğru bilgi taşıyor; bilgi taşımadığı yerde yok.
- Test dosyasının üstündeki yorum neyi kanıtladığını anlatıyor — okuyan kişi
  için `ROL: DOMAIN` satırından daha kullanışlı.
- 94 dosyada yaklaşık dört yüz satır yorum kalktı.
- ADR-0023'ün gövdesi ve 118 üretim dosyası hiç etkilenmedi.

**Bedeli**

- Kural artık tek cümle değil: "her kod dosyası" yerine "her üretim dosyası, ve
  test dosyaları düz açıklama yorumu taşır". Hatırlanacak bir istisna daha.
- Üretim ile test arasındaki sınır `_test.go` son ekine dayanıyor. Go'da bu
  sınır zaten kesin olduğu için risk yok, ama kural dil özelliğine bağlanmış
  oluyor.
- Test dosyasının üstündeki yorumun ne içereceği bu ADR'de örnekle anlatılıyor,
  biçimle değil. Biçim olmadığı için kalitesi yazanın dikkatine bağlı.

**Koda bırakılan**

- Başlık varlığının denetlenip denetlenmeyeceği
  ([ADR-0023](0023-dosya-basligi-kurali.md) bu maddeyi zaten açık bırakmıştı).
  Bu ADR denetimi kolaylaştırıyor: kural artık "üretim dosyası ⇒ başlık var"
  biçiminde, yani `pkg/archcheck` içinde tek bir koşulla ifade edilebilir.
  Denetlenemeyen kısım yine aynı: başlığın **doğru** olup olmadığı.
- Test dosyasının açıklama yorumunun zorunlu olup olmadığı. Bugün 94 dosyanın
  94'ü taşıyor, yani alışkanlık tutuyor; yaptırım yok.
