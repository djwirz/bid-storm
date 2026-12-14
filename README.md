# bid-storm

A load generator that records every stage of a bid storm against a real-time auction, and a data-deep static site built from those recordings. It has two targets: [Holdfast](https://github.com/djwirz/holdfast), where a bid counts only once a card hold covers it, and [holdfast-ex](https://github.com/djwirz/holdfast-ex), the same contract built again in Elixir/OTP. [The comparison](https://bid-storm.pages.dev/comparison) reports the two as run on one laptop, with no winner claimed.

The question the data should answer on sight: many bids land at once, they get one agreed order, and none counts without a hold.

![Price staircase of one recorded storm: accepted bids climb in steps, with the bids that did not count marked around them.](docs/img/staircase.png)

One recorded storm on one laptop, against a local Holdfast and its payment fake. Dig into it at [bid-storm.pages.dev](https://bid-storm.pages.dev), or read the [case study](docs/case-study.md).

**Status:** version one (slices 1a to 2d). A storm against a local Holdfast is recorded end to end, converted, checked, and shown on a static page built from one published recording. CI tests it all and deploys the page from `main`. The page includes where each bid's time went, and the recording proxy's cost has been [measured](docs/proxy-cost.md). Each injected fault has a story there, with a ledger of the holds. A second page shows [sweeps](https://bid-storm.pages.dev/sweeps.html) over request rate, hold delay and decline rate. A third page, [Holdfast and holdfast-ex](https://bid-storm.pages.dev/comparison.html), sets out how the two differ by design and reports a comparison run on one laptop as it ran: seven recordings, six usable, five of the twelve planned slots empty, and no winner claimed ([results](docs/comparison/results.md), [ADR 0015](docs/adr/0015-report-the-comparison-as-run.md)). It is a resting place: version one and the comparison are done, and the results page lists what a follow-up would need. Design: [docs/spec.md](docs/spec.md) and [docs/adr/](docs/adr/). Synthetic users and auctions only, against local deployments.

## The Holdfast family
One problem, that a bid counts only once a card hold covers it, solved twice behind one HTTP and SSE contract and one page, and recorded from outside. No real money and only synthetic data throughout.

| Repo | What it is | See it |
|---|---|---|
| [holdfast](https://github.com/djwirz/holdfast) | The problem solved in TypeScript, Postgres and Redis: a row lock orders the bids, an outbox and a reconciler settle the holds | [live demo](https://holdfast-web-production-9f4b6a45.up.railway.app) |
| [holdfast-ex](https://github.com/djwirz/holdfast-ex) | The same contract built again in Elixir/OTP: a process per auction, an append-only event log, holds derived from state | [live demo](https://holdfast-web-production-aa99a8ad.up.railway.app) |
| [holdfast-web](https://github.com/djwirz/holdfast-web) | The one page, deployed as its own service in front of either | both demos |
| [bid-storm](https://github.com/djwirz/bid-storm) (this repo) | Records a storm of bids from outside and shows it in data; compares the two as run on one laptop, with no winner claimed | [a recorded storm](https://bid-storm.pages.dev), [the comparison](https://bid-storm.pages.dev/comparison) |

## Run a storm

Needs Go 1.27, plus a [Holdfast](https://github.com/djwirz/holdfast) checkout already set up to run (Node 26, Docker, `.env.local`, dependencies installed, database migrated). By default it is looked for at `~/projects/holdfast`.

Start the stack, from this repo. The exported addresses keep the stack on this machine even if Holdfast's `.env.local` says otherwise. `FAKE_PAYMENTS_URL` sends the app's card calls through the recording proxy, which runs only while a storm does: between runs, the app logs that it can't reach the fake.

```bash
(cd ~/projects/holdfast && docker compose up -d --wait)
set -a; source targets/holdfast/fake.env; set +a
DATABASE_URL=postgres://holdfast:holdfast@localhost:5432/holdfast REDIS_URL=redis://localhost:6379 OTEL_EXPORTER_OTLP_ENDPOINT= FAKE_PAYMENTS_URL=http://127.0.0.1:4011 fnm exec --using=26 -- bash ~/projects/holdfast/load/stack.sh
```

Then, in another terminal:

```bash
fnm exec --using=26 -- make storm
```

The recording lands in `runs/<time>-s<seed>/`: `manifest.json`, `schedule.json` and `events.jsonl` ([format](docs/recording-format.md)). Flags go in `ARGS`, for example `make storm ARGS="-rate 100 -seed 2"`; `./bin/bidstorm -h` lists them. `-schedule runs/<run>/schedule.json` sends the same inputs again.

After the last bid it waits for the target to announce the close and to release or capture every hold. The command exits non-zero, keeping the recording, if the generator fell behind its schedule, the run stopped early, no bid was accepted or an accepted bid is missing a stage: 4 when the harness failed and 3 otherwise, and the summary says which each reason is. `-provider-limit 25` makes the proxy forward at most that many requests a second and answer the rest `503` ([ADR 0013](docs/adr/0013-rate-limit-in-the-proxy.md)); `-check-wait` sets how long the target's own checker may wait. To run without the proxy (to measure its cost), start the stack without `FAKE_PAYMENTS_URL` and pass `-proxy=false`. It refuses a target or database that isn't on this machine, and a Holdfast that is wired to Stripe.

## Rehearse the comparison
The last stage compares Holdfast with holdfast-ex ([ADR 0014](docs/adr/0014-lighter-comparison.md)). `targets/compare/rehearse.sh` starts one instance of either system on a fresh database with the shared Stripe fake, throws away a warm-up storm, and records one storm. A rehearsal only shows that the harness works: its numbers are not kept. Each system must be at a full commit you name, and holdfast-ex is built in a clone under `targets/compare/work/`, so its checkout is never written to. Needs Docker, Node 26 and, for holdfast-ex, Elixir and OTP at the versions in its `.tool-versions`:

```bash
PIN_HOLDFAST=$(git -C ~/projects/holdfast rev-parse HEAD) PIN_HOLDFAST_EX=<a full commit> fnm exec --using=26 -- bash targets/compare/rehearse.sh holdfast-ex
```

`targets/compare/run-matrix.sh` is the comparison itself (slice 3d): twelve runs, three rounds of the four combinations of system and condition, each round in an order shuffled by its number (`--print-order` prints it). It refuses to start unless the laptop is on mains power and bid-storm and both targets are clean at the commits you name, waits for a quiet machine, and repeats only a harness failure, once. `DRY=1` runs the guards without a storm. Its commits, versions, variables and order are fixed in [the run sheet](docs/comparison/run-sheet.md) before any run.

## Check a recording

Needs [uv](https://docs.astral.sh/uv/), which fetches Python and DuckDB.

```bash
make check
```

This takes the newest run (or `RUN=runs/<run>`), writes it to Parquet under `parquet/` in the run folder and checks it: nothing lost, every timeline whole, every accepted bid held before any subscriber heard of it, subscribers told the same things, the fake's record in agreement and the target's own checker passing ([the checks](docs/recording-format.md#conversion-and-checks)). Any failure is listed and exits non-zero. These are evidence from outside the target; the target's checker is the verdict on it, and one run says nothing about how often it would pass.

## The site

Needs Node 26, pnpm and uv.

```bash
make site
```

This checks the published recording (`runs/curated/first-storm`), prepares its data and builds the page into `site/dist`. `cd site && pnpm preview` serves it; `pnpm test:e2e` runs the browser tests and `pnpm readme-image` redraws the picture above and the case study's.

CI deploys `site/dist` to Cloudflare Pages ([bid-storm.pages.dev](https://bid-storm.pages.dev)) on pushes to `main`. In a fork it stays off until the repository has the variable `CLOUDFLARE_PROJECT` and the secrets `CLOUDFLARE_API_TOKEN` (permission: Account, Cloudflare Pages, Edit) and `CLOUDFLARE_ACCOUNT_ID`. The project is a direct-upload one, made once with `wrangler pages project create <name> --production-branch main`.

## Measure the proxy's cost

Stop your own stack first; Postgres and Redis stay up. It restarts the stack before each of twenty short storms and takes about ten minutes ([method and result](docs/proxy-cost.md)).

```bash
fnm exec --using=26 -- bash targets/holdfast/proxy-cost.sh
```

## Sweep

Stop your own stack first; Postgres and Redis stay up. Sixty storms, about an hour and a half on an otherwise idle machine. Needs `jq` as well as the above.

```bash
fnm exec --using=26 -- bash targets/holdfast/sweep.sh
```

The published runs are in `runs/curated/sweep/runs.tar.xz` (the proxy measurement's in `runs/curated/proxy-cost/`, and the comparison's seven recordings in `runs/curated/comparison/`, summarized by `bidcompare`); `make verify-recordings` checks the published numbers against them. To publish a new sweep, pack and summarize the folder it names (this replaces both):

```bash
uv run --project analysis bidarchive pack runs/sweep-<time> runs/curated/sweep/runs.tar.xz
uv run --project analysis bidsweep runs/sweep-<time> runs/curated/sweep/summary.json
```

The page's written finding (`site/sweeps.html`) is held to the summary by tests, so new numbers may need new words.

## Tests

`make test` and `make lint` cover the Go, the Python and the TypeScript. CI also scans for secrets and runs a small storm against a pinned Holdfast, checks it, then breaks a copy and requires the check to fail.

## Licence

[MIT](LICENSE).
