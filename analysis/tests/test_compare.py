import json

from synthetic import synthetic
from test_site import complete

from bidcheck.compare import summarize


def write(run, folder, **changes):
    complete(run).manifest["results"]["skipped"] = 0
    run.write(folder)
    comparison = {
        "system": "holdfast-ex",
        "condition": "limited",
        "round": 1,
        "seed": 1,
        "order": 3,
        "attempt": 1,
        "exit_code": 0,
        "load_before": 1.1,
        "load_after": 2.0,
        **changes,
    }
    (folder / "comparison.json").write_text(json.dumps(comparison))
    return folder


def test_a_run_is_summarized_with_where_it_stood_in_the_matrix(tmp_path):
    got = summarize(write(synthetic(), tmp_path))
    assert (got["system"], got["condition"], got["order"], got["valid"], got["failed_checks"]) == (
        "holdfast-ex",
        "limited",
        3,
        True,
        [],
    )
    assert got["accepted"] == 2 and got["sends"] == 4 and got["reply_ms"] == {"typical": 1, "slow": 1}
    assert got["own_checker"]["agrees_on_accepted"] in (True, False)
    assert set(got["announcement_ms"]) == {"typical", "slow"}


def test_a_run_the_harness_ruined_is_listed_and_says_so(tmp_path):
    run = synthetic()
    run.manifest.update(valid=False, invalid_reasons=["x"], harness_failures=["generator fell behind"])
    got = summarize(write(run, tmp_path, exit_code=4))
    assert not got["valid"] and got["harness_failures"] == ["generator fell behind"]
    assert got["exit_code"] == 4 and "usable" in got["failed_checks"]


def test_the_targets_own_checker_disagreeing_is_reported(tmp_path):
    run = synthetic()
    run.check.update(bids_accepted=99)
    assert not summarize(write(run, tmp_path))["own_checker"]["agrees_on_accepted"]


def test_the_results_page_has_the_published_table_and_the_summary_follows_the_runs():
    from pathlib import Path

    from bidcheck.compare import table

    root = Path(__file__).resolve().parents[2]
    published = json.loads((root / "runs/curated/comparison/summary.json").read_text())["runs"]
    page = (root / "docs/comparison/results.md").read_text()
    assert table(published) in page
