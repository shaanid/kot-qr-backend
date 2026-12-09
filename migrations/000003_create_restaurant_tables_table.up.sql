CREATE TABLE restaurant_tables (
    id            BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    table_number  VARCHAR(30)   NOT NULL UNIQUE,
    capacity      SMALLINT      NOT NULL CHECK (capacity > 0),
    qr_token      VARCHAR(128)  NOT NULL UNIQUE,
    is_active     BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
