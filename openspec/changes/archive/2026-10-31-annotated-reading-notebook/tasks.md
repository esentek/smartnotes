# Tasks

## 1. İskelet

- [x] 1.1 Kullanıcının seçtiği web frontend ve backend ile boş uygulamayı oluştur ve kökün ayağa kalktığını doğrula
- [x] 1.2 Hexagonal klasörleri (çekirdek, uygulama, web adaptörü, kalıcılık adaptörü) aç ve çekirdeğin altyapı paketine bağımlı olmadığını doğrula
- [x] 1.3 Log portunu sürüm alanı ile ekle ve örnek bir kaydın sürüm içerdiğini doğrula
- [x] 1.4 `CHANGELOG.md` dosyasını 0.1.0 iskelet notuyla oluştur ve dosyanın kökte durduğunu doğrula

## 2. Kimlik

- [x] 2.1 Kayıt, giriş ve çıkış kurallarını çekirdekte yaz ve girişsiz defter erişiminin reddedildiğini testle doğrula
- [x] 2.2 Hesap yalıtımını çekirdekte yaz ve A'nın B notunu okuyamadığını testle doğrula
- [x] 2.3 Kimlik adaptörünü bağla ve korumalı bir isteğin oturumsuz reddedildiğini doğrula

## 3. Başlık ağacı

- [x] 3.1 Başlık oluşturma, ad değiştirme ve alt alta taşımayı çekirdekte yaz ve ağaç testlerinin geçtiğini doğrula
- [x] 3.2 Her başlıkta dört sistem statüsünün (Tekrar Okunacaklar, Okunacaklar, Okunanlar, Okunmayacaklar) üretildiğini ve silinemediğini testle doğrula
- [x] 3.3 Aynı başlıkta alt başlık ve notun birlikte durabildiğini testle doğrula
- [x] 3.4 Dolu başlık silme yasağını yaz ve içi doluyken silmenin reddedildiğini, boşken silindiğini testle doğrula
- [x] 3.5 Başlık API ve sol ağaç UI'sını bağla ve yeni başlığın dört statü ile göründüğünü doğrula

## 4. Okuma notları

- [x] 4.1 Not oluşturmayı Okunacaklar varsayılanı ile yaz ve yeni notun bu statüde olduğunu testle doğrula
- [x] 4.2 Link-only notu, URL'den başlık denemesini ve başarısızda elle başlığı yaz; gövdesiz kaydın açıldığını testle doğrula
- [x] 4.3 Aynı nota gövde ve link eklemeyi yaz ve yeni kayıt oluşmadan notun zenginleştiğini testle doğrula
- [x] 4.4 Statü değişimini yaz ve notun aynı başlık altında yeni statü düğümüne geçtiğini testle doğrula
- [x] 4.5 Not taşımayı yaz ve heading değişince statünün aynı kaldığını testle doğrula
- [x] 4.6 Not adı güncelleme ve silmeyi yaz; silince açıklamaların da kalktığını testle doğrula
- [x] 4.7 Not Ekle penceresi ve not sayfasını bağla; link kaydı ve Statü değiştir akışının ekranda çalıştığını doğrula

## 5. Satır içi açıklama

- [x] 5.1 Seçim aralığı, metin kopyası ve üst üste binme yasağını çekirdekte yaz ve çakışan seçimin reddedildiğini testle doğrula
- [x] 5.2 Ipliğe halka ekleme, değiştirme ve silmeyi yaz ve alta eklemenin önceki halkayı silmediğini testle doğrula
- [x] 5.3 Boyalı metin silmede onay ve onayda ipliğin silindiğini, vazgeçince kaldığını testle doğrula
- [x] 5.4 Gövde editinde ofseti metin kopyası ile hizalamayı yaz ve kaymış aralığın yeniden bulunduğunu testle doğrula
- [x] 5.5 Zengin yazı panelini ve YouTube/Vimeo gömmesini UI'da bağla; dosya yükleme olmadığını ve tıklayınca açıklamanın kutusuz açıldığını doğrula

## 6. Skill formları

- [x] 6.1 Serbest ve dil anlatımı (çeviri, anlatım, kelimeler) şemalarını kaydet ve dil formunun varsayılan olmadığını testle doğrula
- [x] 6.2 Etiketli yapıştırmayı forma, tanınmayanı serbest halkaya çeviren ayrıştırıcıyı yaz ve her iki yolu testle doğrula
- [x] 6.3 Ayrıştırıcının dış model API'si çağırmadığını kod taraması veya testle doğrula
- [x] 6.4 İkinci formun alta halka eklendiğini ve halka değiştirmenin diğerlerini bozmadığını testle doğrula
- [x] 6.5 Skill talimat metinlerini (`skills/` veya eşdeğeri) yaz ve bir örnek çıktının ayrıştırıcı testinden geçtiğini doğrula
- [x] 6.6 Yapıştırma ve form çizimini açıklama paneline bağla; dil bölümlerinin ayrı göründüğünü doğrula

## 7. Etiket dizini

- [x] 7.1 Etiketi ada göre tekilleştirip açıklamaya çoktan çoğa bağlamayı yaz ve iki notta aynı adın birleştiğini testle doğrula
- [x] 7.2 Seçilen başlık + alt ağaç + dört statü etiket listesini yaz ve kardeş başlığın listede olmadığını testle doğrula
- [x] 7.3 Sonuç sayfasının cümle, tam iplik ve not adını döndüğünü testle doğrula
- [x] 7.4 Sağ kenar listesi ve sonuç sayfasını UI'ya bağla; not adına tıklanınca ilgili seçime gidildiğini doğrula

## 8. Paylaşım

- [x] 8.1 Nota göre salt okunur paylaşımı yaz ve alıcının içeriği değiştiremediğini testle doğrula
- [x] 8.2 Paylaşımın yalnızca o notu verdiğini, sahibin ağacının gitmediğini testle doğrula
- [x] 8.3 Alıcı statüsünü paylaşım kaydında tut ve sahibin statüsünün değişmediğini testle doğrula
- [x] 8.4 Paylaşımı kesmeyi yaz ve notun alıcı listesinden kalktığını testle doğrula
- [x] 8.5 "Bana paylaşılanlar" UI'sını bağla; notun alıcının kendi başlıklarına karışmadığını doğrula

## 9. Entegrasyon

- [x] 9.1 Giriş → başlık → not → seçim → açıklama → etiket → paylaşım yolunu uçtan uca işle ve her adımın ekranda göründüğünü doğrula
- [x] 9.2 `openspec validate --change annotated-reading-notebook` komutunu çalıştır ve doğrulamanın geçtiğini doğrula

## Workflow follow-up

- Uygulama gözden geçirilip ilk sürüm oturunca değişikliği `/opsx-archive` ile arşivle.
- Arşiv sonrası ana spec'lerin `openspec/specs/` altında durduğunu doğrula.
