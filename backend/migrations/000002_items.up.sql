CREATE TYPE item_condition AS ENUM ('new', 'like_new', 'good', 'fair', 'poor');
CREATE TYPE item_status    AS ENUM ('draft', 'active', 'negotiating', 'sold', 'cancelled');

CREATE TABLE items (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_id           UUID NOT NULL REFERENCES users(id),
    title               VARCHAR(255) NOT NULL,
    description         TEXT,
    category            VARCHAR(100) NOT NULL,
    subcategory         VARCHAR(100),
    condition           item_condition NOT NULL,
    asking_price        NUMERIC(10,2) NOT NULL,
    min_acceptable_price NUMERIC(10,2),
    currency            CHAR(3) NOT NULL DEFAULT 'CHF',
    rarity_score        NUMERIC(3,2),           -- 0.00–1.00, set by xAI
    price_range_min     NUMERIC(10,2),
    price_range_max     NUMERIC(10,2),
    ai_tags             JSONB NOT NULL DEFAULT '[]',
    status              item_status NOT NULL DEFAULT 'draft',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE item_images (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id        UUID NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    url            VARCHAR(500) NOT NULL,
    ai_description TEXT,
    ai_tags        JSONB NOT NULL DEFAULT '[]',
    sort_order     INTEGER NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Auto-translated content for each supported language
CREATE TABLE item_translations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id     UUID NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    language    CHAR(2) NOT NULL,
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (item_id, language)
);

CREATE INDEX idx_items_seller_id  ON items(seller_id);
CREATE INDEX idx_items_status     ON items(status);
CREATE INDEX idx_items_category   ON items(category);
CREATE INDEX idx_items_ai_tags    ON items USING gin(ai_tags);
CREATE INDEX idx_item_images_item ON item_images(item_id);
