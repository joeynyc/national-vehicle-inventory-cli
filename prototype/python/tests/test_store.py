from __future__ import annotations

from pathlib import Path

from inventory_cli.filters import SearchFilters
from inventory_cli.providers.sample import SampleProvider
from inventory_cli.store import InventoryStore


def test_store_searches_cached_listings(tmp_path: Path) -> None:
    store = InventoryStore(tmp_path / "inventory.sqlite3")
    listings = SampleProvider().search(SearchFilters(state="NJ"))

    store.upsert_many(listings)
    cached = store.search(SearchFilters(state="NJ", model="Tahoe"))

    assert len(cached) == 1
    assert cached[0].vin == "1GNSKPKD0RR000001"


def test_store_records_snapshots_on_upsert(tmp_path: Path) -> None:
    store = InventoryStore(tmp_path / "inventory.sqlite3")
    listing = SampleProvider().search(SearchFilters(model="Tahoe"))[0]

    store.upsert_many([listing])
    store.upsert_many([listing])

    assert store.snapshot_count(listing.vin) == 2


def test_store_saves_searches(tmp_path: Path) -> None:
    store = InventoryStore(tmp_path / "inventory.sqlite3")
    filters = SearchFilters(zip_code="08540", radius=250, make="Chevrolet", model="Corvette")

    saved = store.add_saved_search("corvette watch", filters)
    loaded = store.get_saved_search(saved.id or 0)

    assert loaded is not None
    assert loaded.name == "corvette watch"
    assert loaded.filters.model == "Corvette"
