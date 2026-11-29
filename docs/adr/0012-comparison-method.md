# 12. How Holdfast and holdfast-ex are compared

Date: 2026-11-29
Status: Accepted

## Context
The last stage of bid-storm compares [Holdfast](https://github.com/djwirz/holdfast) with holdfast-ex, two services built to the same HTTP and SSE contract (spec §8). A method chosen after seeing results can be bent toward them, so it is fixed here, before any measured run.

It is not written blind. Holdfast has been stormed with this tool and its sweeps are published. holdfast-ex's own single-node storms printed latency figures locally, and one of its pull requests gave a rough share of bids answered `pending`. Neither was a comparison, and neither system was tuned for one. The method is also written knowing both systems' code, including that holdfast-ex paces its payment calls and Holdfast does not.

## Options considered
**Settings:** each project's committed defaults; or each system tuned to its best.

**Front proxy:** one proxy of bid-storm's in front of both; or each project's own.

**Verdict:** one set of outside checks for both; or each system's own checker.

## Decision

### What is fixed before the first measured run
A **run sheet**, `docs/comparison/run-sheet.md`, is merged before the first measured run. It names bid-storm's commit, both systems' commits, the machine (model, CPUs, memory, OS), the versions of Node, Elixir, Erlang, Postgres and Redis, every environment variable each system is started with, and the order of runs. Nothing in it or in this ADR changes once that run has started.

- **Holdfast:** commit `427109f8813b6f72a7bb0b8bd42b6033bf250756`, the one holdfast-ex pins for the contract. The shared Stripe fake for **both** systems runs from this commit.
- **holdfast-ex:** a commit on its default branch with its two-node slice merged. It doesn't exist yet, so the run sheet names it.

### The same for both
- **Machine:** one, running one system at a time, with only that system's containers up. No sleep, on mains power, nothing else started by hand. The one-minute load average is recorded before and after each run.
- **Instances:** two of each, behind one round-robin proxy that is part of bid-storm. It passes event streams through unbuffered and names the instance that answered in a reply header. Neither project's own local proxy is used. holdfast-ex's two nodes are clustered, with `NODE_COUNT=2`.
- **Mode:** each project's local development mode, dev sign-in on, `BID_RATE_LIMIT` and `AUTH_RATE_LIMIT` at 100000, no trace export, server output to a file. No Stripe key is set and no env file with one is read.
- **Fresh state:** before every run the system's database (and Holdfast's Redis) is emptied and migrated, and the fake and both instances are restarted. Old auctions would otherwise keep making payment calls.
- **Warm-up:** a short storm at a low rate with no payment limit, waited for until it settles, then thrown away.
- **Payment fake:** `targets/holdfast/fake.env` (a 150 to 500 ms wait on authorize, about 3% declines, about 3% lost answers, a server error every 25th authorization, about 10% of cancels failing).
- **Load:** schedules from seeds 1 to 5, generated once per rate and sent to both with `-schedule`. 30 bidders, 10 seconds of sends, an 8 second auction, retry rate 0.1, conflict rate 0.3, 4 subscribers, price read every 100 ms, polls every 500 ms, send-lag limit 50 ms, in-flight cap 2000.
- **Auction:** starting price 1000 cents, minimum increment 100, which is what each project's seed command already uses.
- **Waits:** poll timeout, drain timeout and the wait given to each system's checker are all ten minutes, so a slow recovery is seen rather than cut off.

### Matrix and order
Two rates, 10 and 50 bids a second, one below and one above what a limit of about 25 provider requests a second can carry (an accepted bid usually costs at least two). Two conditions, **open** (no limit) and **limited** ([ADR 0013](0013-rate-limit-in-the-proxy.md)). Two systems. Five repeats, seeds 1 to 5: forty runs.

A round holds each of the eight combinations once with the same seed, in an order shuffled by the round number. Rounds run one after another, so the two systems interleave and drift in the machine falls on both.

### Provider-rate settings
| Condition | holdfast-ex | Holdfast |
|---|---|---|
| Open | Its gate opened wide, with the values its `scripts/storm.sh` uses: `STRIPE_ACCOUNT_RATE=500`, `STRIPE_BURST=100`, `STRIPE_MAX_IN_FLIGHT=100`, `STRIPE_RESERVE_TOKENS=20`, `STRIPE_RESERVE_IN_FLIGHT=20` | None to set |
| Limited | Committed defaults, with none of those variables set | None to set |

