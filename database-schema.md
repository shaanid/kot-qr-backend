# QR-Based Restaurant Ordering & KOT Software
## Finalized Database Schema and PostgreSQL Migrations

**Stack:** Go + Gin + PostgreSQL  
**Customer access:** Guest ordering  
**Session start:** First order submission  
**Customer information:** Phone number  
**KOT corrections:** Create a separate correction ticket; preserve the original ticket  
**Initial scope:** QR ordering, menu management, table sessions, kitchen workflow, and staff access. Billing and payment processing are excluded.

---

# 1. Finalized business flow

```mermaid
flowchart TD
    A["Customer scans table QR code"] --> B["Backend validates QR token"]
    B --> C["Show menu for that table"]
    C --> D["Customer selects items"]
    D --> E["Customer enters phone number"]
    E --> F["Customer submits order"]
    F --> G{"Active session exists for table?"}
    G -- "No" --> H["Create table session"]
    G -- "Yes" --> I["Use existing active session"]
    H --> J["Create order and order items"]
    I --> J
    J --> K["Create original KOT ticket"]
    K --> L["Kitchen receives KOT with table number"]
    L --> M["Kitchen updates item/ticket progress"]
    M --> N{"Another customer submission?"}
    N -- "Yes" --> O["Create another order in same session"]
    O --> P["Create a new original KOT"]
    P --> L
    N -- "No" --> Q["Staff closes table session"]
```

## KOT correction flow

```mermaid
flowchart TD
    A["Original KOT sent to kitchen"] --> B["An item needs correction or cancellation"]
    B --> C["Keep original KOT unchanged"]
    C --> D["Create a correction KOT"]
    D --> E["Link correction KOT to original KOT"]
    E --> F["Add correction action and affected item"]
    F --> G["Kitchen receives correction KOT"]
    G --> H["Kitchen processes correction"]
```

### Rules

- Scanning a QR code does not create a table session.
- The backend resolves the table using the QR token. Never trust a table ID sent by the browser.
- The first successful order submission creates the active session and order in one database transaction.
- Further submissions for the same table reuse its active session, but create separate orders.
- Each new order gets its own original KOT, starting at ticket sequence `1` for that order.
- A correction creates another KOT linked to the ticket being corrected. The original ticket and its items remain unchanged.
- Staff/admin closes the session. Only one active session may exist per table.
- Capture the phone number on each order. This avoids assuming that every guest at a shared table has the same phone number.
- Store item name and price snapshots in `order_items`; historical orders must not change when the menu is edited.
- Use an idempotency key for order submission so network retries do not create duplicate orders.

---

# 2. Database tables

The schema uses these 11 tables:

| # | Table | Purpose |
|---:|---|---|
| 1 | `roles` | Application roles |
| 2 | `users` | Admin, kitchen, and staff accounts |
| 3 | `restaurant_tables` | Physical tables and QR tokens |
| 4 | `table_sessions` | One visit/session per table |
| 5 | `categories` | Menu categories |
| 6 | `menu_items` | Food and drink menu |
| 7 | `orders` | Each customer submission |
| 8 | `order_items` | Items belonging to an order, with snapshots |
| 9 | `kot_tickets` | Original and correction kitchen tickets |
| 10 | `kot_ticket_items` | Ticket lines and correction actions |
| 11 | `order_status_history` | Audit trail for order status changes |

`golang-migrate` manages its own `schema_migrations` table. Do not create that table manually.

## Relationships

