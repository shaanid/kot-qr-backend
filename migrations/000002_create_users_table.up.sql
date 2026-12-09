CREATE TABLE users (
    id             BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role_id        BIGINT        NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    name           VARCHAR(150)  NOT NULL,
    email          VARCHAR(255)  NOT NULL UNIQUE,
    password_hash  VARCHAR(255)  NOT NULL,
    is_active      BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
