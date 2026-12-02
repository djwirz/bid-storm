"""The run sheet (slice 3d-2) says what the runner does: its order and its variables."""

import re
import subprocess
from pathlib import Path

from test_run_order import printed

ROOT = Path(__file__).resolve().parents[2]
SHEET = (ROOT / "docs" / "comparison" / "run-sheet.md").read_text()


def test_the_sheets_order_is_the_runners():
    rows = re.findall(r"^\| (\d+) \| (\d) \| (\d) \| (holdfast(?:-ex)?) \| (open|limited) \|$", SHEET, re.M)
    assert [list(r) for r in rows] == [[r[0], r[2], r[4], r[5], r[6]] for r in printed()]


def test_the_sheet_carries_every_variable_each_system_is_started_with():
    for system in ("holdfast", "holdfast-ex"):
        for condition in ("open", "limited"):
            out = subprocess.run(
                ["bash", "-c", f". targets/compare/stack-lib.sh; target_env {system} {condition}"],
                capture_output=True,
                text=True,
                check=True,
                cwd=ROOT,
            ).stdout
            block = "\n".join(out.splitlines())
            assert block in SHEET, f"{system} {condition}"


def test_the_sheet_names_three_full_commits():
    assert len(set(re.findall(r"`([0-9a-f]{40})`", SHEET))) == 3
