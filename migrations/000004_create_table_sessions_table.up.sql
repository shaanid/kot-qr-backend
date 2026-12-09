CREATE TABLE table_sessions (
    id              BIGINT       GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    table_id        BIGINT       NOT NULL REFERENCES restaurant_tables(id) ON DELETE RESTRICT,
    session_number  VARCHAR(50)  NOT NULL UNIQUE,
    status          VARCHAR(20)  NOT NULL DEFAULT 'active'
                                 CHECK (status IN ('active', 'closed')),
    opened_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    closed_at       TIMESTAMPTZ,
    closed_by       BIGINT       REFERENCES users(id) ON DELETE RESTRICT,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CHECK (
        (status = 'active' AND closed_at IS NULL AND closed_by IS NULL)
        OR
        (status = 'closed' AND closed_at IS NOT NULL AND closed_by IS NOT NULL)
    )
);

CREATE UNIQUE INDEX idx_table_sessions_one_active_per_table
    ON table_sessions(table_id)
    WHERE status = 'active';

CREATE INDEX idx_table_sessions_table_opened
    ON table_sessions(table_id, opened_at DESC);
