#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:${PORT:-8080}}"

ist_date() {
    TZ=Asia/Kolkata date -v-"$1"d +%F 2>/dev/null || TZ=Asia/Kolkata date -d "$1 days ago" +%F
}

reward() {
    local user_id=$1 symbol=$2 quantity=$3 days_ago=$4
    local day time
    day=$(ist_date "$days_ago")
    if [ "$days_ago" -eq 0 ]; then time="00:05:00"; else time="10:30:00"; fi

    curl -s -o /dev/null -w "user=$user_id $symbol $quantity $day -> %{http_code}\n" \
        -X POST "$BASE_URL/api/v1/reward" \
        -H "Content-Type: application/json" \
        -d "{\"user_id\":$user_id,\"symbol\":\"$symbol\",\"quantity\":\"$quantity\",\"idempotency_key\":\"seed-u$user_id-$symbol-$day\",\"rewarded_at\":\"${day}T${time}+05:30\"}"
}

reward 1 RELIANCE   2        5
reward 1 TCS        1.5      4
reward 1 HDFCBANK   3        3
reward 1 INFY       4.25     2
reward 1 SBIN       6        1
reward 1 RELIANCE   10.5     0
reward 1 TCS        2.25     0

reward 2 ICICIBANK  5        5
reward 2 RELIANCE   1.333333 3
reward 2 ITC        20       2
reward 2 TCS        2        1
reward 2 HDFCBANK   3.123456 0

reward 3 INFY       10       4
reward 3 LT         0.5      2
reward 3 BHARTIARTL 1.75     1
reward 3 HINDUNILVR 2        0
