-- +goose Up
-- ------------------------------------------------------------
-- Sponsors: organisations backing the fair. Independent of the
-- exhibitor lifecycle — a sponsor may or may not also exhibit.
-- ------------------------------------------------------------
CREATE TABLE sponsors (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT NOT NULL UNIQUE,
    tier          TEXT NOT NULL DEFAULT 'partner'
                  CHECK (tier IN ('title','platinum','gold','silver','partner','institutional')),
    logo_url      TEXT NOT NULL DEFAULT '',
    website       TEXT NOT NULL DEFAULT '',
    blurb         TEXT NOT NULL DEFAULT '',
    exhibitor_id  UUID REFERENCES exhibitors(id) ON DELETE SET NULL,
    display_order INT NOT NULL DEFAULT 0,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_sponsors_active ON sponsors(is_active, tier, display_order);

-- ------------------------------------------------------------
-- Promotions: time-boxed placement for APPROVED exhibitors
-- ("promoted shops"). Separate from sponsorship: a promotion is
-- bought by an exhibitor for a window; visibility ends with it.
-- ------------------------------------------------------------
CREATE TABLE promotions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exhibitor_id  UUID NOT NULL REFERENCES exhibitors(id) ON DELETE CASCADE,
    slot          TEXT NOT NULL DEFAULT 'featured'
                  CHECK (slot IN ('home_hero','featured','category_top')),
    starts_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    ends_at       TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);
CREATE INDEX idx_promotions_window ON promotions(slot, starts_at, ends_at);
CREATE INDEX idx_promotions_exhibitor ON promotions(exhibitor_id);

-- ------------------------------------------------------------
-- Fair programme. The name "events" is taken by the analytics
-- log (00001), hence program_events.
-- ------------------------------------------------------------
CREATE TABLE program_events (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug               TEXT NOT NULL UNIQUE,
    title              TEXT NOT NULL,
    kind               TEXT NOT NULL DEFAULT 'forum'
                       CHECK (kind IN ('ceremony','forum','workshop','launch','b2b','entertainment')),
    description        TEXT NOT NULL DEFAULT '',
    venue              TEXT NOT NULL DEFAULT 'Gikondo Expo Grounds, Kigali',
    starts_at          TIMESTAMPTZ NOT NULL,
    ends_at            TIMESTAMPTZ NOT NULL,
    capacity           INT NOT NULL DEFAULT 0,     -- 0 = unlimited
    audience           TEXT NOT NULL DEFAULT 'all'
                       CHECK (audience IN ('all','trade','vip','youth')),
    entry_fee_cents    BIGINT,                     -- NULL = free with gate entry
    host_exhibitor_id  UUID REFERENCES exhibitors(id) ON DELETE SET NULL,
    is_published       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at),
    CHECK (capacity >= 0)
);
CREATE INDEX idx_program_events_time ON program_events(is_published, starts_at);

CREATE TABLE program_registrations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id    UUID NOT NULL REFERENCES program_events(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    email       TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (event_id, email)
);

-- ------------------------------------------------------------
-- Seed: factual institutional backers of RITF (PSF organises the
-- fair with MINICOM; sources: minicom.gov.rw, psf.org.rw).
-- Commercial sponsors are added by the organiser in /admin.
-- ------------------------------------------------------------
INSERT INTO sponsors (name, tier, website, blurb, display_order) VALUES
  ('Private Sector Federation (PSF)', 'institutional', 'https://www.psf.org.rw',
   'Organiser of the Rwanda International Trade Fair — the umbrella body of the Rwandan private sector.', 1),
  ('Ministry of Trade and Industry (MINICOM)', 'institutional', 'https://www.minicom.gov.rw',
   'Co-organiser and government partner promoting trade, industry and Made-in-Rwanda.', 2),
  ('Rwanda Development Board (RDB)', 'institutional', 'https://rdb.rw',
   'Investment promotion partner supporting exhibitors and international buyers.', 3),
  ('National Youth Council (NYC)', 'institutional', 'https://www.nyc.gov.rw',
   'Partner behind the Youth Pavilion and youth entrepreneurship programming.', 4)
ON CONFLICT (name) DO NOTHING;

