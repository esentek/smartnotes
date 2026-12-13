# Tasks

## Change dışında yapılanlar

Karar belgeleri change'in girdisidir, `docs/` altında yaşarlar:

- [ADR-0037](../../../docs/02-architecture/adr/tr/0037-posta-gonderimi.md) —
  posta gönderimi; ADR-0020'nin "hiç çıkmaz" maddesini düşürüyor, geri kalanını
  yürürlükte bırakıyor. **Yazıldı (2026-12-13).**
- ADR-0020'nin başına düşen maddenin notu eklendi, gövdesine dokunulmadı.
- ADR indeksine satır eklendi.

## 1. Posta göndericisi

- [x] 1.1 Gönderim arayüzü `application/` altına yazılsın; `dev` ve `smtp`
      kipleri onu karşılasın. Doğrulama: use case'lerde kip dallanması
      geçmediğini gösteren test
- [x] 1.2 `smtp` göndericisi `net/smtp` ile yazılsın, TEK dosyada. Doğrulama:
      `net/smtp` dizgesinin yalnız o dosyada geçtiğini sınayan test
      (`arch_test.go` kalıbında)
- [x] 1.3 Yapılandırmaya `smtp_host`, `smtp_port`, `smtp_username`,
      `smtp_password`, `smtp_from` eklensin; kullanıcı adı ve şifre ortam
      değişkeninden gelsin. Doğrulama: eksik alanla açılışın reddedildiği test
- [x] 1.4 Kimlik bilgisi log'a ve hata mesajına girmesin. Doğrulama: gönderim
      hatasında dönen mesajın ve log kaydının şifreyi taşımadığı test
- [x] 1.5 Gönderime zaman aşımı konsun. Doğrulama: yanıt vermeyen sunucuda
      isteğin sınırlı sürede hata döndüğü test
- [x] 1.6 `http.Client` yasağının testi hâlâ geçsin — ADR-0037 onu
      düşürmüyor. Doğrulama: var olan `forbidOutboundNetwork` testi yeşil

## 2. `smtp` kipinin açılması

- [x] 2.1 "smtp seçilirse uygulama açılmaz" kilidi kalksın; yerine açılışta
      bağlantı denemesi gelsin ve kurulamazsa uygulama açılmasın. Doğrulama:
      erişilemeyen sunucuyla açılışın reddedildiği test
- [x] 2.2 Kod `smtp` kipinde yanıtta dönmesin, `dev` kipinde dönmeye devam
      etsin. Doğrulama: iki kip için iki test
- [x] 2.3 Üretimde `dev` kipinin açılışı engellemesi aynen sürsün. Doğrulama:
      var olan test yeşil
- [x] 2.4 İstemci `devCode` alanının yokluğunda "posta kutunu kontrol et"
      desin. Doğrulama: alan var ve yokken iki çizim testi

## 3. Doğrulama kodunun amacı

- [x] 3.1 Kod kaydına `purpose` eklensin (`register` / `password-reset`);
      doğrulama hem kodu hem amacı karşılaştırsın. Doğrulama: başka amaç için
      üretilmiş kodun reddedildiği test
- [x] 3.2 "Yeni kod eskisini geçersiz kılar" kuralı amaç başına işlesin.
      Doğrulama: kayıt kodu istemenin duran şifre sıfırlama kodunu öldürmediği
      test
- [x] 3.3 Var olan kayıt akışı bozulmasın. Doğrulama: ömür, deneme sınırı ve
      "yeni kod eskisini geçersiz kılar" testleri yeşil

## 4. Şifremi unuttum

- [x] 4.1 Kod isteme ucu yazılsın; yanıt adresin kayıtlı olup olmadığına göre
      değişmesin. Doğrulama: kayıtlı ve kayıtsız adres için yanıtların ayırt
      edilemediği test
- [x] 4.2 Sıfırlama ucu yazılsın: kod + yeni şifre. Doğrulama: yeni şifreyle
      giriş yapılabildiği ve eski şifrenin reddedildiği testler
- [x] 4.3 Sıfırlama o hesabın BÜTÜN oturumlarını düşürsün. Doğrulama: başka
      oturumun korunan uca erişemediği test
- [x] 4.4 Akış `dev` kipinde kapalı olsun. Doğrulama: `dev` kipinde isteğin
      reddedildiği test
- [x] 4.5 İki uca hız sınırı uygulansın — var olan giriş/kod sınırıyla aynı
      kalıpta. Doğrulama: sınır aşımında reddedildiği test
- [x] 4.6 İstemci ekranları: giriş sayfasından ulaşılan iki adım. Doğrulama:
      adres → kod → yeni şifre akışının çizim testi

