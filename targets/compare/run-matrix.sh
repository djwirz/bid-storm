#!/usr/bin/env bash
# The comparison's runs (ADR 0012 as lightened by ADR 0014, slice 3d): Holdfast and holdfast-ex,
# each in the open and the limited condition, in three rounds, seed = round, at 50 bids a second.
# Every round holds the four combinations once, in an order shuffled by the round number, so drift
# doesn't line up with a system. Both systems are sent the same schedule file for a seed.
#
#   bash targets/compare/run-matrix.sh --print-order        the twelve runs in order, nothing else
#   DRY=1 ... run-matrix.sh                                  the order and every guard, no storm
#   PIN_BIDSTORM=<this repo's commit> PIN_HOLDFAST=<full> PIN_HOLDFAST_EX=<full> \
#   fnm exec --using=26 -- bash targets/compare/run-matrix.sh
#
# Guards, each checked before every run; a failing one stops the matrix before a storm: the
# laptop is on mains power, bid-storm and both targets are clean at the named commits, and the
# tool versions are those of the first run (and of $EXPECT_TOOLS, if set). A busy machine is
# waited out for up to ten minutes (the one-minute load average must fall below 1.0); if it never
# does, that run counts as a harness failure. Only a harness failure (exit 4) is repeated: once,
# with the same seed, at the end of its round. A second failure leaves the slot empty and the
# summary says so. A target's own failure (exit 3) is a result and is never repeated.
# LOAD_MAX and LOAD_WAIT_S exist for trials on a busy machine; the sheet names the real values.
# All three waits are ten minutes, so "unsettled" means it did not settle in ten minutes.
# Nothing is tuned between runs: this script has no knob that changes a system.
set -euo pipefail
cd "$(dirname "$0")/../.."

RATE=50
ROUNDS="${ROUNDS:-3}"
LIMIT=25
LOAD_MAX="${LOAD_MAX:-1.0}"
LOAD_WAIT_S="${LOAD_WAIT_S:-600}"
COMBOS=("holdfast open" "holdfast limited" "holdfast-ex open" "holdfast-ex limited")

order_for() { # round: the four combinations, shuffled by the round number
  printf '%s\n' "${COMBOS[@]}" | python3 -I -c '
import random, sys
combos = sys.stdin.read().splitlines()
random.Random(int(sys.argv[1])).shuffle(combos)
print("\n".join(combos))' "$1"
}

if [ "${1:-}" = --print-order ]; then
  n=0
  for round in $(seq "$ROUNDS"); do
    while read -r system condition; do
      n=$((n + 1))
      echo "$n round $round seed $round $system $condition"
    done < <(order_for "$round")
  done
  exit 0
fi

OUT="${OUT:-runs/comparison-$(date -u +%Y%m%dT%H%M%SZ)}"
FAKE_ENV=targets/holdfast/fake.env
mkdir -p "$OUT/warmup" "$OUT/schedules"
. targets/compare/stack-lib.sh

load() { uptime | sed -E 's/.*load averages?: ([0-9.]+).*/\1/'; }
die() { echo "STOP: $*" >&2; exit 1; }

tools() { # one "name version" a line: what the runs were made with
  echo "machine $(sysctl -n hw.model), $(sysctl -n machdep.cpu.brand_string | tr -s ' ')"
  echo "macos $(sw_vers -productVersion)"
  echo "node $(node --version)"
  echo "go $(go env GOVERSION)"
  echo "docker $(docker --version | sed -E 's/Docker version ([^,]+),.*/\1/')"
  echo "elixir $(elixir --version 2>/dev/null | sed -n 's/^Elixir \([^ ]*\).*/\1/p')"
  echo "otp $(elixir -e 'IO.write(:erlang.system_info(:otp_release))' 2>/dev/null)"
}

guards() { # the checks that stop the matrix
  pmset -g batt | head -1 | grep -q "AC Power" || die "the laptop is not on mains power"
  pin_ok BIDSTORM . "${PIN_BIDSTORM:-}" || die "bid-storm is not clean at PIN_BIDSTORM"
  pin_ok HOLDFAST "$HOLDFAST_DIR" "${PIN_HOLDFAST:-}" || die "Holdfast is not clean at PIN_HOLDFAST"
  local now
  now=$(tools)
  if [ ! -f "$OUT/tools.txt" ]; then printf '%s\n' "$now" >"$OUT/tools.txt"; fi
  [ "$now" = "$(cat "$OUT/tools.txt")" ] || die "the tool versions changed during the matrix"
  [ -z "${EXPECT_TOOLS:-}" ] || [ "$now" = "$(cat "$EXPECT_TOOLS")" ] || die "the tool versions are not those in $EXPECT_TOOLS"
}