-- ------------------------------------------------------------
-- Seed: realistic 2026 programme (29th RITF, 28 Jul–17 Aug 2026,
-- Gikondo Expo Grounds). Kigali is UTC+02.
-- ------------------------------------------------------------
INSERT INTO program_events
  (slug, title, kind, description, venue, starts_at, ends_at, capacity, audience, is_published) VALUES
  ('opening-ceremony-2026', 'Official Opening Ceremony', 'ceremony',
   'Official opening of the 29th Rwanda International Trade Fair by the Guest of Honour, with remarks from PSF and MINICOM leadership, followed by a guided tour of national pavilions.',
   'Main Arena, Gikondo Expo Grounds', '2026-07-28 10:00+02', '2026-07-28 12:30+02', 0, 'all', TRUE),
  ('sme-business-forum', 'SME Business Forum', 'forum',
   'How small and medium enterprises can scale through regional trade: access to finance, certification, and routes to market. Panels with bankers, exporters and support institutions.',
   'Conference Hall A', '2026-07-30 09:00+02', '2026-07-30 13:00+02', 300, 'trade', TRUE),
  ('made-in-rwanda-day', 'Made-in-Rwanda Launch Day', 'launch',
   'Showcase day for new Made-in-Rwanda products across agro-processing, textiles, construction materials and creative industries. Live product launches on the main stage.',
   'Main Arena', '2026-08-01 10:00+02', '2026-08-01 17:00+02', 0, 'all', TRUE),
  ('youth-innovation-day', 'Youth Innovation Day', 'workshop',
   'A full day for young entrepreneurs: pitch clinics, mentorship corners at the Youth Pavilion, and a start-up showcase supported by the National Youth Council.',
   'Youth Pavilion', '2026-08-04 09:00+02', '2026-08-04 17:00+02', 500, 'youth', TRUE),
  ('b2b-matchmaking', 'International B2B Matchmaking', 'b2b',
   'Pre-scheduled one-to-one meetings between Rwandan producers and international buyers from the region and beyond. Registration required; meetings are 20 minutes each.',
   'Business Lounge, Hall B', '2026-08-06 09:00+02', '2026-08-06 16:00+02', 150, 'trade', TRUE),
  ('agribusiness-forum', 'Agri-business & Agro-processing Forum', 'forum',
   'Value addition in agriculture: cold chain, packaging, standards and export readiness for horticulture, coffee, tea and dairy value chains.',
   'Conference Hall A', '2026-08-08 09:00+02', '2026-08-08 13:00+02', 250, 'trade', TRUE),
  ('women-in-business-forum', 'Women in Business Forum', 'forum',
   'Women-led enterprises in trade: financing instruments, cross-border trade experiences, and networking with women business associations.',
   'Conference Hall B', '2026-08-11 09:00+02', '2026-08-11 13:00+02', 250, 'all', TRUE),
  ('afcfta-exporters-masterclass', 'AfCFTA Exporters'' Masterclass', 'workshop',
   'Hands-on masterclass on exporting under the African Continental Free Trade Area: rules of origin, tariff schedules and practical documentation, with trade experts.',
   'Training Room 2', '2026-08-13 09:00+02', '2026-08-13 12:30+02', 100, 'trade', TRUE),
  ('family-entertainment-weekend', 'Family & Entertainment Weekend', 'entertainment',
   'Live music, food court specials and family activities across the grounds on the final weekend of the fair.',
   'Gikondo Expo Grounds', '2026-08-15 12:00+02', '2026-08-16 21:00+02', 0, 'all', TRUE),
  ('closing-awards-ceremony', 'Closing & Exhibitor Awards Ceremony', 'ceremony',
   'Closing of the 29th RITF with awards for best stands and best Made-in-Rwanda exhibitors, hosted by the Private Sector Federation.',
   'Main Arena', '2026-08-17 15:00+02', '2026-08-17 18:00+02', 0, 'all', TRUE)
ON CONFLICT (slug) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS program_registrations;
DROP TABLE IF EXISTS program_events;
DROP TABLE IF EXISTS promotions;
DROP TABLE IF EXISTS sponsors;
