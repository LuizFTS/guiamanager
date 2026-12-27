CREATE TABLE IF NOT EXISTS lojas (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    filial           TEXT NOT NULL UNIQUE,
    uf               TEXT NOT NULL,
    cnpj             TEXT NOT NULL UNIQUE,
    ie               TEXT NOT NULL,
    municipio_codigo TEXT NOT NULL DEFAULT '',
    extra_json       TEXT NOT NULL DEFAULT '{}',
    active           INTEGER NOT NULL DEFAULT 1,
    created_at       TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at       TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_lojas_uf ON lojas (uf);

CREATE TABLE IF NOT EXISTS portal_configs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    uf          TEXT NOT NULL,
    tipo_guia   TEXT NOT NULL,
    url         TEXT NOT NULL DEFAULT '',
    config_json TEXT NOT NULL DEFAULT '{}',
    active      INTEGER NOT NULL DEFAULT 1,
    updated_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    UNIQUE (uf, tipo_guia)
);

CREATE TABLE IF NOT EXISTS guias (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    loja_id        INTEGER NOT NULL,
    periodo        TEXT NOT NULL,
    vencimento     TEXT NOT NULL,
    tipo           TEXT NOT NULL,
    valor_centavos INTEGER NOT NULL,
    fcp_centavos   INTEGER NOT NULL DEFAULT 0,
    notas_json     TEXT NOT NULL DEFAULT '[]',
    fretes_json    TEXT NOT NULL DEFAULT '[]',
    status         TEXT NOT NULL DEFAULT 'pending',
    pdf_path       TEXT NOT NULL DEFAULT '',
    last_error     TEXT NOT NULL DEFAULT '',
    generated_at   TEXT NOT NULL DEFAULT '',
    created_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    FOREIGN KEY (loja_id) REFERENCES lojas (id) ON DELETE RESTRICT,
    UNIQUE (loja_id, periodo, tipo)
);

CREATE INDEX IF NOT EXISTS idx_guias_periodo ON guias (periodo);
CREATE INDEX IF NOT EXISTS idx_guias_status ON guias (status);

CREATE TABLE IF NOT EXISTS generation_logs (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    guia_id       INTEGER NOT NULL,
    started_at    TEXT NOT NULL,
    finished_at   TEXT NOT NULL,
    duration_ms   INTEGER NOT NULL DEFAULT 0,
    status        TEXT NOT NULL,
    pdf_path      TEXT NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (guia_id) REFERENCES guias (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_generation_logs_guia ON generation_logs (guia_id);
CREATE INDEX IF NOT EXISTS idx_generation_logs_started ON generation_logs (started_at DESC);

CREATE TABLE IF NOT EXISTS app_settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- Seed default MG portal configurations (URL can be adjusted in Settings > Portais)
INSERT OR IGNORE INTO portal_configs (uf, tipo_guia, url, config_json, active) VALUES
    ('MG', 'ICMS',  'https://daeonline1.fazenda.mg.gov.br/daeonline/executeReceitaOrgaosEstaduais.action', '{"tipoTributo":"ICMS APURADO NO PERIODO","tipoIdentificacao":"","receitaLabel":"","receitaIndex":10}', 1),
    ('MG', 'DIFAL', 'https://daeonline1.fazenda.mg.gov.br/daeonline/executeReceitaOrgaosEstaduais.action', '{"tipoTributo":"ICMS OUTROS","tipoIdentificacao":"Inscrição Estadual","receitaLabel":"0317-8 - ICMS DIFERENCA DE ALIQUOTA"}', 1),
    ('MG', 'ST',    'https://daeonline1.fazenda.mg.gov.br/daeonline/executeReceitaOrgaosEstaduais.action', '{"tipoTributo":"ICMS SUBSTITUICAO TRIBUTARIA","tipoIdentificacao":"Inscrição Estadual","receitaLabel":"0313-7 - ICMS ST RECOLHIMENTO ANTECIPADO"}', 1);