## 5. Şifre değiştirme

- [x] 5.1 Uç yazılsın: mevcut şifre + yeni şifre. Doğrulama: doğru ve yanlış
      mevcut şifre için iki test
- [x] 5.2 Yeni şifre kayıttaki biçim kurallarına uysun. Doğrulama: kısa şifrenin
      reddedildiği test
- [x] 5.3 DİĞER oturumlar düşsün, işlemi yapan oturum açık kalsın. Doğrulama:
      iki oturumlu test — biri düşüyor, öteki korunan uca erişmeye devam ediyor
- [x] 5.4 Başka hesabın şifresi değiştirilemesin. Doğrulama: kimliğin yalnız
      jetondan okunduğunu gösteren test

## 6. Defter özeti

- [x] 6.1 `notes` modülüne özet sorgusu eklensin: not, konu başlığı, açıklama
      ve etiket sayıları. Doğrulama: sayıların doğru olduğu test
- [x] 6.2 Sayım yalnız isteği yapan hesabın kayıtlarını saysın. Doğrulama:
      iki hesaplı test
- [x] 6.3 Boş defterde sıfır dönsün. Doğrulama: yeni hesap testi
- [x] 6.4 Uç `/notes/summary` olarak bağlansın ve korunsun. Doğrulama:
      oturumsuz isteğin 401 aldığı test

## 7. İstemci: ayarlar menüsü ve hesap sayfası

- [x] 7.1 Ayarlar menüsüne "Hesap ayarları" girişi eklensin; Çıkış ayrı zeminde
      dursun. Doğrulama: girişin menüde olduğu ve Çıkış'ın farklı sınıf
      taşıdığı testler
- [x] 7.2 Hesap sayfası kendi adresine bağlansın; oturumsuz erişimde girişe
      yönlensin. Doğrulama: doğrudan adres, yenileme ve oturumsuz erişim
      testleri
- [x] 7.3 Sol menü ve iki görünüm; açılışta kullanıcı bilgileri gelsin.
      Doğrulama: geçiş ve açılış testleri
- [x] 7.4 Kullanıcı bilgileri görünümü: ad, e-posta; adres değiştirme yolu
      sunulmasın. Doğrulama: iki test
- [x] 7.5 Defter özeti görünümü dört sayıyı çizsin. Doğrulama: dolu ve boş
      defter testleri
- [x] 7.6 Şifre değiştirme formu; tekrar alanı sunucuya gitmesin. Doğrulama:
      eşleşmeyen tekrarda istek atılmadığı test

## 9. Tarayıcıda bakıldıktan sonra eklenenler

Aşağıdakiler elle kontrolde istendi; change açıkken eklendi.

- [x] 9.1 Görünen ad değiştirilebilsin: uç + hesap sayfasında düzenleme.
      Doğrulama: biçim kuralı, normalizasyon, sahiplik ve oturumun düşmediği
      testler
- [x] 9.2 Şifre alanlarına göster/gizle düğmesi. Doğrulama: gizli başladığı
      ve düğmenin alanı okunur yaptığı testler
- [x] 9.3 Şifre kuralları form açılır açılmaz görünsün. Doğrulama: kuralların
      istek gönderilmeden önce ekranda olduğu test
- [x] 9.4 Kimlik uçlarında 401 "oturum söndü" sayılmasın; sunucu yanıt
      veremediğinde anlaşılır mesaj. Doğrulama: giriş 401'inde yenileme
      denenmediği ve 502'de mesajın anlamlı olduğu testler

## 8. Uçtan uca doğrulama

- [x] 8.1 `gofmt -l .` boş, `go vet ./...` temiz, `go test ./...` geçiyor
- [x] 8.2 İstemci `npx vitest run` ve `npm run build` geçiyor
- [x] 8.3 Uçtan uca akış `dev` kipinde sürücüyle doğrulansın: kayıt → giriş →
      şifre değiştir → diğer oturum düştü → özet sayıları doğru
- [x] 8.4 `smtp` kipi gerçek Gmail hesabıyla elle denensin: kayıt kodu posta
      kutusuna geliyor, şifremi unuttum kodu geliyor, yanlış kimlik bilgisiyle
      uygulama açılmıyor
- [x] 8.5 Tarayıcıda elle kontrol: ayarlar menüsü, hesap sayfası, iki görünüm,
      şifre değiştirme, şifremi unuttum akışı

## Workflow follow-up

- Aşama kaydı `docs/03-development-stages/12-posta-ve-hesap/` altına yazılır.
- Change arşivlenir ve delta spec'ler ana spec'lere geçirilir.