```mermaid
erDiagram
    ROLES ||--o{ USERS : has
    RESTAURANT_TABLES ||--o{ TABLE_SESSIONS : has
    USERS o|--o{ TABLE_SESSIONS : closes
    CATEGORIES ||--o{ MENU_ITEMS : contains
    TABLE_SESSIONS ||--o{ ORDERS : groups
    ORDERS ||--|{ ORDER_ITEMS : contains
    ORDERS ||--o{ KOT_TICKETS : generates
    KOT_TICKETS ||--|{ KOT_TICKET_ITEMS : contains
    KOT_TICKETS o|--o{ KOT_TICKETS : corrected_by
    KOT_TICKET_ITEMS o|--o{ KOT_TICKET_ITEMS : refers_to
    USERS o|--o{ KOT_TICKETS : creates
    ORDERS ||--o{ ORDER_STATUS_HISTORY : records
    USERS o|--o{ ORDER_STATUS_HISTORY : changes

    ROLES {
        bigint id PK
        varchar name UK
    }
    USERS {
        bigint id PK
        bigint role_id FK
        varchar name
        varchar email UK
        varchar password_hash
        boolean is_active
    }
    RESTAURANT_TABLES {
        bigint id PK
        varchar table_number UK
        varchar qr_token UK
        smallint capacity
        boolean is_active
    }
    TABLE_SESSIONS {
        bigint id PK
        bigint table_id FK
        varchar session_number UK
        varchar status
        timestamptz opened_at
        timestamptz closed_at
        bigint closed_by FK
    }
    CATEGORIES {
        bigint id PK
        varchar name
        integer sort_order
        boolean is_active
    }
    MENU_ITEMS {
        bigint id PK
        bigint category_id FK
        varchar name
        numeric price
        boolean is_available
    }
    ORDERS {
        bigint id PK
        bigint table_session_id FK
        varchar order_number UK
        varchar customer_phone
        varchar idempotency_key UK
        varchar status
        timestamptz placed_at
    }
    ORDER_ITEMS {
        bigint id PK
        bigint order_id FK
        bigint menu_item_id FK
        varchar item_name
        integer quantity
        numeric unit_price
        text notes
    }
    KOT_TICKETS {
        bigint id PK
        bigint order_id FK
        bigint correction_of_ticket_id FK
        integer sequence_number
        varchar ticket_type
        varchar status
        bigint created_by FK
    }
    KOT_TICKET_ITEMS {
        bigint id PK
        bigint kot_ticket_id FK
        bigint order_item_id FK
        bigint related_ticket_item_id FK
        varchar action
        integer quantity
        varchar item_name
        text notes
        varchar status
    }
    ORDER_STATUS_HISTORY {
        bigint id PK
        bigint order_id FK
        bigint changed_by FK
        varchar old_status
        varchar new_status
    }
```

---

# 3. Important design choices

## 3.1 Phone number belongs to `orders`

A table can be shared by multiple guests. Storing one phone number on `table_sessions` would incorrectly imply that the whole table has one customer. Therefore, each submitted order stores its own `customer_phone`.

This design assumes a phone number is required for every order. If you later want anonymous orders, make this column nullable and update request validation.

## 3.2 Session creation

When an order is submitted:

1. Validate the QR token and find the active table.
2. Start a PostgreSQL transaction.
3. Find the table's active session.
4. If none exists, create one.
5. Create the order and order items.
6. Create the first original KOT and its ticket items.
7. Commit the transaction.

Use the partial unique index on active sessions to prevent two concurrent requests from creating two active sessions for one table. If concurrent requests race, handle the unique-constraint conflict by fetching the session that was created by the other request and retrying the transaction as appropriate.

## 3.3 KOT corrections

`kot_tickets.ticket_type` is either `original` or `correction`.

- An original ticket has `correction_of_ticket_id = NULL`.
- A correction ticket points to the original ticket it corrects.
- A correction ticket gets its own sequence number within the order.
- The original ticket is not updated or deleted to represent a correction.
- `kot_ticket_items.action` describes the instruction: `prepare`, `cancel`, or `replace`.
- For `cancel` and `replace`, `related_ticket_item_id` points to the original ticket line being corrected.
- For a `replace` action, create a new `order_items` row for the replacement item and reference it from the correction ticket line. Keep the original order item and original KOT line intact.
- For a correction that only cancels an item, the correction line can reference the original order item and original KOT line.

The database stores the correction relationship and action. Your Go service must validate that the referenced ticket line belongs to the ticket being corrected and that the correction belongs to the same order.

## 3.4 Statuses

Suggested order statuses:

- `placed`
- `in_progress`
- `ready`
- `completed`
- `cancelled`

Suggested KOT ticket statuses:

- `pending`
- `preparing`
- `ready`
- `completed`
- `cancelled`

Suggested KOT ticket item statuses:

- `pending`
- `preparing`
- `ready`
- `served`
- `cancelled`

The application should update ticket-level status consistently with its ticket items. Do not let the browser directly set arbitrary status strings.

---

# 4. Migration files

