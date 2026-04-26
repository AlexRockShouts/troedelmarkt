-- Buyer agent: what a buyer wants and how aggressive to negotiate
CREATE TABLE buyer_preferences (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    buyer_id              UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name                  VARCHAR(255) NOT NULL,
    categories            JSONB NOT NULL DEFAULT '[]',
    keywords              TEXT[],
    max_price             NUMERIC(10,2),
    currency              CHAR(3) NOT NULL DEFAULT 'CHF',
    auto_negotiate        BOOLEAN NOT NULL DEFAULT true,
    max_negotiation_rounds INTEGER NOT NULL DEFAULT 3,
    is_active             BOOLEAN NOT NULL DEFAULT true,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seller agent: per-item negotiation config
CREATE TABLE seller_agent_configs (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id               UUID NOT NULL REFERENCES items(id) ON DELETE CASCADE UNIQUE,
    min_price             NUMERIC(10,2) NOT NULL,
    max_negotiation_rounds INTEGER NOT NULL DEFAULT 5,
    auto_negotiate        BOOLEAN NOT NULL DEFAULT true,
    strategy              VARCHAR(20) NOT NULL DEFAULT 'balanced', -- aggressive, balanced, flexible
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_buyer_preferences_buyer ON buyer_preferences(buyer_id);
CREATE INDEX idx_buyer_preferences_active ON buyer_preferences(buyer_id, is_active);
