# Recording format (schema version 2)

A run is a folder, `runs/<UTC time>-s<seed>/`. The rules for changing this format are in [ADR 0007](adr/0007-event-schema.md). Times are integer Unix microseconds. A value that doesn't apply is `null`.

## `schedule.json`
Saved before the storm: `version`, `params` (`seed`, `rate_per_second`, `duration_us`, `bidders`, `retry_rate`, `conflict_rate`) and `entries`.

| Entry field | Meaning |
|---|---|
| `seq` | Position in the schedule; joins to events |
| `offset_us` | Intended send, from the start of the storm |
| `bidder` | Bidder number, from 0 (login `storm-<n>`) |
| `steps` | Minimum increments to bid above the lowest acceptable amount |
| `retry_of` | `seq` of the earlier bid whose idempotency key this reuses |
| `change_amount` | A retry that raises the amount, which the target should refuse |

Arrivals are Poisson at a constant mean rate. Amounts are decided at send time.

## `events.jsonl`
One JSON object per line, in the order exchanges **finished**. Sort by a time or `seq` field. Every line has `v` and `type`.

**`bid`**: one `POST` of a bid.

| Field | Meaning |
|---|---|
| `seq`, `bidder`, `retry_of` | As in the schedule |
| `intended_us` | When the schedule called for the send. Latency counts from here |
| `idempotency_key` | Auction id prefix and the `seq` of the key's first use |
| `amount` | Cents offered |
| `min_next_seen` | The lowest acceptable amount the bidder had seen |
| `price_age_us` | How old that reading was at the intended send (0 if it arrived later). It is the original's for a retry, and grows after the close |
| exchange fields | Below |

**`poll`**: one `GET` of a bid answered as pending. `seq` of that bid, `n` from 1, and the exchange fields. `bid_id` is the bid asked about.

**`skipped`**: a send never made. `seq`, `bidder`, `intended_us`, `at_us`, `why` (`in_flight_cap`).

**`hold`**: one request from the target to the Stripe fake, seen by the recording proxy.

| Field | Meaning |
|---|---|
| `op` | `authorize`, `cancel` or `capture` |
| `received_us`, `replied_us` | The request reached the proxy; the fake's answer had been read (or forwarding failed). The target gets the answer after `replied_us` |
| `bid_id`, `auction_id` | From the authorize request. Cancel and capture name only the intent, so theirs come from the authorize reply that created it; `null` if that was never seen |
| `intent_id`, `amount`, `idempotency_key` | As sent (the intent id of an authorize is from the reply). A cancel has no amount |
| `http_status`, `ok`, `reason`, `retryable`, `error_code`, `transport_error` | The fake's answer. A `503` (`error_code` `transient`) says nothing about whether a hold exists, and the target asks again. With a provider limit on (ADR 0013), a request the proxy refused is recorded with `http_status` 503, `ok` and `reason` null and `error_code` `rate_limited`; it never reached the fake |

**`stream`**: one event as one subscriber received it. `subscriber` (from 0), `arrived_us`, `event` (`snapshot`, `bid.accepted`, `auction.closed`), `version`, `amount`, `bidder` (the target's public alias; the winner on a close), `server_at` (the target's clock, as text) and `status`.

**`stream_conn`**: a subscriber's connection. `subscriber`, `n` from 1, `event` (`open` or `end`), `at_us`, `last_event_id` (set when resuming), `instance`, `http_status`, `transport_error`.

Subscribers connect before the first bid. Don't assume versions are contiguous.

## Joining a bid's timeline
| Stage | Where | Join on |
|---|---|---|
| Intended send, send, reply | `bid`, then `poll` | `seq`; `bid_id` once known |
| Hold, release, capture | `hold` | `bid_id` |
| Announcement to each subscriber | `stream`, `bid.accepted` | `amount` |

Stream events name no bid. Accepted amounts strictly increase within an auction, so an amount identifies one accepted bid there. Rejected bids can share that amount, so join only to bids seen `accepted`, `outbid` or `won`.

A hold can be retried, so a bid may have several `authorize` lines. Use the one with `ok` true.

**Exchange fields** (of `bid` and `poll`)

| Field | Meaning |
|---|---|
| `sent_us` | Just before the request was handed to the HTTP client, so connection setup counts as latency |
| `replied_us` | After the reply was read, or the failure |
| `http_status` | `null` if no response arrived |
| `instance` | Which target instance answered (Holdfast: `x-holdfast-instance`) |
| `bid_id`, `bid_status`, `reason` | From the reply's bid |
| `error_code` | The `error` field of an error reply |
| `transport_error` | `timeout`, `canceled`, `connection_refused`, `connection_reset`, `connection_closed`, `bad_response` or `other` |

`change_amount` in the schedule is what was intended, not what must happen. Under load a retry can reach the target before its original, or its original can have been skipped. The retry then takes the key (`201`), and whichever send with a different amount arrives later gets the `422`.

A `201` can carry a `rejected` or `lost_race` bid. A retried key returns the original bid as it is now, so count distinct `bid_id`s, not lines.

## `manifest.json`
Written when the run starts and again when it ends.

