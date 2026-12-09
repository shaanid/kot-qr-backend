CREATE TABLE orders (
    id                BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    table_session_id  BIGINT        NOT NULL REFERENCES table_sessions(id) ON DELETE RESTRICT,
    order_number      VARCHAR(50)   NOT NULL UNIQUE,
    customer_phone    VARCHAR(20)   NOT NULL,
    idempotency_key   VARCHAR(100)  NOT NULL UNIQUE,
    status            VARCHAR(30)   NOT NULL DEFAULT 'placed'
                                    CHECK (status IN ('placed', 'in_progress', 'ready', 'completed', 'cancelled')),
    notes             TEXT,
    placed_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_session_placed
    ON orders(table_session_id, placed_at DESC);

CREATE INDEX idx_orders_status_placed
    ON orders(status, placed_at DESC);