Each table has its own migration pair (`.up.sql` / `.down.sql`) in `migrations/`. The numeric prefix sets the run order, which follows foreign-key dependencies: a table is always created after every table it references.

| # | Migration | Depends on |
|---:|---|---|
| 1 | `000001_create_roles_table` | — |
| 2 | `000002_create_users_table` | roles |
| 3 | `000003_create_restaurant_tables_table` | — |
| 4 | `000004_create_table_sessions_table` | restaurant_tables, users |
| 5 | `000005_create_categories_table` | — |
| 6 | `000006_create_menu_items_table` | categories |
| 7 | `000007_create_orders_table` | table_sessions |
| 8 | `000008_create_order_items_table` | orders, menu_items |
| 9 | `000009_create_kot_tickets_table` | orders, users (self-reference for corrections) |
| 10 | `000010_create_kot_ticket_items_table` | kot_tickets, order_items (self-reference for corrections) |
| 11 | `000011_create_order_status_history_table` | orders, users |

Rules for migrations:

- Never edit a migration that has already been applied to a shared or production database. Add a new numbered migration instead (`make migrate-new name=add_tax_to_orders`).
- golang-migrate runs each file as one multi-statement request; PostgreSQL executes it in a single implicit transaction, so a failing file leaves no partial table behind.
- Migrations only change the schema (tables, indexes, constraints). They never insert data; data is inserted by seeders (see section 4.2).

## 4.1 Up migrations

### `migrations/000001_create_roles_table.up.sql`

```sql
CREATE TABLE roles (
    id           BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         VARCHAR(50)   NOT NULL UNIQUE,
    description  VARCHAR(255),
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
```

### `migrations/000002_create_users_table.up.sql`

```sql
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
```

### `migrations/000003_create_restaurant_tables_table.up.sql`

```sql
CREATE TABLE restaurant_tables (
    id            BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    table_number  VARCHAR(30)   NOT NULL UNIQUE,
    capacity      SMALLINT      NOT NULL CHECK (capacity > 0),
    qr_token      VARCHAR(128)  NOT NULL UNIQUE,
    is_active     BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
```

### `migrations/000004_create_table_sessions_table.up.sql`

```sql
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
```

### `migrations/000005_create_categories_table.up.sql`

```sql
CREATE TABLE categories (
    id           BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         VARCHAR(100)  NOT NULL UNIQUE,
    description  TEXT,
    sort_order   INTEGER       NOT NULL DEFAULT 0,
    is_active    BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
```

### `migrations/000006_create_menu_items_table.up.sql`

```sql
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
```

### `migrations/000007_create_orders_table.up.sql`

```sql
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
```

### `migrations/000008_create_order_items_table.up.sql`

```sql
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
```

### `migrations/000009_create_kot_tickets_table.up.sql`

```sql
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
```

### `migrations/000010_create_kot_ticket_items_table.up.sql`

```sql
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
```

### `migrations/000011_create_order_status_history_table.up.sql`

```sql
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
```

## 4.2 Seeders

Seeders insert data and live outside `migrations/`, so schema history and data stay separate.

```text
cmd/seed/main.go                         entry point (`make seed`)
internal/database/seeders/seeder.go      Seeder interface, run order, transaction runner
internal/database/seeders/role_seeder.go default roles
internal/database/seeders/admin_seeder.go    first admin account
```

| Seeder | Data | Kind |
|---|---|---|
| `RoleSeeder` | `admin`, `kitchen`, `staff` roles | Reference data: required, authorization depends on these names |
| `AdminSeeder` | Default admin account `admin@example.com` / `password` | Initial account: inserted once, never overwritten |

The admin seeder:

- Logs in as `admin@example.com` with password `password`. Change it after the first login, and before any real deployment.
- Stores only a bcrypt hash of the password, never the plain text.
- Skips the insert if the admin already exists (`ON CONFLICT DO NOTHING`), so re-running `make seed` never resets the password.
- Runs after `RoleSeeder`, because it looks up the `admin` role by name.

Rules for seeders:

- Every seeder must be idempotent (`INSERT ... ON CONFLICT`), so `make seed` can run any number of times without duplicating rows.
- All seeders run in one transaction: if one fails, nothing is written.
- Run order is defined in `seeders.All()`. A seeder that depends on another (e.g. an admin user needs the `admin` role) must be listed after it.
- To add a seeder: create a type implementing `Name()` and `Run(ctx, tx)` in `internal/database/seeders/`, then add it to `seeders.All()`.
- Seed data can be updated by changing the seeder and re-running it; no new migration is needed.

