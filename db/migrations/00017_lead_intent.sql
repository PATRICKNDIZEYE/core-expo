-- +goose Up
ALTER TABLE leads
ADD COLUMN intent TEXT NOT NULL DEFAULT 'other'
CHECK (intent IN ('call', 'appointment', 'quote', 'catalogue', 'buy', 'partnership', 'other'));

CREATE INDEX leads_exhibitor_intent_idx
ON leads (exhibitor_id, intent, created_at DESC);

-- +goose Down
DROP INDEX leads_exhibitor_intent_idx;

ALTER TABLE leads
DROP COLUMN intent;
