# How Holdfast and holdfast-ex differ by design

Holdfast (TypeScript, Postgres, Redis) and holdfast-ex (Elixir/OTP, Postgres) are two auctions built to one HTTP contract. In both, a bid counts only once a card hold covers it. This page has two parts. The design sections (1 to 5) set out where the designs differ, what a fair test of each difference would need, and what a test on one laptop cannot show; they are a reading of the two projects' documents and code, and nothing in them was measured. The last section reports what was run, as it ran: seven recordings, six usable, five of the twelve planned slots empty. The page claims no winner.

The reading is not a review of either project. Links are pinned to the commits that were read:

- **Holdfast** [`427109f`](https://github.com/djwirz/holdfast/tree/427109f8813b6f72a7bb0b8bd42b6033bf250756), the commit holdfast-ex pins for the contract and the comparison's method fixes ([ADR 0012](../adr/0012-comparison-method.md)).
- **holdfast-ex** [`86713a8`](https://github.com/djwirz/holdfast-ex/tree/86713a82bae199a0c727b47ded34400aa0841386), its default branch on 2026-12-01. The commit the runs use is fixed later, in the run sheet, and this page is re-read against it if it differs ([ADR 0014](../adr/0014-lighter-comparison.md)).

Where a claim rests on a project's own description and I did not read the code that does it, the text says "per its ADR" or "per its spec".

## 1. Who decides a bid, and in what order

| Aspect | Holdfast | holdfast-ex |
|---|---|---|
| Where the decision happens | The database. A bid is stored as `pending`, authorized, then recorded under a row lock on the auction that rechecks the price ([ADR 0002](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/docs/adr/0002-hold-then-commit-bid-flow.md)). | One supervised process per auction. A bid is a message, the authorization runs in a separate task, and its result comes back as a message ([ADR 0002](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/adr/0002-one-process-per-auction.md)). |
| What orders bids | Commit order: the order in which row locks are won. | Mailbox order: the order authorization results arrive, in memory. |
| What stops two deciders | The row lock. | The process, and as a backstop a unique `(auction_id, seq)` in the log, so a second writer's append fails ([ADR 0005](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/adr/0005-single-writer-by-sequence-constraint.md)). |
| Source of truth | Current-state tables. | An append-only event log, replayed to rebuild a process ([ADR 0003](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/adr/0003-append-only-event-log.md)). |

**What they share:** both say that a bidder who clicked first can lose a tie to one whose card was authorized sooner, and both accept it.

**What a fair test needs:** many bids close together on one auction, with hold times that vary, and the checks that read the result from outside: the same accepted bids seen by every subscriber, each rising by the minimum increment, none after the end. bid-storm's `timelines`, `amounts` and `streams` checks do this without looking inside either system.

**What it can't show:** which order is "better". Both put the decision after the hold. A storm shows whether each kept its own rules, not whether the rule is right.

## 2. Holds: who cancels the ones that should not exist

| Aspect | Holdfast | holdfast-ex |
|---|---|---|
| One hold per | Bid (a PaymentIntent each, [ADR 0006](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/docs/adr/0006-one-paymentintent-per-bid-and-stripe-fake.md)). | Bid. |
| How a stray hold is released | A cancel job is written to an outbox in the same transaction as the decision. Workers retry it. A reconciler, every few seconds, settles bids left `pending` and cancels holds of bids already resolved ([ADR 0003](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/docs/adr/0003-transactional-outbox-and-reconciler.md)). | No job list. HoldKeeper works out from the log which holds should exist, lists the provider's live holds, and cancels the difference, on an interval and when nudged ([ADR 0006](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/adr/0006-declarative-holds.md), [0017](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/adr/0017-hold-keeper-rules.md)). |
| Holds it never recorded (a crash between authorize and write) | Found by the reconciler through the bid's `pending` row. | Found by the provider's list, so none need a record. Holds whose auction is not in its log are left alone. |
| Cost | Cancel jobs ride in the outbox. | The list is a provider call on every pass. |

**What a fair test needs:** a record of the provider's side that does not come from either system (the shared fake's `/audit` and the proxy's record), read after everything is idle, and a wait for the last hold to be released or captured, so a slow cleanup is seen and not cut off. Checks `hold_first`, `nothing_lost` and `audit` use that record.

**What it can't show:** any difference that needs real Stripe: how often a list is refused, how long a real intent lives, what a real account shared with other apps does to a list.

## 3. The provider's rate limit

| Aspect | Holdfast | holdfast-ex |
|---|---|---|
| Pacing of calls | None before the call. | A gate on every network call: a token bucket, an in-flight cap, and a reserve of the budget for cancels, captures and hold lists, so bids cannot starve them ([ADR 0008](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/adr/0008-stripe-gate.md)). |
| On a `429` | The real adapter reads it as "outcome unknown" and tries the same key again later (`classify` in [`server/src/payments/stripe.ts`](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/server/src/payments/stripe.ts)). | The gate slows down, per its ADR. |
| Gate shared between nodes | Not applicable. | Each node gets a share of the rate, burst and reserves, so together they stay within the account's limit ([decisions log](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/decisions-log.md), Q42). |

This is the clearest difference by design, and it is known before any run: one paces, the other doesn't.

**What a fair test needs:** a provider that takes only so many calls a second and refuses the rest, and both systems started with their committed settings. Stripe refuses with `429`, but neither system's adapter for the shared fake handles that ([ADR 0013](../adr/0013-rate-limit-in-the-proxy.md)), so bid-storm's proxy refuses with `503`, which both read as "ask again".

**What it can't show:** how either reacts to Stripe's real `429`. holdfast-ex's slowing on it is never triggered by a `503`. What can be seen is how each behaves when many of its provider calls fail, and whether pacing in advance helps.

## 4. When something fails

The two projects' own failure tables ([Holdfast spec §7](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/docs/spec.md), [holdfast-ex spec §7](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/spec.md)), side by side, for what the shared fake can cause:

| Failure | Holdfast | holdfast-ex | Does the fake cause it? |
|---|---|---|---|
| Card declined | Bid `rejected`. | `bid_rejected`. | Yes, about 3% ([`fake.env`](../../targets/holdfast/fake.env)). |
| Slow authorize | The caller gets `202` and polls. Answered `pending` after 8 s (per [ADR 0012](../adr/0012-comparison-method.md)). | The same, after 2 s. | Yes, 150 to 500 ms. |
| Authorize happened, answer lost | `pending`. The reconciler replays the key. | `pending`. The task retries the same key. | Yes, about 3%. |
| Provider server error | Outcome unknown, retried by key. | Retried by key through the gate. | Yes, every 25th authorization. |
| A cancel fails | Retried with backoff, at most ten times. A row that runs out stops and is visible in metrics ([`outbox/worker.ts`](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/server/src/outbox/worker.ts)). | HoldKeeper tries again on its next pass, with growing waits up to five minutes, and never gives up ([ADR 0017](https://github.com/djwirz/holdfast-ex/blob/86713a82bae199a0c727b47ded34400aa0841386/docs/adr/0017-hold-keeper-rules.md)). | Yes, about 10% of cancels. |
| The process dies mid-bid | The reconciler settles the `pending` row. Its spec lists tests that kill a handler after authorizing and before committing ([spec §10](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/docs/spec.md)). | The supervisor restarts the server, replay rebuilds it, and unresolved bids are authorized again. | No. |
| An instance dies, or instances are split | Instances share Postgres. Outbox rows are claimed under a lease, so another instance can take over ([`outbox/worker.ts`](https://github.com/djwirz/holdfast/blob/427109f8813b6f72a7bb0b8bd42b6033bf250756/server/src/outbox/worker.ts)). I found no run that kills an instance in its spec or load files. | Handled, per its spec, with its own kill and split runs. | No. |

**The difference that may show up in a run:** after the same burst of failed cancels, Holdfast can stop trying and leave a hold, and holdfast-ex will keep trying. Whether either actually leaves one is a result, and under the limit it is possible. It is also a design choice with a cost: a retry that never ends can hold a card for a long time if nothing is wrong with the card.

**What it can't show:** process crashes, instance loss and splits, because the fake cannot cause them and the comparison does not kill either system. holdfast-ex's own kill and split runs are its evidence, and Holdfast's matching evidence, if any, is outside what was read here.

## 5. What a fair test needs, and what this one will not do

**It needs:**
- Both systems at pinned commits with committed defaults, and nothing tuned once a run starts. Choices are fixed in a run sheet before the first run ([ADR 0012](../adr/0012-comparison-method.md), [0014](../adr/0014-lighter-comparison.md)).
- One machine, one system running at a time, fresh state before each run.
- Load that follows a seeded schedule whether or not replies have come back, so slow answers cannot slow the test.
- The same outside checks for both, with each system's own checker reported beside them.
- The runs spread over repeats, shown one by one.

**It will not show:**
- Stripe's real `429` and holdfast-ex's slowing down on it.
- Two instances of either system: clustering, ordering across nodes, an instance dying. Both projects run two in their own tests; a measured run uses one of each.
- Another host, a real network, or clocks that differ between machines.
- Stripe itself. The fake waits on authorize only, and it is Holdfast's code.
- Long auctions, replay cost, the deployed services, memory and CPU limits. Nothing is capped.
- Anything that needs more than three runs of one auction shape.

## 6. The measured part

The plan was one request rate, with and without the limit, three runs each. Nothing was to be called a difference unless every run of one system fell on one side of every run of the other, and a gap was to be put down to design only where the reading above gave a reason. What happened is reported next, as it happened, and it falls short of that plan.
