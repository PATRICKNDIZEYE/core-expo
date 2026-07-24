-- +goose Up
ALTER TABLE deal_drafts
ADD COLUMN boost_channels TEXT[] NOT NULL DEFAULT '{}';

CREATE TABLE offer_boost_requests (
    id          BIGSERIAL PRIMARY KEY,
    offer_id    INT NOT NULL UNIQUE REFERENCES offers(id) ON DELETE CASCADE,
    channels    TEXT[] NOT NULL,
    status      TEXT NOT NULL DEFAULT 'requested' CHECK (status IN ('requested', 'scheduled', 'completed', 'cancelled')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (cardinality(channels) > 0)
);

-- +goose Down
DROP TABLE offer_boost_requests;
ALTER TABLE deal_drafts DROP COLUMN boost_channels;
