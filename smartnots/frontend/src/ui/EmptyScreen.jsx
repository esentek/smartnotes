// Orta kolonun boş hâli. TEK BİR YERDE duruyor, çünkü iki ayrı durum
// AYNI ekranı göstermek zorunda:
//
//   1. Henüz bir şey seçilmedi.
//   2. Adresteki kimlik geçersiz — ya hiç yok, ya başka hesaba ait.
//
// İkisi birbirinden ayırt edilemiyor olmalı. "Not bulunamadı" yazsaydı
// kullanıcı, kendisine ait OLMAYAN bir notun kimliğini adrese yazıp
// "bulunamadı" ile "yetkiniz yok" arasındaki farktan o notun var olduğunu
// öğrenirdi. Sunucu da aynı sebeple ikisine de 404 dönüyor (ADR-0012).
//
// İki ekran ayrı yazılsaydı biri değiştiğinde fark açılırdı ve o fark tam
// olarak sızıntının kendisi olurdu.

import { column } from "../ui.js";

export function EmptyScreen() {
  return (
    <p className={column + " py-10 text-muted leading-8"}>
      Soldan bir statü seç ya da Başlık / Not ekle.
    </p>
  );
}
