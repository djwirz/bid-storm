# Case study: bid-storm

bid-storm throws a few hundred bids at a live auction in a few seconds, records every stage of each one, checks the recording, and publishes it as pages you can dig through.

- [One storm in detail](https://bid-storm.pages.dev)
- [Sixty storms](https://bid-storm.pages.dev/sweeps.html)
- [The sixty recordings](https://bid-storm.pages.dev/data/sweep-runs.tar.xz) (about 4 MB) and the [code](https://github.com/djwirz/bid-storm)

## The question

The first target is [Holdfast](https://github.com/djwirz/holdfast), an auction where a bid counts only once a card hold covers it. Under a rush of bids that promise has three parts: many bids really do land at once, they get one agreed order, and none counts without a hold.

A load test usually ends in a summary line and a latency chart, which can both look fine while one of those is broken. The aim was to make each claim something a reader can see in recorded events, and to say beside it what the events can't show.

## How it works

```
generator ──▶ target (Holdfast) ──▶ recording proxy ──▶ payment fake
    ▲  └── stream subscribers ◀── live updates
    └──────────── events ──▶ checks ──▶ prepared data ──▶ static pages
```

- **A generator (Go)** sends bids on a seeded schedule whether or not earlier ones have been answered, and counts latency from when each bid was *due*. A generator that waits for replies slows down with its target and flatters it ([ADR 0004](adr/0004-open-model-seeded-schedule.md)).
- **A recording proxy** sees card holds without changing the target ([ADR 0003](adr/0003-recording-proxy-for-holds.md)). It shares one process, and so one clock, with the generator and the subscribers listening to live updates.
- **Only named fields are recorded** ([ADR 0007](adr/0007-event-schema.md)), so cookies and headers have nowhere to go.
- **Nine checks (Python and DuckDB)** judge a recording, from nothing being lost to every accepted bid being held before anyone heard of it ([the list](recording-format.md#conversion-and-checks)). A run that can't show something fails; "passed" never includes "not checked" ([ADR 0008](adr/0008-end-of-run-evidence-and-checks.md)).
- **The pages (TypeScript and D3)** are static. The data step refuses to prepare a recording that fails a check.

Two traps shaped it. Go's HTTP client can quietly resend a request that carries an idempotency key, so that is switched off. And a retry can reach the target before its original, so the checks don't assume the retry is the one refused.

## What the data shows

### One storm

![Price staircase of one recorded storm.](img/staircase.png)

About 480 bid requests in ten seconds, with up to two dozen awaiting a reply at once. Thirty-eight bids were accepted, in one order that all four subscribers agreed on. Every one had its card hold finished before any subscriber heard of it, typically by about 80 milliseconds and never by less than about 25.

### Where the time went

A bid refused without needing a hold took around 15 milliseconds. A bid that needed one took about a third of a second, nearly all of it the payment fake's deliberate wait.

The slow ones were different in kind. Eight holds were placed but their answer was lost. Those bidders were told "pending" and learned the outcome more than thirty seconds later, almost all of it spent waiting for the target to ask again. An average would have hidden them.

The proxy adds a hop to every card call. Alternating runs with and without it found no cost that could be told apart from run-to-run noise ([method and limits](proxy-cost.md)).

### When things went wrong

Six kinds of fault were injected: a declined card, a provider error, a lost answer, a refused release, a repeated request, and a reused key with a different amount. Each has a real example on the page. About 270 holds were placed; all but the winner's were released, and the fake's own record agrees.

One case can't be shown. When the provider errors *after* placing a hold, the fake recovers by itself and answers as for success. From outside there is nothing to see, and the page says so instead of guessing.

### Sixty storms

<img src="img/sweep.png" width="560" alt="Accepted bids against request rate and against hold delay, every run drawn.">

One thing was changed at a time, five runs at each value. Each mark is a run; hollow ones are invalid.

- **Hold delay set the pace.** About 110 bids were accepted when holds were instant, about 65 at 50 to 150 ms, about 40 at 150 to 500 and about 18 at 500 to 1500.
- **Request rate mattered more than expected.** The guess written down beforehand was that rate would matter much less than hold delay. Accepted bids rose from about 20 at 10 requests a second to about 40 at 50. At 100, runs ranged from about 20 to 45. At 200 and 300, replies took seconds and fewer than 15 bids got through.
- **Declined cards made little difference** that five runs could separate from noise.
- **All 58 valid runs passed every check.** The two invalid ones were kept, not rerun.

## What it can't show

- **No capacity figure.** Generator, two target instances, payment fake, database and subscribers shared one busy 8-core laptop. The collapse at high rates is the laptop's as much as the target's.
- **No real payments or network.** Holds go to a stand-in for Stripe, on the same machine.
- **Not independent.** One target, by the same author as the tool. The checks look from outside, but a shared assumption could slip past both.
- **Not how often it would fail.** Passing runs are a small sample.
- **Faults that weren't injected:** an instance dying, a live stream dropping, a release or capture failing for good.
- **Accepted counts depend on these bidders**, who read the price ten times a second and bid just above it in an eight-second auction.
- The pages have been tried only in Chromium, and not with a screen reader.

## The comparison with holdfast-ex

The same harness was pointed at holdfast-ex, an Elixir build of the same auction ([the page](comparison/results.md)). It began as a heavy plan (forty runs, two instances of each, a front proxy) and was cut to a design page first and twelve runs ([ADR 0014](adr/0014-lighter-comparison.md)). Seven of the twelve made a recording and six are usable; the machine would not go quiet enough for the other five. The page reports that, makes no claim of a winner, and says what a follow-up would need.

## How it was built

Built with Claude Code. A spec and the first decision records came before any code. The work then went in seven thin slices, each planned and approved first and merged as its own pull request with a note on how it was tested. A changed decision got a new record, not an edit: the in-browser database was dropped when its binary proved too big for the host ([ADR 0009](adr/0009-prepared-json-for-the-first-views.md)).

## What went wrong

### Measurements that were wrong

- **The first proxy measurement compared two different systems.** For the runs without the proxy, a setting was left empty where it had to be unset, and the target quietly used a private payment fake with its own delay and no faults. The runs still counted as valid, because validity was about the recording and not about what the target had done. It showed up as a zero-delay run taking over 200 ms. All twenty runs were thrown out, and the summary now rejects a run the shared fake holds nothing for.
- **A column silently changed type.** `bidder` is a number on one kind of event and a name on another, and the converter let the second win. Its tests passed, because none looked at column types. It surfaced when the page's data showed a number in quotes.

### Checks that didn't check enough

- A new allowance for the secret scanner was tried only with the version on the laptop. CI ran an older one that ignores that form, and failed.
- The accessibility scan ran only at desktop width, where wide tables don't scroll. At phone width, their scroll boxes couldn't be reached by keyboard.
- Early drafts of the checks and the plan assumed things that weren't so: that a changed retry would always be refused, that a format change was "only additions" while it changed what two fields meant, and that `make` would pass an exit code through.

### Found only by looking

The tests passed on all of these.

- Race lanes cut off at the chart's edges, which made holds look as if they started together.
- Marks for "auction ended" appearing mid-auction with nothing to explain them. They were bids still unsettled when time ran out.
- A card call shown as taking no time because another ran alongside it, and calls after a long wait drawn just past the end of their scale.

### Caught before it shipped

- The database address, password included, was a command's default value, so its help text would have printed it.
- The first fault view's data carried the target's internal bid ids into the published file. An existing test refused it.

### Judgement

- **The recordings were left out.** The sweep first published only a summary, to keep the repository small, going by a size never measured compressed. Compressed it was about a tenth of that. A plain question about why they weren't there put it right ([ADR 0011](adr/0011-publish-sweep-recordings.md)).
- **A guess stated and missed.** Writing the expectation down before the sweep is what made it visible that request rate mattered more than thought.

### The comparison

- **A design page that said Holdfast had no failure handling.** It was written before its spec was read; reading it showed Holdfast has instance-failure handling and its own kill tests. The page was corrected before anything was merged.
- **A loop that stopped after two runs.** A command inside the runner's loop read the loop's own input. Found in a rehearsal.
- **A packer that refused holdfast-ex's recordings.** Its idempotency keys and its name had shapes nobody had listed. Found in a rehearsal.
- **A repeat step that never ran.** A bash expansion that does nothing in macOS's bash 3.2. It was found only after all twelve runs, which by the method would set them all aside. They were kept instead, by choice, and reported as they are ([ADR 0015](adr/0015-report-the-comparison-as-run.md)).
- **A check that counted refused calls as lost.** Found when the first run under the provider limit failed it; fixed, with no recording changed.

## What's next

- Try the pages in other browsers and with a screen reader.
- Open any of the sixty runs in the detailed view.
- Further out, and not yet designed ([spec §8](spec.md)): a stand-in that speaks Stripe's own API against a deployed target, and the same storm against a second implementation of the auction.
