import json
import tarfile

import pytest
from synthetic import synthetic

from bidcheck.archive import pack, unpack
from bidcheck.convert import Unreadable

AUCTION = "0f8c621a-d2a2-4565-a781-1a808fe28ecc"


def recording(tmp_path, **extra):
    """The synthetic run with ids of the real shapes, which is all the packer accepts."""
    run = synthetic()
    folder = tmp_path / "runs" / "20260101T000000.000Z-s1"
    folder.mkdir(parents=True)
    run.manifest = {"schema_version": 2, "target": {"auction_id": AUCTION}}
    run.events = [{"v": 2, "type": "bid", "bid_id": AUCTION, **extra}]
    run.audit = run.check = None
    run.schedule = []
    run.write(folder)
    return folder


def test_the_same_runs_pack_to_the_same_bytes_and_name_no_user(tmp_path):
    recording(tmp_path)
    (tmp_path / "runs" / "20260101T000000.000Z-s1" / "checks.json").write_text("derived")
    first, second = tmp_path / "a.tar.xz", tmp_path / "b.tar.xz"
    pack(tmp_path / "runs", first)
    pack(tmp_path / "runs", second)
    assert first.read_bytes() == second.read_bytes()
    with tarfile.open(first) as archive:
        members = archive.getmembers()
    assert [m.name.split("/")[1] for m in members] == ["events.jsonl", "manifest.json", "schedule.json"]
    assert all((m.uid, m.gid, m.uname, m.gname, m.mtime) == (0, 0, "", "", 0) for m in members)
    assert len(unpack(first, tmp_path / "out")) == 1


@pytest.mark.parametrize(
    "extra",
    [
        {"cookie": "sid=abc"},  # a field nobody listed
        {"reason": "Bearer abc.def"},  # a listed field with something else in it
        {"idempotency_key": "sk_" + "test_51H8notARealKey"},
        {"bidder": "someone@example.com"},
    ],
)
def test_text_of_an_unexpected_shape_is_not_packed(tmp_path, extra):
    recording(tmp_path, **extra)
    with pytest.raises(Unreadable) as refused:
        pack(tmp_path / "runs", tmp_path / "a.tar.xz")
    # The refusal names the field, never the value.
    assert list(extra.values())[0] not in str(refused.value)


def test_a_refusal_by_the_limit_and_its_manifest_fields_are_packed(tmp_path):
    folder = recording(tmp_path, error_code="rate_limited")
    manifest = {
        "schema_version": 2,
        "target": {"auction_id": AUCTION},
        "harness_failures": ["generator fell behind: a send started 60ms late (limit 50ms)"],
        "results": {"refused": {"authorize": 3, "other": 1}, "other_calls": 2},
        "settings": {"provider_limit_per_s": 25, "check_wait_us": 600000000},
    }
    (folder / "manifest.json").write_text(json.dumps(manifest))
    pack(tmp_path / "runs", tmp_path / "a.tar.xz")


def comparison(**changes):
    document = {
        "system": "holdfast-ex",
        "condition": "limited",
        "round": 1,
        "seed": 1,
        "commits": {"bidstorm_commit": "a" * 40, "holdfast_commit": "b" * 40, "holdfast_ex_commit": "c" * 40},
        "tools": ["machine MacBookPro15,4, Intel(R) Core(TM) i5-8257U CPU @ 1.40GHz", "node v26.13.1"],
        "environment": [
            "BID_RATE_LIMIT=100000",
            "OTEL_EXPORTER_OTLP_ENDPOINT=",
            "DATABASE_URL=ecto://postgres:postgres@localhost:5434/holdfast_ex_dev",
            "NODE_COUNT=1",
        ],
    }
    return {**document, **changes}


def test_what_a_comparison_run_was_made_with_is_packed(tmp_path):
    folder = recording(tmp_path)
    (folder / "comparison.json").write_text(json.dumps(comparison()))
    pack(tmp_path / "runs", tmp_path / "a.tar.xz")
    with tarfile.open(tmp_path / "a.tar.xz") as archive:
        assert any(m.name.endswith("/comparison.json") for m in archive.getmembers())


@pytest.mark.parametrize(
    "change",
    [
        {"environment": ["STRIPE_SECRET_KEY=" + "sk_" + "test_abc"]},  # a variable nobody listed
        {"environment": ["DATABASE_URL=postgres://admin:hunter2@db.example.com/x"]},  # another database
        {"system": "somebody-else"},
        {"tools": ["note remember to rotate Bearer abc.def"]},
    ],
)
def test_a_comparison_file_with_anything_else_is_not_packed(tmp_path, change):
    folder = recording(tmp_path)
    (folder / "comparison.json").write_text(json.dumps(comparison(**change)))
    with pytest.raises(Unreadable):
        pack(tmp_path / "runs", tmp_path / "a.tar.xz")


@pytest.mark.parametrize(
    "key", [f"cancel:pi_fake_{'a1' * 16}:pQ6GyX5l9h5Qfigl", f"capture:pi_fake_{'0f' * 16}:QhRrdlRQuMrebJi"]
)
def test_the_keys_holdfast_ex_sends_are_packed(tmp_path, key):
    recording(tmp_path, idempotency_key=key)
    pack(tmp_path / "runs", tmp_path / "a.tar.xz")


def test_a_holdfast_ex_manifest_is_packed(tmp_path):
    folder = recording(tmp_path)
    manifest = {"schema_version": 2, "target": {"auction_id": AUCTION, "name": "holdfast-ex"}}
    (folder / "manifest.json").write_text(json.dumps(manifest))
    pack(tmp_path / "runs", tmp_path / "a.tar.xz")
