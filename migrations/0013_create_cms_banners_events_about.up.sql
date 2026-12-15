-- Migration 0013: Home Banners, Calendar Events, and Site Configs (About GOZ & Calendar Sync)

CREATE TABLE IF NOT EXISTS home_banners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    subtitle VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    tag VARCHAR(100) NOT NULL DEFAULT '',
    cta_label VARCHAR(120) NOT NULL DEFAULT '',
    desktop_image_url TEXT NOT NULL DEFAULT '',
    mobile_image_url TEXT NOT NULL DEFAULT '',
    link_url TEXT NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_home_banners_active_order ON home_banners (is_active, sort_order);

CREATE TABLE IF NOT EXISTS calendar_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    title_en VARCHAR(255) NOT NULL DEFAULT '',
    event_date DATE NOT NULL,
    start_time VARCHAR(16) NOT NULL DEFAULT '',
    end_time VARCHAR(16) NOT NULL DEFAULT '',
    location VARCHAR(255) NOT NULL DEFAULT '',
    tag VARCHAR(32) NOT NULL DEFAULT 'activity',
    source VARCHAR(32) NOT NULL DEFAULT 'manual',
    external_id VARCHAR(255),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_calendar_events_active_date ON calendar_events (is_active, event_date);
CREATE UNIQUE INDEX IF NOT EXISTS idx_calendar_events_external_id
    ON calendar_events (external_id)
    WHERE external_id IS NOT NULL AND external_id <> '';

CREATE TABLE IF NOT EXISTS site_configs (
    key VARCHAR(100) PRIMARY KEY,
    value JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
