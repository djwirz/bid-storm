# 14. A lighter comparison: a design page first, then twelve runs

Date: 2026-12-01
Status: Accepted

Supersedes the matrix, the instance count, the front proxy and the build list of [ADR 0012](0012-comparison-method.md). Everything else in ADR 0012 and all of [ADR 0013](0013-rate-limit-in-the-proxy.md) still stands.

## Context
ADR 0012 fixed a heavy method: forty runs, two instances of each system behind a front proxy, and a long list of harness work before the first number. The aim of the last stage is to show how Holdfast and holdfast-ex differ by design and what a fair test of those differences needs. It is a how-and-what experiment, and it does not need exact figures where they can't be had. Measuring everything ADR 0012 asks for would cost more than the question is worth, and a page that waits for forty runs shows nothing until the end.

holdfast-ex (read 2026-12-01, `origin/main` at `09ef189`) already has slices 1 to 6 merged: two clustered nodes, a rate gate, HoldKeeper, observability and a deployable image. Its own storm passes its own checker against Holdfast's shared fake. Nothing in the live deploy, the README polish (slice 7) or the stretch items is needed to compare the two locally, so none of it blocks this.

## Options considered
1. Keep ADR 0012 as merged: forty runs, two instances each.
2. Measure less, and say so: one rate, both conditions, one instance each, with the weight on a page about design.
3. Publish a design page and no runs.

## Decision
Option 2, in this order: the page first, the measured runs after, and the page is a complete stopping point if the runs never happen.

### What stays from ADR 0012
Targets are black boxes. Both commits are pinned and named in a run sheet that is merged before the first measured run. Each project's committed defaults, with no tuning, and nothing in either system changes once a run has started. One machine running one system at a time, fresh state before every run, a warm-up that is thrown away, the shared fake (`fake.env`), the same seeded schedules for both, judging by bid-storm's own outside checks plus each system's own checker, the waits of ten minutes, what counts as a harness failure and its one repeat, the provider-rate settings table, a fault in bid-storm resetting the matrix, and every recording published. No overall winner, no significance claims, no runs left out. The proxy's `503` limit of ADR 0013 stays as it is.

### What is relaxed
- **Matrix:** one rate, **50 bids a second**, and the two conditions (open, limited), for two systems and **three** repeats, seeds 1 to 3: **twelve runs**. The 10 a second rate is dropped: one or two provider requests per accepted bid is under the 25 a second limit, so it would show two systems that both cope.
- **Instances:** **one of each system**, so `NODE_COUNT=1` for holdfast-ex. No front proxy and no cluster launch scripts. The recording proxy is the only proxy, as in every earlier storm.
- **Order:** a round holds the four combinations once with the same seed, in an order shuffled by the round number. Three rounds one after another.

### What the page is
A page on the existing site, with its source as a document, and the measured runs as one section of it. It sets out how the two systems differ by design: ordering of bids, when a hold is placed and released, how each limits calls to the provider, and what each does when a call fails or is lost. Each claim cites a file or decision at a named commit of that project, read-only. It then says what a fair test of each difference needs, and which of those the twelve runs cover. The runs are published packed, as in [ADR 0011](0011-publish-sweep-recordings.md), under the same page.

### What can't be tested here, and the page says so
- Stripe's real `429` and holdfast-ex's slowing down on it. The `503` limit does not exercise it (ADR 0013).
- Two instances of either system: clustering, ordering across nodes, and a node dying. holdfast-ex's own slice 5 evidence is cited as its own, not as a comparison; Holdfast has none to match it.
- Another host, a real network or a clock that differs between machines.
- Stripe itself: the fake waits only on authorize.
- Long auctions, replay cost, the deployed services, memory and CPU limits (nothing is pinned or capped).
- Anything that depends on a sample larger than three runs of one auction shape.

### Slices
Each ends before the next starts, one pull request each.

| Slice | What | Finish line |
|---|---|---|
| 3a | The design page | Dan can read how the two differ by design: every claim cites a file or ADR at a named commit of each project, a list of what a fair test needs, a list of what can't be tested. It builds with the site. A fair stopping point. |
| 3b | A holdfast-ex target | One command starts a single instance of either system with fresh state and the shared fake, and storms it. holdfast-ex's adapter creates an auction, refuses Stripe, and maps its checker to `check.json`. One rehearsal of each settles through bid-storm; its numbers are thrown away. |
| 3c | The limit, and a harness that can tell | The limit flag of ADR 0013 works and is tested, requests the proxy passes without recording are counted, the checker wait is settable, and a report separates a harness failure from what a target did. `recording-format.md` gains `rate_limited`. A rehearsal under the limit shows refusals recorded. |
| 3d | The run sheet | `docs/comparison/run-sheet.md` names both systems' commits, bid-storm's commit, the machine and versions, every environment variable, and the order of runs. Merged before any run. |
| 3e | The runs | Twelve recordings, each judged and published packed, and the page's measured section: every run, the middle value and range in words, and what the runs can't show. The case study gains the comparison. |

If the holdfast-ex commit named in 3d differs from the one 3a read, the page is re-read for that diff first and any change to a claim is made in the 3d PR.

## Why
- Most of what separates the two is design, and a document built from their own specs and ADRs shows it without a single run.
- Fewer runs and one instance remove the front proxy and cluster scripts, the heaviest harness work, and keep the one contrast known beforehand: pacing against none, under a limit.
- The rule that makes it honest, choices fixed before a run and neither side tuned, costs nothing and stays.

## Consequences
- Twelve runs is too few to say how close two results are. The page reports each run and the range, and nothing is called a difference unless every run in one system's group falls on one side of the other's.
- One instance each means holdfast-ex's gate holds the whole account rate (about 20 a second, under the 25 limit), so in the limited condition it will rarely be refused and Holdfast will be. That is a difference the method knows in advance, and the page says so.
- Rehearsals are for the harness only, as in ADR 0012, and neither system is changed to improve them.
- holdfast-ex is pinned only when its owner is done changing it for its own reasons. A change after the run sheet is not made, and a later one is a new comparison.
- ADR 0012's wording on forty runs, two instances and the front proxy no longer applies. Spec §7 to §9 are updated in the same pull request.
