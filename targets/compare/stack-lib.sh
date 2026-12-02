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

# The variables each system is started with, one NAME=value a line, so that what is set and what
# is recorded (comparison.json, the run sheet) are the same list. No secrets: Holdfast's session
# secret is a placeholder it needs to start and is left out.
# CONDITION is open or limited (ADR 0012): open opens holdfast-ex's gate wide, limited leaves its
# committed defaults. Holdfast has nothing to set in either.
target_env() { # target condition
  local target=$1 condition=${2:-open}
  echo "BID_RATE_LIMIT=100000"
  echo "AUTH_RATE_LIMIT=100000"
  echo "PORT=3000"
  echo "OTEL_EXPORTER_OTLP_ENDPOINT="
  echo "FAKE_PAYMENTS_URL=http://127.0.0.1:4011"
  if [ "$target" = holdfast ]; then
    echo "NODE_ENV=development"
    echo "DEV_SIGN_IN=1"
    echo "DATABASE_URL=$HOLDFAST_DB"
    echo "REDIS_URL=redis://localhost:6379"
    echo "APP_ORIGIN=http://localhost:3000"
  else
    echo "DATABASE_URL=$EX_DB"
    echo "APP_ORIGIN=http://localhost:3000"
    echo "NODE_COUNT=1"
    if [ "$condition" = open ]; then
      echo "STRIPE_ACCOUNT_RATE=500"
      echo "STRIPE_BURST=100"
      echo "STRIPE_MAX_IN_FLIGHT=100"
      echo "STRIPE_RESERVE_TOKENS=20"
      echo "STRIPE_RESERVE_IN_FLIGHT=20"
    fi
  fi
}

start_stack() { # target fake-env-file proxy(true|false) [condition]
  local target=$1 file=$2 proxy=$3 condition=${4:-open}
  require_free_ports
  reset_state "$target"
  (
    set -a
    . "$file"
    set +a
    # Unset, not empty: Holdfast reads an empty value as "no shared fake".
    if [ "$proxy" = true ]; then export FAKE_PAYMENTS_URL=http://127.0.0.1:4011; else unset FAKE_PAYMENTS_URL; fi
    # Nothing the caller has set may reach either system, and no key for Stripe.
    unset STRIPE_SECRET_KEY STRIPE_PUBLISHABLE_KEY STRIPE_WEBHOOK_SECRET \
      STRIPE_ACCOUNT_RATE STRIPE_BURST STRIPE_MAX_IN_FLIGHT STRIPE_RESERVE_TOKENS STRIPE_RESERVE_IN_FLIGHT NODE_COUNT
    while IFS== read -r name value; do export "$name=$value"; done < <(target_env "$target" "$condition")
    # The fake first, the same one for both.
    (cd "$HOLDFAST_DIR/server" && FAKE_PORT=4010 exec node src/payments/fake-server.ts) &
    if [ "$target" = holdfast ]; then
      export SESSION_SECRET=load-only-not-a-secret-00000000000000
      cd "$HOLDFAST_DIR/server" && node --import ./src/telemetry.ts src/main.ts &
    else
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
