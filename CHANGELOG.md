# Değişiklik günlüğü

## 1.0.0

İlk tam sürüm. 0.2.1'den sonraki ara sürümler ayrıca yazılmadı: o aralıkta
uygulama PostgreSQL + iki servisten MongoDB + tek binary'ye taşındı ve
yeniden yazıldı. Aşağıdaki liste bitmiş hâlin tamamıdır; aşama aşama dökümü
`docs/03-development-stages/` içindedir.

### Eklenenler
- Hesap: kayıt, e-posta doğrulama kodu, giriş, oturum yenileme, çıkış
- Gerçek e-posta gönderimi (SMTP), şifremi unuttum ve şifre değiştirme
- Hesap sayfası: kullanıcı bilgileri, defter özeti, şifre değiştirme formu
- İç içe konu başlığı ağacı, taşıma, dört okuma statüsü ve statü başına sayılar
- Okuma notu: zengin metin gövde, otomatik kayıt, çok kaynaklı künye
- Notun bölümleri: her bölüm kendi sayfası, sıra, gövdeden türeyen ara başlık,
  bölümden bölüme referans
- Cümleye bağlanan açıklama ve akışta açılan iplik
- Etiket: açıklamaya takılan ad, bütün etiketler listesi, kendi adresi olan
  sonuç sayfası
- Arama: dört kapsam, açılır sonuç listesi ve tam sayfa sonuç, Türkçe metin
  dizini
- Dil notu: uygulamanın hazırladığı prompt, dönen JSON'un forma dönmesi
- Tema seçimi, dar ekran çekmeceleri, katlanabilir raylar
- Yapıştırmayla resim yükleme ve dosya deposu

### Değişenler
- Veritabanı PostgreSQL yerine MongoDB
- İstemci tek binary'nin içine gömüldü; ayrı web servisi kalktı
- Oturum `localStorage` yerine `HttpOnly` çerezde (ADR-0029)
- Arka uç artık tek bir posta sunucusuna çıkıyor; "hiçbir yere çıkmaz" kuralı
  o madde için düştü (ADR-0037)

### Çıkarılanlar
- Salt okunur not paylaşımı sürüm 1 kapsamından çıkarıldı. Silinmedi,
  ertelendi: gerekçesi `docs/03-development-stages/README.md` içinde
- `skills/` klasörü; dil notu promptunu artık kod üretiyor

### Versiyon notu
- SmartNots 1.0.0: tek kullanıcının tarayıcıda tuttuğu açıklamalı okuma defteri

## 0.2.1

### Eklenenler
- (yok)

### Düzeltilenler
- Go sunucu paketleri `internal/api`, `internal/app`, `internal/domain`, `internal/infra` katmanlarına taşındı; `adapter` kalktı

### Versiyon notu
- SmartNots 0.2.1: backend klasör yerleşimi; kullanıcı yüzeyi aynı

## 0.2.0

### Eklenenler
- Masa kabuğu kâğıt/mürekkep palet, yuvarlatılmış paneller ve dar ekranda ağaç/etiket çekmeceleri
- "Dizin / Not ekle" menüsü: ayrı Dizin Ekle (ad + üst dizin) ve Not Ekle (zorunlu dizin seçimi)

### Düzeltilenler
- Dar pencerede üç sütunun üst üste binmesi
- Tek "Not Ekle" penceresinin dizin ile notu karıştırması

### Versiyon notu
- SmartNots 0.2.0: sakin okuma masası; dizin ve not ayrı eklenir

## 0.1.0

### Eklenenler
- Go API, React+Tailwind arayüz, PostgreSQL ve Docker iskeleti
- Hesap, başlık ağacı, okuma notları, satır içi açıklama, skill formu, etiket dizini ve salt okunur paylaşım

### Düzeltilenler
- (ilk sürüm)

### Versiyon notu
- SmartNots 0.1.0: tarayıcıda kişisel açıklamalı okuma defteri
