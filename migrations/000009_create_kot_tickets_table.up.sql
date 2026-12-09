CREATE TABLE kot_tickets (
    id                       BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id                 BIGINT       NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    sequence_number          INTEGER      NOT NULL CHECK (sequence_number > 0),
    ticket_number            VARCHAR(50)  NOT NULL UNIQUE,
    ticket_type              VARCHAR(20)  NOT NULL DEFAULT 'original'
                                          CHECK (ticket_type IN ('original', 'correction')),
    correction_of_ticket_id  BIGINT       REFERENCES kot_tickets(id) ON DELETE RESTRICT,
    status                   VARCHAR(30)  NOT NULL DEFAULT 'pending'
                                          CHECK (status IN ('pending', 'preparing', 'ready', 'completed', 'cancelled')),
    correction_reason        TEXT,
    created_by               BIGINT       REFERENCES users(id) ON DELETE RESTRICT,
    sent_at                  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    completed_at             TIMESTAMPTZ,
    created_at               TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (order_id, sequence_number),
    CHECK (
        (ticket_type = 'original' AND correction_of_ticket_id IS NULL AND correction_reason IS NULL)
        OR
        (ticket_type = 'correction' AND correction_of_ticket_id IS NOT NULL
            AND correction_reason IS NOT NULL AND LENGTH(TRIM(correction_reason)) > 0)
    ),
    CHECK (correction_of_ticket_id IS NULL OR correction_of_ticket_id <> id)
);

CREATE INDEX idx_kot_tickets_order_sent
    ON kot_tickets(order_id, sent_at);

CREATE INDEX idx_kot_tickets_status_sent
    ON kot_tickets(status, sent_at);
