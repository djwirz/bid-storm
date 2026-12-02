# Run sheet for the comparison (ADR 0014, slice 3d)

Everything the twelve runs of stage 3e depend on, named before the first of them. This sheet is merged before any run, and **once the first run starts nothing in it changes.** If bid-storm turns out to have a fault, the fix is made, every run so far is set aside, and a new sheet starts the matrix again, with the write-up saying so and why (ADR 0012). Neither system is tuned at any point (ADR 0012, ADR 0013). Nothing here was measured; the runs are made later.

## Commits

| What | Commit |
|---|---|
| bid-storm, where the runner and this method are | `4c7e62b4509f18b4d35f2f79faf710f4ee18fe51` (the merge of the runner, PR 18) |
| Holdfast | `427109f8813b6f72a7bb0b8bd42b6033bf250756` |
| holdfast-ex | `3d4ff5144bdca4a721b1074fb1088be5ab1674ab` |

The runs are made from a clean checkout of the bid-storm commit above (this sheet is added after it, and is not code that runs). The runner refuses to start unless bid-storm, Holdfast and holdfast-ex are each clean at the commits named in `PIN_BIDSTORM`, `PIN_HOLDFAST` and `PIN_HOLDFAST_EX`. holdfast-ex is built in a clone under `targets/compare/work/`, so its own checkout is never written to, and neither project is changed.

[The design page](design.md) read holdfast-ex at `86713a8`. Between that commit and the one above only `docs/decisions-log.md` (Q58, the budget alert) and `docs/runbook.md` (the same alert) changed, and the design page cites neither of those lines, so no claim on it changes.

## The machine and the versions

One MacBook Pro (MacBookPro15,4, 2019), Intel Core i5-8257U at 1.4 GHz with 4 cores and 8 threads, 16 GB of memory, macOS 15.7.9, on mains power. The generator, the recording proxy, the Stripe fake, the database and the system under test all share it. Docker is Docker Desktop's engine, version 27.3.1.

| Tool | Version |
|---|---|
| Node (Holdfast and the fake) | v26.13.1 |
| Go (the generator and proxy) | go1.27.4 |
| Elixir / OTP (holdfast-ex) | 1.20.5 / 29 (29.1.3) |
| Holdfast's Postgres | 17.12, image `postgres:17`, digest `sha256:97fb53376be3e4fb1a8a61421daa69dcc3bf2fa39bda3259f5245f9a455af1a9` |
| Holdfast's Redis | 8.12.0, image `redis:8`, digest `sha256:ca1cb6df9313d0186b68f19b60fc2802e0c76e8542b2c05650b560e7bbb3cc8f` |
| holdfast-ex's Postgres | 18.7, image `postgres:18.7`, digest `sha256:64c8b0d31e4ab6ea665e8426ea406a94bf52de3c05b3a4a8bf713704eefa9328` |

The runner records the machine, macOS, Node, Go, Docker, Elixir and OTP versions in `comparison.json` beside every recording and stops if they change between runs.

## The load

The same for both systems, ADR 0012's values. Both are sent the same schedule file for a seed, generated once by `bidstorm -schedule-out` before the first run.

| Setting | Value |
|---|---|
| Rate | 50 bids a second, open model (sends follow the schedule whether or not replies have come back) |
| Bidders | 30 |
| Sending | 10 s |
| Auction length | 8 s |
| Retry rate / conflict rate | 0.1 / 0.3 |
| Live-stream subscribers | 4 |
| Price read / pending poll | every 100 ms / every 500 ms |
| A send later than | 50 ms invalidates the run (a harness failure) |
| In-flight cap | 2000 bids awaiting a reply |
| Starting price and minimum step | 1000 and 100 |
| Waits (`-poll-timeout`, `-drain-timeout`, `-check-wait`) | ten minutes each, so "unsettled" means it did not settle in ten minutes |

SHA-256 of the schedule files, at 50 bids a second:

```
5f2fcdd46e46aab6af8dba1fe3563810fb6d154b77b189fa31a5c24ccbc86ee2  seed-1.json
7f35d1f13898e0b2e9e34cd02967fdeab6367aeb57374d299fa3d0e4f9643a56  seed-2.json
86c48fa000c14d287ca3086c5ff1712b976e474b2974abceaf2da627244de84c  seed-3.json
```

## The fake

One Stripe fake for both systems: Holdfast's `server/src/payments/fake-server.ts` at the Holdfast commit above, with these declared settings (`targets/holdfast/fake.env`):

```
FAKE_LATENCY_MS=150-500
FAKE_DECLINE_RATE=0.03
FAKE_LOST_RESPONSE_RATE=0.03
FAKE_SERVER_ERROR_EVERY=25
FAKE_CANCEL_FAULT_RATE=0.1
```

A recording proxy sits between each system and the fake. In the **limited** condition it also forwards at most 25 requests a second and answers the rest `503 {"error":"transient"}` (`-provider-limit 25`, ADR 0013). In the **open** condition it forwards everything.

## What each system is started with

One instance of each system (ADR 0014), on a freshly emptied database, after a thrown-away warm-up storm. Nothing the caller has set reaches either system, and no Stripe key is set. Holdfast also needs a session secret to start; a placeholder is set and is left out of the lists and of the recordings. These lists are what `targets/compare/stack-lib.sh` prints, and a test checks that this page carries every line.

