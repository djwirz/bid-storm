"""bidcompare DIR OUT: one small summary of the comparison's runs (ADR 0012, slice 3e).

DIR holds run folders, each with the comparison.json that targets/compare/run-matrix.sh wrote.
Every recording is listed, usable or not, with its checks' results and what the target's own
checker said. Times are in milliseconds from the intended send.
"""

import argparse
import json
import sys
from pathlib import Path

from .checks import run_checks
from .convert import Run, Unreadable
from .site import storm
from .sweep import OUTCOMES, outcome, quantiles

KEPT = ("system", "condition", "round", "seed", "order", "attempt", "exit_code", "load_before", "load_after")


def summarize(folder: Path) -> dict:
    comparison = json.loads((folder / "comparison.json").read_text())
    run = Run(folder)
    results = run_checks(run)
    data = storm(run, results)
    manifest = run.manifest
    made = manifest["results"]
    bids = data["bids"]
    counts = dict.fromkeys(OUTCOMES, 0)
    for bid in bids:
        counts[outcome(bid)] += 1
    replies = [r[0] for r in run.db.execute("SELECT replied_us - intended_us FROM bids").fetchall()]
    # An accepted bid is announced when every subscriber has heard it.
    announced = [max(b["heard"]) - b["intended"] for b in bids if b["heard"] and None not in b["heard"]]
    check = run.check or {}
    sends = len(replies)
    return {
        **{key: comparison[key] for key in KEPT},
        "run_id": manifest["run_id"],
        "valid": manifest["valid"],
        "invalid_reasons": manifest["invalid_reasons"],
        "harness_failures": manifest.get("harness_failures", []),
        "failed_checks": [name for name, problems in results if problems],
        "own_checker": {
            "ran": bool(check),
            "exit_code": check.get("exit_code"),
            "violations": len(check.get("violations", [])),
            "accepted": check.get("bids_accepted"),
            "agrees_on_accepted": check.get("bids_accepted") == made["accepted_bids"],
        },
        "sends": sends,
        "skipped": made["skipped"],
        "accepted": made["accepted_bids"],
        "outcomes": counts,
        "pending_replies": run.db.execute("SELECT count(*) FROM bids WHERE http_status = 202").fetchone()[0],
        "hold_calls": made["hold_calls"],
        "refused": made.get("refused", {}),
        "other_calls": made.get("other_calls", 0),
        "reply_ms": quantiles(run, replies),
        "resolution_ms": quantiles(
            run, [b["resolved"] - b["intended"] for b in bids if b["resolved"] is not None]
        ),
        "announcement_ms": quantiles(run, announced),
        "settle_ms": round(made.get("drain_us", 0) / 1000),
        "drain_waiting": made.get("drain_waiting", []),
        "send_lag_max_ms": round(made["send_lag_max_us"] / 1000),
    }


def pair(times: dict) -> str:
    return "none" if times["typical"] is None else f"{times['typical']} / {times['slow']}"


def table(runs: list[dict]) -> str:
    """The page's table of every recording, as Markdown. A test holds the page to it."""
    head = (
        "| Run | System | Condition | Seed | Usable | Accepted | Answered `pending` | "
        "Resolution, typical / slow (ms) | Announcement, typical / slow (ms) | "
        "Calls refused by the limit | Settled after (ms) |\n"
        "|---|---|---|---|---|---|---|---|---|---|---|"
    )
    rows = [
        f"| {r['order']} | {r['system']} | {r['condition']} | {r['seed']} | "
        f"{'yes' if r['valid'] else 'no: ' + (r['harness_failures'] or r['invalid_reasons'])[0]} | "
        f"{r['accepted']} | {r['pending_replies']} of {r['sends']} | {pair(r['resolution_ms'])} | "
        f"{pair(r['announcement_ms'])} | {sum(r['refused'].values())} | {r['settle_ms']} |"
        for r in runs
    ]
    return "\n".join([head, *rows])


def write(runs: list[dict], out: Path) -> None:
    out.parent.mkdir(parents=True, exist_ok=True)
    # One run per line, so a change to the file reads as a change to runs.
    lines = ",\n".join(json.dumps(r, separators=(",", ":")) for r in runs)
    out.write_text(f'{{"v":1,"runs":[\n{lines}\n]}}\n')


def main() -> None:
    parser = argparse.ArgumentParser(prog="bidcompare", description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    try:
        runs = [summarize(f) for f in sorted(args.directory.iterdir()) if (f / "comparison.json").exists()]
    except (Unreadable, OSError, KeyError, TypeError, ValueError) as err:
        print(f"UNREADABLE: {err}", file=sys.stderr)
        sys.exit(2)
    if not runs:
        print("no comparison runs there", file=sys.stderr)
        sys.exit(2)
    runs.sort(key=lambda r: r["order"])
    write(runs, args.out)
    unusable = sum(not r["valid"] for r in runs)
    print(f"{args.out}: {len(runs)} recordings, {unusable} not usable")


if __name__ == "__main__":
    main()
