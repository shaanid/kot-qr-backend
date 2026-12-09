CREATE TABLE order_items (
    id            BIGINT          GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id      BIGINT          NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    menu_item_id  BIGINT          NOT NULL REFERENCES menu_items(id) ON DELETE RESTRICT,
    item_name     VARCHAR(150)    NOT NULL,
    quantity      INTEGER         NOT NULL CHECK (quantity > 0),
    unit_price    NUMERIC(10, 2)  NOT NULL CHECK (unit_price >= 0),
    notes         TEXT,
    created_at    TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_order_items_order
    ON order_items(order_id);
