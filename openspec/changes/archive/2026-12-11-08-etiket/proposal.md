# Proposal

## Why

Açıklama bitti (07). Kullanıcı bir cümleyi işaretleyip altına istediği
kadar yazı yazabiliyor. Ama yazdıkları **dağınık duruyor**: aynı konuya
beş ayrı notta değinmiş olabiliyor ve onları bir arada görmenin yolu yok.

Etiketin tek işi bu: bir cümleyi, defterin başka yerlerindeki ilgili
cümlelerle birleştirmek.

```
  Yazilim/Mimari/DDD      notunda bir cumle   #aggregate
  Veritabani/Mongo        notunda bir cumle   #aggregate
  Kitaplar/Evans          notunda bir cumle   #aggregate
        |
        v
  #aggregate -> UCU BIRDEN, her biri kaynak notuyla
```

## Değişen karar: kapsam kalktı, etiket EVRENSEL

İlk yazılan spec, konu başlığı ağacına bağlı bir kapsam tarif ediyordu:
bir başlık seçilince o başlığın ve **alt ağacının** etiketleri
toplanacaktı (`docs/01-project-design/01-kullanici-akislari` → 7).

O madde DÜŞTÜ. Etiket artık defterin tamamında evrensel: hangi konu
başlığının altında olursa olsun, aynı ad aynı etiket.

**Niçin:** kapsam, etiketin var olma sebebini kısıtlıyordu. Kullanıcı
aynı konuyu ağacın iki ayrı dalında işlediyse — ki asıl ihtiyaç tam
orada doğuyor — onları bir arada göremezdi.

NE DEĞİŞTİ: toplamanın kapsamı ve defter ekranındaki konu başlığına
bağlı ray.
NE DEĞİŞMEDİ: etiketin açıklamaya takılması, aynı adın tek etiket
sayılması, sonuçta işaretli cümle + açıklamalar + kaynak notun
gösterilmesi.

Bir yan kazanç: toplama iki sorgudan tek sorguya iniyor, alt ağaç
kimliklerini çıkarma adımı tamamen düşüyor.

## What Changes

```
sunucu    aciklamaya etiket tak / cikar
          butun etiketler + eslesme sayilari      tek aggregate
          bir etiketin butun eslesmeleri          tek aggregate
          YALNIZ ETIKETLI aciklama acma

istemci   secim balonuna ikinci dugme: "Etiket ekle"
          iplik kutusunda etiket bolumu ve "Etiket ekle"
          isaret ikonu ne tasidigina bakiyor:  (i) / #
          not sayfasinin rayi: iki gorunum
          etiket sonuc gorunumu ve ADRESI
```

**Etiketli cümle AYRI bir kayıt değil:** açıklaması olmayan bir
açıklama (`design.md` → karar 1). 07'de yazılan işaret, kutu,
uzlaştırma ve silme onayı olduğu gibi çalışıyor.

**Kapsam dışı:** etiket yeniden adlandırma, birleştirme, silme; etiket
rengi; otomatik etiket önerisi; etiketle arama kutusu. Hiçbiri
konuşulmadı.

## Impact

| Dosya | Ne |
|---|---|
`backend/.../domain/annotation.go` | Etiket kuralları zaten yazılı (07) |
`backend/.../application/command` | Etiket tak / çıkar, yalnız etiketli açıklama açma |
`backend/.../application/query` | Bütün etiketler, bir etiketin eşleşmeleri |
`backend/.../infrastructure` | İki aggregate sorgusu |
`frontend/src/notes/TagRail.jsx` | Boş kabuk dolacak, iki görünüm |
`frontend/src/notes/AnnotationBubble.jsx` | İkinci düğme |
`frontend/src/notes/ThreadView.jsx` | Etiket bölümü ve ekleme kutusu |
`frontend/src/notes/aciklamaKatmani.js` | İkon ne taşıdığına bakıyor |
`frontend/src/routes.jsx` | Etiket sonucunun adresi |

## Ne zaman bitti sayılır

Kullanıcı iki ayrı notta aynı etiketi takıp, birinden o etikete
tıkladığında ikisini birden görebiliyorsa.
