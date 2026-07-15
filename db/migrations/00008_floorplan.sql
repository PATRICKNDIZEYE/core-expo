-- +goose Up
-- Single-row table holding the editable floor-plan spec (see internal/venue).
CREATE TABLE floorplan (
    id         INT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    spec       JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE floorplan;
