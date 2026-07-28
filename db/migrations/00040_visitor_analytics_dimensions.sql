-- +goose Up
-- +goose StatementBegin
ALTER TABLE events
    ADD COLUMN network_hash BYTEA,
    ADD COLUMN device_type TEXT NOT NULL DEFAULT 'unknown',
    ADD COLUMN os_family TEXT NOT NULL DEFAULT 'unknown',
    ADD COLUMN browser_family TEXT NOT NULL DEFAULT 'unknown',
    ADD COLUMN source TEXT NOT NULL DEFAULT 'direct-or-existing-qr';

CREATE INDEX idx_events_expo_session_time
    ON events (expo_id, session_hash, occurred_at DESC);
CREATE INDEX idx_events_expo_source_time
    ON events (expo_id, source, occurred_at DESC);
CREATE INDEX idx_events_expo_device_time
    ON events (expo_id, device_type, occurred_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_events_expo_device_time;
DROP INDEX IF EXISTS idx_events_expo_source_time;
DROP INDEX IF EXISTS idx_events_expo_session_time;
ALTER TABLE events
    DROP COLUMN IF EXISTS source,
    DROP COLUMN IF EXISTS browser_family,
    DROP COLUMN IF EXISTS os_family,
    DROP COLUMN IF EXISTS device_type,
    DROP COLUMN IF EXISTS network_hash;
-- +goose StatementEnd
