-- +goose Up
-- +goose StatementBegin

-- ------------------------------------------------------------
-- Expos: the platform hosts multiple fairs (RITF, AgriShow, …).
-- Everything venue- or fair-specific hangs off expos.id, and all
-- pre-existing rows are backfilled to 'ritf'.
-- ------------------------------------------------------------
CREATE TABLE expos (
    id            TEXT PRIMARY KEY,             -- URL slug: 'ritf', 'agrishow'
    name          TEXT NOT NULL,                -- full name
    short_name    TEXT NOT NULL,                -- 'RITF 2026'
    tagline       TEXT NOT NULL DEFAULT '',
    venue         TEXT NOT NULL DEFAULT '',
    maps_query    TEXT NOT NULL DEFAULT '',     -- Google Maps destination string
    starts_on     DATE,                         -- NULL = dates not announced yet
    ends_on       DATE,
    fee_rwf       BIGINT NOT NULL DEFAULT 147000 CHECK (fee_rwf > 0),
    ref_prefix    TEXT NOT NULL,                -- payment customerRef prefix
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    display_order INT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO expos (id, name, short_name, tagline, venue, maps_query,
                   starts_on, ends_on, fee_rwf, ref_prefix, display_order) VALUES
  ('agrishow', 'Rwanda AgriShow', 'AGRISHOW 2026',
   'National agriculture and agribusiness exhibition',
   'Mulindi Agri-Show Grounds, Kigali',
   'Mulindi Agri Show Ground, Kigali, Rwanda',
   NULL, NULL, 147000, 'AGRI', 1),
  ('ritf', 'Rwanda International Trade Fair', 'RITF 2026',
   'The 29th Rwanda International Trade Fair',
   'Gikondo Expo Grounds, Kigali',
   'Gikondo Expo Grounds, KK 15 Rd, Kigali, Rwanda',
   '2026-07-28', '2026-08-17', 147000, 'RITF', 2);

-- ------------------------------------------------------------
-- Zones: per-expo (same letters may exist at both fairs).
-- ------------------------------------------------------------
ALTER TABLE subcategories DROP CONSTRAINT subcategories_zone_id_fkey;
ALTER TABLE booths        DROP CONSTRAINT booths_zone_id_fkey;

ALTER TABLE zones ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE CASCADE;
ALTER TABLE zones ALTER COLUMN expo_id DROP DEFAULT;
ALTER TABLE zones DROP CONSTRAINT zones_pkey;
ALTER TABLE zones ADD PRIMARY KEY (expo_id, id);

-- ------------------------------------------------------------
-- Booths: codes unique per expo, zone FK follows the expo.
-- ------------------------------------------------------------
ALTER TABLE booths ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE CASCADE;
ALTER TABLE booths ALTER COLUMN expo_id DROP DEFAULT;
ALTER TABLE booths ADD CONSTRAINT booths_zone_fkey
    FOREIGN KEY (expo_id, zone_id) REFERENCES zones(expo_id, id) ON DELETE RESTRICT;
ALTER TABLE booths DROP CONSTRAINT booths_code_key;
ALTER TABLE booths ADD CONSTRAINT booths_expo_code_key UNIQUE (expo_id, code);
CREATE INDEX idx_booths_expo ON booths(expo_id);

-- ------------------------------------------------------------
-- Subcategories: per-expo taxonomy tied to per-expo zones.
-- (categories stay global.)
-- ------------------------------------------------------------
ALTER TABLE subcategories ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE CASCADE;
ALTER TABLE subcategories ALTER COLUMN expo_id DROP DEFAULT;
ALTER TABLE subcategories ADD CONSTRAINT subcategories_zone_fkey
    FOREIGN KEY (expo_id, zone_id) REFERENCES zones(expo_id, id) ON DELETE RESTRICT;
ALTER TABLE subcategories DROP CONSTRAINT subcategories_zone_id_slug_key;
ALTER TABLE subcategories ADD CONSTRAINT subcategories_expo_zone_slug_key UNIQUE (expo_id, zone_id, slug);

-- ------------------------------------------------------------
-- Exhibitors: one profile per user PER EXPO (a company may
-- exhibit at both fairs with separate booths and payments).
-- ------------------------------------------------------------
ALTER TABLE exhibitors ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE RESTRICT;
ALTER TABLE exhibitors ALTER COLUMN expo_id DROP DEFAULT;
ALTER TABLE exhibitors DROP CONSTRAINT exhibitors_user_id_key;
ALTER TABLE exhibitors ADD CONSTRAINT exhibitors_expo_user_key UNIQUE (expo_id, user_id);
ALTER TABLE exhibitors DROP CONSTRAINT exhibitors_slug_key;
ALTER TABLE exhibitors ADD CONSTRAINT exhibitors_expo_slug_key UNIQUE (expo_id, slug);
CREATE INDEX idx_exhibitors_expo ON exhibitors(expo_id);

-- exhibitor_booths needs no change: booth_id stays PK, and
-- UNIQUE(exhibitor_id) now means one booth per profile per expo.

-- ------------------------------------------------------------
-- Floor plan: one editable spec per expo.
-- ------------------------------------------------------------
ALTER TABLE floorplan DROP CONSTRAINT floorplan_id_check;
ALTER TABLE floorplan DROP CONSTRAINT floorplan_pkey;
ALTER TABLE floorplan ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE CASCADE;
ALTER TABLE floorplan ALTER COLUMN expo_id DROP DEFAULT;
ALTER TABLE floorplan DROP COLUMN id;
ALTER TABLE floorplan ADD PRIMARY KEY (expo_id);

-- ------------------------------------------------------------
-- Payments: scoped so admin totals are per expo.
-- ------------------------------------------------------------
ALTER TABLE payments ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE RESTRICT;
ALTER TABLE payments ALTER COLUMN expo_id DROP DEFAULT;
CREATE INDEX idx_payments_expo ON payments(expo_id, created_at DESC);

-- ------------------------------------------------------------
-- Sponsors / promotions / programme: per expo.
-- ------------------------------------------------------------
ALTER TABLE sponsors ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE CASCADE;
ALTER TABLE sponsors ALTER COLUMN expo_id DROP DEFAULT;
ALTER TABLE sponsors DROP CONSTRAINT sponsors_name_key;
ALTER TABLE sponsors ADD CONSTRAINT sponsors_expo_name_key UNIQUE (expo_id, name);

ALTER TABLE promotions ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE CASCADE;
ALTER TABLE promotions ALTER COLUMN expo_id DROP DEFAULT;

ALTER TABLE program_events ADD COLUMN expo_id TEXT NOT NULL DEFAULT 'ritf' REFERENCES expos(id) ON DELETE CASCADE;
ALTER TABLE program_events ALTER COLUMN expo_id DROP DEFAULT;
ALTER TABLE program_events DROP CONSTRAINT program_events_slug_key;
ALTER TABLE program_events ADD CONSTRAINT program_events_expo_slug_key UNIQUE (expo_id, slug);

-- ------------------------------------------------------------
-- Analytics: events carry the expo dimension.
-- ------------------------------------------------------------
ALTER TABLE events ADD COLUMN expo_id TEXT REFERENCES expos(id) ON DELETE SET NULL;
UPDATE events SET expo_id = 'ritf';

ALTER TABLE event_hourly ADD COLUMN expo_id TEXT;
UPDATE event_hourly SET expo_id = 'ritf';
DROP INDEX uidx_event_hourly;
CREATE UNIQUE INDEX uidx_event_hourly ON event_hourly (
    bucket, kind, COALESCE(expo_id, ''), COALESCE(exhibitor_id::text, ''), COALESCE(category_id, 0)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX uidx_event_hourly;
CREATE UNIQUE INDEX uidx_event_hourly ON event_hourly (
    bucket, kind, COALESCE(exhibitor_id::text, ''), COALESCE(category_id, 0)
);
ALTER TABLE event_hourly DROP COLUMN expo_id;
ALTER TABLE events DROP COLUMN expo_id;

ALTER TABLE program_events DROP CONSTRAINT program_events_expo_slug_key;
ALTER TABLE program_events ADD CONSTRAINT program_events_slug_key UNIQUE (slug);
ALTER TABLE program_events DROP COLUMN expo_id;
ALTER TABLE promotions DROP COLUMN expo_id;
ALTER TABLE sponsors DROP CONSTRAINT sponsors_expo_name_key;
ALTER TABLE sponsors ADD CONSTRAINT sponsors_name_key UNIQUE (name);
ALTER TABLE sponsors DROP COLUMN expo_id;

DROP INDEX idx_payments_expo;
ALTER TABLE payments DROP COLUMN expo_id;

ALTER TABLE floorplan DROP CONSTRAINT floorplan_pkey;
ALTER TABLE floorplan ADD COLUMN id INT DEFAULT 1 CHECK (id = 1);
UPDATE floorplan SET id = 1;
ALTER TABLE floorplan DROP COLUMN expo_id;
ALTER TABLE floorplan ADD PRIMARY KEY (id);

DROP INDEX idx_exhibitors_expo;
ALTER TABLE exhibitors DROP CONSTRAINT exhibitors_expo_slug_key;
ALTER TABLE exhibitors ADD CONSTRAINT exhibitors_slug_key UNIQUE (slug);
ALTER TABLE exhibitors DROP CONSTRAINT exhibitors_expo_user_key;
ALTER TABLE exhibitors ADD CONSTRAINT exhibitors_user_id_key UNIQUE (user_id);
ALTER TABLE exhibitors DROP COLUMN expo_id;

ALTER TABLE subcategories DROP CONSTRAINT subcategories_expo_zone_slug_key;
ALTER TABLE subcategories ADD CONSTRAINT subcategories_zone_id_slug_key UNIQUE (zone_id, slug);
ALTER TABLE subcategories DROP CONSTRAINT subcategories_zone_fkey;
ALTER TABLE subcategories DROP COLUMN expo_id;

DROP INDEX idx_booths_expo;
ALTER TABLE booths DROP CONSTRAINT booths_expo_code_key;
ALTER TABLE booths ADD CONSTRAINT booths_code_key UNIQUE (code);
ALTER TABLE booths DROP CONSTRAINT booths_zone_fkey;
ALTER TABLE booths DROP COLUMN expo_id;

ALTER TABLE zones DROP CONSTRAINT zones_pkey;
ALTER TABLE zones DROP COLUMN expo_id;
ALTER TABLE zones ADD PRIMARY KEY (id);
ALTER TABLE subcategories ADD CONSTRAINT subcategories_zone_id_fkey
    FOREIGN KEY (zone_id) REFERENCES zones(id) ON DELETE RESTRICT;
ALTER TABLE booths ADD CONSTRAINT booths_zone_id_fkey
    FOREIGN KEY (zone_id) REFERENCES zones(id) ON DELETE RESTRICT;

DROP TABLE expos;
-- +goose StatementEnd
