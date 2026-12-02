#!/usr/bin/env bash
# One rehearsal of the comparison harness (ADR 0014, slice 3b): a warm-up storm that is thrown
# away, then one storm of the named system on a fresh stack. It shows that the harness works.
# Its numbers are not kept or used, and nothing in either system is changed to improve them.
#
#   PIN_HOLDFAST=$(git -C ~/projects/holdfast rev-parse HEAD) \
#   PIN_HOLDFAST_EX=<a full commit of holdfast-ex> \
#   fnm exec --using=26 -- bash targets/compare/rehearse.sh holdfast|holdfast-ex
#
# CONDITION=limited uses holdfast-ex's committed gate defaults and the proxy's limit of 25 a second.
# LIMIT=n sets the proxy's provider limit (ADR 0013); the default is none.
#
# Needs Docker, Node 26 and, for holdfast-ex, Elixir and OTP on PATH. Stop your own stack first.
set -euo pipefail
cd "$(dirname "$0")/../.."
TARGET="${1:?usage: rehearse.sh holdfast|holdfast-ex}"
case "$TARGET" in holdfast | holdfast-ex) ;; *) echo "target is holdfast or holdfast-ex" >&2; exit 1 ;; esac
OUT="${OUT:-runs/rehearsal-$TARGET-$(date -u +%Y%m%dT%H%M%SZ)}"
FAKE_ENV=targets/holdfast/fake.env
mkdir -p "$OUT/warmup"
. targets/compare/stack-lib.sh

prepare "$TARGET"
make build
flags=(-target "$TARGET" -fake-env "$FAKE_ENV")
CONDITION="${CONDITION:-open}"
# The limited condition is ADR 0013's 25 a second; LIMIT overrides it.
[ "$CONDITION" != limited ] || LIMIT="${LIMIT:-25}"
[ -z "${LIMIT:-}" ] || flags+=(-provider-limit "$LIMIT")
EX_CLONE_FLAG=()
[ "$TARGET" != holdfast-ex ] || { flags+=(-holdfast-ex "$EX_CLONE"); EX_CLONE_FLAG=(-holdfast-ex "$EX_CLONE"); }

start_stack "$TARGET" "$FAKE_ENV" true open
./bin/bidstorm -target "$TARGET" -fake-env "$FAKE_ENV" ${EX_CLONE_FLAG[@]+"${EX_CLONE_FLAG[@]}"} -duration 3s -auction 2s -out "$OUT/warmup" >/dev/null 2>&1 || true
stop_stack

start_stack "$TARGET" "$FAKE_ENV" true "$CONDITION"
./bin/bidstorm "${flags[@]}" -out "$OUT" | grep -E "HARNESS FAILURE|TARGET RESULT|provider limit|recording:" || true
stop_stack
rm -rf "$OUT/warmup"
echo "rehearsal kept in $OUT; judge it with: make check RUN=<the folder under it>"
