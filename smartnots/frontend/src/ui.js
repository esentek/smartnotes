// Bütün ekranların paylaştığı Tailwind sınıf sabitleri. Tasarım dili
// tek yerde: yuvarlak köşe, sıcak kademe, accent vurgusu.

// Kenarlıklar `line`, ikincil metin `muted`. İkisi de Tailwind'in `stone`
// tonlarının yerine geçti: stone soğuk bir gri ve sıcak zemin (`paper`)
// üstünde grileşiyordu (05-not-yuzeyi design → karar 1).

export const field =
  "w-full rounded-2xl border border-line bg-white px-3 py-2.5 text-sm outline-none focus:border-accent";

export const btn =
  "rounded-2xl bg-accent text-white px-4 py-2.5 text-sm hover:opacity-90 disabled:opacity-40";

export const ghost = "rounded-2xl px-3 py-2 text-sm text-muted hover:bg-mist";

// btnSoft, ikincil eylem düğmesi: kod gönderme gibi, akışı bitirmeyen
// ama bir şey yapan düğmeler.
//
// Etiketi `ink`'te kaldı, `muted`'a çekilmedi: bu bir düğme yazısı,
// ikincil metin değil. Düğmenin ikincilliğini zemini ve kenarlığı
// anlatıyor, yazısının soluklaşması okunurluğu düşürürdü.
export const btnSoft =
  "rounded-2xl border border-line bg-white px-4 py-2.5 text-sm text-ink hover:bg-mist disabled:opacity-40";

// kolon ve olcu, orta kolonun hizası. İKİ SAYFA DA bunları kullanıyor —
// liste ve not sayfası aynı kutuyu paylaşıyor, hizaları ayrı düşerse
// nota her geçişte içerik yana zıplar (05-not-yuzeyi design → karar 7).
//
// Sarmalayıcı yerine SABİT kullanılıyor çünkü not sayfasının künyeyi
// gövdeden ayıran çizgisi yatay boşluğun DIŞINA taşıyor: tek bir
// sarmalayıcı o çizgiyi kenarlardan kırpardı. Tek kaynak artık
// sarmalayıcı değil, bu iki sabit.

// column, yatay boşluk. Yazı kenardan değil içeriden başlıyor.
export const column = "px-5 lg:px-12";

// measure, okuma genişliği: satırda 70-80 karakter. Daha genişi uzun
// makalede gözü satır başına döndürürken yorduruyor.
export const measure = "max-w-[42rem]";

// --- İPLİĞİN DÜĞMELERİ ---
//
// İpliğin üst bandındaki ve parçalarındaki küçük düğmeler. Sayfanın
// büyük düğmelerinden (`btn`, `btnSoft`) AYRI: iplik gövdenin akışında
// duran küçük bir kutu ve oradaki düğmeler 2.5 birimlik dolgu taşırsa
// kutu düğme tarlasına dönüyor.
//
// Önce yalnız yazıydılar — ne tıklanabilir oldukları ne de nerede
// bittikleri belliydi. Kenarlık ve beyaz zemin ikisini de söylüyor.
export const threadButton =
  "rounded-xl border border-threadLine bg-white px-2.5 py-1 font-label " +
  "text-[0.8125rem] font-medium text-ink shadow-sm transition-colors " +
  "hover:border-mark hover:text-mark " +
  "disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:border-threadLine " +
  "disabled:hover:text-ink";

// threadButtonDanger, GERİ ALINAMAZ işler: kaldır, sil.
//
// Kırmızı zemin, hover'da değil BAŞTAN. Önce yalnız üstüne gelince
// kırmızılaşıyordu; o hâlde "Kaldır" ile "Etiket ekle" aynı düğme gibi
// duruyordu ve biri açıklamayı yok ediyordu.
export const threadButtonDanger =
  "rounded-xl border border-red-200 bg-red-50 px-2.5 py-1 font-label " +
  "text-[0.8125rem] font-medium text-red-700 transition-colors " +
  "hover:bg-red-100 hover:border-red-300";
