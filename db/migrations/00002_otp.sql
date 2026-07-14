-- +goose Up
-- +goose StatementBegin
ALTER TABLE users ADD COLUMN phone TEXT;
ALTER TABLE users ADD COLUMN verified_at TIMESTAMPTZ;

-- Accounts created before OTP verification existed are grandfathered in.
UPDATE users SET verified_at = now();

CREATE TABLE otp_codes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code_hash   BYTEA NOT NULL,                 -- sha256 of the 6-digit code
    channel     TEXT NOT NULL CHECK (channel IN ('email', 'whatsapp')),
    destination TEXT NOT NULL,                  -- email address or phone number
    attempts    INT NOT NULL DEFAULT 0,
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX otp_codes_user_idx ON otp_codes (user_id, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS otp_codes;
ALTER TABLE users DROP COLUMN IF EXISTS verified_at;
ALTER TABLE users DROP COLUMN IF EXISTS phone;
-- +goose StatementEnd
