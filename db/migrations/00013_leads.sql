-- +goose Up
CREATE TABLE leads (
    id BIGSERIAL PRIMARY KEY,
    expo_id TEXT NOT NULL REFERENCES expos (id),
    exhibitor_id UUID NOT NULL REFERENCES exhibitors (id) ON DELETE CASCADE,
    name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX leads_exhibitor_idx ON leads (exhibitor_id, created_at DESC);

-- +goose Down
DROP TABLE leads;
