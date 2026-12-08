// ROL:     -
//          Sunucudan gelen düz konu başlığı listesini ağaca çeviren saf
//          fonksiyon. Ağ çağrısı, React, tarayıcı — hiçbirini bilmiyor.
// KALIP:   -

// buildTree, düz listeyi iç içe ağaca çevirir.
//
// Sunucu konu başlıklarını düz liste olarak gönderiyor ve her kayıt üst başlığıni
// taşıyor. İç içe yapı burada kuruluyor.
//
// Giriş:
//
//	[ {id:"a", parentId:"",  name:"Yazılım"},
//	  {id:"b", parentId:"a", name:"Mimari"} ]
//
// Çıkış:
//
//	[ {id:"a", name:"Yazılım", children:[
//	    {id:"b", name:"Mimari", children:[]} ]} ]
//
// Sıra: her seviyede ada göre, Türkçe harf sırasıyla. Sunucu da ada göre
// sıralı gönderiyor ama onun sıralaması bayt düzeyinde; "Çağrı" ile
// "Cihaz" arasındaki doğru sırayı tarayıcının karşılaştırıcısı biliyor.
//
// YETİM KAYIT: üst başlığı listede bulunmayan bir kayıt KÖKE alınıyor,
// atılmıyor. Sebebi şu — böyle bir kayıt normalde oluşmaz (silme kuralı
// dolu konu başlığını silmiyor), ama oluşursa kullanıcının o konu başlığını görüp
// taşıyabilmesi gerekir. Atılsaydı konu başlığı veritabanında durur, ekranda
// hiç görünmez ve kullanıcı onu kurtaramazdı.
export function buildTree(flat) {
  const rows = Array.isArray(flat) ? flat : [];

  // Her kayıt için bir düğüm. Kopya çıkarılıyor: gelen nesneler
  // değiştirilmiyor, çünkü çağıran taraf onları başka yerde de
  // kullanabilir.
  const nodes = new Map();
  for (const row of rows) {
    if (!row || !row.id) continue;
    nodes.set(row.id, {
      id: row.id,
      parentId: row.parentId || "",
      name: row.name || "",
      children: [],
    });
  }

  const roots = [];
  for (const node of nodes.values()) {
    const parent = node.parentId ? nodes.get(node.parentId) : null;
    if (parent) {
      parent.children.push(node);
    } else {
      // Üst başlığı yok (kök) ya da üst başlığı listede bulunamadı
      // (yetim). İkisi de köke.
      roots.push(node);
    }
  }

  sortRecursive(roots);
  return roots;
}

// sortRecursive, her seviyeyi ada göre sıralar.
//
// Karşılaştırma `localeCompare` ile ve Türkçe yerelle: varsayılan
// karşılaştırma "Z" ile "Ç" arasındaki sırayı yanlış veriyor, çünkü
// Türkçe alfabede Ç, C'den sonra ve D'den önce geliyor.
function sortRecursive(nodes) {
  nodes.sort((a, b) => a.name.localeCompare(b.name, "tr"));
  for (const node of nodes) {
    if (node.children.length > 0) sortRecursive(node.children);
  }
}

// NOTES_PREFIX, sanal Notlar düğümünün kimlik öneki.
//
// Gerçek bir konu başlığı kimliği Mongo'nun ürettiği onaltılık bir dizge;
// iki nokta içermiyor. Bu yüzden önek çakışmıyor ve bir satırın sanal olup
// olmadığı kimliğinden de anlaşılıyor.
export const NOTES_PREFIX = "notes:";

// notesIdFor, bir konu başlığının Notlar düğümünün kimliğini verir.
export function notesIdFor(topicId) {
  return NOTES_PREFIX + topicId;
}

