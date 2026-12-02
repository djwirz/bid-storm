"""The comparison's run order (slice 3d): printed by the runner, never chosen by hand."""

import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
RUNNER = ROOT / "targets" / "compare" / "run-matrix.sh"


def printed(rounds=3):
    out = subprocess.run(
        ["bash", str(RUNNER), "--print-order"],
        capture_output=True,
        text=True,
        check=True,
        cwd=ROOT,
        env={"PATH": "/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin", "ROUNDS": str(rounds)},
    ).stdout
    return [line.split() for line in out.splitlines()]


def test_every_round_holds_each_combination_once_with_seed_equal_to_round():
    runs = printed()
    assert [r[0] for r in runs] == [str(n) for n in range(1, 13)]
    for round_ in ("1", "2", "3"):
        mine = [r for r in runs if r[2] == round_]
        assert all(r[4] == round_ for r in mine)
        assert sorted((r[5], r[6]) for r in mine) == [
            ("holdfast", "limited"),
            ("holdfast", "open"),
            ("holdfast-ex", "limited"),
            ("holdfast-ex", "open"),
        ]


def test_the_order_is_the_same_every_time_and_differs_between_rounds():
    assert printed() == printed()
    rounds = [[(r[5], r[6]) for r in printed() if r[2] == str(n)] for n in (1, 2, 3)]
    assert len({tuple(r) for r in rounds}) > 1


def test_the_runner_is_valid_shell():
    for script in ("run-matrix.sh", "stack-lib.sh", "rehearse.sh"):
        subprocess.run(["bash", "-n", str(ROOT / "targets" / "compare" / script)], check=True)
