-- +goose Up
-- RITF draw campaigns are server-authoritative. A share-sheet handoff is
-- never proof of completion: referral tasks qualify only after a distinct
-- entry verifies a unique email and phone, while public-post evidence remains
-- pending for admin review.
CREATE SEQUENCE draw_ticket_number_seq;

CREATE TABLE draw_campaigns (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    expo_id              TEXT NOT NULL REFERENCES expos(id) ON DELETE CASCADE,
    title                TEXT NOT NULL,
    title_rw             TEXT NOT NULL DEFAULT '',
    description          TEXT NOT NULL DEFAULT '',
    description_rw       TEXT NOT NULL DEFAULT '',
    prize                TEXT NOT NULL,
    prize_rw             TEXT NOT NULL DEFAULT '',
    share_message        TEXT NOT NULL,
    starts_at            TIMESTAMPTZ NOT NULL,
    closes_at            TIMESTAMPTZ NOT NULL,
    draw_at              TIMESTAMPTZ NOT NULL,
    status               TEXT NOT NULL DEFAULT 'draft'
                         CHECK (status IN ('draft','open','closed','drawn')),
    min_verified_tasks   INT NOT NULL DEFAULT 1 CHECK (min_verified_tasks BETWEEN 0 AND 3),
    winner_count         INT NOT NULL DEFAULT 1 CHECK (winner_count BETWEEN 1 AND 20),
    created_by           UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (starts_at < closes_at),
    CHECK (closes_at <= draw_at)
);

CREATE UNIQUE INDEX draw_one_open_campaign_idx
ON draw_campaigns (expo_id) WHERE status = 'open';

CREATE TABLE draw_tasks (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id          UUID NOT NULL REFERENCES draw_campaigns(id) ON DELETE CASCADE,
    code                 TEXT NOT NULL,
    channel              TEXT NOT NULL CHECK (channel IN ('whatsapp','instagram','sms')),
    verification         TEXT NOT NULL CHECK (verification IN ('qualified_referral','manual_url')),
    title                TEXT NOT NULL,
    title_rw             TEXT NOT NULL DEFAULT '',
    instructions         TEXT NOT NULL,
    instructions_rw      TEXT NOT NULL DEFAULT '',
    tickets_awarded      INT NOT NULL DEFAULT 1 CHECK (tickets_awarded BETWEEN 1 AND 10),
    is_active            BOOLEAN NOT NULL DEFAULT true,
    display_order        INT NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (campaign_id, code),
    UNIQUE (campaign_id, channel)
);

CREATE TABLE draw_entries (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id          UUID NOT NULL REFERENCES draw_campaigns(id) ON DELETE CASCADE,
    name                 TEXT NOT NULL,
    phone                TEXT NOT NULL,
    email                TEXT NOT NULL DEFAULT '',
    visitor_hash         BYTEA NOT NULL,
    ip_hash              BYTEA NOT NULL,
    entry_token_hash     BYTEA NOT NULL UNIQUE,
    otp_hash             BYTEA,
    otp_expires_at       TIMESTAMPTZ,
    otp_attempts         INT NOT NULL DEFAULT 0,
    otp_sent_at          TIMESTAMPTZ,
    verified_at          TIMESTAMPTZ,
    referral_code        TEXT NOT NULL UNIQUE,
    referred_by          UUID REFERENCES draw_entries(id) ON DELETE SET NULL,
    referral_channel     TEXT CHECK (referral_channel IN ('whatsapp','instagram','sms')),
    risk_status          TEXT NOT NULL DEFAULT 'clear'
                         CHECK (risk_status IN ('clear','review','blocked')),
    status               TEXT NOT NULL DEFAULT 'pending'
                         CHECK (status IN ('pending','verified','qualified','rejected','winner')),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (campaign_id, phone),
    CHECK ((otp_hash IS NULL) = (otp_expires_at IS NULL))
);

CREATE INDEX draw_entries_admin_idx
ON draw_entries (campaign_id, status, created_at DESC);

CREATE UNIQUE INDEX draw_entries_email_idx
ON draw_entries (campaign_id, lower(email)) WHERE email <> '';

CREATE TABLE draw_task_claims (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entry_id             UUID NOT NULL REFERENCES draw_entries(id) ON DELETE CASCADE,
    task_id              UUID NOT NULL REFERENCES draw_tasks(id) ON DELETE CASCADE,
    evidence_url         TEXT NOT NULL DEFAULT '',
    source_entry_id      UUID UNIQUE REFERENCES draw_entries(id) ON DELETE SET NULL,
    status               TEXT NOT NULL DEFAULT 'pending'
                         CHECK (status IN ('pending','verified','rejected')),
    reviewed_by          UUID REFERENCES users(id) ON DELETE SET NULL,
    review_note          TEXT NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (entry_id, task_id)
);

CREATE INDEX draw_claims_review_idx
ON draw_task_claims (status, created_at) WHERE status = 'pending';

