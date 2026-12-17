#!/usr/bin/env bash
set -euo pipefail

# Local demo: build, start, sample, capture output, shutdown.
# Run via: make demo

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
OUT_DIR="$PROJECT_ROOT/out"
PORT="${PORT:-8000}"
API="http://localhost:$PORT"
PID=""

cleanup() {
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    echo "  Stopping server (pid $PID)..."
    kill "$PID" 2>/dev/null || true
    wait "$PID" 2>/dev/null || true
  fi
}
trap cleanup EXIT

header() { printf "\n\033[1;36m▸ %s\033[0m\n" "$1"; }

cd "$PROJECT_ROOT"

# -------------------------------------------------------------------
header "Building (Go + Rust + React frontend)"
make build

# -------------------------------------------------------------------
header "Starting server on :$PORT"
PORT="$PORT" ./bin/api &
PID=$!
sleep 3

if ! kill -0 "$PID" 2>/dev/null; then
  echo "ERROR: server failed to start" >&2
  exit 1
fi

# -------------------------------------------------------------------
header "Health check"
curl -sf "$API/api/health" | python3 -m json.tool

# -------------------------------------------------------------------
header "Provider diagnostics"
curl -fsS --max-time 30 "$API/api/health/providers" | python3 -m json.tool || echo "(provider diagnostics unavailable)"

# -------------------------------------------------------------------
header "Dashboard sample (limit=5; waiting for the first build if needed)"
# A healthy API returns 503 with Retry-After until the first snapshot is ready.
DASH=$(curl -fsS --retry 60 --retry-delay 10 --retry-max-time 600 --max-time 10 "$API/api/dashboard?limit=5")

# -------------------------------------------------------------------
header "Generating report artifact → ./out/"
mkdir -p "$OUT_DIR"

printf '%s\n' "$DASH" | python3 -m json.tool > "$OUT_DIR/dashboard-sample.json"
curl -sf "$API/api/health" | python3 -m json.tool > "$OUT_DIR/health.json"

# Count populated fields
python3 -c "
import json, sys
d = json.load(sys.stdin)
companies = [c for sector in d['sectors'] for c in sector['companies']]
n = len(companies)
with_price = sum(c['price'] is not None for c in companies)
with_trend = sum(c['quarter_trend'] is not None for c in companies)
print('As of:', d['as_of'])
print(f'Companies: {n}  |  With price: {with_price}  |  With trend: {with_trend}')
" < "$OUT_DIR/dashboard-sample.json" | tee "$OUT_DIR/summary.txt"

# -------------------------------------------------------------------
header "Artifacts written"
ls -lh "$OUT_DIR"/

echo ""
echo "Done. Server shutting down."
