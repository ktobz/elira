CREATE TABLE payments (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider       VARCHAR(32) NOT NULL,
    provider_tx_id VARCHAR(128) NOT NULL,
    reference      VARCHAR(128) NOT NULL UNIQUE,
    idempotency_key VARCHAR(64),
    authorization_url TEXT,
    tier           VARCHAR(32) NOT NULL CHECK (tier IN ('essential','curated','preferred')),
    amount_minor   BIGINT NOT NULL CHECK (amount_minor >= 0),
    currency       VARCHAR(8) NOT NULL CHECK (currency IN ('USD','NGN')),
    status         VARCHAR(16) NOT NULL DEFAULT 'pending'
                   CHECK (status IN ('pending','succeeded','failed','refunded')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_payment_provider_tx UNIQUE (provider, provider_tx_id),
    CONSTRAINT uq_payment_idempotency UNIQUE (user_id, idempotency_key)
);

CREATE TABLE subscriptions (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tier               VARCHAR(32) NOT NULL CHECK (tier IN ('essential','curated','preferred')),
    provider           VARCHAR(32) NOT NULL,
    provider_sub_id    VARCHAR(128) NOT NULL UNIQUE,
    status             VARCHAR(32) NOT NULL
                       CHECK (status IN ('trialing','active','past_due','canceled','expired')),
    currency           VARCHAR(8) NOT NULL DEFAULT 'USD',
    price_minor        BIGINT NOT NULL DEFAULT 0,
    current_period_end TIMESTAMPTZ NOT NULL,
    cancel_at_period_end BOOLEAN NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_subscriptions_user ON subscriptions (user_id, status);

-- Every inbound webhook is recorded by a stable event key so replays are inert.
CREATE TABLE webhook_events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider     VARCHAR(32) NOT NULL,
    event_key    VARCHAR(255) NOT NULL,
    payload      JSONB NOT NULL,
    received_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    CONSTRAINT uq_webhook_event UNIQUE (provider, event_key)
);