CREATE TABLE draw_tickets (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id          UUID NOT NULL REFERENCES draw_campaigns(id) ON DELETE CASCADE,
    entry_id             UUID NOT NULL REFERENCES draw_entries(id) ON DELETE CASCADE,
    claim_id             UUID REFERENCES draw_task_claims(id) ON DELETE SET NULL,
    ticket_code          TEXT NOT NULL UNIQUE,
    source_key           TEXT NOT NULL,
    is_active            BOOLEAN NOT NULL DEFAULT true,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (campaign_id, source_key)
);

CREATE INDEX draw_tickets_pool_idx
ON draw_tickets (campaign_id, is_active, created_at);

CREATE TABLE draw_referral_hits (
    id                   BIGSERIAL PRIMARY KEY,
    campaign_id          UUID NOT NULL REFERENCES draw_campaigns(id) ON DELETE CASCADE,
    referrer_entry_id    UUID NOT NULL REFERENCES draw_entries(id) ON DELETE CASCADE,
    channel              TEXT NOT NULL CHECK (channel IN ('whatsapp','instagram','sms')),
    visitor_hash         BYTEA NOT NULL,
    ip_hash              BYTEA NOT NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX draw_referral_hits_idx
ON draw_referral_hits (referrer_entry_id, created_at DESC);

CREATE TABLE draw_runs (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id          UUID NOT NULL UNIQUE REFERENCES draw_campaigns(id) ON DELETE CASCADE,
    eligible_entries     INT NOT NULL,
    eligible_tickets     INT NOT NULL,
    entropy              BYTEA NOT NULL,
    entropy_hash         BYTEA NOT NULL,
    run_by               UUID REFERENCES users(id) ON DELETE SET NULL,
    run_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE draw_winners (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id               UUID NOT NULL REFERENCES draw_runs(id) ON DELETE CASCADE,
    position             INT NOT NULL,
    ticket_id            UUID NOT NULL REFERENCES draw_tickets(id),
    entry_id             UUID NOT NULL REFERENCES draw_entries(id),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (run_id, position),
    UNIQUE (run_id, entry_id)
);

-- A usable RITF campaign is present immediately, but every instruction and
-- date remains editable in the organiser console.
WITH campaign AS (
    INSERT INTO draw_campaigns (
        expo_id, title, title_rw, description, description_rw, prize, prize_rw,
        share_message, starts_at, closes_at, draw_at, status, min_verified_tasks
    ) VALUES (
        'ritf',
        'RITF 2026 Visitor Draw',
        'Tombola ya RITF 2026',
        'Verify your contact details, complete one verified sharing task, and receive your official draw ticket.',
        'Emeza amakuru yawe, ukore nibura kimwe mu bisabwa cyo gusangiza abandi, maze ubone itike yawe ya tombola.',
        'RITF visitor prize — details announced by the organiser',
        'Igihembo cya RITF — ibisobanuro bizatangazwa n’abategura',
        'Join me at RITF 2026. Open this personal link and verify your entry:',
        '2026-07-24 00:00:00+02', '2026-08-17 17:00:00+02', '2026-08-17 18:00:00+02',
        'open', 1
    ) RETURNING id
)
INSERT INTO draw_tasks (
    campaign_id, code, channel, verification, title, title_rw,
    instructions, instructions_rw, tickets_awarded, display_order
)
SELECT id, 'whatsapp_referral', 'whatsapp', 'qualified_referral',
       'Invite someone on WhatsApp', 'Tumira umuntu kuri WhatsApp',
       'Share your personal link. This task is verified only when a different person opens it and verifies their contact details.',
       'Ohereza undi muntu link yawe. Byemezwa gusa iyo ayifunguye akemeza amakuru ye.', 1, 1
FROM campaign
UNION ALL
SELECT id, 'instagram_post', 'instagram', 'manual_url',
       'Publish a public Instagram post', 'Sangiza kuri Instagram',
       'Publish your personal link or referral code in a public post or reel, then submit its URL for organiser review.',
       'Shyira link cyangwa kode yawe mu nyandiko ya Instagram ibonwa na bose, maze wohereze URL yayo isuzumwe.', 1, 2
FROM campaign
UNION ALL
SELECT id, 'sms_referral', 'sms', 'qualified_referral',
       'Invite someone by SMS', 'Tumira umuntu ukoresheje SMS',
       'Send your personal link by SMS. Credit is added only after a different person completes verification.',
       'Ohereza link yawe muri SMS. Byemezwa gusa iyo undi muntu arangije kwemezwa.', 1, 3
FROM campaign;

-- +goose Down
DROP TABLE draw_winners;
DROP TABLE draw_runs;
DROP TABLE draw_referral_hits;
DROP TABLE draw_tickets;
DROP TABLE draw_task_claims;
DROP TABLE draw_entries;
DROP TABLE draw_tasks;
DROP TABLE draw_campaigns;
DROP SEQUENCE draw_ticket_number_seq;
