# bid-storm: spec

## 1. Goal
Record a bid storm in enough detail to show that many bids land at once, they get one agreed order, and none counts without a hold. Publish the recordings as a data-deep static site.

## 2. Pieces
```
generator (Go) ──HTTP──▶ target (Holdfast) ──▶ recording proxy (Go) ──▶ target's Stripe fake
     ▲  └─ stream subscribers ◀──SSE──┘                 │
     └────────────── events (JSON lines) ◀──────────────┘
                          │
                 analysis (Python, DuckDB) ──▶ Parquet, and prepared JSON ──▶ site (TypeScript, D3)
```
A small per-target adapter covers what the contract lacks: creating an auction, and running the target's own checker. Holdfast has no endpoint for creating auctions, so its adapter runs Holdfast's own `seed-e2e.ts` from a local checkout, as `load/run.sh` does. That fixes the starting price and increment.

## 3. Recorded data
- **Generator:** intended send, actual send, reply, status, bid id, outcome and reason, polls after `202`, retried keys, and the price each bid was based on. One background reader refreshes that price, so no read delays a send. Format: `recording-format.md`.
- **Proxy:** each authorize, cancel and capture: bid id, start, end, result.
- **Subscribers (several):** accepted bids and the close, with `version` and arrival time. A stream event names no bid; the accepted amount identifies it, since amounts strictly increase within an auction.

The proxy and subscribers run inside the generator's process, so one clock times every stage. The target is started with its fake's address pointing at the proxy. Before exiting, a run waits for the close to reach every subscriber and for every hold to be released or captured.
- **End of run:** the fake's `/audit` and the target checker's verdict (ADR 0008).
- **Manifest:** seed, rate, whether the proxy ran, subscriber count, fake settings, target commit, instances, machine, generator version. The fake doesn't report its settings, so they are what the operator declares. The commit is the checkout's, assumed to be what is running. Instances are those seen answering.

## 4. What the data can claim
- **Many at once:** measured arrival times.
- **One order:** accepted bids by `version`, identical across subscribers. Rejected bids have no version; no order is implied for them. Don't assume versions are contiguous.
- **Hold first:** every accepted bid has a successful hold that finished before the stream announced it. Evidence from outside; the target's checker is the verdict.
- **Latency:** before, during and after the hold. Lock wait alone isn't visible from outside.
- **Replay:** the site replays a recording exactly. Re-sending a schedule repeats inputs, not outcomes (timing differs and the fake's faults aren't seeded).

## 5. Honest measurement
Sends follow the schedule whether or not replies have returned, and latency counts from the intended send. A run where the generator fell behind is invalid: by default, any send more than 50 ms late, or any send skipped because too many were still waiting for a reply. A recording is also invalid if an accepted bid is missing its hold or an announcement. Valid is about the recording; whether it supports §4 is for the checks, which fail what they can't check (ADR 0008). Repeat and show spread. One machine runs everything, and the site says so. The proxy's cost is measured by running with and without it (done in 2b: `proxy-cost.md`).

## 6. Views
Price staircase with rejected bids beneath; race lanes; latency heatmap and per-bid waterfall; rule-check strip; stream agreement; hold ledger; sweep surfaces; fault view.

## 7. Slices
Each ends before the next starts.

| Slice | What | Finish line |
|---|---|---|
| 1a | Generator: schedule, sign-in, auction adapter, events | One command storms a local Holdfast and leaves a recording |
| 1b | Proxy and subscribers | Every accepted bid has its whole timeline |
| 1c | Conversion and checks, CI | A broken recording fails loudly, a clean one passes, CI runs a small storm |
| 2a | Site: anatomy of one storm | Live public page from a real recording, and a README image |
| 2b | Latency forensics | Click a slow bid and see where its time went |
| 2c | Failures and recovery | Each injected fault type has a visible story |
| 2d | Sweeps over rate, hold delay, decline rate | A sweep page with spread and a short finding, including what it doesn't show |
| 3a | Comparison: the design page | How Holdfast and holdfast-ex differ by design, each claim cited at a named commit, with what a fair test needs and what can't be tested (ADR 0014). Built: `docs/comparison/design.md`, shown at `comparison.html` |
| 3b | Comparison: a holdfast-ex target | One command storms one instance of either system with fresh state; a rehearsal of each settles. Built: `-target holdfast-ex`, `internal/target/holdfastex`, `targets/compare/` |
| 3c | Comparison: the limit and a harness that can tell | ADR 0013's limit works and is tested; harness failures are told apart from target results. Built: `-provider-limit`, `-check-wait`, `harness_failures` and exit code 4 |
| 3d | Comparison: the run sheet | Commits, machine, versions and order named and merged before any run. Built in two PRs: the runner (`targets/compare/run-matrix.sh`, `-schedule-out`, `comparison.json` per run), then the sheet, `docs/comparison/run-sheet.md`, which names the runner's merge commit |
| 3e | Comparison: the runs | Twelve published recordings and a measured section with spread in words. Built, as run ([ADR 0015](adr/0015-report-the-comparison-as-run.md)): seven recordings (six usable), five empty slots, reported on `comparison.html` with `runs/curated/comparison/` |

Version one ends at 2d. 2a is a fair stopping point. 2d is built: sixty storms, a page at `sweeps.html`, and per-run summaries as its data and the runs themselves published packed (ADR 0011). The comparison, 3a to 3e, is the last stage, as lightened by [ADR 0014](adr/0014-lighter-comparison.md); 3a is its fair stopping point.

Checked in 2a: Cloudflare's free limit is 25 MiB per file and the DuckDB-WASM binary was over 30 MiB, so the first views read prepared JSON and in-browser queries wait until a view needs them (ADR 0009).

2a's page shows the rule checks, price staircase, race lanes and stream agreement. The hold ledger goes with the fault view in 2c. 2b adds the latency heatmap and per-bid waterfall to the same page. 2c adds a story for each injected fault and the hold ledger. A provider error injected after a hold has no story: the fake recovers by itself, so from outside it looks like success. Instance failures, stream drops and permanent release or capture failures are not injected.

## 8. Later, not designed here
- **A Stripe fake and a deployed target.** First measure whether the current fake limits throughput. The better case for a new one is fidelity: speaking Stripe's API would load the target's real adapter. Keep it private, set a budget alarm, check host terms.
- **Holdfast against holdfast-ex,** the last stage. Built, and reported as run ([ADR 0015](adr/0015-report-the-comparison-as-run.md), [results](comparison/results.md)). Its method was fixed ahead of any run: black boxes only, no tuning once runs begin ([ADR 0012](adr/0012-comparison-method.md), lightened by [ADR 0014](adr/0014-lighter-comparison.md) to one rate, one instance each and twelve runs), with and without a limit of about 25 provider requests a second, imposed by the proxy as a `503` ([ADR 0013](adr/0013-rate-limit-in-the-proxy.md)). What must exist first is listed under ADR 0012's consequences.

## 9. Open questions
1. Settled before slice 1b: the proxy is in Go (ADR 0003), confirmed by Dan.
2. Settled in slice 1a: the adapter runs the target's own seed script (§2).
3. Settled in slice 2a: raw files of chosen runs in `runs/curated/<name>/`; the first is one default storm (ADR 0009).
4. Settled in ADR 0014: a page on the site with its source as a document, and the twelve recordings published packed as in ADR 0011.
