-- +goose Up
-- +goose StatementBegin
CREATE TABLE exhibitor_slug_aliases (
    slug          TEXT PRIMARY KEY,
    exhibitor_id  UUID NOT NULL REFERENCES exhibitors(id) ON DELETE CASCADE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);

CREATE INDEX idx_exhibitor_slug_aliases_exhibitor
    ON exhibitor_slug_aliases(exhibitor_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE exhibitor_slug_aliases;
-- +goose StatementEnd
