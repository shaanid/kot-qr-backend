CREATE TABLE menu_items (
    id            BIGINT          GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id   BIGINT          NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    name          VARCHAR(150)    NOT NULL,
    description   TEXT,
    price         NUMERIC(10, 2)  NOT NULL CHECK (price >= 0),
    image_url     TEXT,
    is_available  BOOLEAN         NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_menu_items_category_available
    ON menu_items(category_id, is_available);
