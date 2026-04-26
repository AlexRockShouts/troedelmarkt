CREATE TYPE negotiation_status AS ENUM (
    'active',
    'awaiting_buyer_decision',
    'awaiting_seller_decision',
    'accepted',
    'rejected',
    'expired'
);

CREATE TYPE message_sender AS ENUM (
    'buyer_agent',
    'seller_agent',
    'buyer_human',
    'seller_human',
    'system'
);

CREATE TABLE negotiations (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id              UUID NOT NULL REFERENCES items(id),
    buyer_id             UUID NOT NULL REFERENCES users(id),
    seller_id            UUID NOT NULL REFERENCES users(id),
    buyer_preference_id  UUID REFERENCES buyer_preferences(id),
    status               negotiation_status NOT NULL DEFAULT 'active',
    current_price        NUMERIC(10,2) NOT NULL,
    final_price          NUMERIC(10,2),
    shipping_cost        NUMERIC(10,2),
    shipping_method      VARCHAR(100),
    round                INTEGER NOT NULL DEFAULT 0,
    max_rounds           INTEGER NOT NULL DEFAULT 5,
    next_action_at       TIMESTAMPTZ,          -- for async scheduling
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE negotiation_messages (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    negotiation_id   UUID NOT NULL REFERENCES negotiations(id) ON DELETE CASCADE,
    sender_type      message_sender NOT NULL,
    message          TEXT NOT NULL,
    proposed_price   NUMERIC(10,2),
    proposed_shipping NUMERIC(10,2),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_negotiations_item_id   ON negotiations(item_id);
CREATE INDEX idx_negotiations_buyer_id  ON negotiations(buyer_id);
CREATE INDEX idx_negotiations_seller_id ON negotiations(seller_id);
CREATE INDEX idx_negotiations_status    ON negotiations(status);
CREATE INDEX idx_neg_messages_neg_id    ON negotiation_messages(negotiation_id);
