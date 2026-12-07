# Spec Delta

## Purpose

Go sunucusunun paketlerini `cmd/api` ve `internal` altında `api`, `app`, `domain`, `infra` katmanlarıyla tutar; HTTP ile kalıcılığı ayırır, çekirdeği altyapıya bağlanmaz.

## ADDED Requirements

### Requirement: Dört katman ve giriş
Sunucu Go kodu `cmd/api` girişinden MUST çalışır. Destek paketleri `internal/api`, `internal/app`, `internal/domain` ve `internal/infra` altında MUST durur. `internal/adapter` ve kök `pkg` MUST bulunmaz.

#### Scenario: Paket ağacı
- **WHEN** geliştirici backend modülüne bakar
- **THEN** `cmd/api` giriş noktası durur
- **AND** `internal` altında `api`, `app`, `domain`, `infra` klasörleri vardır
- **AND** `adapter` klasörü yoktur

### Requirement: Çekirdek altyapıya bakmaz
`internal/domain` paketleri HTTP, veritabanı sürücüsü, `internal/api` veya `internal/infra` MUST import etmez.

#### Scenario: Domain import tarama
- **WHEN** domain paketinin importları taranır
- **THEN** `api`, `infra`, `database/sql` veya `pgx` yolu yoktur

### Requirement: Sözleşme uygulama katmanında
Dış dünya için arayüzler (depo, oturum, log, parola, kimlik) `internal/app` MUST tanımlar. `internal/domain` MUST yalnızca varlık tipleri ve hata değerleri tutar.

#### Scenario: Arayüz yeri
- **WHEN** bir depo veya log sözleşmesi aranır
- **THEN** sözleşme `internal/app` altındadır
- **AND** `internal/domain` içinde arayüz dosyası yoktur

### Requirement: HTTP ve kalıcılık ayrı
Gelen HTTP `internal/api` MUST durur. Postgres, bellek deposu, günlük ve kripto `internal/infra` MUST durur.

#### Scenario: HTTP ile depo ayrılır
- **WHEN** bir HTTP işleyici dosyası aranır
- **THEN** dosya `internal/api` altındadır
- **AND** Postgres veya bellek deposu `internal/infra` altındadır

### Requirement: Dış sözleşme aynı kalır
Katman taşıması REST yollarını, JSON gövdelerini ve oturum başlığını MUST değiştirmez.

#### Scenario: Sağlık ve giriş
- **WHEN** taşıma bittikten sonra istemci `/api/health` ve mevcut giriş ucunu çağırır
- **THEN** yanıt şeması önceki sürümle uyumludur