// flattenVisible, ağacı ekranda çizilecek sıraya açar.
//
// Kapalı bir konu başlığının çocukları listeye girmiyor. `expanded`, açık
// satır kimliklerini tutan bir Set.
//
// HER BAŞLIĞIN ALTINA, alt başlıklarından ÖNCE sanal bir "Notlar" düğümü
// ekleniyor. Okuma statüleri onun altında yaşıyor. Önceden statüler
// başlığın doğrudan altındaydı ve alt başlıklarla aynı seviyedeydi;
// hangisinin konu hangisinin içerik olduğu okunmuyordu (design → karar 17).
//
// Notlar düğümü SANAL: veritabanında karşılığı yok. `buildTree`'ye değil
// buraya ekleniyor, çünkü `pickerRows` de aynı ağacı kullanıyor ve üst
// başlık seçicisinde Notlar çıkmamalı.
//
// Dönen her satır kendi derinliğini ve türünü taşıyor: girinti derinlikten,
// çizim biçimi türden geliyor.
export function flattenVisible(tree, expanded) {
  const out = [];

  function walk(nodes, depth) {
    for (const node of nodes) {
      const isExpanded = expanded.has(node.id);

      out.push({
        id: node.id,
        parentId: node.parentId,
        name: node.name,
        depth,
        kind: "topic",
        // Notlar düğümü her başlıkta var, dolayısıyla her başlık
        // açılabilir — alt başlığı olmasa bile.
        hasChildren: true,
        isExpanded,
      });

      if (!isExpanded) continue;

      const notesId = notesIdFor(node.id);
      out.push({
        id: notesId,
        parentId: node.id,
        name: "Notlar",
        depth: depth + 1,
        kind: "notes",
        hasChildren: true,
        isExpanded: expanded.has(notesId),
      });

      walk(node.children, depth + 1);
    }
  }

  walk(tree, 0);
  return out;
}

// pickerRows, üst başlık seçicisinin göstereceği satırları üretir.
//
// Her satır kendi DERİNLİĞİNİ taşıyor, yolunu taşımıyor: seçici girintiyle
// çiziliyor. Önceki biçim her satırda yolu ayraçla yazıyordu ("Yazılım /
// Mimari / DDD") ve atalar her satırda yeniden okunuyordu; girinti aynı
// bilgiyi tekrarsız veriyor (design → karar 12).
//
// exclude, listeye girmeyecek kimlikler. Taşıma penceresi konu başlığının kendisini
// ve torunlarını buraya veriyor. Torunlar da küme içinde olduğu için tek
// kontrol bütün DALI düşürüyor — ağaç biçiminde kayıp bir satır değil,
// kayıp bir dal görünüyor ve bu doğru olan.
export function pickerRows(flat, exclude) {
  const skip = exclude || new Set();
  const out = [];

  function walk(nodes, depth) {
    for (const node of nodes) {
      if (skip.has(node.id)) continue;
      out.push({ id: node.id, name: node.name, depth });
      if (node.children.length > 0) walk(node.children, depth + 1);
    }
  }

  walk(buildTree(flat), 0);
  return out;
}

// topicPath, bir konu başlığının kökten itibaren yolunu yazı olarak döner.
//
// Seçicide DEĞİL, bağlamlı eklemede kullanılıyor: ekleme bir ağaç
// satırından başladığında üst başlık sorulmuyor, "Yazılım / Mimari altına
// eklenecek" diye yazılıyor. Burada ayraç sorun değil çünkü bu bir seçenek
// listesi değil tek bir bilgi.
//
// Zincirde kayıp bir halka olursa (yetim kayıt) döngüye girmemek için adım
// sayısı sınırlı.
export function topicPath(flat, id) {
  const byId = new Map();
  for (const row of flat || []) {
    if (row && row.id) byId.set(row.id, row);
  }

  const row = byId.get(id);
  if (!row) return "";

  const parts = [row.name || ""];
  let current = row;
  for (let i = 0; i < 64; i++) {
    if (!current.parentId) break;
    const parent = byId.get(current.parentId);
    if (!parent) break;
    parts.unshift(parent.name || "");
    current = parent;
  }
  return parts.join(" / ");
}

// descendantIds, bir konu başlığının bütün torunlarının kimliklerini döner.
//
// Taşıma penceresinde gerekiyor: konu başlığının kendisi ve torunları hedef
// olarak seçilemez. Sunucu da reddediyor ama kullanıcıya baştan
// gösterilmemesi gerekiyor — reddedilecek bir seçeneği sunmak kötü.
export function descendantIds(flat, id) {
  const childrenOf = new Map();
  for (const row of flat || []) {
    if (!row || !row.id) continue;
    const key = row.parentId || "";
    if (!childrenOf.has(key)) childrenOf.set(key, []);
    childrenOf.get(key).push(row.id);
  }

  const out = new Set();
  const stack = [id];
  while (stack.length > 0) {
    const current = stack.pop();
    for (const child of childrenOf.get(current) || []) {
      if (out.has(child)) continue;
      out.add(child);
      stack.push(child);
    }
  }
  return out;
}
