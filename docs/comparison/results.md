# What the runs showed

Twelve runs were planned ([the run sheet](run-sheet.md)): Holdfast and holdfast-ex, each with the provider open and limited, three seeds. **Seven made a recording, six are usable, and no system has all three of its runs in both conditions.** This is what happened, as it happened ([ADR 0015](https://github.com/djwirz/bid-storm/blob/main/docs/adr/0015-report-the-comparison-as-run.md)). It is one record of two builds on one laptop, not a benchmark, and it claims no winner.

| Combination | Usable runs | Planned |
|---|---|---|
| holdfast-ex, limited | 3 (seeds 1, 2, 3) | 3 |
| holdfast-ex, open | 2 (seeds 2, 3) | 3 |
| Holdfast, limited | 1 (seed 1) | 3 |
| Holdfast, open | 0 (seed 2 was recorded but is unusable) | 3 |

## Every recording

Times are from the moment a bid was meant to be sent. "Resolution" is when its outcome was first seen, by reply or poll; "announcement" is when every subscriber had heard it accepted. "Settled after" is the wait after the last reply until every hold was released or captured. The numbers come from the [published recordings](https://github.com/djwirz/bid-storm/tree/main/runs/curated/comparison), and a test holds this table to them.

<!-- table:start -->
| Run | System | Condition | Seed | Usable | Accepted | Answered `pending` | Resolution, typical / slow (ms) | Announcement, typical / slow (ms) | Calls refused by the limit | Settled after (ms) |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | holdfast-ex | limited | 1 | yes | 6 | 322 of 483 | 9727 / 25247 | 673 / 2288 | 0 | 100 |
| 4 | holdfast | limited | 1 | yes | 26 | 205 of 483 | 443 / 58278 | 372 / 455 | 328 | 0 |
| 6 | holdfast-ex | open | 2 | yes | 37 | 0 of 538 | 239 / 470 | 263 / 427 | 0 | 0 |
| 7 | holdfast-ex | limited | 2 | yes | 6 | 343 of 538 | 9788 / 26864 | 1684 / 3856 | 0 | 2950 |
| 8 | holdfast | open | 2 | no: generator fell behind: a send started 61.354ms late (limit 50ms) | 37 | 10 of 538 | 274 / 486 | 398 / 554 | 0 | 0 |
| 9 | holdfast-ex | limited | 3 | yes | 5 | 330 of 496 | 10692 / 25680 | 2192 / 2324 | 0 | 601 |
| 11 | holdfast-ex | open | 3 | yes | 39 | 0 of 496 | 261 / 477 | 260 / 371 | 0 | 0 |
<!-- table:end -->

Both systems passed every outside check and their own checker on every usable run, and every one settled well within the ten minutes it was given.

## What the recordings show

- **With the provider open, only holdfast-ex has usable runs.** No bid was answered `pending`, a bid was typically resolved in about a quarter of a second, and 37 and 39 bids were accepted. Holdfast's one open recording looks much the same (37 accepted, a few bids answered `pending`, nothing slow), but it is not usable and is not counted.
- **Under the limit, they behaved very differently, as the design said they might.** The proxy refused no call from holdfast-ex: its gate paces provider calls to about 20 a second by itself, under the limit of 25. That pacing meant about two thirds of its bids were answered `pending` after its two-second deadline and resolved typically in about ten seconds, and it accepted 5 or 6 bids in each of three runs. Holdfast has no pacing, was refused several hundred calls (cancels as well as authorizations), accepted 26 bids, resolved a typical bid in well under a second, and still released every hold. Its slowest bids took nearly a minute.
- **Not a difference yet.** The method says nothing is a difference unless every run of one system falls on one side of the other's. Holdfast's single limited run falls on one side of all three holdfast-ex runs, but one run is not a spread, so this page reports what was seen and stops there.
- **First-reply time and the share answered `pending` are not like for like**: the two systems give up waiting for a hold after 8 s and 2 s. Resolution and announcement times are the ones to read across.

## What went wrong, and what stopped it

- **The machine never went quiet.** The sheet asked for a one-minute load average below 1.0 before each run. Five runs (2, 3, 5, 10 and 12) waited the full ten minutes with the load at 1.25 to 1.86 and nothing running from the harness, and counted as harness failures. Docker's virtual machine, Spotlight indexing and the desktop app were the likely load. The runs that did go ahead were then at 1.2 to 1.7 before the storm and up to 4.7 after it.
- **The repeat step did not work.** It should have run each of those once more at the end of its round. Its loop used a bash expansion that does nothing in macOS's bash 3.2, and it was found only after the matrix ended. By the method that sets the runs aside; they were kept instead, by choice, and reported as they are.
- **One run was ruined by the generator.** Run 8 (Holdfast, open) had a send start 61 ms late against a limit of 50 ms, so it is marked unusable and was not repeated.
- **A check was wrong.** `nothing_lost` counted the calls the limit refused as lost, so Holdfast's limited run first failed it. The check was fixed to count them apart, and no recording changed.

## What this can't show

Everything on the [design page](design.md) and the run sheet still stands: a fake and not Stripe, no process or instance failure, one instance of each, committed defaults and not each system's best. In addition:

- one to three runs a combination is too few to say how close two results are, and for one combination there are none;
- the limit refuses with `503`, so a system cannot tell it went too fast, and holdfast-ex's slowing on a real `429` was never exercised;
- the generator, the proxy, the fake, the database and the system under test all ran on one 2019 laptop that was not quiet.

## If this is followed up

- Run the empty slots first (Holdfast open and limited, and holdfast-ex open seed 1), from a fixed runner and a new sheet, on a machine that does nothing else: a second computer or a cloud machine of one's own.
- Fix the runner first: its repeat step, and a load rule that is measured where the storm will run.
- Then the ideas ADR 0012 set aside: two instances of each system behind a front proxy, and a run where an instance is killed.
- Another implementation of the same contract would fit the same harness: the adapter is the only part that knows a system.
