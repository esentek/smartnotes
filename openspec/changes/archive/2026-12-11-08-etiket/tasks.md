# Tasks

```
  grup 1   sunucu: etiket tak / cikar
  grup 2   sunucu: toplama ve sonuc
  grup 3   istemci: etiket takma yolu
  grup 4   istemci: ray ve sonuc gorunumu
  grup 5   dogrulama
```

Tasarım `design.md`'de, dokuz karar. Kurallar (`NormalizeTag`,
`MaxTagRunes`, `MaxTagsPerAnnotation`) 07'de yazıldı ve yerinde duruyor.

## 1. Sunucu — etiket tak / çıkar

- [x] 1.1 Depo: açıklamaya etiket ekleme ve çıkarma. Aynı ad iki kere
      takılmıyor; sınır `MaxTagsPerAnnotation`. Her sorgu **kullanıcı**
      kimliğiyle (ADR-0012)
- [x] 1.2 Uçlar: `POST /notes/:id/annotations/:aid/tags` ve
      `DELETE /notes/:id/annotations/:aid/tags/:tag`. İkisi de notun
      tamamını döndürüyor — istemci rayı yeniden çiziyor
- [x] 1.3 YALNIZ ETİKETLİ açıklama açılabiliyor: `AddAnnotation` zaten
      halkasız kayıt açıyor, yeni bir uç GEREKMİYOR — doğrula ve
      gerekiyorsa düzelt (design → karar 1)
- [x] 1.4 Testle doğrula: aynı ad iki kere takılmıyor; sınır dolunca
      reddediliyor; başka hesabın notuna takılamıyor ve cevap kaydın
      varlığını sızdırmıyor; açıklama silinince etiketleri gidiyor

## 2. Sunucu — toplama ve sonuç

- [x] 2.1 Bütün etiketler ucu: ad + eşleşme sayısı, sayıya göre sıralı.
      TEK `notes.aggregate`, yalnız `userId` süzgeciyle — alt ağaç
      adımı YOK (design → karar 3)
- [x] 2.2 Bir etiketin eşleşmeleri ucu: işaretli metin, açıklamanın
      tamamı, kaynak notun adı ve kimliği. Yalnız etiketli açıklamalar
      da geliyor
- [x] 2.3 Index: `annotations.tags` üzerinde, `userId` ile birlikte.
      Olmadan her sorgu bütün notları tarar (ADR-0016)
- [x] 2.4 Testle doğrula: ağacın ayrı dallarındaki eşleşmeler birlikte
      geliyor; dört statü de kapsamda; aynı ad bir kez görünüyor; başka
      hesabın notları hiç taranmıyor; eşleşmesi olmayan ad boş dönüyor

## 3. İstemci — etiket takma yolu

- [x] 3.1 Seçim balonuna ikinci düğme: "Etiket ekle". Aynı kaydı açıyor,
      ayrı bir kayıt DEĞİL (design → karar 4)
- [x] 3.2 İplik kutusunun üst bandına "Etiket ekle", "Kaldır"ın yanına
- [x] 3.3 Etiket kutusu: kullanıcı yalnız adı yazıyor, `#` çizimde
      ekleniyor (design → karar 5)
- [x] 3.4 Kutu yazarken var olan etiketleri öneriyor; öneri `Tüm
      etiketler` ucundan geliyor, ayrı uç değil (design → karar 9)
- [x] 3.5 İplik kutusunda etiket bölümü: "+ Açıklama ekle"nin ÜSTÜNDE,
      başlık + ince çizgi + `#ad` listesi (design → karar 6)
- [x] 3.6 İşaret ikonu ne taşıdığına bakıyor: yazı varsa `(i)`, yalnız
      etiket varsa `#` (design → karar 2)
- [x] 3.7 Testle doğrula: balondan etiket eklemek işaret koyuyor; yalnız
      etiketli cümle aynı kutuyu açıyor; sonradan yazı eklenince aynı
      kayıt zenginleşiyor; ikon duruma göre değişiyor

## 4. İstemci — ray ve sonuç görünümü

- [x] 4.1 Ray iki görünüm: "Bu notun etiketleri" ve "Tüm etiketler".
      İkisinde de TOPLAM eşleşme sayısı yazıyor (design → karar 7)
- [x] 4.2 Etiket sonucu: ekranın ortasında katman, her eşleşmede
      işaretli metin + açıklamalar + kaynak notun adı
