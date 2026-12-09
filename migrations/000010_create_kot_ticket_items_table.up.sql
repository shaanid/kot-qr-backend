CREATE TABLE kot_ticket_items (
    id                      BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kot_ticket_id           BIGINT        NOT NULL REFERENCES kot_tickets(id) ON DELETE RESTRICT,
    order_item_id           BIGINT        NOT NULL REFERENCES order_items(id) ON DELETE RESTRICT,
    related_ticket_item_id  BIGINT        REFERENCES kot_ticket_items(id) ON DELETE RESTRICT,
    action                  VARCHAR(20)   NOT NULL DEFAULT 'prepare'
                                          CHECK (action IN ('prepare', 'cancel', 'replace')),
    item_name               VARCHAR(150)  NOT NULL,
    quantity                INTEGER       NOT NULL CHECK (quantity > 0),
    notes                   TEXT,
    status                  VARCHAR(30)   NOT NULL DEFAULT 'pending'
                                          CHECK (status IN ('pending', 'preparing', 'ready', 'served', 'cancelled')),
    created_at              TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    CHECK (
        (action = 'prepare' AND related_ticket_item_id IS NULL)
        OR
        (action IN ('cancel', 'replace') AND related_ticket_item_id IS NOT NULL)
    ),
    CHECK (related_ticket_item_id IS NULL OR related_ticket_item_id <> id)
);

CREATE INDEX idx_kot_ticket_items_ticket
    ON kot_ticket_items(kot_ticket_id);

CREATE INDEX idx_kot_ticket_items_order_item
    ON kot_ticket_items(order_item_id);

CREATE INDEX idx_kot_ticket_items_status
    ON kot_ticket_items(status);
