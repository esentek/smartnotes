// Açık ipliğin gövdenin akışına yerleştirilmesi.

import { Extension } from "@tiptap/core";
import { Plugin, PluginKey } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";

import { aciklamaAraliklari } from "./annotations.js";

export const ACIKLAMA_KATMANI = new PluginKey("aciklamaKatmani");

// AciklamaKatmani, açık olan ipliğin kutusunu gövdeye yerleştirir.
//
// NİÇİN DEKORASYON, NİÇİN AYRI BİR PANEL DEĞİL (07 design → karar
// 11'in gerektirdiği yer): iplik "seçimin HEMEN ALTINDA, paragraf
// akışının içinde" açılıyor. Yani altındaki metin aşağı kayıyor, iplik
// metnin üstüne binmiyor. Sağda yüzen bir panel ya da üstte açılan bir
// pencere bunu veremezdi: ikisi de okunan cümleyle iplik arasındaki
// bağı koparıyor.
//
// Kutu WIDGET DEKORASYONU olarak konuyor ve yeri açıklamanın bittiği
// metni taşıyan BLOĞUN hemen sonrası. Metnin tam bittiği yere konsaydı
// satırın İÇİNE girer, cümleyi ortadan ikiye bölerdi.
//
// Kutunun kendisi React tarafından doluyor: burada yalnız boş bir `div`
// yerleştiriliyor, içine React portal ile yazıyor. Dekorasyonun içine
// elle HTML DİZESİ basmak ADR-0021'in yasakladığı yola girerdi —
// kullanıcının yazdığı metin o yoldan geçerse betik olarak
// çalıştırılabiliyor.
export const AciklamaKatmani = Extension.create({
  name: "aciklamaKatmani",

  addOptions() {
    return {
      // acik, o an açık olan açıklamanın kimliğini veren işlev.
      // İŞLEV olarak alınıyor, değer olarak değil: eklenti editörle
      // birlikte BİR KERE kuruluyor, açık iplik ise değişiyor.
      acik: () => null,

      // kutu, React'in içine yazdığı kapsayıcı `div`.
      kutu: () => null,

      // tur, bir açıklamanın ne taşıdığını söyleyen işlev:
      // "yazi" ya da "etiket".
      //
      // İŞLEV olarak alınıyor, değer olarak değil: eklenti editörle
      // birlikte bir kere kuruluyor, kayıtlar ise değişiyor.
      tur: () => "yazi",

      // suz, her işleme izin verip vermeyen süzgeç.
      //
      // NİÇİN BURADA: `filterTransaction` ProseMirror'da bir
      // EKLENTİ alanı, `editorProps` alanı DEĞİL. İlk hâlinde
      // `editorProps` içine yazılmıştı ve HİÇ ÇAĞRILMIYORDU —
      // yani açıklama silme onayı hiç çalışmıyordu. Deneyle
      // bulundu: onay işareti kontrolü bozulduğunda testler yeşil
      // kaldı, çünkü sınanan kod hiç koşmuyordu.
      suz: () => true,
    };
  },

  addProseMirrorPlugins() {
    const secenekler = this.options;

    return [
      new Plugin({
        key: ACIKLAMA_KATMANI,

        filterTransaction(tr, state) {
          return secenekler.suz(tr, state);
        },

        props: {
          decorations(state) {
            const araliklar = aciklamaAraliklari(state.doc);
            if (araliklar.size === 0) return null;

            const acikId = secenekler.acik();
            const kutu = secenekler.kutu();
            const suslemeler = [];

            for (const [id, aralik] of araliklar) {
              // "i" İKONU her açıklamanın SONUNDA.
              //
              // Alt çizgi tek başına "burada bir şey var" diyor ama ne
              // olduğunu söylemiyor; dahası alt çizgi birçok metinde
              // zaten vurgu demek. İkon hem açıklamanın varlığını hem
              // de tıklanabilir olduğunu söylüyor.
              const bu = id === acikId;
              const tur = secenekler.tur(id);

              suslemeler.push(
                Decoration.widget(aralik.son, () => ikon(id, bu, tur), {
                  side: 1,

                  // ANAHTAR AÇIK/KAPALI DURUMUNU DA TAŞIYOR.
                  //
                  // ProseMirror aynı anahtarlı widget'ı eşit sayıyor ve
                  // DOM'unu yeniden kurmuyor. Anahtar yalnız kimlik
                  // olsaydı ikon ilk çizildiği hâlde donar, iplik
                  // açılıp kapandığında dolup boşalmazdı.
                  key: "i-" + id + "-" + tur + (bu ? "-acik" : ""),
                  ignoreSelection: true,

                  // `stopEvent` VERİLMİYOR (varsayılan: durdurma).
                  // İkona yapılan tıklamanın gövdenin tıklama
                  // işleyicisine ULAŞMASI gerekiyor; ipliği açan orası.
                }),
              );

              if (!bu || !kutu) continue;

              const $son = state.doc.resolve(aralik.son);

              // Metin her zaman bir bloğun içinde durur; derinlik sıfır
              // olursa belgenin kökündeyiz ve `after` orada hata
              // veriyor. Olmaması gereken bir durum, ama dekorasyonun
              // içinde atılan hata editörün tamamını karartır.
              if ($son.depth === 0) continue;

              // `$son.depth` açıklamanın bittiği metni SARAN en yakın
              // blok. Liste maddesinin içindeki paragrafta `after(1)`
              // listenin tamamından sonrasını verirdi — iplik o zaman
              // cümlenin altında değil, listenin altında açılırdı.
              suslemeler.push(
                Decoration.widget($son.after($son.depth), () => kutu, {
                  // `side: 1`: kutu bu konumdaki başka içerikten SONRA
                  // duruyor.
                  side: 1,

                  // `key`: aynı açıklama açıkken dekorasyon yeniden
                  // kurulmuyor, yani içindeki yazı kutusu odağını
                  // kaybetmiyor.
                  key: "iplik-" + id,

                  // Kutu DÜZENLENEMEZ. Olmazsa ProseMirror onu gövdenin
                  // metni sanıp imleci içine sokar ve kullanıcının
                  // yazdığı iplik gövdeye karışırdı.
                  ignoreSelection: true,

                  // KUTUNUN İÇİNDEKİ OLAYLAR GÖVDEYE GİTMİYOR.
                  //
                  // İpliğin içinde kendi yazı yüzeyleri var ve onlara
                  // basılan her tuş DOM ağacında yukarı, gövdenin
                  // editörüne kadar çıkıyor. Durdurulmazsa gövde o tuşu
                  // kendi metnine uygulamaya çalışıyor: iplikte Enter'a
                  // basmak gövdeye paragraf eklerdi.
                  //
                  // Durdurma BURADA yapılıyor, React tarafında bir
                  // propagation durdurmasıyla değil. React dinleyicileri
                  // kök kapsayıcıda, yani gövdenin editöründen YUKARIDA
                  // duruyor: React tarafında durdurmak hem geç kalıyor
                  // hem de ipliğin kendi düğmelerini çalışmaz hâle
                  // getiriyor.
                  stopEvent: () => true,
                }),
              );
            }

            return DecorationSet.create(state.doc, suslemeler);
          },
        },
      }),
    ];
  },
});

