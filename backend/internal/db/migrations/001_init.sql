CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'viewer' CHECK (role IN ('admin', 'viewer')),
    totp_secret_enc TEXT NOT NULL DEFAULT '',
    totp_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS locations (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    type TEXT NOT NULL DEFAULT 'local' CHECK (type IN ('local', 'remote_cloud', 'remote_edge')),
    notes TEXT NOT NULL DEFAULT '',
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cloud_accounts (
    id BIGSERIAL PRIMARY KEY,
    provider TEXT NOT NULL CHECK (provider IN ('tuya', 'xmcloud')),
    label TEXT NOT NULL,
    region TEXT NOT NULL DEFAULT 'us',
    credentials_enc TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cameras (
    id BIGSERIAL PRIMARY KEY,
    location_id BIGINT REFERENCES locations(id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    brand TEXT NOT NULL DEFAULT 'generic',
    stream_protocol TEXT NOT NULL DEFAULT 'rtsp',
    control_protocol TEXT NOT NULL DEFAULT 'none',
    host TEXT NOT NULL DEFAULT '',
    port INT NOT NULL DEFAULT 554,
    control_port INT NOT NULL DEFAULT 34567,
    username TEXT NOT NULL DEFAULT '',
    password_enc TEXT NOT NULL DEFAULT '',
    main_stream_uri TEXT NOT NULL DEFAULT '',
    sub_stream_uri TEXT NOT NULL DEFAULT '',
    channel INT NOT NULL DEFAULT 0,
    cloud_account_id BIGINT REFERENCES cloud_accounts(id) ON DELETE SET NULL,
    cloud_device_id TEXT NOT NULL DEFAULT '',
    capabilities JSONB NOT NULL DEFAULT '{"ptz":false,"twoWayAudio":false,"presets":false,"hdSd":true}'::jsonb,
    status TEXT NOT NULL DEFAULT 'unknown',
    last_seen_at TIMESTAMPTZ,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cameras_location_id ON cameras(location_id);
CREATE INDEX IF NOT EXISTS idx_cameras_enabled ON cameras(enabled);

CREATE TABLE IF NOT EXISTS camera_presets (
    id BIGSERIAL PRIMARY KEY,
    camera_id BIGINT NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    preset_token TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_camera_presets_camera_id ON camera_presets(camera_id);

CREATE TABLE IF NOT EXISTS user_camera_permissions (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    camera_id BIGINT NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
    can_view BOOLEAN NOT NULL DEFAULT TRUE,
    can_ptz BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (user_id, camera_id)
);

CREATE TABLE IF NOT EXISTS layouts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    grid_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    camera_id BIGINT REFERENCES cameras(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    ip_address TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at DESC);

INSERT INTO locations (name, slug, type, notes, sort_order)
SELECT 'Minha Casa', 'minha-casa', 'local', 'Rede local principal', 0
WHERE NOT EXISTS (SELECT 1 FROM locations);
