# One instance of Holdfast or holdfast-ex, with the shared Stripe fake, started fresh
# (ADR 0012, lightened by ADR 0014). Source it from the repository root after setting OUT.
#
# Both systems use the same fake: Holdfast's server/src/payments/fake-server.ts at the
# commit in PIN_HOLDFAST. holdfast-ex is built in a clone of its own under targets/compare/work,
# at PIN_HOLDFAST_EX, so its checkout is never written to. Neither system's code is changed.
set -euo pipefail
HOLDFAST_DIR="${HOLDFAST_DIR:-$HOME/projects/holdfast}"
HOLDFAST_EX_DIR="${HOLDFAST_EX_DIR:-$HOME/projects/holdfast-ex}"
WORK="${WORK:-targets/compare/work}"
EX_CLONE="$WORK/holdfast-ex"
# The local placeholders from each project's compose file; nothing here is a secret.
HOLDFAST_DB="postgres://holdfast:holdfast@localhost:5432/holdfast"
EX_DB="ecto://postgres:postgres@localhost:5434/holdfast_ex_dev"
export OTEL_EXPORTER_OTLP_ENDPOINT=

pin_ok() { # name dir pin: the checkout is at exactly the commit the run names
  local name=$1 dir=$2 pin=${3:-}
  [[ "$pin" =~ ^[0-9a-f]{40}$ ]] || { echo "set PIN_$name to a full commit hash" >&2; return 1; }
  [ "$(git --no-optional-locks -C "$dir" rev-parse HEAD)" = "$pin" ] ||
    { echo "$dir is not at $pin" >&2; return 1; }
  [ -z "$(git --no-optional-locks -C "$dir" status --porcelain)" ] ||
    { echo "$dir has uncommitted changes" >&2; return 1; }
}

prepare() { # target: checks pins; builds the holdfast-ex clone
  pin_ok HOLDFAST "$HOLDFAST_DIR" "${PIN_HOLDFAST:-}"
  if [ "$1" = holdfast-ex ]; then
    [[ "${PIN_HOLDFAST_EX:-}" =~ ^[0-9a-f]{40}$ ]] || { echo "set PIN_HOLDFAST_EX to a full commit hash" >&2; return 1; }
    command -v mix >/dev/null || { echo "mix is not on PATH: holdfast-ex needs Elixir and OTP (its .tool-versions)" >&2; return 1; }
    mkdir -p "$WORK"
    [ -d "$EX_CLONE/.git" ] || git clone -q --no-checkout "$HOLDFAST_EX_DIR" "$EX_CLONE"
    git -C "$EX_CLONE" fetch -q "$HOLDFAST_EX_DIR" "$PIN_HOLDFAST_EX" 2>/dev/null || true
    git -C "$EX_CLONE" checkout -q --detach "$PIN_HOLDFAST_EX"
    pin_ok HOLDFAST_EX "$EX_CLONE" "$PIN_HOLDFAST_EX"
    (cd "$EX_CLONE" && mix deps.get >/dev/null && mix compile >/dev/null)
  fi
}

require_free_ports() {
  local port
  for port in 3000 4010 4011; do
    if (exec 3<>"/dev/tcp/127.0.0.1/$port") 2>/dev/null; then
      echo "something is already listening on :$port; stop it first" >&2
      return 1
    fi
  done
}

reset_state() { # target: the database emptied and migrated (and Holdfast's Redis)
  if [ "$1" = holdfast ]; then
    local c=(docker compose -f "$HOLDFAST_DIR/docker-compose.yml")
    "${c[@]}" up -d --wait >/dev/null
    "${c[@]}" exec -T postgres psql -q -U holdfast -d holdfast -c 'set client_min_messages = warning; drop schema if exists drizzle cascade; drop schema public cascade; create schema public;' >/dev/null
    "${c[@]}" exec -T redis redis-cli FLUSHALL >/dev/null
    (cd "$HOLDFAST_DIR/server" && DATABASE_URL="$HOLDFAST_DB" node src/db/migrate-cli.ts >/dev/null)
  else
    docker compose -f "$HOLDFAST_EX_DIR/compose.yaml" up -d --wait >/dev/null
    (cd "$EX_CLONE" && export DATABASE_URL="$EX_DB" &&
      mix ecto.drop --force --quiet && mix ecto.create --quiet && mix ecto.migrate --quiet)
  fi
}

set -m # each stack gets its own process group, so all of it can be stopped
stack=
stop_stack() {
  [ -n "$stack" ] || return 0
  kill -- "-$stack" 2>/dev/null || true
  wait "$stack" 2>/dev/null || true
  stack=
  while curl -s -o /dev/null localhost:3000 || curl -s -o /dev/null localhost:4010; do sleep 0.5; done
}
trap stop_stack EXIT

start_stack() { # target fake-env-file proxy(true|false)
  local target=$1 file=$2 proxy=$3
  require_free_ports
  reset_state "$target"
  (
    set -a
    . "$file"
    set +a
    # Unset, not empty: Holdfast reads an empty value as "no shared fake".
    if [ "$proxy" = true ]; then export FAKE_PAYMENTS_URL=http://127.0.0.1:4011; else unset FAKE_PAYMENTS_URL; fi
    unset STRIPE_SECRET_KEY STRIPE_PUBLISHABLE_KEY STRIPE_WEBHOOK_SECRET
    export BID_RATE_LIMIT=100000 AUTH_RATE_LIMIT=100000
    # The fake first, the same one for both.
    (cd "$HOLDFAST_DIR/server" && FAKE_PORT=4010 exec node src/payments/fake-server.ts) &
    if [ "$target" = holdfast ]; then
      export NODE_ENV=development DEV_SIGN_IN=1 PORT=3000 DATABASE_URL="$HOLDFAST_DB" \
        REDIS_URL=redis://localhost:6379 APP_ORIGIN=http://localhost:3000 \
        SESSION_SECRET=load-only-not-a-secret-00000000000000
      cd "$HOLDFAST_DIR/server" && node --import ./src/telemetry.ts src/main.ts &
    else
      # The gate opened wide for the open condition (ADR 0012), on one node (ADR 0014).
      export PORT=3000 DATABASE_URL="$EX_DB" APP_ORIGIN=http://localhost:3000 NODE_COUNT=1 \
        STRIPE_ACCOUNT_RATE=500 STRIPE_BURST=100 STRIPE_MAX_IN_FLIGHT=100 \
        STRIPE_RESERVE_TOKENS=20 STRIPE_RESERVE_IN_FLIGHT=20
      cd "$EX_CLONE" && mix run --no-halt &
    fi
    wait
  ) >>"$OUT/stack.log" 2>&1 &
  stack=$!
  local health=/api/config _
  [ "$target" = holdfast ] && health=/api/healthz
  for _ in $(seq 120); do
    curl -sf -o /dev/null "localhost:3000$health" && curl -sf -o /dev/null localhost:4010/healthz && return 0
    sleep 1
  done
  echo "the stack did not come up; see $OUT/stack.log" >&2
  return 1
}
