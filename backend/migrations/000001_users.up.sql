CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255) NOT NULL,
    first_name      VARCHAR(100) NOT NULL,
    last_name       VARCHAR(100) NOT NULL,
    phone           VARCHAR(50),
    preferred_lang  CHAR(2) NOT NULL DEFAULT 'de', -- en, de, fr, it
    role            VARCHAR(20) NOT NULL DEFAULT 'user', -- user, admin
    stripe_customer_id VARCHAR(255),
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE addresses (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label                VARCHAR(100),
    street               VARCHAR(255) NOT NULL,
    city                 VARCHAR(100) NOT NULL,
    postal_code          VARCHAR(20) NOT NULL,
    country              CHAR(2) NOT NULL DEFAULT 'CH',
    is_default_shipping  BOOLEAN NOT NULL DEFAULT false,
    is_default_billing   BOOLEAN NOT NULL DEFAULT false,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_addresses_user_id ON addresses(user_id);