- [x] 4.3 Sonucun ADRESİ var: `/e/<etiketAdi>`. Sayfa yenilenince aynı
      görünüm geliyor, geri düğmesi geldiği yere döndürüyor
      (design → karar 8)
- [x] 4.4 Kaynak notun adına tıklamak o notu açıyor
- [x] 4.5 Testle doğrula: adres yenilemeye dayanıyor; geri düğmesi
      çalışıyor; eşleşmesi olmayan etiket boş ekran veriyor ve kaydın
      varlığını sızdırmıyor

## 5. Doğrulama

- [x] 5.1 Her yeni korumayı BOZARAK sına — koruma ısırmıyorsa test
      değersiz
- [x] 5.2 `npx vitest run`, `npm run build` ve `go test ./...` geçsin
- [ ] 5.3 Tarayıcıda: iki ayrı notta aynı etiketi tak, birinden tıkla —
      ikisi birden gelsin
- [ ] 5.4 Tarayıcıda: bir cümleye YALNIZ etiket tak — altı çizilsin,
      yanında `#` çıksın, tıklayınca kutu açılsın
- [ ] 5.5 Tarayıcıda: "Tüm etiketler" görünümü, öneri listesi, sonuç
      adresinin yenilenmesi

## 6. Tarayıcı düzeltmeleri

Kullanıcının ilk tarayıcı denemesinden çıkan düzeltmeler. Hepsi
arayüz; uç, şema ve sorgu değişmedi.

- [x] 6.1 Etiketler bloğu işaretli cümlenin HEMEN ALTINA, açıklamaların
      üstüne taşındı — en altta son açıklamanın eki gibi okunuyordu
- [x] 6.2 "Açıklama ekle" ipliği AÇIYOR ve yazı kutusu hazır geliyor —
      kullanıcı niyetini zaten söylemişken ikinci bir düğmeye
      bastırıyordu
- [x] 6.3 "Etiket ekle" ipliği etiket kutusu AÇIK açıyor — aynı sebep
- [x] 6.4 `ThreadView` `key={id}` aldı: başka cümleye geçince kutu
      yeniden doğuyor, yoksa açılış kipi yalnız ilk seferde işlerdi
- [x] 6.5 Kaldırma uyarısı ETİKETİ de sayıyor — yalnız etiketli kutuda
      "bu açıklama kaldırılacak" diyordu, oysa giden şey etiketlerdi
- [x] 6.6 Uyarı, aynı etiketin BAŞKA NOTLARDA kalacağını yazıyor
- [x] 6.7 Depo testi: bir nottan etiket çıkarmak aynı etiketi başka
      notlarda bırakıyor (`UpdateMany` ile bozularak doğrulandı)
- [x] 6.8 Başlık yazı tipi: `@fontsource-variable/manrope` npm'den,
      `font-label` ailesi; "İŞARETLİ CÜMLE" / "ETİKETLER" ve bant
      düğmeleri bir tık büyüdü

- [x] 6.9 Not silme onayı notun DÖKÜMÜNÜ gösteriyor: kaç açıklama,
      kaç yazı, kaç resim, kaç kaynak — ve etiketler sayıyla değil
      ADLARIYLA
- [x] 6.10 Döküm yalnız dolu notta; boş notta eski kısa metin kalıyor
- [x] 6.11 Sayım saf fonksiyonda (`noteContents`) ve gövdeyi
      EKRANDAKİ hâliyle alıyor — kaydedilmemiş resim de sayılıyor

- [x] 6.12 Spec düzeltmesi: `inline-annotations` "kaldırmada onay
      istenmez" diyordu, oysa kodda onay şeridi var. Eski gereksinim
      REMOVED, yerine "Açıklama kaldırılmadan önce ne gideceği sorulur"
      geldi

## Workflow follow-up

- **Ürün belgesi düzeltilecek.**
  `docs/01-project-design/01-kullanici-akislari` → 7 hâlâ alt ağaç
  kapsamını anlatıyor; o madde düştü (proposal → Değişen karar). Belge
  bu change bitince yeniden yazılır.
- **Etiket yeniden adlandırma yok.** Yazım hatası düzeltmenin tek yolu
  etiketi kaldırıp yenisini takmak. İhtiyaç belirirse ayrı bir change.
- **Türkçe büyük/küçük harf** bilerek AYRIM sayılıyor (design → karar
  9). `strings.ToLower` Türkçe'de yanlış sonuç veriyor ve elle eşleme
  yazmak her Türkçe metinde sessiz hata riski demek.
