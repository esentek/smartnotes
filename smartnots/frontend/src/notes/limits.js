// ROL:     -
//          Sunucudaki sınırların istemci karşılığı.
// KALIP:   -

// MAX_BODY, gövdenin en fazla kaç karakter olabileceği.
//
// Sunucuda da yazılı (domain/note.go). İKİ YERDE OLMASI bilinçli: bu
// değer bir KURAL değil, kullanıcıya gösterilen bir SAYAÇ. Sunucudan
// sorulsaydı sayacı çizmek için bir ağ turu daha gerekirdi.
//
// Kuralın kendisi sunucuda: istemci sayacı yanlış gösterse bile sunucu
// sınırı aşan gövdeyi reddediyor (ADR-0027 kural 21).
export const MAX_BODY = 100000;