---

# 5. Down migrations

Each down migration drops only its own table. Rolling back runs them in reverse order (11 → 1), so dependent tables are always dropped before the tables they reference.

| Migration | Down SQL |
|---|---|
| `000001_create_roles_table.down.sql` | `DROP TABLE IF EXISTS roles;` |
| `000002_create_users_table.down.sql` | `DROP TABLE IF EXISTS users;` |
| `000003_create_restaurant_tables_table.down.sql` | `DROP TABLE IF EXISTS restaurant_tables;` |
| `000004_create_table_sessions_table.down.sql` | `DROP TABLE IF EXISTS table_sessions;` |
| `000005_create_categories_table.down.sql` | `DROP TABLE IF EXISTS categories;` |
| `000006_create_menu_items_table.down.sql` | `DROP TABLE IF EXISTS menu_items;` |
| `000007_create_orders_table.down.sql` | `DROP TABLE IF EXISTS orders;` |
| `000008_create_order_items_table.down.sql` | `DROP TABLE IF EXISTS order_items;` |
| `000009_create_kot_tickets_table.down.sql` | `DROP TABLE IF EXISTS kot_tickets;` |
| `000010_create_kot_ticket_items_table.down.sql` | `DROP TABLE IF EXISTS kot_ticket_items;` |
| `000011_create_order_status_history_table.down.sql` | `DROP TABLE IF EXISTS order_status_history;` |

**Warning:** Down migrations drop tables and all data in them. Do not run them against a database containing data you need to keep.

---

# 6. Migration commands

Database settings live in `.env` as separate variables (do not commit real credentials to Git):

```env
DB_HOST=127.0.0.1
DB_PORT=5432
DB_DATABASE=kot_software
DB_USERNAME=your_db_user
DB_PASSWORD=
DB_SSLMODE=disable
```

The `Makefile` builds the connection URL from these variables. From the project root:

| Command | What it does |
|---|---|
| `make migrate-up` | Apply all pending migrations |
| `make migrate-version` | Show the current migration version |
| `make migrate-down` | Roll back the most recent migration (destructive) |
| `make migrate-new name=add_something` | Create the next numbered migration pair |
| `make seed` | Run all seeders (idempotent) |
| `make db-setup` | Fresh setup: `migrate-up`, then `seed` |
| `make migrate-fresh` | Drop all tables (data lost), re-run all migrations, then seed |

To roll back everything (destructive), run the CLI directly:

```bash
set -a; source .env; set +a
migrate -path migrations -database "postgres://$DB_USERNAME:$DB_PASSWORD@$DB_HOST:$DB_PORT/$DB_DATABASE?sslmode=$DB_SSLMODE" down -all
```

---

# 7. Important backend rules to implement in Go

The SQL schema provides structure and constraints, but some business rules must be enforced in your Go service inside transactions.

1. **QR validation:** accept the QR token, look up the active table, and reject unknown or inactive tokens.
2. **Menu validation:** fetch current menu item names and prices from PostgreSQL. Never trust item prices or names sent by the browser.
3. **Session creation:** create/reuse the active session and create the order in one transaction.
4. **Idempotency:** require a unique idempotency key per order submission. If the same request is retried, return the existing order rather than creating a duplicate.
5. **Order/table consistency:** ensure the session belongs to the table identified by the QR token.
6. **KOT creation:** create the order, order items, original KOT, and KOT lines atomically.
7. **Correction validation:** a correction ticket must point to an original ticket from the same order. A correction line must point to an item on the ticket being corrected. Validate this in the service layer or add database triggers if you later need database-enforced cross-row rules.
8. **Session closing:** only authorized staff/admin can close a session. Do not close while active kitchen work remains unless an authorized override/cancellation workflow is implemented.
9. **Audit trail:** insert an `order_status_history` row whenever an order status changes.
10. **Historical data:** do not hard-delete menu items, orders, order items, or KOT records referenced by history. Mark menu items unavailable instead.

---

# 8. A few deliberate limitations

