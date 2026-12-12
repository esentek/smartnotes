# Spec Delta

## MODIFIED Requirements

### Requirement: Açıklama notla birlikte yaşar ve ölür

Açıklamalar, halkalar ve etiketler, açıklandıkları **gövdenin kaydının**
içinde MUST saklanır: notun gövdesindeki açıklamalar notun kaydında,
bölümün gövdesindeki açıklamalar o bölümün kaydında.

Not silindiğinde açıklamaları da MUST gider. Bölüm silindiğinde o bölümün
açıklamaları da MUST gider. Ayrı bir temizlik işlemi MUST gerekmez.

#### Scenario: Not silinince açıklamalar gidiyor

- **WHEN** açıklamalı bir not silinir
- **THEN** o notun açıklamaları ve halkaları da silinir

#### Scenario: Bölüm silinince açıklamaları gidiyor

- **WHEN** açıklamalı bir bölüm silinir
- **THEN** o bölümün açıklamaları ve halkaları da silinir
- **AND** notun kendi açıklamaları etkilenmez

#### Scenario: Not silinince bölümlerinin açıklamaları da gidiyor

- **WHEN** bölümlerinde açıklamalar olan bir not silinir
- **THEN** bölümlerin açıklamaları da erişilemez olur

#### Scenario: Not taşınınca açıklamalar taşınıyor

- **WHEN** açıklamalı bir not başka bir konu başlığına taşınır
- **THEN** açıklamaları ve halkaları notla birlikte gider

#### Scenario: Bölüm taşınınca açıklamaları taşınıyor

- **WHEN** açıklamalı bir bölüm notun içinde başka bir sıraya taşınır
- **THEN** açıklamaları ve halkaları bölümle birlikte gider
