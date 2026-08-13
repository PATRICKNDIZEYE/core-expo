-- +goose Up
-- Field registration staff receive short, human-friendly codes. The numeric
-- identity is rendered as 001, 002, …; it is never reused, so attribution
-- remains auditable even when a staff member is deactivated.
CREATE TABLE registration_agents (
    id         BIGSERIAL PRIMARY KEY,
    expo_id    TEXT NOT NULL REFERENCES expos(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    phone      TEXT NOT NULL DEFAULT '',
    active     BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX registration_agents_expo_idx
    ON registration_agents (expo_id, active, id);

CREATE TABLE exhibitor_referrals (
    exhibitor_id UUID PRIMARY KEY REFERENCES exhibitors(id) ON DELETE CASCADE,
    agent_id     BIGINT NOT NULL REFERENCES registration_agents(id) ON DELETE RESTRICT,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX exhibitor_referrals_agent_idx
    ON exhibitor_referrals (agent_id);

-- Package intent originates on a public promotion card and must survive every
-- onboarding step until checkout.
ALTER TABLE exhibitor_onboarding
    ADD COLUMN selected_package_code TEXT NOT NULL DEFAULT 'starter'
    CHECK (selected_package_code IN (
        'starter', 'kt_starter', 'bronze', 'silver', 'gold', 'platinum', 'title'
    ));

-- +goose Down
ALTER TABLE exhibitor_onboarding DROP COLUMN selected_package_code;
DROP TABLE exhibitor_referrals;
DROP TABLE registration_agents;
