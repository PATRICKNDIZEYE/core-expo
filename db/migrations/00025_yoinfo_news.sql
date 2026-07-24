-- +goose Up
CREATE TABLE yoinfo_news (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    expo_id       TEXT NOT NULL REFERENCES expos(id) ON DELETE CASCADE,
    title         TEXT NOT NULL,
    summary       TEXT NOT NULL DEFAULT '',
    body          TEXT NOT NULL DEFAULT '',
    image_url     TEXT NOT NULL DEFAULT '',
    tag           TEXT NOT NULL DEFAULT 'Expo News',
    source_name   TEXT NOT NULL DEFAULT '',
    source_url    TEXT NOT NULL DEFAULT '',
    is_published  BOOLEAN NOT NULL DEFAULT false,
    published_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX yoinfo_news_public_idx
ON yoinfo_news (expo_id, published_at DESC)
WHERE is_published;

CREATE UNIQUE INDEX yoinfo_news_source_idx
ON yoinfo_news (expo_id, source_url)
WHERE source_url <> '';

INSERT INTO yoinfo_news
    (expo_id, title, summary, body, image_url, tag, source_name, source_url, is_published, published_at)
VALUES
    (
        'ritf',
        'PSF and Kigali Today Sign MoU to Expand Expo 2026 Business Coverage',
        'A new media partnership will bring continuous radio, web, YouTube and social coverage to exhibitors throughout Expo 2026.',
        E'The Private Sector Federation and Kigali Today Ltd formalised a partnership ahead of Expo 2026, as organisers prepare for an expanded edition expected to host more than 500 exhibitors.\n\nKigali Today Media Group says KT Radio will broadcast live from the fairgrounds, while KT Press, KigaliToday.com, YouTube and social channels will cover exhibitors, products and business opportunities throughout the event.\n\nThe partnership is also intended to help entrepreneurs understand standards, business regulations, training and market-access opportunities.',
        'https://www.ktpress.rw/wp-content/uploads/2026/06/55343018250_6cd4da80c9_k.jpg',
        'Partnership',
        'KT Press',
        'https://www.ktpress.rw/2026/06/rwandas-largest-trade-fair-to-expand-in-2026-as-organizers-target-more-than-500-exhibitors/',
        true,
        '2026-06-18T09:00:00+02:00'
    ),
    (
        'ritf',
        'Expo 2026 Returns to Gikondo from 28 July to 17 August',
        'The 29th Rwanda International Trade Fair is expected to welcome more than 500 exhibitors and over 300,000 visitors.',
        E'Expo 2026 returns to the Gikondo Expo Grounds in Kigali from 28 July to 17 August 2026, organised by the Private Sector Federation in partnership with the Ministry of Trade and Industry.\n\nOrganisers expect more than 500 local and international exhibitors, over 300,000 visitors and participants from more than 20 countries.\n\nThe fair will focus on product discovery, investment opportunities, business networking, market access and regional collaboration.',
        'https://www.pureafricanews.com/wp-content/uploads/2026/07/exp-ok.jpg',
        'Expo 2026',
        'Pure Africa News',
        'https://www.pureafricanews.com/2026/07/03/rwandas-largest-annual-trade-exhibition-returns-from-28-july-to-17-august-2026/',
        true,
        '2026-07-03T09:00:00+02:00'
    );

-- +goose Down
DROP TABLE yoinfo_news;
