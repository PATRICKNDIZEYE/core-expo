-- +goose Up
CREATE TABLE deal_drafts (
    token                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    expo_id                TEXT NOT NULL REFERENCES expos(id) ON DELETE CASCADE,
    business_name          TEXT NOT NULL,
    body                   TEXT NOT NULL,
    details                TEXT NOT NULL DEFAULT '',
    badge                  TEXT NOT NULL DEFAULT '',
    accent                 TEXT NOT NULL DEFAULT '',
    valid_until            DATE,
    claimed_exhibitor_id   UUID REFERENCES exhibitors(id) ON DELETE CASCADE,
    claimed_at             TIMESTAMPTZ,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at             TIMESTAMPTZ NOT NULL DEFAULT (now() + INTERVAL '7 days'),
    CHECK (claimed_at IS NULL OR claimed_exhibitor_id IS NOT NULL)
);

CREATE INDEX deal_drafts_open_idx
ON deal_drafts (expires_at)
WHERE claimed_at IS NULL;

-- +goose Down
DROP TABLE deal_drafts;
