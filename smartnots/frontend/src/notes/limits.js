// Sunucudaki sınırların istemci karşılığı.

// MAX_BODY, gövdenin en fazla kaç karakter olabileceği.
//
// Sunucuda da yazılı (domain/note.go). İKİ YERDE OLMASI bilinçli: bu
// değer bir KURAL değil, kullanıcıya gösterilen bir SAYAÇ. Sunucudan
// sorulsaydı sayacı çizmek için bir ağ turu daha gerekirdi.
//
// Kuralın kendisi sunucuda: istemci sayacı yanlış gösterse bile sunucu
// sınırı aşan gövdeyi reddediyor (ADR-0027 kural 21).
export const MAX_BODY = 100000;

// MAX_SELECTED_TEXT, bir açıklamanın işaretlediği metnin saklanan
// uzunluğu.
//
// Sunucuda da yazılı (domain/annotation.go → MaxSelectedTextRunes) ve
// MAX_BODY ile aynı sebeple iki yerde: bu sayı kuralın kendisi değil,
// düğmeyi pasifleştirip sebebini yazmak için gereken bilgi. Sunucuya
// sorulsaydı her seçim değişiminde bir ağ turu olurdu.
//
// Kural sunucuda: istemci yanlış sayarsa sunucu yine reddediyor.
export const MAX_SELECTED_TEXT = 2000;

// MAX_TURN, bir halkanın metin içeriğinin karakter sınırı.
export const MAX_TURN = 10000;

// MAX_TURNS, bir iplikteki en fazla halka sayısı.
export const MAX_TURNS = 50;

// MAX_ANNOTATIONS, bir nottaki en fazla açıklama sayısı.
export const MAX_ANNOTATIONS = 500;

// MAX_TAG, bir etiket adının karakter sınırı.
//
// Sunucuda da yazılı (domain/annotation.go → MaxTagRunes). MAX_BODY ile
// aynı sebeple iki yerde: bu sayı kuralın kendisi değil, yazı kutusunu
// sınırlamak için gereken bilgi.
export const MAX_TAG = 50;

// MAX_TAGS, bir açıklamaya takılabilecek etiket sayısı.
export const MAX_TAGS = 20;
