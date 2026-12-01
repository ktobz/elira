CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "postgis";

CREATE TABLE users (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email            VARCHAR(255) NOT NULL,
    phone_number     VARCHAR(32) UNIQUE,
    password_hash    VARCHAR(255) NOT NULL,
    birthdate        DATE NOT NULL,
    is_verified      BOOLEAN NOT NULL DEFAULT FALSE,
    verification_tier VARCHAR(32) NOT NULL DEFAULT 'none'
                     CHECK (verification_tier IN ('none','photo','id')),
    status           VARCHAR(32) NOT NULL DEFAULT 'active'
                     CHECK (status IN ('active','paused','banned','deleted')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX uq_users_email_lower ON users (lower(email));
CREATE INDEX idx_users_status ON users (status) WHERE status = 'active';

CREATE TABLE profiles (
    user_id           UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    display_name      VARCHAR(64) NOT NULL,
    gender            VARCHAR(32) NOT NULL,
    intent            VARCHAR(64) NOT NULL,
    bio               TEXT,
    location          GEOGRAPHY(Point, 4326),
    city              VARCHAR(128),
    language          VARCHAR(16) NOT NULL DEFAULT 'en',
    location_precision VARCHAR(16) NOT NULL DEFAULT 'city'
                      CHECK (location_precision IN ('city','exact')),
    ghost_mode        BOOLEAN NOT NULL DEFAULT FALSE,
    quiet_hours       JSONB NOT NULL DEFAULT '{}'::jsonb,
    interests         TEXT[] NOT NULL DEFAULT '{}',
    photo_urls        TEXT[] NOT NULL DEFAULT '{}',
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_profiles_location ON profiles USING GIST (location);
CREATE INDEX idx_profiles_interests ON profiles USING GIN (interests);
CREATE INDEX idx_profiles_city_lower ON profiles (lower(city));
CREATE INDEX idx_profiles_display_name_lower ON profiles (lower(display_name));

CREATE TABLE refresh_tokens (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   BYTEA NOT NULL UNIQUE,
    device_id    VARCHAR(128) NOT NULL,
    device_label VARCHAR(128),
    ip           VARCHAR(64),
    expires_at   TIMESTAMPTZ NOT NULL,
    revoked_at   TIMESTAMPTZ,
    rotated_from UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_refresh_user ON refresh_tokens (user_id) WHERE revoked_at IS NULL;

CREATE TABLE audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    actor_id    UUID,
    action      VARCHAR(64) NOT NULL,
    target_type VARCHAR(64),
    target_id   UUID,
    metadata    JSONB NOT NULL DEFAULT '{}'::jsonb,
    ip          VARCHAR(64),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_actor ON audit_logs (actor_id, created_at DESC);