// ikon, açıklamanın sonunda duran işareti üretir.
//
// NE TAŞIDIĞINA BAKIYOR (08 design → karar 2):
//
//   "yazi"     (i)   okunacak bir sey var
//   "etiket"    #    yalnizca baglanti noktasi
//
// İkisi birden varsa `(i)`: etiket zaten kutunun içinde görünüyor,
// yazı ise ancak açılınca. İki ikon çizmek bir cümlenin sonunu iki
// küçük işaretle doldurmak olurdu.
//
// DOLU = kapalı, BOŞ = açık. Durum renkle söyleniyor, fareyle
// üzerine gelmeyi beklemeden.
//
// BELGEYE YAZILMIYOR: bir dekorasyon, yani kaydedilen metne girmiyor
// ve kopyalanan metinde çıkmıyor. Kimliği `data-annotation-id` ile
// taşıyor — gövdenin tıklama işleyicisi işaretin kendisini de bu
// nitelikten tanıyor, yani ikon için ayrı bir yol yazılmıyor.
function ikon(id, acik, tur) {
  const etiketMi = tur === "etiket";

  const el = document.createElement("span");
  el.className = "aciklama-i" + (acik ? " acik" : "");
  el.textContent = etiketMi ? "#" : "i";
  el.setAttribute("data-annotation-id", id);

  const ad = etiketMi ? "Etiketli cümle" : "Bu cümlenin açıklaması var";
  el.setAttribute("title", acik ? "Kapat" : ad + " — açmak için tıkla");
  el.setAttribute("aria-label", acik ? "Kapat" : "Aç");
  el.contentEditable = "false";
  return el;
}
