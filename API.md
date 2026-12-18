# API spec

Base url when running locally: `http://localhost:8080`

All the actual APIs are under `/api/v1`. Health checks are outside it.

Decimals (quantity, price, INR values) are returned as **strings** so nothing gets lost to float rounding. You can send quantity as a string or a number, both work.

"Today" means today in IST (Asia/Kolkata), not UTC.

| Method | Path | What it does |
|---|---|---|
| GET | `/health` | process is up |
| GET | `/readyz` | DB is reachable |
| POST | `/api/v1/reward` | give a user some shares |
| GET | `/api/v1/today-stocks/:userId` | rewards the user got today |
| GET | `/api/v1/historical-inr/:userId` | INR value of holdings for each past day (till yesterday) |
| GET | `/api/v1/stats/:userId` | today's shares per stock + current portfolio value |
| GET | `/api/v1/portfolio/:userId` | holdings per stock with current value |

---

## POST /api/v1/reward

Records that a user got X shares of a stock at some time. Stocky buys the shares and pays the fees, the fees go into the ledger and the user never sees them.

```bash
curl -X POST localhost:8080/api/v1/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "symbol": "RELIANCE",
    "quantity": "10.5",
    "idempotency_key": "onboarding-u1-001",
    "rewarded_at": "2026-12-18T10:00:00Z"
  }'
```

Body:

- `user_id` (int) - required, user has to exist
- `symbol` (string) - required, NSE symbol like `TCS`, `INFY`. case doesn't matter
- `quantity` (decimal) - required, > 0, max 6 decimal places (fractional shares are fine)
- `idempotency_key` (string) - required, max 255 chars. one key = one reward
- `rewarded_at` (RFC3339 timestamp) - required, when the user actually earned it. can't be in the future

Response `200`:

```json
{
  "id": 7,
  "user_id": 1,
  "stock_id": 1,
  "quantity": "10.5",
  "rewarded_at": "2026-12-18T10:00:00Z"
}
```

About the idempotency key:

- same key + same body again -> you get the same reward back (200), nothing new is created. so retries are safe
- same key + different body -> `409 idempotency key conflict`

Errors:

| Status | Body | When |
|---|---|---|
| 400 | `{"error":"invalid input"}` | missing field, bad json, quantity <= 0, future timestamp etc |
| 400 | `{"error":"invalid input: quantity exceeds 6 decimal places"}` | |
| 400 | `{"error":"invalid input: quantity must be less than 1000000000000"}` | |
| 400 | `{"error":"invalid input: reward value exceeds ledger limit"}` | quantity x price too big for the ledger |
| 400 | `{"error":"invalid input: idempotency key exceeds 255 characters"}` | |
| 404 | `{"error":"user not found"}` | |
| 404 | `{"error":"stock not found"}` | symbol not in our stocks table |
| 409 | `{"error":"idempotency key conflict"}` | see above |
| 503 | `{"error":"stock price unavailable"}` | we don't have any price for that stock yet |

---

## GET /api/v1/today-stocks/:userId

All rewards the user got today.

```bash
curl localhost:8080/api/v1/today-stocks/1
```

```json
{
  "user_id": 1,
  "rewards": [
    {
      "id": 7,
      "user_id": 1,
      "stock_id": 1,
      "quantity": "10.5",
      "rewarded_at": "2026-12-18T04:30:00Z"
    },
    {
      "id": 8,
      "user_id": 1,
      "stock_id": 2,
      "quantity": "2.25",
      "rewarded_at": "2026-12-18T05:30:00Z"
    }
  ]
}
```

Nothing today -> `"rewards": []`

---

## GET /api/v1/historical-inr/:userId

For every day from the user's first reward till yesterday, the INR value of everything they held at the end of that day (using the last known price of that day).

```bash
curl localhost:8080/api/v1/historical-inr/1
```

```json
{
  "user_id": 1,
  "history": [
    { "date": "2026-12-15", "value_inr": "2492" },
    { "date": "2026-12-16", "value_inr": "6302.5" },
    { "date": "2026-12-17", "value_inr": "10973.325" }
  ]
}
```

`value_inr` can be `null` if we had no price for some stock on that day (eg. before the price worker started). We return null instead of 0 so it doesn't look like the shares were worth nothing.

---

## GET /api/v1/stats/:userId

```bash
curl localhost:8080/api/v1/stats/1
```

```json
{
  "user_id": 1,
  "today_stocks": [
    { "symbol": "RELIANCE", "quantity": "10.5" },
    { "symbol": "TCS", "quantity": "2.25" }
  ],
  "total_value_inr": "29770.325"
}
```

- `today_stocks` - shares rewarded today, grouped by symbol
- `total_value_inr` - whole portfolio (all time) at latest prices

---

## GET /api/v1/portfolio/:userId

Holdings per stock with the latest price.

```bash
curl localhost:8080/api/v1/portfolio/1
```

```json
{
  "user_id": 1,
  "holdings": [
    { "symbol": "INFY", "quantity": "4.25", "price": "1098.9", "value_inr": "4670.325" },
    { "symbol": "RELIANCE", "quantity": "12.5", "price": "1246", "value_inr": "15575" },
    { "symbol": "TCS", "quantity": "3.75", "price": "2540", "value_inr": "9525" }
  ],
  "total_value_inr": "29770.325"
}
```

If some holding has no price at all you get `503 stock price unavailable`.

---

## Errors for the GET endpoints

| Status | Body | When |
|---|---|---|
| 400 | `{"error":"invalid input"}` | userId isn't a positive number |
| 404 | `{"error":"user not found"}` | |
| 503 | `{"error":"stock price unavailable"}` | portfolio / stats only |
| 500 | `{"error":"internal server error"}` | something broke, check logs with the `X-Request-ID` header value |

Every response has an `X-Request-ID` header, same id shows up in the server logs.

---

## Health

```bash
curl localhost:8080/health   # {"status":"ok"}
curl localhost:8080/readyz   # {"status":"ready"}  or 503 {"status":"unavailable"} if DB is down
```

## Test data

After `make migrate-up` there are 3 users (ids 1, 2, 3) and 10 stocks:
RELIANCE, TCS, INFY, HDFCBANK, ICICIBANK, SBIN, BHARTIARTL, ITC, LT, HINDUNILVR.

`make seed-rewards` adds some rewards for the last few days + today so all the GET apis have something to show.
