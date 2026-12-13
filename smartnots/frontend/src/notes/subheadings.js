// Ara başlıkların gövde belgesinden türetilmesi (ADR-0036 madde 4).

// NE SAKLANIYOR: hiçbir şey.
//
// Ara başlık gövdedeki `heading` düğümünün kendisi. Ayrı bir kayıt
// tutulsaydı gövde düzenlendiğinde ikisi ayrı düşerdi: kullanıcı
// başlığı siler, liste onu göstermeye devam eder ve tıklanınca
// gidecek yer bulunamazdı.
//
// Bedeli: liste her çizimde yeniden hesaplanıyor. Ölçüsü bir gövde
// ağacını bir kez gezmek — en uzun notta bile binlerce düğüm değil.

// araBasliklar, belgedeki başlık düğümlerini sırayla döner.
//
// Dönen her öğe:
//
//   sira   belgedeki kacinci baslik (0 tabanli). KIMLIK OLARAK
//          kullaniliyor cunku baslik dugumunun kimligi YOK ve
//          olmasina da gerek yok: liste govdeyle ayni anda
//          ciziliyor, yani sira ikisinde de ayni.
//   level  1, 2 ya da 3 (ADR-0032'nin izin verdigi seviyeler)
//   text   basligin duz metni
//
// SIRA NEDEN YETERLİ: tıklama DOM'daki o sıradaki başlığa kaydırıyor.
// Kalıcı bir kimlik gerekmiyor çünkü bu bir SAYFA İÇİ gezinme — kayıt
// dışına çıkan bir referans değil. Bölümler arası referans için ise
// bölümün kendi kimliği var (ADR-0036).
export function subheadings(belge) {
  const out = [];
  walk(belge, out);
  return out;
}

// gez, ağacı derinlik öncelikli dolaşır.
//
// ÖZYİNELEMELİ ve bu bilinçli: başlık yalnız kökte durmuyor —
// alıntının ya da liste maddesinin içinde de olabilir. Yalnız kökün
// çocuklarına bakılsaydı o başlıklar listeye hiç girmezdi ve
// kullanıcı gövdede gördüğü başlığı listede bulamazdı.
function walk(node, out) {
  if (!node || typeof node !== "object") return;

  if (node.type === "heading") {
    const text = plainText(node).trim();

    // BOŞ BAŞLIK LİSTEYE GİRMİYOR. Kullanıcı başlık biçimi verip
    // metni henüz yazmamış olabiliyor; adsız bir satır tıklanabilir
    // ama nereye gittiği okunamaz olurdu.
    if (text !== "") {
      out.push({
        order: out.length,
        // Seviye yoksa 1 sayılıyor: sunucu da aynısını yapıyor
        // (domain/document.go → temizDugumNitelikleri).
        level: node.attrs?.level || 1,
        text: text,
      });
    }

    // Başlığın İÇİNE girilmiyor: başlık içinde başlık olamıyor ve
    // metnini zaten topladık.
    return;
  }

  for (const c of node.content || []) walk(c, out);
}

// duzMetin, bir düğümün altındaki metni birleştirir.
function plainText(node) {
  if (!node || typeof node !== "object") return "";
  if (node.type === "text") return node.text || "";

  let s = "";
  for (const c of node.content || []) s += plainText(c);
  return s;
}

// baslikNumarasi, ara başlığın görünen numarasını üretir.
//
// Sayfanın numarası ile ara başlığın sırası birleşiyor: "2.1", "2.2".
// Birinci sayfada sayfa numarası 1, yani "1.1".
//
// SEVİYE HESABA GİRMİYOR ve bu bilinçli: iç içe seviyelerden
// ("2.1.1") gerçek bir numaralandırma üretmek, kullanıcının başlık
// seviyelerini tutarlı kullandığını varsaymayı gerektirir. Yapıştırılan
// bir makalede h1 ve h3 yan yana olabiliyor ve o varsayım tutmuyor.
// Düz sıra yanlış bir şey söylemiyor.
export function headingNumber(pageNumber, order) {
  return `${pageNumber}.${order + 1}`;
}
