# Stocky

Backend for the Stocky assignment. Users get rewarded with shares of Indian stocks (RELIANCE, TCS, INFY.. etc etc). Stocky buys those shares and pays the brokerage / taxes itself, the user always gets the full quantity. All of that money movement is tracked in a double entry ledger.

Go + gin + logrus + Postgres (db name: `assignment`).

API details with request/response payloads are in [API.md](API.md).

## Running it

Need Docker. For running outside docker you also need Go 1.25 and [golang-migrate](https://github.com/golang-migrate/migrate).

Easiest way, everything in docker:

```bash
docker compose up -d --build   # postgres + migrations + app on :8080
make seed-rewards              # optional, adds some demo rewards
```

Or run the app locally against the docker postgres:

```bash
cp .env.example .env           # or create .env, see below
docker compose up -d postgres
make migrate-up
go run ./cmd/server
```

`.env`:

```
DATABASE_URL=postgres://postgres:postgres@localhost:5432/assignment?sslmode=disable
PORT=8080
LOG_LEVEL=info     # debug / info / warn / error
LOG_FORMAT=json    # json or text
```

Make targets: `migrate-up`, `migrate-down` (one step), `migrate-version`, `seed-rewards`.

## Code layout

```
cmd/server/          main - wires everything, starts http server + price worker, graceful shutdown
internal/config/     reads env
internal/database/   pgx pool + WithTx helper
internal/handler/    gin routes, request/response structs, maps service errors to http codes
internal/service/    the actual logic (reward, ledger, fees, portfolio, pricing)
internal/repository/ sql queries
internal/models/     plain structs
internal/logger/     logrus setup, request id + request logging middleware, panic recovery
internal/worker/     hourly price refresh
migrations/          schema + seed data (users, stocks, ledger accounts)
scripts/             seed_rewards.sh
```

Flow is the usual handler -> service -> repository. Handlers don't touch the db, repositories don't have business logic.

## How a reward works

`POST /api/v1/reward` does all of this in **one db transaction**:

1. check user exists
2. find the stock by symbol
3. check idempotency key - if a reward already exists with that key and same data, return it. different data -> 409
4. take the latest price of the stock
5. calculate cost = quantity x price + fees (brokerage, STT, exchange fee, SEBI fee, stamp duty, GST on top) - see `service/fees.go`
6. insert the reward
7. write ledger entries

If anything fails everything rolls back, so we never get a reward without its ledger entries or the other way around.

## Ledger

Double entry. Each reward creates one `ledger_transaction` with entries like:

```
DEBIT  STOCK_REWARD_EXPENSE   50646.0150
DEBIT  BROKERAGE_EXPENSE         50.6460
DEBIT  STT_EXPENSE               50.6460
DEBIT  GST_EXPENSE                9.3989
DEBIT  EXCHANGE_FEE_EXPENSE       1.5194
DEBIT  SEBI_FEE_EXPENSE           0.0506
DEBIT  STAMP_DUTY_EXPENSE         7.5969
CREDIT COMPANY_CASH           50765.8728
```

Debits always equal credits, the service checks it before writing (`ErrUnbalancedLedger`). Fees are only here, never in any user facing response.

## Prices

There's a worker that runs on startup and then every hour. For each stock it calls Yahoo Finance (`{SYMBOL}.NS`, 1h interval, last 5 days) and upserts the hourly close prices.

Why 5 days and not just the latest: if the app was down for a while, the next run fills the gaps by itself. And on a fresh db you get some history right away so `/historical-inr` isn't empty.

One stock failing doesn't stop the others, errors are collected and logged.

Note: Yahoo's chart api is not an official public api, it's fine for this but could change / rate limit anytime.

## Schema

```
users ──< rewards >── stocks ──< stock_prices
              │
              └──< ledger_transactions ──< ledger_entries >── ledger_accounts
```

- `users` - id, name, email
- `stocks` - id, symbol (unique), name
- `stock_prices` - stock_id, price `NUMERIC(18,4)`, priced_at. unique on (stock_id, priced_at)
- `rewards` - user_id, stock_id, quantity `NUMERIC(18,6)`, idempotency_key (unique), rewarded_at
- `ledger_accounts` - COMPANY_CASH + the expense accounts, seeded by migration
- `ledger_transactions` - one per reward
- `ledger_entries` - transaction_id, account_id, DEBIT/CREDIT, amount `NUMERIC(18,4)`

Full thing in `migrations/000001_init_schema.up.sql`.

Quantities are `NUMERIC(18,6)` so fractional shares work. NSE/BSE only trade whole shares, so the idea is Stocky buys whole shares and keeps the fractional split per user in its own books.

## Edge cases

**Duplicate rewards / replays** - `idempotency_key` is unique in the db. Same key + same payload returns the existing reward, different payload gives 409. If two identical requests race each other, one hits the unique constraint, its transaction rolls back and it returns the reward the other one created.

**Rounding** - no floats anywhere for money or quantity, everything is `shopspring/decimal` in Go and `NUMERIC` in Postgres. Quantity max 6 dp, INR rounded to 4 dp. Each fee is rounded first and total is the sum of rounded fees, so the ledger always balances to the paisa. Decimals go out as strings in json.

**Price api down / stale data** - we always use the last known price. Missed hours get backfilled on the next run (5 day window). If a stock has no price at all, reward returns 503 instead of guessing. In historical, a day with no price comes back as `null` not `0`.

**Bad input** - quantity/amount limits match the db column sizes so you get a 400 instead of a db overflow 500. Future `rewarded_at` is rejected.

**Not done yet:**

- stock splits / mergers / delisting
- refunds / adjustments 
- stock units in the ledger - right now the ledger tracks INR only, units are in `rewards`
- tests pending 

## Scaling notes

- reward writes are one short transaction, hot paths are indexed (`rewards(user_id, rewarded_at)`, unique keys)
- pool is 10 conns max, can be bumped or put pgbouncer in front
- app is stateless so you can run more instances behind a LB. the price worker though should run in only one place (separate process or a leader lock) otherwise every instance hits Yahoo
- portfolio/stats are computed on the fly, if that gets heavy a daily snapshot table for historical values would help

## Logs

JSON (or text) logs with a `request_id` on every line of a request. Same id comes back in the `X-Request-ID` response header so it's easy to find a failing request.
