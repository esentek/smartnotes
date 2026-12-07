# ADR-0017 — Yapılandırma

> **İki maddesi [ADR-0029](0029-yapilandirma-dosyasi-ve-viper.md)'a taşındı:**
> *Neden diğerleri değil* bölümündeki **Viper'ın elenmesi**, ve yapılandırma
> dosyasının yazılmaması. Artık viper kullanılıyor ve `config.yaml` okunuyor.
>
> Bu ADR'nin **geri kalanı yürürlükte**: sır / davranış ayrımı, öncelik sırası,
> eksik ayarda açılmama, tek okuma noktası. Gövdeye dokunulmadı.

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-07
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0016](0016-yasam-dongusu.md), [ADR-0027](0027-guvenlik-tabani.md), [ADR-0029](0029-yapilandirma-dosyasi-ve-viper.md)

## Bağlam

İlk sürümde yapılandırma `os.Getenv` çağrılarıyla dağınıktı ve varsayılan
değerler kodun içine gömülüydü:

```go
version := getenv("APP_VERSION", "0.2.1")
addr := getenv("HTTP_ADDR", ":18080")
if url := os.Getenv("DATABASE_URL"); url != "" { ... } else { bellek deposu }
```

Son satır tehlikeli: `DATABASE_URL` yanlış yazılırsa uygulama sessizce **bellek
deposuyla** açılıyor. Kullanıcı notunu yazıyor, uygulama kapanınca hepsi
kayboluyor ve hiçbir yerde uyarı yok.

Ayrıca `docker-compose.yml` içinde veritabanı şifresi düz metin duruyor.

## Karar

**İki kaynak, iki tür ayar:**

| Tür | Nerede | Örnek |
|---|---|---|
**Sır** | ortam değişkeni (`.env`) | MongoDB bağlantı dizgisi |
**Davranış** | `config.yaml` | HTTP adresi, oturum ömrü, kapanış süresi, log seviyesi |

Ayrım ölçütü basit: **sızdığında zarar veren şey sırdır.** Sır depoya girmez;
`.env` `.gitignore`'dadır ve `.env.example` yalnızca anahtar adlarını listeler,
değer taşımaz.

**Tek yerde okunur: `pkg/config`.** Başka hiçbir paket `os.Getenv` çağırmaz.
Okunan değerler tipli bir struct'ta döner.

**Zorunlu bir ayar eksikse uygulama açılmaz.** Sessiz varsayılana düşmek yasak:

```
  YASAK:  bağlantı dizgisi yoksa belleğe düş
  DOĞRU:  bağlantı dizgisi yoksa hata yaz, çıkış kodu 1
```

Bellek deposu yalnızca **testlerde** kullanılır ve testler onu doğrudan kurar;
çalışma anında bir yedek yol olarak bulunmaz.

**Öncelik sırası:** ortam değişkeni > `config.yaml` > kodda yazılı varsayılan.
Ortamın kazanması gerekiyor çünkü konteyner kurulumunda tek müdahale yolu o.

**Kodda yazılı varsayılan yalnızca zararsız ayarlar için olur:** log seviyesi,
kapanış süresi. Bağlantı dizgisi gibi bir ayarın varsayılanı olmaz.

**Sır log'a yazılmaz.** Bağlantı dizgisi log'a basılmaz; basılacaksa şifre kısmı
maskelenir ([ADR-0018](0018-log.md)).

## Neden diğerleri değil

### Her şeyi ortam değişkeninde tutmak

12-factor yaklaşımı, konteynerle uyumlu, tek mekanizma.

Elenme sebebi: ayar sayısı arttıkça `docker-compose.yml` okunmaz hâle geliyor ve
hangi değerin ne anlama geldiği hiçbir yerde yazılı olmuyor. `config.yaml` yorum
satırı kabul ediyor.

### Her şeyi `config.yaml`'da tutmak

Tek dosya, okunabilir.

Elenme sebebi: sır dosyaya girer ve bir gün depoya commit edilir. Ayrım fiziksel
olmalı.

### Yapılandırma kütüphanesi (Viper)

Çok kaynak, otomatik birleştirme, canlı yenileme.

Elenme sebebi: ihtiyaç duyulan şey on ayarı okumak. Viper büyük bir bağımlılık ve
getirdiği esneklik (canlı yenileme, uzak kaynak) burada kullanılmayacak.
`os.Getenv` artı küçük bir YAML çözücü yeterli.

### Veritabanından ayar okumak

Kullanıcının panelden değiştirdiği ayarlar. Elenme sebebi: şu an öyle bir ayar
yok. Gerekirse ayrı bir karar olur.

## Sonuçlar

**İyi yönü**

- Yanlış yazılmış bir ayar sessizce yutulmuyor; uygulama açılmıyor.
- Sır dosyadan ayrı; depoya sızma yolu kapalı.
- Ayarların tamamı tek struct'ta görünüyor.
- Veri kaybına yol açan "sessizce belleğe düşme" yolu kapandı.

**Bedeli**

- İki kaynak var; bir ayarın nerede olduğunu bilmek gerekiyor. Ölçüt yazılı.
- `.env.example` bakımı gerekiyor; yeni bir sır eklenince oraya da satır
  eklenmeli.

**Koda bırakılan**

- `config.yaml`'ın `embed.FS` ile binary'ye gömülüp gömülmeyeceği. Gömülürse tek
  dosya dağıtım kolaylaşır ama ayar değiştirmek yeniden derleme ister.