quiet() { # waits for a quiet machine; 1 if it never is
  local waited=0
  until python3 -I -c 'import sys; sys.exit(0 if float(sys.argv[1]) < float(sys.argv[2]) else 1)' "$(load)" "$LOAD_MAX"; do
    [ "$waited" -lt "$LOAD_WAIT_S" ] || return 1
    sleep 10
    waited=$((waited + 10))
  done
}

[ "$(uname)" = Darwin ] && { caffeinate -i -w $$ & }
guards
make build
for seed in $(seq "$ROUNDS"); do
  [ -s "$OUT/schedules/seed-$seed.json" ] ||
    ./bin/bidstorm -rate "$RATE" -seed "$seed" -schedule-out "$OUT/schedules/seed-$seed.json" >/dev/null
done
echo "schedules (sha256):"
(cd "$OUT/schedules" && shasum -a 256 seed-*.json)

attempt_run() { # n round seed system condition attempt: the exit code of the storm
  local n=$1 round=$2 seed=$3 system=$4 condition=$5 attempt=$6
  local flags=(-target "$system" -fake-env "$FAKE_ENV" -poll-timeout 10m -drain-timeout 10m -check-wait 10m)
  [ "$system" != holdfast-ex ] || flags+=(-holdfast-ex "$EX_CLONE")
  echo "== run $n: round $round, seed $seed, $system, $condition (attempt $attempt)"
  guards
  prepare "$system"
  quiet || { echo "HARNESS FAILURE: the machine did not go quiet (load average $(load), limit $LOAD_MAX)"; return 4; }
  # A fresh server is slow at first: a short storm goes first and is thrown away.
  start_stack "$system" "$FAKE_ENV" true open
  ./bin/bidstorm "${flags[@]}" -duration 3s -auction 2s -drain-timeout 1s -check-wait 5s \
    -out "$OUT/warmup" >/dev/null 2>&1 </dev/null || true
  stop_stack
  start_stack "$system" "$FAKE_ENV" true "$condition"
  local extra=(-schedule "$OUT/schedules/seed-$seed.json")
  [ "$condition" != limited ] || extra+=(-provider-limit "$LIMIT")
  local before code=0 output run
  before=$(load)
  output=$(./bin/bidstorm "${flags[@]}" "${extra[@]}" -out "$OUT" </dev/null 2>&1) || code=$?
  echo "$output" | grep -E "HARNESS FAILURE|TARGET RESULT|INVALID|recording:" || true
  run=$(echo "$output" | sed -n 's/^recording: //p')
  if [ -n "$run" ]; then
    jq -n --arg system "$system" --arg condition "$condition" --argjson round "$round" \
      --argjson seed "$seed" --argjson order "$n" --argjson attempt "$attempt" --argjson exit "$code" \
      --argjson before "$before" --argjson after "$(load)" \
      --arg bidstorm "$PIN_BIDSTORM" --arg holdfast "$PIN_HOLDFAST" --arg holdfast_ex "${PIN_HOLDFAST_EX:-unknown}" \
      --arg tools "$(cat "$OUT/tools.txt")" --arg env "$(target_env "$system" "$condition")" \
      '{system: $system, condition: $condition, round: $round, seed: $seed, order: $order,
        attempt: $attempt, exit_code: $exit, load_before: $before, load_after: $after,
        commits: {bidstorm_commit: $bidstorm, holdfast_commit: $holdfast, holdfast_ex_commit: $holdfast_ex},
        tools: ($tools | split("\n")), environment: ($env | split("\n"))}' >"$run/comparison.json"
    echo "$n $system $condition seed $seed attempt $attempt exit $code $(basename "$run")" >>"$OUT/summary.txt"
  else
    echo "NO RECORDING: $(echo "$output" | tail -5)"
    echo "$n $system $condition seed $seed attempt $attempt exit $code NO RECORDING" >>"$OUT/summary.txt"
  fi
  stop_stack
  return "$code"
}

n=0
for round in $(seq "$ROUNDS"); do
  retries=()
  while read -r system condition; do
    n=$((n + 1))
    if [ "${DRY:-}" = 1 ]; then
      echo "dry: run $n: round $round, seed $round, $system, $condition"
      guards
      continue
    fi
    code=0
    # Nothing in a run may read the loop's input, or the loop ends early.
    attempt_run "$n" "$round" "$round" "$system" "$condition" 1 </dev/null || code=$?
    [ "$code" -ne 4 ] || retries+=("$system $condition")
  done < <(order_for "$round")
  for i in ${!retries[@]+"${!retries[@]}"}; do
    read -r system condition <<<"${retries[$i]}"
    n=$((n + 1))
    code=0
    attempt_run "$n" "$round" "$round" "$system" "$condition" 2 </dev/null || code=$?
    [ "$code" -ne 4 ] || echo "SLOT EMPTY: $system $condition seed $round failed twice (harness)" | tee -a "$OUT/summary.txt"
  done
done
rm -rf "$OUT/warmup"
echo "done: $OUT"
[ -f "$OUT/summary.txt" ] && cat "$OUT/summary.txt"
