# ADR-0025 — İstemci ağaçları

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0021](0021-istemci-guvenligi.md), [ADR-0022](0022-api-sozlesmesi.md)

## Bağlam

İlk sürümde tek istemci var: `web/` altında React uygulaması. Tek dosya,
`App.jsx`, 696 satır ve içinde on bileşen.

Kullanıcı proje ağacında dört istemci yüzeyi istiyor: `backend`, `desktop`,
`frontend`, `mobile`. Üçünün teknolojisi henüz seçilmedi.

## Karar

**Ağaç yerleşimi:**

```
smartnots/
  backend/       Go + Fiber v3
  frontend/      React + Vite + Tailwind      <-- mevcut uygulama buraya taşınır
  desktop/       boş — teknoloji seçilmedi
  mobile/        boş — teknoloji seçilmedi
```

**`frontend/` şu an tek çalışan istemcidir** ve React + Vite + Tailwind ile
kalır. Teknoloji değiştirmek için bir sebep yok; sorunlar teknolojide değil
yapıda.

**`App.jsx` bölünür.** 696 satırlık tek dosya, bileşen başına dosyaya ayrılır.
Bu bir **görsel değişiklik değildir**: ekranlar, düzen ve palet aynı kalır
([ADR-0022](0022-api-sozlesmesi.md)).

Bölme ölçütü: bir dosya bir bileşen. Bileşen bir iş yapar.

**`api.js` yeniden yazılır.** Yeni uç adreslerine ve `camelCase` alan adlarına
uyar ([ADR-0022](0022-api-sozlesmesi.md)).

**Metin biçimlendirme saf fonksiyon olur** ve ayrı dosyada durur
([ADR-0021](0021-istemci-guvenligi.md)). Test edilebilir olması güvenlik
gerekçesiyle zorunlu.

**`desktop/` ve `mobile/` birer `README.md` taşır**, başka hiçbir şey. İçerik
şudur: bu yüzey henüz yok, teknoloji seçilmedi, seçildiğinde ayrı bir ADR
yazılacak.

Boş klasör sürüm kontrolünde durmaz; `README.md` bu yüzden var ve niçin boş
olduğunu söylüyor — `.gitkeep` bunu söylemiyor.

**Üç istemci de aynı arka uca konuşur.** Ayrı uç kümesi, ayrı sürüm, ayrı
sözleşme yazılmaz. Sürümleme yolda ve ortak
([ADR-0022](0022-api-sozlesmesi.md)).

**Hiçbir istemci iş kuralı taşımaz.** İstemci tarafındaki doğrulama kullanıcı
deneyimi içindir; sunucu her şeyi yeniden doğrular
([ADR-0015](0015-dogrulama-yerlesimi.md)).

## Neden diğerleri değil

### Tek istemci (yalnız web)

En az iş. Elenme sebebi: kullanıcı ağaçta dört yüzey istiyor ve masaüstü
istemci ileride hedef. Klasörü şimdi açmak bedava; ileride ağacı yeniden
düzenlemek değil.

### Desktop için Electron

Web kodunu yeniden kullanır, tek teknoloji.

Karar **verilmedi**, erteledi. Bu uygulamanın masaüstüne niçin ihtiyacı olduğu
henüz belli değil (çevrimdışı çalışma mı, yerel dosya erişimi mi, yalnızca
pencere mi). Gerekçe belli olmadan teknoloji seçmek, gerekçeyi teknolojiye
uydurmak demek.

### `frontend/` yerine `web/` adında kalmak

Mevcut ad. Elenme sebebi: diğer üçü yüzey adıyla duruyor (`desktop`, `mobile`);
`web` yerine `frontend` demek tutarlı değil ama kullanıcının istediği yerleşim
bu ve `frontend` yaygın bir ad.

### TypeScript'e geçmek

Tip güvenliği, API sözleşmesinin istemcide de tipli olması.

Elenmedi, **ertelendi**. Gerçek bir iyileştirme olurdu ama bu değişikliğin
kapsamı zaten büyük: arka uç yeniden yazılıyor, veritabanı değişiyor, uçlar
değişiyor. Dil değişimini de aynı adıma koymak riski artırıyor. Ayrı bir karar
olarak sonra ele alınır.

### Her istemci için ayrı API sürümü

`/api/v1/web`, `/api/v1/desktop`. Elenme sebebi: aynı veriyi veren iki sözleşme
ayrışır ve iki yerde bakım gerektirir.

## Sonuçlar

**İyi yönü**

- Ağaç dört yüzeyi barındırıyor; yeni istemci eklemek yer açmak değil dosya
  yazmak oluyor.
- `frontend/` bölündükten sonra bir bileşeni değiştirmek 696 satırlık dosyayı
  açmayı gerektirmiyor.
- Boş klasörler niçin boş olduğunu söylüyor.

**Bedeli**

- İki klasör uzun süre boş kalacak.
- `App.jsx`'i bölmek görsel hiçbir kazanç getirmiyor; yalnız bakım kolaylığı.
  Kullanıcı açısından görünmez bir iş.
- İstemci JavaScript'te kaldığı için API sözleşmesi istemcide tipli değil.

**Koda bırakılan**

- `frontend/` içindeki klasör yapısı: bileşen başına dosya mı, özellik başına
  klasör mü. İkincisi büyüdükçe daha iyi; kod yazılırken karara bağlanacak.
