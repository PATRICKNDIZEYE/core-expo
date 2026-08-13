-- +goose Up
-- Keep the existing admin account, password, sessions and audit identity;
-- only replace the retired RITF mailbox used to sign in.
UPDATE users
SET email = 'info@yoguide.africa'
WHERE role = 'admin'
  AND email = 'admin@ritf.rw'
  AND NOT EXISTS (
      SELECT 1 FROM users WHERE email = 'info@yoguide.africa'
  );

-- +goose Down
UPDATE users
SET email = 'admin@ritf.rw'
WHERE role = 'admin'
  AND email = 'info@yoguide.africa'
  AND NOT EXISTS (
      SELECT 1 FROM users WHERE email = 'admin@ritf.rw'
  );
