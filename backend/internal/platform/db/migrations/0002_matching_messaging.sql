CREATE TABLE interactions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    action          VARCHAR(16) NOT NULL CHECK (action IN ('like','pass','super_like')),
    note            TEXT,
    idempotency_key VARCHAR(64) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_actor_target UNIQUE (actor_id, target_id),
    CONSTRAINT uq_interaction_idempotency UNIQUE (actor_id, idempotency_key)
);
CREATE INDEX idx_interactions_target ON interactions (target_id, action);

CREATE TABLE matches (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_a     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_b     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    matched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    status     VARCHAR(16) NOT NULL DEFAULT 'active'
               CHECK (status IN ('active','converted','expired','unmatched')),
    CONSTRAINT uq_match_pair UNIQUE (user_a, user_b),
    CONSTRAINT ck_match_order CHECK (user_a < user_b)
);
CREATE INDEX idx_matches_a_active ON matches (user_a, status, matched_at DESC);
CREATE INDEX idx_matches_b_active ON matches (user_b, status, matched_at DESC);

CREATE TABLE conversations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    match_id        UUID NOT NULL UNIQUE REFERENCES matches(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_message_at TIMESTAMPTZ,
    last_seq        BIGINT NOT NULL DEFAULT 0
);

-- Messages are partition-ready. When volume requires it, convert to
-- RANGE partitions on created_at; queries already filter by conversation + seq.
CREATE TABLE messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sender_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_msg_id   VARCHAR(64) NOT NULL,
    seq             BIGINT NOT NULL,
    content_type    VARCHAR(16) NOT NULL DEFAULT 'text'
                    CHECK (content_type IN ('text','voice','image','system')),
    body            TEXT,
    media_url       TEXT,
    media_duration_sec INT,
    delivered_at    TIMESTAMPTZ,
    read_at         TIMESTAMPTZ,
    tombstone_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_conv_client_id UNIQUE (conversation_id, client_msg_id),
    CONSTRAINT uq_conv_seq UNIQUE (conversation_id, seq)
);
CREATE INDEX idx_messages_conv_seq ON messages (conversation_id, seq DESC);
CREATE INDEX idx_messages_sender ON messages (sender_id);

CREATE TABLE outbox_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type VARCHAR(64) NOT NULL,
    aggregate_id   UUID NOT NULL,
    event_type     VARCHAR(64) NOT NULL,
    payload        JSONB NOT NULL,
    attempts       INT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at   TIMESTAMPTZ
);
CREATE INDEX idx_outbox_unprocessed ON outbox_events (next_attempt_at)
    WHERE processed_at IS NULL;