| Field | Meaning |
|---|---|
| `schema_version`, `run_id`, `started_us`, `ended_us` | |
| `complete` | The whole schedule ran, the close reached every subscriber, every hold seen was settled and the events were saved |
| `valid`, `invalid_reasons` | Whether the recording can be trusted: the generator kept up (spec §5) and no accepted bid is missing a stage. Not a verdict on the target |
| `harness_failures` | The part of `invalid_reasons` that is the generator's, the proxy's or the machine's: it fell behind, skipped sends, saw no authorize, stopped early or could not write. Empty when what is wrong is the target's, such as holds it never settled. Only the first kind is repeated (ADR 0012). Recordings from before this field lack it |
| `end_of_run` | `audit_saved`, `check_saved`. No bearing on `complete` or `valid` |
| `schedule`, `schedule_from` | The schedule's `params`; `generated` or `file` |
| `settings` | Auction length, lag limit, in-flight cap, price, poll and timeout intervals, whether the proxy ran, subscriber count, drain limit, how long the target's checker may wait (`check_wait_us`) and the proxy's limit in requests a second (`provider_limit_per_s`, 0 for none) |
| `target` | Name, URL, auction id, checkout commit and whether it was dirty, declared fake settings, instances seen |
| `machine` | OS, architecture, CPU count |
| `generator` | Go version, source revision and whether it was dirty |
| `results` | Counts and send lag, for a quick look; the events are the record. `bids_by_last_status` is what replies last showed, not final state: most outbid bids are never read again. `hold_calls` is `null` when the proxy was off. `drain_us` is the wait for the target after the last reply and `drain_waiting` what never happened. `timeline` counts accepted bids with a stage missing. `other_calls` counts requests on other paths that passed the proxy, and `refused` the requests its limit answered `503` by `authorize`, `cancel`, `capture` or `other`; neither records a path |

`invalid_reasons` on a recording whose generator was killed reads "the run did not finish".

`bidstorm` exits 0 for a usable run, 3 for any other run that is not usable (for example, no bid was accepted, or the target left holds unsettled), and 4 for a harness failure. A runner repeats only a 4.

## `audit.json`
The Stripe fake's own record of the run's auction, asked of the fake directly once the target's checker has finished: `v`, `auction_id`, `fetched_us` and `intents`, each with `intent_id`, `bid_id`, `amount`, `amount_capturable` and `status` (`requires_capture`, `canceled` or `succeeded`). Other auctions' intents are left out.

## `check.json`
The verdict of the target's own checker (Holdfast: `server/src/check-invariants.ts`): `v`, `auction_id`, `exit_code` (0 means it passed), `quiet` (the target settled in time; if not, it checked no invariants), `status`, the counts `bids_accepted`, `lost_race`, `rejected`, `won`, `holds`, `holds_released`, `holds_captured`, `holds_live`, `outbox_failed`, and `violations` (`invariant`, `bid_id`, `message`, the checker's own sentence, clipped). Its console output is never saved. For holdfast-ex (`mix holdfast.check`, which prints text and writes no file, and is not changed for bid-storm) the adapter reads the text: `bids_accepted`, `rejected`, `lost_race` and `holds_released` come from its first line (the last is the log's count), `holds`, `holds_live` and `holds_captured` from its count of intents at the fake, and `won` equals `holds_captured`. It has no outbox, so `outbox_failed` is 0, and its violations carry no `bid_id`. Text the adapter doesn't recognise is an error with no verdict, not a pass.

Either file is absent if the run was stopped early or it couldn't be had. Both were added within version 2.

## Conversion and checks
`make check` (`bidcheck <run>`) writes `parquet/`: `bids`, `polls`, `skipped`, `holds`, `stream`, `stream_conns`, `schedule` and `audit`, with the fields above as columns (without `v` and `type`) and times still integer microseconds. The manifest, `check.json` and `checks.json` stay JSON. The converter refuses a line that doesn't parse, a value of the wrong type, a missing identifier or time, and any other schema version. Unknown fields and event types are ignored.

It then runs these, writes the results to `checks.json`, and exits 0 if all pass, 1 if one fails, 2 if the folder can't be read:

| Check | Passes when |
|---|---|
| `usable` | The run is complete and valid, holds were recorded, at least two subscribers listened and a bid was accepted |
| `nothing_lost` | Line counts match what the manifest counted |
| `timelines` | Every scheduled `seq` was sent or skipped exactly once, no bid is left pending and times are in order |
| `keys` | An idempotency key made at most one bid; a bid has one key and one amount. A retry with a changed amount need not have been refused (above) |
| `hold_first` | Every accepted bid has a successful authorize for its amount that finished before any subscriber heard of it |
| `amounts` | Accepted amounts are unique, and accepted bids and announcements match one for one at every subscriber |
| `streams` | Subscribers heard the same accepted and close events, in the same order, with the same fields (snapshots aside). Versions and amounts increase; versions need not be contiguous. One close, last |
| `audit` | The fake holds exactly one intent per accepted bid and no more than one per bid; only the winner's is still held or captured; it agrees with what the proxy saw |
| `target_verdict` | The target's checker passed, and counts as many accepted bids as the recording |

## Published sets
`runs/curated/sweep/runs.tar.xz` and `runs/curated/proxy-cost/runs.tar.xz` hold many run folders, each with its raw files (a sweep run also has `sweep.json`: its setting, order, repeat and the load average around it; a comparison run has `comparison.json`: system, condition, round, seed, order, attempt, the load average around it, the three commits, the tool versions and every environment variable the system was started with). No Parquet or `checks.json`; `make check RUN=<folder>` remakes them. `make verify-recordings` unpacks both sets and requires the sweep summary and the proxy-cost report to follow from them (ADR 0011). Unpack one with `tar -xJf runs.tar.xz -C <a new folder>`.

## Not recorded
Cookies, session tokens, headers, raw bodies, error message text, hostnames, user names and file paths. The price reader's requests (counted only if they fail) and sign-ins. The proxy never reads `userId`, and passes other requests to the fake without recording them.

## Version 1
Slice 1a wrote version 1. Its `bid`, `poll` and `skipped` lines are the same apart from `v`, and it has no `hold`, `stream` or `stream_conn` lines. Version 2 raised the number because the manifest's `complete` and `valid` now mean more: in version 1 they said nothing about the close, holds or announcements. The `schedule.json` format has its own version, still 1.
