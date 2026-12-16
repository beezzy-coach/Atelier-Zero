-- Schéma initial d'Atelier Zéro.
-- Les migrations sont appliquées dans l'ordre des noms de fichier au démarrage de l'API.

-- Référentiel atelier ------------------------------------------------------

CREATE TABLE IF NOT EXISTS machines (
    id                 SERIAL PRIMARY KEY,
    code               TEXT NOT NULL UNIQUE,
    name               TEXT NOT NULL,
    station            TEXT NOT NULL,
    kind               TEXT NOT NULL,
    rate_per_hour      INTEGER NOT NULL CHECK (rate_per_hour > 0),
    scrap_pct          NUMERIC(5, 2) NOT NULL DEFAULT 0,
    breakdowns_per_day NUMERIC(5, 2) NOT NULL DEFAULT 0
);

-- TODO: À implémenter par le développeur (ATZ-020) — tables products et routing_steps (gammes),
-- alimentées depuis config/usine/produits.yaml.

CREATE TABLE IF NOT EXISTS stop_causes (
    code     TEXT PRIMARY KEY,
    label    TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('planifie', 'panne', 'organisation', 'reglage'))
);

-- Production ---------------------------------------------------------------

-- Une ligne par machine et par heure de production : pièces bonnes et rebutées.
CREATE TABLE IF NOT EXISTS production_records (
    id          BIGSERIAL PRIMARY KEY,
    machine_id  INTEGER NOT NULL REFERENCES machines(id),
    hour_start  TIMESTAMPTZ NOT NULL,
    good_count  INTEGER NOT NULL DEFAULT 0 CHECK (good_count >= 0),
    scrap_count INTEGER NOT NULL DEFAULT 0 CHECK (scrap_count >= 0),
    UNIQUE (machine_id, hour_start)
);

-- Arrêts machine. ended_at est vide tant que l'arrêt est en cours.
CREATE TABLE IF NOT EXISTS stops (
    id         BIGSERIAL PRIMARY KEY,
    machine_id INTEGER NOT NULL REFERENCES machines(id),
    cause_code TEXT NOT NULL REFERENCES stop_causes(code),
    started_at TIMESTAMPTZ NOT NULL,
    ended_at   TIMESTAMPTZ,
    comment    TEXT,
    CHECK (ended_at IS NULL OR ended_at >= started_at)
);
CREATE INDEX IF NOT EXISTS stops_machine_started ON stops (machine_id, started_at);

-- Maintenance --------------------------------------------------------------

CREATE TABLE IF NOT EXISTS maintenance_requests (
    id          BIGSERIAL PRIMARY KEY,
    machine_id  INTEGER NOT NULL REFERENCES machines(id),
    title       TEXT NOT NULL,
    description TEXT,
    priority    TEXT NOT NULL DEFAULT 'normale' CHECK (priority IN ('basse', 'normale', 'urgente')),
    status      TEXT NOT NULL DEFAULT 'ouverte' CHECK (status IN ('ouverte', 'en_cours', 'cloturee')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at   TIMESTAMPTZ
);

-- TODO: À implémenter par le développeur (ATZ-026) — table des plans préventifs
-- (machine, opération, fréquence) et génération des échéances.

-- Qualité ------------------------------------------------------------------

-- TODO: À implémenter par le développeur (ATZ-027) — table quality_defects
-- (machine, type de défaut issu de la typologie ATZ-012, quantité, photo, commentaire, date).

-- Sécurité -----------------------------------------------------------------

CREATE TABLE IF NOT EXISTS safety_checks (
    code          TEXT PRIMARY KEY,
    label         TEXT NOT NULL,
    period_months INTEGER NOT NULL CHECK (period_months > 0),
    last_done_on  DATE
);
