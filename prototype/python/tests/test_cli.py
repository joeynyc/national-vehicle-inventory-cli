from __future__ import annotations

import json
from pathlib import Path

from typer.testing import CliRunner

from inventory_cli.cli import app


runner = CliRunner()


def test_find_json_output_and_vin_lookup(tmp_path: Path) -> None:
    db = tmp_path / "inventory.sqlite3"
    result = runner.invoke(
        app,
        [
            "find",
            "--state",
            "NJ",
            "--model",
            "Tahoe",
            "--format",
            "json",
            "--db",
            str(db),
        ],
    )

    assert result.exit_code == 0, result.output
    listings = json.loads(result.output)
    assert listings[0]["vin"] == "1GNSKPKD0RR000001"

    vin_result = runner.invoke(
        app,
        ["vin", "1GNSKPKD0RR000001", "--format", "json", "--db", str(db)],
    )

    assert vin_result.exit_code == 0, vin_result.output
    assert json.loads(vin_result.output)[0]["model"] == "Tahoe"


def test_cached_search_and_dealers(tmp_path: Path) -> None:
    db = tmp_path / "inventory.sqlite3"
    runner.invoke(app, ["find", "--state", "NJ", "--db", str(db)])

    cached = runner.invoke(
        app,
        ["find", "--cached", "--model", "Silverado", "--format", "json", "--db", str(db)],
    )
    dealers = runner.invoke(
        app,
        ["dealers", "--state", "NJ", "--format", "json", "--db", str(db)],
    )

    assert cached.exit_code == 0, cached.output
    assert json.loads(cached.output)[0]["model"] == "Silverado 1500"
    assert dealers.exit_code == 0, dealers.output
    assert len(json.loads(dealers.output)) == 2


def test_watch_add_list_and_run(tmp_path: Path) -> None:
    db = tmp_path / "inventory.sqlite3"
    add_result = runner.invoke(
        app,
        [
            "watch",
            "add",
            "--zip",
            "08540",
            "--radius",
            "250",
            "--model",
            "Tahoe",
            "--format",
            "json",
            "--db",
            str(db),
        ],
    )
    list_result = runner.invoke(app, ["watch", "list", "--format", "json", "--db", str(db)])
    run_result = runner.invoke(app, ["watch", "run", "1", "--format", "json", "--db", str(db)])

    assert add_result.exit_code == 0, add_result.output
    assert json.loads(add_result.output)[0]["filters"]["model"] == "Tahoe"
    assert list_result.exit_code == 0, list_result.output
    assert json.loads(list_result.output)[0]["id"] == 1
    assert run_result.exit_code == 0, run_result.output
    assert json.loads(run_result.output)[0]["model"] == "Tahoe"


def test_invalid_filters_return_error() -> None:
    result = runner.invoke(app, ["find", "--radius", "100"])

    assert result.exit_code == 2
    assert "radius" in result.output