Holdfast, open and limited (the same):

```
BID_RATE_LIMIT=100000
AUTH_RATE_LIMIT=100000
PORT=3000
OTEL_EXPORTER_OTLP_ENDPOINT=
FAKE_PAYMENTS_URL=http://127.0.0.1:4011
NODE_ENV=development
DEV_SIGN_IN=1
DATABASE_URL=postgres://holdfast:holdfast@localhost:5432/holdfast
REDIS_URL=redis://localhost:6379
APP_ORIGIN=http://localhost:3000
```

holdfast-ex, open (its gate opened wide, with the values its own `scripts/storm.sh` uses):

```
BID_RATE_LIMIT=100000
AUTH_RATE_LIMIT=100000
PORT=3000
OTEL_EXPORTER_OTLP_ENDPOINT=
FAKE_PAYMENTS_URL=http://127.0.0.1:4011
DATABASE_URL=ecto://postgres:postgres@localhost:5434/holdfast_ex_dev
APP_ORIGIN=http://localhost:3000
NODE_COUNT=1
STRIPE_ACCOUNT_RATE=500
STRIPE_BURST=100
STRIPE_MAX_IN_FLIGHT=100
STRIPE_RESERVE_TOKENS=20
STRIPE_RESERVE_IN_FLIGHT=20
```

holdfast-ex, limited (its committed gate defaults; none of the five `STRIPE_*` variables are set):

```
BID_RATE_LIMIT=100000
AUTH_RATE_LIMIT=100000
PORT=3000
OTEL_EXPORTER_OTLP_ENDPOINT=
FAKE_PAYMENTS_URL=http://127.0.0.1:4011
DATABASE_URL=ecto://postgres:postgres@localhost:5434/holdfast_ex_dev
APP_ORIGIN=http://localhost:3000
NODE_COUNT=1
```

## Committed defaults, as read at the commits above

Neither side's settings change. These are what the systems ship with.

| Setting | Holdfast | holdfast-ex |
|---|---|---|
| Database pool per instance | 20 | 10 |
| Bid answered `pending` after | 8 s | 2 s |
| Background loops | outbox 100 ms (batch 20), lifecycle 500 ms, reconciler 5 s (bids older than 30 s) | sweep 5 s, HoldKeeper 5 s and 500 ms after a change |
| Stream fallback read | 2 s | 10 s |
| Provider pacing | none | 20 a second, burst 5, 8 in flight, 2 of each reserved for cancels, captures and lists |
| Postgres | 17.12, with Redis 8.12 | 18.7 |

These match the table in ADR 0012.

## The matrix and its order

Two systems, two conditions (open and limited), one rate, three rounds with seeds 1 to 3: twelve runs. Each round holds the four combinations once in an order shuffled by the round number, printed by `bash targets/compare/run-matrix.sh --print-order`. A test checks that this table is that output.

| Run | Round | Seed | System | Condition |
|---|---|---|---|---|
| 1 | 1 | 1 | holdfast-ex | limited |
| 2 | 1 | 1 | holdfast | open |
| 3 | 1 | 1 | holdfast-ex | open |
| 4 | 1 | 1 | holdfast | limited |
| 5 | 2 | 2 | holdfast | limited |
| 6 | 2 | 2 | holdfast-ex | open |
| 7 | 2 | 2 | holdfast-ex | limited |
| 8 | 2 | 2 | holdfast | open |
| 9 | 3 | 3 | holdfast-ex | limited |
| 10 | 3 | 3 | holdfast | open |
| 11 | 3 | 3 | holdfast-ex | open |
| 12 | 3 | 3 | holdfast | limited |

## Rules the runner enforces

- **Before every run** it checks that the laptop is on mains power, that bid-storm and both targets are clean at the named commits, and that the tool versions are unchanged. A failure stops the matrix before a storm. The machine is kept awake for the length of the matrix.
- **A quiet machine.** The one-minute load average must be below 1.0 before a run. If it is not, the runner waits up to ten minutes; if it never is, that run is a harness failure.
- **Repeats.** Only a harness failure (exit code 4: the generator fell behind, a recording could not be made, the machine never went quiet) is repeated, once, with the same seed, at the end of its round. A second failure leaves the slot empty, and the write-up says so. A target's own failure, such as holds left unsettled, is a result and is never repeated. Repeats are counted per system.
- **No tuning.** The runner has no setting that changes either system.

## What this cannot show

The design page's limits stand: no real Stripe, no process or instance failure, no real network, one instance of each, and a fake that cannot cause the faults a real provider does. In addition:

- **The machine.** A 2019 laptop runs everything on four cores, and it may slow itself when hot. The load-average rule and the repeats show part of that and not all of it, so a difference of the size of a repeat's own spread is not a difference.
- **Three repeats** per combination are few. Spread is given in words, from those three, and no winner is claimed that they cannot support.
- **Defaults are not each system's best.** The results are about these two builds as shipped, not about their languages or designs.
- **The order is shuffled, not randomised away**: drift in the machine is spread across the combinations but not removed.
