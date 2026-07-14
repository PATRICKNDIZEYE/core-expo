-- +goose Up
-- +goose StatementBegin

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

-- ------------------------------------------------------------
-- Reference data: zones, categories, subcategories
-- ------------------------------------------------------------
CREATE TABLE zones (
    id           TEXT PRIMARY KEY,            -- 'A' .. 'G'
    name         TEXT NOT NULL,
    color        TEXT NOT NULL,
    display_order INT NOT NULL DEFAULT 0
);

CREATE TABLE categories (
    id           SERIAL PRIMARY KEY,
    name         TEXT NOT NULL UNIQUE,
    slug         TEXT NOT NULL UNIQUE
);

CREATE TABLE subcategories (
    id           SERIAL PRIMARY KEY,
    zone_id      TEXT NOT NULL REFERENCES zones(id) ON DELETE RESTRICT,
    category_id  INT  NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    slug         TEXT NOT NULL,
    label        TEXT NOT NULL,
    keyword      TEXT NOT NULL,
    UNIQUE (zone_id, slug)
);
CREATE INDEX idx_subcategories_category ON subcategories(category_id);

-- ------------------------------------------------------------
-- Booths (physical grid slots on the venue floor)
-- ------------------------------------------------------------
CREATE TABLE booths (
    id           SERIAL PRIMARY KEY,
    code         TEXT NOT NULL UNIQUE,        -- 'C-1-3'
    zone_id      TEXT NOT NULL REFERENCES zones(id) ON DELETE RESTRICT,
    row_num      INT  NOT NULL,
    seat_num     INT  NOT NULL,
    x0           NUMERIC(9,3) NOT NULL,
    y0           NUMERIC(9,3) NOT NULL,
    x1           NUMERIC(9,3) NOT NULL,
    y1           NUMERIC(9,3) NOT NULL,
    door_x       NUMERIC(9,3) NOT NULL,
    door_y       NUMERIC(9,3) NOT NULL,
    status       TEXT NOT NULL DEFAULT 'available'
                 CHECK (status IN ('available', 'reserved', 'assigned', 'blocked')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_booths_zone ON booths(zone_id);
CREATE INDEX idx_booths_status ON booths(status);

-- ------------------------------------------------------------
-- Users (unified: role decides which app slice they see)
-- ------------------------------------------------------------
CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         CITEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('admin', 'exhibitor')),
    display_name  TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_login_at TIMESTAMPTZ
);

-- Sessions: opaque token in cookie, hash stored server-side
CREATE TABLE sessions (
    token_hash    BYTEA PRIMARY KEY,           -- sha256 of cookie value
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf_token    TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at    TIMESTAMPTZ NOT NULL,
    user_agent    TEXT,
    ip            INET
);
CREATE INDEX idx_sessions_user ON sessions(user_id);
CREATE INDEX idx_sessions_expires ON sessions(expires_at);

-- ------------------------------------------------------------
-- Exhibitors (business profile owned by a user)
-- ------------------------------------------------------------
CREATE TABLE exhibitors (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    name             TEXT NOT NULL,
    slug             TEXT NOT NULL UNIQUE,
    subcategory_id   INT REFERENCES subcategories(id) ON DELETE SET NULL,
    tagline          TEXT NOT NULL DEFAULT '',
    description      TEXT NOT NULL DEFAULT '',
    logo_url         TEXT NOT NULL DEFAULT '',
    phone            TEXT NOT NULL DEFAULT '',
    hours            TEXT NOT NULL DEFAULT 'Open daily 08:00–20:00',
    website          TEXT NOT NULL DEFAULT '',
    approved_at      TIMESTAMPTZ,
    submitted_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_exhibitors_subcat ON exhibitors(subcategory_id);
CREATE INDEX idx_exhibitors_approved ON exhibitors(approved_at) WHERE approved_at IS NOT NULL;

-- One exhibitor <-> one booth for now (unique constraint on booth_id enforces it)
CREATE TABLE exhibitor_booths (
    booth_id       INT PRIMARY KEY REFERENCES booths(id) ON DELETE RESTRICT,
    exhibitor_id   UUID NOT NULL REFERENCES exhibitors(id) ON DELETE CASCADE,
    assigned_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (exhibitor_id)
);

CREATE TABLE products (
    id            SERIAL PRIMARY KEY,
    exhibitor_id  UUID NOT NULL REFERENCES exhibitors(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    price_cents   BIGINT,                       -- NULL = "Ask at stand"
    currency      TEXT NOT NULL DEFAULT 'RWF',
    image_url     TEXT NOT NULL DEFAULT '',
    sort_order    INT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_products_exhibitor ON products(exhibitor_id);

CREATE TABLE offers (
    id            SERIAL PRIMARY KEY,
    exhibitor_id  UUID NOT NULL REFERENCES exhibitors(id) ON DELETE CASCADE,
    body          TEXT NOT NULL,
    sort_order    INT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_offers_exhibitor ON offers(exhibitor_id);

CREATE TABLE exhibitor_images (
    id            SERIAL PRIMARY KEY,
    exhibitor_id  UUID NOT NULL REFERENCES exhibitors(id) ON DELETE CASCADE,
    url           TEXT NOT NULL,
    alt           TEXT NOT NULL DEFAULT '',
    sort_order    INT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_exhibitor_images_exh ON exhibitor_images(exhibitor_id);

-- ------------------------------------------------------------
-- Analytics: append-only event log + rollups
-- ------------------------------------------------------------
CREATE TABLE events (
    id               BIGSERIAL PRIMARY KEY,
    kind             TEXT NOT NULL,             -- 'view_home','view_storefront','search','directions','journey_step','live_view'
    session_hash     BYTEA NOT NULL,            -- sha256 of anonymised session cookie
    exhibitor_id     UUID REFERENCES exhibitors(id) ON DELETE SET NULL,
    booth_code       TEXT,
    category_id      INT REFERENCES categories(id) ON DELETE SET NULL,
    meta             JSONB NOT NULL DEFAULT '{}'::jsonb,
    occurred_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_events_occurred ON events(occurred_at DESC);
CREATE INDEX idx_events_kind_time ON events(kind, occurred_at DESC);
CREATE INDEX idx_events_exhibitor_time ON events(exhibitor_id, occurred_at DESC) WHERE exhibitor_id IS NOT NULL;
CREATE INDEX idx_events_booth_time ON events(booth_code, occurred_at DESC) WHERE booth_code IS NOT NULL;

-- Hourly rollup (populated by a background job or on-demand)
CREATE TABLE event_hourly (
    id            BIGSERIAL PRIMARY KEY,
    bucket        TIMESTAMPTZ NOT NULL,        -- date_trunc('hour', occurred_at)
    kind          TEXT NOT NULL,
    exhibitor_id  UUID,
    category_id   INT,
    count         BIGINT NOT NULL,
    unique_sessions BIGINT NOT NULL
);
CREATE UNIQUE INDEX uidx_event_hourly ON event_hourly (
    bucket, kind, COALESCE(exhibitor_id::text, ''), COALESCE(category_id, 0)
);
CREATE INDEX idx_event_hourly_bucket ON event_hourly(bucket DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS event_hourly;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS exhibitor_images;
DROP TABLE IF EXISTS offers;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS exhibitor_booths;
DROP TABLE IF EXISTS exhibitors;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS booths;
DROP TABLE IF EXISTS subcategories;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS zones;
-- +goose StatementEnd
