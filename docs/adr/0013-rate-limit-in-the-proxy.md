# 13. A payment rate limit, imposed by the recording proxy as a 503

Date: 2026-11-29
Status: Accepted

Supersedes the part of [ADR 0003](0003-recording-proxy-for-holds.md) that has the proxy only pass through, for runs that ask for a limit. Otherwise it still does.

## Context
The comparison ([ADR 0012](0012-comparison-method.md)) has a condition where the provider takes only about 25 requests a second. The shared fake has no limit, and neither system may be changed for the comparison.

Stripe refuses with `429`. Neither system's shared-fake adapter understands that (read on 2026-11-29, Holdfast at `427109f`, holdfast-ex at `b6368b1`):
- **Holdfast** treats a `5xx` or no answer as outcome unknown. It reads any other status as an answer, so a `429` on authorize would likely reject the bid as if the card had been declined.
- **holdfast-ex** treats a `5xx` or no answer the same way, and raises on any other non-`200`. Its gate slows down only on a `429` seen by its real Stripe adapter, so its fake adapter never triggers that.

## Options considered
1. The proxy refuses over the limit with `503`.
2. The proxy refuses with `429`: faithful to Stripe, but breaks both fake adapters as above.
3. The proxy delays requests until the limit allows them: no errors, but not how a provider behaves, and it would hide each system's handling of refusal.
4. A limit in the fake: it is Holdfast's code, used as a black box.

## Decision
Option 1.
- At most 25 requests are forwarded in any rolling one-second window, counted across all instances and all paths, the hold list included. A request over that is answered at once with `503` and `{"error":"transient"}`, and never reaches the fake. Refused requests don't count toward the window.
- The limit is a flag, off by default. The manifest records it. A refused authorize, cancel or capture is recorded like any other, with `error_code` `rate_limited`. Refusals on other paths are counted.
- The generator and each system's checker read the fake directly, so the limit never touches them.

## Why
Both systems already treat a `503` as "ask again", so both run unchanged and are refused by the same rule.

## Consequences
- This is not Stripe. A refusal looks like a lost answer, so a system can't tell it was too fast. holdfast-ex's slowing on `429` is not exercised, and the results must say so.
- What it does show: how each system behaves when many of its calls fail, and whether pacing calls in advance matters. holdfast-ex's default gate is set under this limit and Holdfast has none, so the condition tests a difference known beforehand.
- holdfast-ex's burst is per node, so two nodes together can go over 25 in a first busy second and be refused.
- A system may give up on a refused cancel and leave a hold behind (Holdfast's outbox stops after ten attempts). That is a result.
- Recording a new `error_code` value stays within the recording format's version (ADR 0007); the format document and the archive's field shapes gain it when this is built.
