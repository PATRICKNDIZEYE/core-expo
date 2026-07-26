-- +goose Up
CREATE TABLE exhibitor_onboarding (
    exhibitor_id    UUID PRIMARY KEY REFERENCES exhibitors(id) ON DELETE CASCADE,
    current_step    SMALLINT NOT NULL DEFAULT 1 CHECK (current_step BETWEEN 1 AND 5),
    logo_skipped    BOOLEAN NOT NULL DEFAULT false,
    product_skipped BOOLEAN NOT NULL DEFAULT false,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Existing exhibitors resume at the first unfinished stage. Paid exhibitors
-- are complete immediately and continue to their normal dashboard.
INSERT INTO exhibitor_onboarding (
    exhibitor_id, current_step, completed_at
)
SELECT
    e.id,
    CASE
        WHEN paid.user_id IS NOT NULL THEN 5
        WHEN COALESCE(u.display_name, '') = '' OR e.contact_role = '' OR e.phone = '' THEN 1
        WHEN e.description = '' OR e.location = '' OR e.subcategory_id IS NULL THEN 2
        WHEN e.logo_url = '' THEN 3
        WHEN NOT EXISTS (SELECT 1 FROM products p WHERE p.exhibitor_id = e.id) THEN 4
        ELSE 5
    END,
    CASE WHEN paid.user_id IS NOT NULL THEN now() END
FROM exhibitors e
JOIN users u ON u.id = e.user_id
LEFT JOIN (
    SELECT DISTINCT user_id, expo_id
    FROM payments
    WHERE status = 'SUCCESS'
      AND (amount <> 20000 OR created_at > now() - interval '7 days')
) paid ON paid.user_id = e.user_id AND paid.expo_id = e.expo_id;

-- +goose Down
DROP TABLE exhibitor_onboarding;
