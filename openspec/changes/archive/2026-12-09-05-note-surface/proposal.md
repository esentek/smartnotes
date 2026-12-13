# Proposal

## Why

Not kaydının tamamı 04'te çalıştı: ekleniyor, gövdesi dolduruluyor, statüsü
değişiyor, taşınıyor, siliniyor. Ama yüzeyi bir okuma defterine benzemiyor.

Üç somut sebep:

1. **Hiç yazı tipi seçilmemiş.** `index.html` ve `index.css` içinde font
   tanımı yok; Tailwind'in varsayılanı devrede ve o da işletim sisteminin
   arayüz fontu (Windows'ta Segoe UI). Uzun makale okunan bir uygulama bir
   ayarlar penceresi fontuyla yazılıyor.
2. **Renk kademesi iki tonda kalmış.** Sayfa zemini (`paper`) ve beyaz.
   Satırların kendi zemini yok, aralarında çizgi yok. Üç kademesi olmayan
   arayüz düz görünüyor.
3. **Liste satırı tıklanabilir görünmüyor.** Arka plan yalnızca imleç
   üstüne gelince beliriyor; o ana kadar satır düz metin gibi duruyor.

Bu change bunları toplar ve yüzeye ait her yeni iş buraya ekleniyor.

## Change açık kalır

Bu change arşivlenmeden duracak ve yüzeye ait her yeni iş buraya görev
olarak eklenecek. Sebebi: arka uç değişmediği sürece her tasarım
düzeltmesi için ayrı change açmak, işin kendisinden uzun sürüyor.

Arşivleme koşulu tek: **cümle seçip altına açıklama ekleme işine
geçildiğinde** bu change kapanır ve `06-inline-annotations` açılır. O iş
arka uç, aralık saklama ve yeni bir ADR gerektiriyor; bu change'in içine
sığmaz.

Bedeli bilinerek alınıyor: change açık kaldığı sürece buradaki kararlar
`openspec/specs/reading-notes/spec.md` içine geçmez, yani "uygulama şu an
neyi garanti ediyor" sorusunun cevabı ana spec ile bu change'e dağılır.
Arşivlemede bir kerede kapanır.

## What Changes

**Liste sayfası**

- Kolon sayfanın ortasından sola, ağaca yakın bir yere taşınır. Not sayfası
  da aynı hizaya gelir; ikisi aynı kutuyu paylaştığı için biri ortada biri
  solda olursa nota tıklandığında içerik yana zıplar.
- Statü adı ve konu başlığı yolu okunabilir bir başlık düzenine girer.
- Listenin üstüne `Notlar` başlığı gelir.
- Her satırın başında nokta işareti durur. **Numara kullanılmaz:** sıra
  sunucudan geliyor ve son dokunulan nota göre değişiyor; numara sabit bir
  sıra olduğunu söyleyip yalan söylerdi.
- Satır zemini varsayılan olarak dolu. İmleç üstüne gelince zemin
  değişmez, satırın etrafında çerçeve çizilir.
- Kaynak linki satırda tam adres yerine yalnızca alan adıyla yazılır
  (`medium.com`), tam adres not sayfasında kalır.
- "Not ekle" bağlantısı liste doluyken de görünür; şu an yalnızca liste
  boşken var.

**Tasarım dili**

- Yazı tipi ikiye ayrılır: arayüz (ağaç, düğmeler, etiketler) sans kalır,
  içerik (not adı, not gövdesi) serif olur.
- Palet camgöbeği ailesine çekilir: sıcak krem kalkar, yedi kademe gelir.
  Vurgu rengi (`accent`) değişmez.
- Notun işlemleri üç nokta menüsünde toplanır; künye yalnız ada ve
  kaynağa kalır.
- "Metni düzenle" kalkar: gövde her zaman yazılabilir ve kendiliğinden
  kaydedilir.
- Kaynak linki değiştirilebilir hâle gelir (yeni uç).
- `index.css` içindeki ölü kurallar silinir: `mark.ann` ve `.thread-block`
  ilk sürümden kalmış, açıklama için yazılmış, hiçbir yerden çağrılmıyor.

## Kapsam dışı

- **Açıklama:** cümle seçme, renklendirme, iplik, `Realign`. `06` işi.
- **Ağaç:** sol kolonun görünümü ve davranışı. 03'te kuruldu, çalışıyor.
- **Not ekleme penceresi** ve kaynak linki doğrulaması. 04'te kuruldu.
- **Arka uç, kaynak linki ucu dışında.** Başka hiçbir uç, alan ya da
  index değişmiyor.
- **Vurgu renginin değişmesi.** Zemin vurguya yaklaştırıldı, tersi değil:
  `accent` ağaçta, pencerelerde, düğmelerde ve giriş ekranlarında
  yerleşik, değiştirmek on üç dosyaya yayılırdı.

## Capabilities

### New Capabilities

Yok. Yetenek sayısı dokuzda kalıyor
(`docs/01-project-design/02-yetenekler/`).

### Modified Capabilities

- `reading-notes`: iki madde değişiyor, altı madde ekleniyor.

  **Değişen:** `İstemcide not listesi` (satır biçimi, nokta işareti,
  `Notlar` başlığı, not ekleme bağlantısının her zaman durması) ve
  `İstemcide not sayfası`.

  **Eklenen:** `Satır tıklanabilir olduğunu dinlenme hâlinde gösterir`,
  `Listede kaynak yalnızca alan adıyla yazar`, `Liste ile not sayfası
  aynı hizada durur`, `İçerik ve arayüz farklı yazı tipleriyle çizilir`,
  `Kaynak linki değiştirilebilir`, `Gövde doğrudan yazılır ve
  kendiliğinden kaydedilir`, `Not işlemleri tek menüde toplanır`.

Renk değerlerinin kendisi spec'e girmiyor: hangi altılık kodun
kullanıldığı sunum kararı, bir yeteneğin garanti ettiği davranış değil.
`design.md` içinde duruyor. Yazı tipi ayrımının VAR OLMASI spec'te,
hangi yığının seçildiği design'da.

## Impact

Ağırlık istemcide:

| Dosya | Ne oluyor |
|---|---|
`frontend/tailwind.config.js` | renk tokenları, font yığınları |
`frontend/src/index.css` | ölü kurallar silinir |
`frontend/src/ui.js` | sınıf sabitleri kademeye uyarlanır |
`frontend/src/notes/NoteList.jsx` | baştan düzenlenir |
`frontend/src/notes/NotePage.jsx` | künye, menü, yazı yüzeyi, oto-kayıt |
`frontend/src/notes/NoteActions.jsx` | **yeni** — üç nokta menüsü |
`frontend/src/notes/source.js` | **yeni** — alan adı çıkarma |
`frontend/src/api/notes.js` | `updateSource` eklenir |
`frontend/src/Desk.jsx` | ana kutunun hizası, üst bant |
`backend/.../application/note_repository.go` | `UpdateSourceURL` portu |
`backend/.../infrastructure/note_repository.go` | port karşılığı |
`backend/.../command/update_source_handler.go` | **yeni** |
`backend/.../api/server.go` | `PATCH /notes/:id/source` |
`backend/.../notes/module.go` | handler bağlanır |

Arka uçta tek iş var: kaynak linkini değiştiren uç (design → karar 12).
Yüzeyin eksik parçasıydı — "Linki Düzenle" için sunucuda karşılık yoktu.
Yeni paket yok, yeni index yok, yeni alan yok.
