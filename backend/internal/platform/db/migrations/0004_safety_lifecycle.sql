CREATE TABLE blocks (
    blocker_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    blocked_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (blocker_id, blocked_id)
);
CREATE INDEX idx_blocks_blocked ON blocks (blocked_id);

CREATE TABLE reports (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reporter_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reported_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reason             VARCHAR(64) NOT NULL,
    notes              TEXT,
    evidence_ciphertext BYTEA,
    severity           VARCHAR(16) NOT NULL CHECK (severity IN ('critical','high','normal')),
    sla_deadline       TIMESTAMPTZ NOT NULL,
    status             VARCHAR(32) NOT NULL DEFAULT 'pending'
                       CHECK (status IN ('pending','reviewing','resolved','dismissed')),
    decision           VARCHAR(32),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at        TIMESTAMPTZ
);
CREATE INDEX idx_reports_queue ON reports (status, severity, sla_deadline);
CREATE INDEX idx_reports_reported ON reports (reported_id, created_at DESC);

CREATE TABLE verification_submissions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    selfie_key  TEXT,
    id_doc_key  TEXT,
    provider    VARCHAR(32) NOT NULL DEFAULT 'mock',
    confidence  NUMERIC(4,3),
    status      VARCHAR(16) NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','approved','rejected')),
    reason      VARCHAR(255),
    reviewer_id UUID,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    decided_at  TIMESTAMPTZ
);
CREATE INDEX idx_verification_queue ON verification_submissions (status, created_at)
    WHERE status = 'pending';

CREATE TABLE data_exports (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status     VARCHAR(16) NOT NULL DEFAULT 'queued'
               CHECK (status IN ('queued','ready','expired')),
    object_key TEXT,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE account_deletions (
    user_id     UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    purge_after  TIMESTAMPTZ NOT NULL,
    status       VARCHAR(16) NOT NULL DEFAULT 'scheduled'
                 CHECK (status IN ('scheduled','completed','cancelled')),
    completed_at TIMESTAMPTZ
);

CREATE TABLE notification_prefs (
    user_id      UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    quiet_hours  JSONB NOT NULL DEFAULT '{}'::jsonb,
    channels     JSONB NOT NULL DEFAULT '{"push":true,"email":true,"sms":false}'::jsonb,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
