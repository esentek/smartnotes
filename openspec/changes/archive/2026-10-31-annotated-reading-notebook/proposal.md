# Proposal

## Why

Okunan makaleler tarayıcıda kaybolur; beğenilen yazıyı saklamak, anlamadığı cümleyi kendi dilinde açıklamak ve aynı konudaki parçaları sonra bir arada görmek ayrı araçlara dağılır. SmartNots, kişisel bir web okuma defteri olarak bu işi tek yerde toplar: konu ağacı, okuma statüsü, cümleye bağlı açıklama ve etiketle derleme.

## What Changes

- Tarayıcıda çalışan, hesaba bağlı, halka açık olmayan bir not uygulaması eklenir. Frontend ve backend teknolojisini kullanıcı seçer; çekirdek Clean/Hexagonal ve SOLID ayrımına uyar, DDD uygulanmaz.
- İç içe **başlık** ağacı eklenir. Her başlığın altında hem alt başlık hem not olabilir. Her başlıkta dört sabit statü bulunur: Tekrar Okunacaklar, Okunacaklar, Okunanlar, Okunmayacaklar.
- **Not** eklenir: isteğe bağlı kaynak linki, isteğe bağlı yapıştırılmış gövde, sonradan zenginleştirme. Yeni not Okunacaklar'a düşer. Statü not sayfasından değişir. Not başka başlığa taşınınca statü aynı kalır. Başlık, not ve açıklama için CRUD vardır. Dolu başlık silinmez.
- Gövde serbestçe düzenlenir. Kullanıcı bir parçayı seçer; parça renklenir; tıklanınca açıklama paragrafın içinde (kutu değil) açılır. Açıklama bir **ipliktir**: zengin yazı, video (YouTube/Vimeo linki), skill formu. Yeni parça alta eklenir; halka değiştirilebilir veya silinebilir. Boyalı metin silinirken onay istenir; onayda seçim ve açıklama birlikte gider.
- Ürünün tanımladığı **skill**ler etiketli form üretir. Kullanıcı çıktıyı kendi LLM'ine üretip yapıştırır. Uygulama LLM API çağırmaz; etiketlere göre açıklamayı çizer. Dil öğrenmek zorunlu değildir; çeviri+anlatım+kelime formu isteğe bağlı bir skill'dir.
- Açıklamaya **etiket** takılır. Bir başlığa tıklanınca sağ listede o başlık ve tüm alt başlıklardaki etiketler toplanır. Etikete tıklanınca cümle, açıklamanın tamamı ve kaynak not adı listelenir; ada tıklanınca ilgili nota gidilir.
- Bir not başka hesaba **salt okunur** paylaşılır. Karşı tarafta "Bana paylaşılanlar"da durur; kendi ağacına karışmaz. Paylaşanın içeriği değişmez. Alıcının o not için kendi statüsü olabilir.

## Capabilities

### New Capabilities

- `user-auth`: Hesap ile giriş, her kullanıcının kendi defteri, girissiz not yok
- `heading-tree`: İç içe başlıklar, dört statü, taşıma, yeniden adlandırma, doluyken silme yasağı
- `reading-notes`: Linkli/yazılı not, gövde, statü, taşıma, başlık, CRUD
- `inline-annotations`: Seçim, renk, açılır iplik, zengin yazı, video linki, silme onayı
- `skill-forms`: Skill çıktısını forma çevirme, yapıştırma, LLM'siz doldurma
- `tag-index`: Açıklama etiketleri, klasör alt ağacı listesi, etiket sonuç sayfası
- `note-sharing`: Nota göre salt okunur paylaşım ve "Bana paylaşılanlar"

### Modified Capabilities

- (yok — proje boş, mevcut spec yok)

## Impact

- Yeşil alan: henüz uygulama kodu yok. Bu değişiklik ilk ürün davranışını tanımlar.
- Etkilenen yüzeyler: kimlik, başlık API'si, not API'si, açıklama/iplik, etiket dizini, paylaşım.
- Bilinçli dışarıda: uygulama içi LLM çağrısı, video dosyası yükleme, halka açık keşif, birlikte düzenleme, kelime kartı / Anki uygulaması, gerçek zamanlı sohbet istemcisi.
- Mimari kısıt: iş kuralları arayüz ve kalıcılıktan ayrı (port/adapter); kullanıcı stack'i sonradan seçer.
