CREATE TYPE transaction_status AS ENUM (
    'pending_payment',
    'paid',
    'processing',
    'shipped',
    'delivered',
    'disputed',
    'refunded',
    'completed',
    'cancelled'
);

CREATE TABLE transactions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    negotiation_id          UUID NOT NULL REFERENCES negotiations(id) UNIQUE,
    item_id                 UUID NOT NULL REFERENCES items(id),
    buyer_id                UUID NOT NULL REFERENCES users(id),
    seller_id               UUID NOT NULL REFERENCES users(id),
    final_price             NUMERIC(10,2) NOT NULL,
    platform_fee_rate       NUMERIC(5,4) NOT NULL DEFAULT 0.0250,
    platform_fee            NUMERIC(10,2) NOT NULL,
    shipping_cost           NUMERIC(10,2) NOT NULL DEFAULT 0,
    total_buyer_amount      NUMERIC(10,2) NOT NULL, -- final_price + shipping_cost
    seller_payout           NUMERIC(10,2) NOT NULL, -- final_price - platform_fee
    currency                CHAR(3) NOT NULL DEFAULT 'CHF',
    stripe_payment_intent_id VARCHAR(255),
    stripe_charge_id        VARCHAR(255),
    stripe_transfer_id      VARCHAR(255),
    status                  transaction_status NOT NULL DEFAULT 'pending_payment',
    shipping_address_id     UUID REFERENCES addresses(id),
    sendcloud_parcel_id     VARCHAR(255),
    sendcloud_label_url     VARCHAR(500),
    tracking_number         VARCHAR(255),
    tracking_url            VARCHAR(500),
    notes                   TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_transactions_buyer_id  ON transactions(buyer_id);
CREATE INDEX idx_transactions_seller_id ON transactions(seller_id);
CREATE INDEX idx_transactions_status    ON transactions(status);
CREATE INDEX idx_transactions_item_id   ON transactions(item_id);
