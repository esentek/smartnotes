# Tasks

## Change dışında yapılanlar

Bunlar kararın kendisi, change'in girdisi — `docs/` altında yaşıyorlar ve
2026-12-13'te güncellendiler:

- `docs/01-project-design/03-sozluk/` — halka türleri, iki şemanın alanları, kayıt,
  grup, parça, prompt terimleri. Kod adları buradan geliyor
  ([ADR-0024](../../../docs/02-architecture/adr/tr/0024-kod-ve-belge-dili.md)).
- `docs/01-project-design/01-kullanici-akislari/` — bölüm 6 yeni akışa göre
  yeniden yazıldı; bölüm 5'teki ipliğin şekli güncellendi.
- `docs/01-project-design/02-yetenekler/` — `skill-forms` artık spec'li.
- `docs/03-development-stages/README.md` — aşama 11 ve "Sırada".
- `CLAUDE.md` — `notes` modülünün sorumluluğuna dil notu eklendi.

Yeni ADR **gerekmiyor**: ADR-0011'in doküman şekli zaten `turns: [{ id, seq,
kind, schemaId, payload }]` yazıyor, ADR-0032 ise gövdeyi düzenliyor ve dil
notunun düz metin olması onu gevşetmiyor.

## 1. Domain: halka türü ve şema alanları

- [x] 1.1 `Turn` dil notunun şema alanlarını taşısın (iki şemanın başı + ortak
      kayıt listesi + baş kutularının sırası); serbest halka `Payload` ile
      çalışmaya devam etsin. Doğrulama: iki halka türünün de yuvarlak gidiş
      dönüşünü geçen `domain` testleri
- [x] 1.2 `ValidateTurn` dil notunu kabul etsin, serbest halka ve dil notu
      dışındaki her türü reddetsin. Doğrulama: kabul ve ret için ayrı test; var
      olan `TestSectionTurnKindComesFromServerNotRequest` hâlâ geçiyor
- [x] 1.3 Dil notu için serbest halkadan yüksek karakter sınırı tanımlansın
      (alanların toplam uzunluğu). Doğrulama: sınır altı kabul, sınır üstü ret testi
- [x] 1.4 Dil notu doğrulaması eksik alanı kabul etsin, şemada olmayan alanı atsın.
      Doğrulama: eksik alanlı ve fazla alanlı iki test
- [x] 1.5 Baş kutularının sırası alan adlarıyla saklansın; eksik ya da tanınmayan
      sırada şemanın varsayılan sırasına düşülsün. Doğrulama: saklanan sıra,
      eksik sıra ve şemada olmayan alan adı için üç test
- [x] 1.6 İpliğin parça sırası saklansın (Etiketler / Açıklamalar / Dil notu);
      sıra değiştirmek halkaların `Seq` numaralarına dokunmasın; sıra kaydı yoksa
      varsayılan düzene düşülsün. Doğrulama: sıra değişimi, numara kaymaması ve
      varsayılana düşme için üç test
- [x] 1.7 Kayıt grupları saklansın: grup başlığı artı kayıtların soru metinleri.
      Tazelemede eşleşen kayıt grubunda kalsın, eşleşmeyen gruplanmamış listeye
      düşsün ve yanlış gruba girmesin. Doğrulama: tazelemede korunma, eşleşmeyen
      kaydın düşmesi ve bir kaydın en fazla bir grupta olması için üç test
- [x] 1.8 `AnnotationSearchText` dil notunun alanlarını da gezsin — bugün yalnız
      `PlainText(t.Payload)` okuyor ve dil notu içeriği sessizce aranamaz olurdu.
      Doğrulama: dil notundaki bir kelimenin açıklama aramasında bulunduğu test

## 2. Ayrıştırıcı

- [x] 2.1 JSON bloğu bulma ve iki şemaya ayrıştırma yazılsın. Doğrulama: her iki
      şema için gerçek çıktıya benzeyen örneklerle test
- [x] 2.2 Etiketli metin ayrıştırması ikinci kademe olarak yazılsın. Doğrulama:
      JSON taşımayan ama etiket taşıyan metnin dil notuna döndüğü test
- [x] 2.3 Tanınmayan metin reddedilsin ve sebebi söylensin; iplikte halka
      oluşmasın. Doğrulama: ortadan kesilmiş JSON ve düz yazı için iki test, ikisi
      de ret üretiyor ve kayıt açmıyor
- [x] 2.4 Çok sözcüklü deyimin sözcükleri ve birleşik anlamı ayrıştırılsın.
      Doğrulama: tek sözcüklü ve iki sözcüklü girdi için iki test

## 3. Depolama ve uçlar

- [x] 3.1 Halka ekleme ve güncelleme uçları dil notunu kabul etsin. Doğrulama:
      `api` testi dil notu ekleyip geri okuyor
- [x] 3.2 Bir açıklamada tek dil notu kuralı uygulansın: ikinci yapıştırma var
      olanı tazelesin, yenisini eklemesin, ipliğin blok sırasını değiştirmesin.
      Doğrulama: üç kayıttan beş kayda geçen tazeleme testi
- [x] 3.3 Tazeleme serbest halkalara ve baş kutularının sırasına dokunmasın.
      Doğrulama: serbest halkaların içeriği ve sırası ile kullanıcının verdiği kutu
      sırasının tazeleme sonrası korunduğu testler
- [x] 3.4 Dil notunun silinmesi var olan halka silme yolundan geçsin. Doğrulama:
      dil notu silinince işaretin, etiketlerin ve serbest halkaların durduğu test
- [x] 3.5 Parça sırası değiştirme ucu eklensin. Doğrulama: sıra değiştiren istek
      sonrası okunan ipliğin yeni sırada geldiği test
- [x] 3.6 Kayıt gruplama uçları eklensin: grup açma, başlık değiştirme, kaldırma,
      kayıt taşıma, grup sırası. Doğrulama: grup kaldırılınca kayıtların silinmediği
      ve gruplanmamış listeye döndüğü test

## 4. İstemci: giriş, uyarı ve prompt kutusu

- [x] 4.1 İpliğin üst bandına "Dil notu ekle" eklensin; seçim balonuna
      dokunulmasın. Doğrulama: üst bantta çıktığı ve balonun değişmediği testler
- [x] 4.2 Uyarı adımı yazılsın: dil notunun ne olduğu, prompt gerektiği ve prompt
      kutusuna giden yol. Doğrulama: uyarının çıktığı ve vazgeçince iplikte hiçbir
      şey oluşmadığı testler
- [x] 4.3 Prompt kutusu şema seçimi ve iki yazılabilir alanla kurulsun; metin
      boşken prompt üretilmesin ve sebebi söylensin. Doğrulama: şema seçimi, dolu
      ve boş alan testleri
- [x] 4.4 Üretilen prompt salt okunur gösterilsin, dokunulmaması uyarısı yanında
      dursun, tek işlemle panoya kopyalansın. Doğrulama: kopyalama ve
      değiştirilemezlik testleri
- [x] 4.5 Prompt kutusunun tek işlemi kopyalamak olsun, en altta dursun ve yanında
      sıradaki adım yazılı olsun; kutuda yapıştırma alanı BULUNMASIN. Doğrulama:
      kopyalama, sonraki adımın yazılı olduğu ve yapıştırma alanının olmadığı
      testler
- [x] 4.6 Yapıştırma alanı dil notu parçasında dursun; prompt kutusu kapanınca açık
      gelsin, prompt üretmeden de ("Cevabım hazır") açılabilsin. Doğrulama:
      kopyaladıktan sonra açık gelme, doğrudan açma ve tazeleme testleri

## 5. İstemci: dil notunun çizimi

- [x] 5.1 Her baş alanı kendi başlığıyla ayrı kutuda çizilsin; cümle şeması
      varsayılan sırasında gelsin. Doğrulama: ayrı kutu ve varsayılan sıra testleri,
      eksik alan için boş kutu çizilmediği test
- [x] 5.2 Kelime şemasının başı çizilsin; tek sözcüklüde parçalar kutusu
      gösterilmesin, çok sözcüklüde her sözcük ve birleşik anlam görünsün.
      Doğrulama: iki ayrı çizim testi
- [x] 5.3 Kayıt listesi geldiği sırayla çizilsin; her kayıtta soru, başlık ve cevap
      birlikte görünsün. Doğrulama: üç kayıtlı form testi
- [x] 5.4 Alanlar düz metin olarak çizilsin: satır sonları korunsun, içerik React
      elemanına ayrıştırılsın, HTML olarak çizilmesin. Doğrulama: satır sonu testi
      ve `src/security.test.js` içine işaretleme görünümlü içeriğin düz yazı kaldığı
      test
- [x] 5.5 Kayıtsız dil notu yalnız başıyla çizilsin. Doğrulama: kayıt listesi boş
      olan dil notu testi

## 6. İstemci: üç parçalı iplik, sıralama ve gruplama

- [x] 6.1 `ThreadView` üç parçaya ayrılsın: Etiketler, Açıklamalar, Dil notu. Bugün
      etiketler sabit üstte ve bütün halkalar tek liste; bu düzen kalkıyor.
      Doğrulama: üç parçanın çizildiği ve boş parçanın hiç çizilmediği testler
- [x] 6.2 Açıklamalar ve Dil notu açılıp kapansın, kapalı gelsin, kapalı başlık
      kaç halka taşıdığını yazsın. Doğrulama: kapalı gelme, sayı yazma ve kapatıp
      açınca içeriğin durduğu testler
- [x] 6.3 Niyetle açılan parça açık gelsin — `ThreadView` bugün `baslangic` ile
      niyeti zaten biliyor, dil notu ona eklensin. Doğrulama: açıklama niyetiyle
      ve dil notu niyetiyle açılan ipliğin testleri
- [x] 6.4 Parça sırası değiştirilebilsin; sıra sunucuya yazılsın ve iplik kapanıp
      açıldığında korunsun. Doğrulama: taşıma, kalıcılık ve varsayılana düşme
      testleri
- [x] 6.5 Baş kutuları sıralanabilsin; verilen sıra tazelemede korunsun.
      Doğrulama: sıralama ve tazelemede korunma testleri
- [x] 6.6 Kayıt gruplama arayüzü: grup açma, başlık yazma, kayıt taşıma, grup
      sıralama. Grup içinde kayıt sıralama yolu sunulmasın. Doğrulama: gruplama,
      grup sırası ve grup içi sıralamanın sunulmadığı testler
- [x] 6.7 Sıralama ve gruplama klavyeyle de yapılabilsin. Doğrulama: fare olmadan
      parça taşıyan ve kayıt gruplayan testler

## 7. Şablon dosyaları

- [x] 7.1 Prompt şablonları istemci kodunda yaşasın ve `skills/` klasörü
      kaldırılsın. Doğrulama: `skills/` yok, üretilen prompt testleri geçiyor,
      depoda klasöre atıf kalmamış

## 8. Uçtan uca doğrulama

- [x] 8.1 `gofmt -l .` boş, `go vet ./...` temiz, `go test ./...` geçiyor
- [x] 8.2 İstemci `npx vitest run` ve `npm run build` geçiyor
- [x] 8.3 Uçtan uca akış gerçek uçlarla doğrulansın: dil notu ekle → kayıtları
      grupla → tazele → gruplama korunuyor → serbest halka ekle → kutuları sırala →
      parçaları sırala → arama dil notu içeriğini buluyor → not silinince dil notu
      da gidiyor
- [x] 8.4 Tarayıcıda elle kontrol: uyarı adımı, cümle ve kelime promptu üretme,
      gerçek bir dil modeli çıktısını yapıştırma, tazeleme, bozuk JSON'un
      reddedilmesi, parçaların kapalı gelmesi, iki seviyede sıralama, gruplama.
      Kontrolü kullanıcı kendi yaptı ve geçtiğini bildirdi (2026-12-13).
      Tarayıcıdan gelen düzeltmeler: kopyalama düğmesinin yeri, yapıştırmanın
      prompt kutusundan ipliğe taşınması, takip promptunun kaldırılması,
      parçaların ayrı zeminleri, dil notunun adı, alan başlıklarının ara başlık
      hâline gelmesi, başlık ile adın taban hizası

## Workflow follow-up

- Aşama kaydı `docs/03-development-stages/11-skill-formlari/` altına yazılır.
- Change arşivlenir ve delta spec'ler ana spec'lere geçirilir.
