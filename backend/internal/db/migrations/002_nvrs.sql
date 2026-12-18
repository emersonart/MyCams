CREATE TABLE IF NOT EXISTS nvrs (
    id BIGSERIAL PRIMARY KEY,
    location_id BIGINT REFERENCES locations(id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    brand TEXT NOT NULL DEFAULT 'icsee',
    protocol TEXT NOT NULL DEFAULT 'dvrip',
    host TEXT NOT NULL,
    port INT NOT NULL DEFAULT 34567,
    control_port INT NOT NULL DEFAULT 34567,
    username TEXT NOT NULL DEFAULT 'admin',
    password_enc TEXT NOT NULL DEFAULT '',
    channel_count INT NOT NULL DEFAULT 4,
    device_info JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'unknown',
    last_seen_at TIMESTAMPTZ,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_nvrs_location_id ON nvrs(location_id);

ALTER TABLE cameras
    ADD COLUMN IF NOT EXISTS nvr_id BIGINT REFERENCES nvrs(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_cameras_nvr_id ON cameras(nvr_id);
