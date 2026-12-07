# Design

## Context

Proje boş; davranış sözleşmesi `proposal.md` ve `specs/` altındadır. Kullanıcı frontend ve backend teknolojisini sonra seçer. Bu tasarım stack kilitlemez; iş kurallarını arayüz ve veritabanından ayırır (Clean / Hexagonal). DDD uygulanmaz.

## Goals / Non-Goals

**Goals:**

- Çekirdekte başlık, not, açıklama ipliği, etiket ve paylaşım kurallarını port'lar üzerinden tanımlamak
- Ağacı UI'da statü düğümleriyle göstermek; kalıcılıkta statüyü not alanı olarak tutmak
- Skill formunu LLM'siz, etiketli yapıştırma ile çizmek
- Seçim-açıklama bağını gövde düzenlemesine dayanıklı tutmak

**Non-Goals:**

- Somut framework, ORM veya barındırma seçimi
- Uygulama içi LLM istemcisi veya MCP sunucusu (skill metinleri ürün belgesi olarak durur)
- Gerçek zamanlı ortak düzenleme
- Kelime kartı ürünü

## Decisions

### 1. Katmanlar: çekirdek + adaptör

İş kuralları `domain` / `application` içinde kalır. Web HTTP ve kalıcılık adaptördür. SOLID: bir port bir iş. Alternatif: MVC'de kuralı kontrolcüye gömmek — stack değişince kurallar da gider, reddedildi.

### 2. Statü klasör değil alan

Dört statü her başlıkta UI düğümüdür. Veride `Note.readingStatus` + `Note.headingId` durur. Taşıma yalnızca `headingId` değiştirir; statü aynı kalır. Alternatif: her başlıkta dört gerçek alt kayıt — silme/taşıma şişer, reddedildi.

### 3. Açıklama seçime bağlı iplik

`Annotation` bir gövde aralığına bağlıdır (başlangıç, uzunluk, seçilen metin kopyası). `AnnotationTurn` iplik halkasıdır: serbest zengin belge veya skill formu. Yeni halka sona eklenir; değiştir/sil halka üzerindedir. Üst üste binen aralık reddedilir.

Gövde düzenlenince ofset kayabilir. Seçilen metin kopyası ile yeniden hizalanır; bulunamazsa silme onayı akışına düşer (kullanıcı zaten boyalı silmede onay bekler). Alternatif: yalnızca ofset — metin editi bağı koparır.

### 4. Skill: şema kaydı, yapıştırma ayrıştırıcı

Ürün şemaları (serbest; dil: çeviri / anlatım / kelimeler) kodda veya yapılandırmada durur. Yapıştırma etiketleri şemaya uyarsa form halkası, uymazsa serbest halka. Backend model çağırmaz. Skill metinleri (LLM'e gidecek talimat) ayrı dokümandır; uygulama onları çalıştırmaz.

Alternatif: her kullanıcıya skill editörü — ilk sürüm şişer. Alternatif: JSON-only yapıştırma — LLM çıktısı kırılgan olur; etiketli metin + isteğe bağlı JSON kabul edilir.

### 5. Etiket dizini

Etiket kullanıcı defterinde ada göre tektir. `Annotation` ile çoktan çoğa bağlanır. Sağ liste, seçilen başlığın alt ağacındaki notların etiketlerini toplar (dört statü dahil). Sonuç sayfası ipliğin tamamını ve kaynak notu döner; istemci notu açıp aralığa kaydırır.

### 6. Paylaşım ACL + alıcı statüsü

`NoteShare(noteId, recipientId)`. Alıcı salt okur. Alıcı statüsü `NoteShare.recipientStatus` (veya eşdeğer) üzerinde durur; sahibin `readingStatus` alanına yazılmaz. "Bana paylaşılanlar" bu kayıtlardan üretilir, başlık ağacına karışmaz.

### 7. Kimlik ve başlık çekme

Oturum zorunlu; yetki not sahibine veya alıcı paylaşımına göre. URL'den başlık: sunucu tarafı kısa zaman aşımı ile alır, başarısızsa kullanıcı girer. Video: yalnızca YouTube ve Vimeo adresleri, gömülü oynatıcı.

### 8. Günlük

Kritik iş ve hatalar merkezi bir log portuna yazılır (dosya veya konsol). Uygulama sürümü kayda eklenir. Somut paket stack seçimine bırakılır.

## Risks / Trade-offs

- [Gövde düzeni açıklama ofsetini bozar] → Metin kopyası ile yeniden hizala; kopunca onaylı silme
- [Skill yapıştırması şemaya uymaz] → Serbest halka; kullanıcı halkayı değiştirir
- [Alt ağaç etiket sorgusu büyür] → Başlık yolu veya kapatma tablosu; ilk sürümde küçük defter varsayılır
- [Dış URL başlık/video] → Zaman aşımı, izin listesi, gömme başarısızsa link göster
- [Stack henüz yok] → Port'lar sabit, adaptörler seçimden sonra yazılır

## Migration Plan

Yeşil alan. İlk sürüm boş şema ile ayağa kalkar. Geri alma: sürümü durdurmak yeter; üretim verisi yokken şema sıfırlanabilir.

## Open Questions

- Frontend ve backend somut seçimi (kullanıcıya ait; spec'i değiştirmez)
- Kayıt kanalı: e-posta/parola mı, harici kimlik mi (davranış aynı: oturum + yalıtım)
- Skill yapıştırma dilinin tam sözdizimi (etiket satırları; şema alanları spec'te kilitli)