- This schema assumes one restaurant/location and one kitchen workflow.
- It uses one role per user. If a user later needs multiple roles, introduce `user_roles`.
- It stores phone numbers as text, not numeric values, because phone numbers can contain a country prefix and leading zeroes.
- `idempotency_key` is globally unique in this first version. If the system later supports multiple restaurants or clients, scope the key by tenant.
- The database does not yet model taxes, discounts, payments, invoices, table transfers, split bills, or multiple kitchen stations because they are outside the agreed initial scope.
- The database cannot, using these simple constraints alone, guarantee that every correction reference belongs to the same order/ticket. Enforce that relationship in the Go service transaction.


---

# 9. Authentication (staff login)

## 9.0 Views

| View | Who | Login | Route group |
|---|---|---|---|
| Admin dashboard | `admin` | Email + password | `/api/v1/admin/...` (`RequireRole("admin")`) |
| Kitchen view | `kitchen`, `admin` | Email + password | `/api/v1/kitchen/...` (`RequireRole("kitchen", "admin")`) |
| Staff view | `staff`, `admin` | Email + password | `/api/v1/staff/...` (`RequireRole("staff", "admin")`) |
| Customer view | Guests | None: table QR token | `/api/v1/public/...` |

All staff roles use one login page; the frontend sends the user to their view based on `user.role`. The backend still enforces the role on every request.

Staff (admin, kitchen, staff) log in with email and password and receive a JWT. Customers never log in; they are identified by the table's QR token.

## 9.1 Settings (`.env`)

| Key | Example | Purpose |
|---|---|---|
| `JWT_SECRET` | output of `openssl rand -hex 32` | Signs tokens. Required, at least 32 characters; the API refuses to start otherwise. Keep it secret: anyone with it can create tokens. |
| `JWT_TTL` | `12h` | How long a login lasts. |

## 9.2 Endpoints

| Method | Path | Auth | Body | Response |
|---|---|---|---|---|
| `POST` | `/api/v1/auth/login` | none | `{"email","password"}` | `{"token","token_type":"Bearer","expires_at","user"}` |
| `GET` | `/api/v1/auth/user` | token | — | `{"user"}` |
| `POST` | `/api/v1/auth/change-password` | token | `{"current_password","new_password"}` | `{"message"}` |

Send the token on every protected request: `Authorization: Bearer <token>`. Errors are always `{"error": "message"}`.

| Status | When |
|---|---|
| `400` | Missing/invalid body, new password under 8 or over 72 characters, same as current, or current password wrong |
| `401` | No token, invalid or expired token, user deactivated, or wrong login credentials |
| `403` | Logged in but the role is not allowed (`RequireRole`) |

## 9.3 Rules

- Wrong email, wrong password and inactive user all return `401 invalid credentials`, with the same response time, so emails cannot be discovered.
- Email matching is case-insensitive.
- Passwords are stored as bcrypt hashes only. The hash is never returned in JSON.
- Tokens are HS256 only and must have an expiry. The token holds the user id (`sub`) and role.
- Every protected request reloads the user from the database, so a deactivated user is blocked immediately and the role is always current.
- Logout is done by the client deleting its token. Changing a password does not revoke tokens already issued; they expire after `JWT_TTL`.

## 9.4 Code layout

```text
internal/platform/token/token.go               issue and verify tokens (token.Manager)
internal/middleware/auth.go                    Auth (token check), RequireRole, CurrentUser
internal/models/user.go                        User struct
internal/handlers/auth/auth_handler.go         login, auth user, change-password
internal/handlers/health/health_handler.go     GET /health
internal/requests/auth/auth_request.go         request bodies + validation rules (LoginRequest, ChangePasswordRequest)
internal/repository/auth/auth_repository.go    user queries for login, middleware, password change
internal/shared/errors.go                      ErrNotFound, ServerError (logs, returns a generic message)
```

Each handler and repository file lives in its own folder, named after the feature
(`handlers/<feature>/<feature>_handler.go`, `repository/<feature>/<feature>_repository.go`).
Because both trees use the same package names, import them with aliases such as
`authhandler` and `authrepo`.

Protect a group of routes by role:

```go
admin := private.Group("/admin", middleware.RequireRole("admin"))
kitchen := private.Group("/kitchen", middleware.RequireRole("kitchen", "admin"))
```
