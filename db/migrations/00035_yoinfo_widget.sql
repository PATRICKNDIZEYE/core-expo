-- +goose Up
-- One centrally managed campaign powers every KT embed. Changing the opening
-- creative here updates all partner sites without replacing their script tag.
ALTER TABLE expos
ADD COLUMN widget_enabled BOOLEAN NOT NULL DEFAULT TRUE,
ADD COLUMN widget_intro_mode TEXT NOT NULL DEFAULT 'auto'
    CHECK (widget_intro_mode IN ('auto', 'product', 'qr')),
ADD COLUMN widget_target_url TEXT NOT NULL DEFAULT 'https://ritf.yoguide.africa/?view=yoinfo',
ADD COLUMN widget_label_rw TEXT NOT NULL DEFAULT 'Poromosiyo za Expo Rwanda 2026',
ADD COLUMN widget_label_en TEXT NOT NULL DEFAULT 'Expo Rwanda 2026 deals',
ADD COLUMN widget_label_fr TEXT NOT NULL DEFAULT 'Offres Expo Rwanda 2026';

-- +goose Down
ALTER TABLE expos
DROP COLUMN widget_label_fr,
DROP COLUMN widget_label_en,
DROP COLUMN widget_label_rw,
DROP COLUMN widget_target_url,
DROP COLUMN widget_intro_mode,
DROP COLUMN widget_enabled;