The open condition has no provider limit, so a gate left at its default would only measure the gate. The limited condition uses the defaults the project would ship with.

### Pool sizes and loop intervals
Each project's committed defaults at its pinned commit; the run sheet lists them. As read when this was written (holdfast-ex before its two-node slice):

| Setting | Holdfast | holdfast-ex |
|---|---|---|
| Database pool per instance | 20 | 10 |
| Bid answered `pending` after | 8 s | 2 s |
| Background loops | outbox 100 ms (batch 20), lifecycle 500 ms, reconciler 5 s (bids older than 30 s), health sample 30 s | sweep 5 s, HoldKeeper 5 s and 500 ms after a change |
| Stream fallback read | 2 s | 10 s |
| Postgres image | 17, with Redis 8 | 18.7 |
| Provider pacing | none | 20 a second shared by the nodes, burst 5 and 8 in flight on each |

### No tuning
After the first measured run, neither system's code or settings change, and nor does this method. A system that fails, stalls or leaves holds behind has produced a result. A fault in bid-storm is the one exception: it is fixed, every run so far is set aside, the whole matrix starts again, and the write-up says so and why.

Rehearsals while building the adapter may only show that the harness works. Their numbers are not kept or used, and nothing is changed in either system to improve them.

### Which runs count
A run is repeated, with the same seed, at the end of its round only if the harness failed: the generator fell behind or skipped a send, bid-storm or its proxy crashed, the stack did not start, or the machine slept. One repeat; a second failure leaves that slot empty. Repeats are counted per system and reported. Everything the target did stays in, including a run that never settled.

### What counts as correct
Both systems are judged by bid-storm's own checks over what is seen from outside: the contract, the fake's record and the proxy's record. They are `nothing_lost`, `timelines`, `keys`, `hold_first`, `amounts`, `streams` and `audit` ([format](../recording-format.md#conversion-and-checks)), plus whether the run settled within the waits. Each is reported per run, pass or fail. A run with no accepted bid fails.

Each system's own checker must also run. Its pass or fail, and whether its count of accepted bids matches the recording, are reported beside the outside checks. The two checkers look at different things, so their details are not compared. Turning a checker's output into bid-storm's `check.json` is the adapter's job, and neither system is changed to print anything for it.

### What is measured and how it is reported
From the intended send: to the first reply, to the bid's resolution as seen by reply or poll (to within the poll interval), and to each accepted bid's announcement at the subscribers. Also the share of bids answered `pending`, the number accepted, rejected and lost, provider requests by kind, requests refused by the limit, and the wait after the last reply until every hold was released or captured.

The two services give up waiting for a hold at different times (8 s and 2 s), so first-reply time and the `pending` share are not like for like. Resolution and announcement times are the ones read across systems.

For each combination: every run, the middle value and the range, in honest estimates in words. No overall winner, no significance claims, no runs left out. Every recording is published.

## Why
- Committed defaults are what each project chose without a comparison in mind, and leave no room to tune one side harder.
- One proxy and one fake remove two differences that aren't the systems.
- Two instances is the shape both are built to show: Holdfast's local stack runs two, and holdfast-ex's next slice does.
- Outside checks hold both to the same standard with no change to either.

## Consequences
- Defaults are not each system's best. The results are about these two builds as shipped, not about their languages or designs in general.
- Two instances each is not equal compute: one BEAM node uses every core, one Node process mostly one. Nothing is pinned or capped.
- Generator, proxies, fake, database and both instances share one machine, and five repeats is a small sample.
- The fake is not Stripe, and only authorize waits.
- Building it needs work in bid-storm only, before the run sheet:
  - target selection, a holdfast-ex adapter (create an auction, preflight that refuses Stripe, revision, checker mapped to `check.json`) and launch scripts for both stacks with fresh state;
  - the front proxy;
  - the payment limit of ADR 0013, and counting the requests the proxy passes without recording today;
  - a checker wait that can be set (it is fixed at a minute now);
  - a report that separates harness failures from what a target did (today an unsettled run is only "invalid").
- It also needs, before the run sheet is merged: holdfast-ex's two-node slice merged; each system passing its own checker on a two-instance storm with this fake, at its pinned commit; and one rehearsal of each through bid-storm that settles. A failure there is that project's ordinary bug to fix before its commit is named, without looking at speed.
