CREATE TABLE order_status_history (
    id          BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id    BIGINT       NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    changed_by  BIGINT       REFERENCES users(id) ON DELETE RESTRICT,
    old_status  VARCHAR(30),
    new_status  VARCHAR(30)  NOT NULL
                             CHECK (new_status IN ('placed', 'in_progress', 'ready', 'completed', 'cancelled')),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_order_status_history_order_created
    ON order_status_history(order_id, created_at DESC);
