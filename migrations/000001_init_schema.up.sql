BEGIN;

-- Tables


CREATE TABLE users (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    email       VARCHAR(255) NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE stocks (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    symbol      VARCHAR(50)  NOT NULL UNIQUE,
    name        VARCHAR(255) NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE stock_prices (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    stock_id    BIGINT         NOT NULL REFERENCES stocks(id),
    price       NUMERIC(18, 4) NOT NULL CHECK (price > 0),
    priced_at   TIMESTAMPTZ    NOT NULL,
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW(),

    UNIQUE (stock_id, priced_at)
);


CREATE TABLE rewards (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id          BIGINT         NOT NULL REFERENCES users(id),
    stock_id         BIGINT         NOT NULL REFERENCES stocks(id),
    quantity         NUMERIC(18, 6) NOT NULL CHECK (quantity > 0),
    idempotency_key  VARCHAR(255)   NOT NULL UNIQUE,
    rewarded_at      TIMESTAMPTZ    NOT NULL,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);


-- Indexes

CREATE INDEX idx_rewards_user_rewarded_at
    ON rewards (user_id, rewarded_at DESC);

CREATE TABLE ledger_accounts (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code          VARCHAR(100) NOT NULL UNIQUE,
    name          VARCHAR(255) NOT NULL,
    account_type  VARCHAR(20)  NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CHECK (account_type IN (
        'ASSET',
        'LIABILITY',
        'EQUITY',
        'REVENUE',
        'EXPENSE'
    ))
);

CREATE TABLE ledger_transactions (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    reward_id    BIGINT      NOT NULL REFERENCES rewards(id),
    description  TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_transactions_reward_id
    ON ledger_transactions (reward_id);



CREATE TABLE ledger_entries (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    transaction_id  BIGINT         NOT NULL REFERENCES ledger_transactions(id),
    account_id      BIGINT         NOT NULL REFERENCES ledger_accounts(id),
    direction       VARCHAR(6)     NOT NULL,
    amount          NUMERIC(18, 4) NOT NULL,
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT NOW(),

    CHECK (direction IN ('DEBIT', 'CREDIT')),
    CHECK (amount > 0)
);

CREATE INDEX idx_ledger_entries_transaction_id
    ON ledger_entries (transaction_id);

CREATE INDEX idx_ledger_entries_account_id
    ON ledger_entries (account_id);

COMMIT;



