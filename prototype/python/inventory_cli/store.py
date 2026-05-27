from __future__ import annotations

import json
import sqlite3
from datetime import datetime, timezone
from pathlib import Path

from inventory_cli.filters import SearchFilters
from inventory_cli.models import Dealer, Listing, SavedSearch


SCHEMA = """
CREATE TABLE IF NOT EXISTS listings (
  vin TEXT PRIMARY KEY,
  make TEXT NOT NULL,
  model TEXT NOT NULL,
  trim TEXT,
  year INTEGER,
  dealer_name TEXT NOT NULL,
  dealer_city TEXT NOT NULL,
  dealer_state TEXT NOT NULL,
  price INTEGER,
  mileage INTEGER,
  source TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  payload TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_listings_state_model ON listings (dealer_state, make, model);
CREATE INDEX IF NOT EXISTS idx_listings_price ON listings (price);
CREATE INDEX IF NOT EXISTS idx_listings_mileage ON listings (mileage);

CREATE TABLE IF NOT EXISTS listing_snapshots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  vin TEXT NOT NULL,
  observed_at TEXT NOT NULL,
  price INTEGER,
  mileage INTEGER,
  source TEXT NOT NULL,
  payload TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_listing_snapshots_vin ON listing_snapshots (vin, observed_at);

CREATE TABLE IF NOT EXISTS saved_searches (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  filters TEXT NOT NULL,
  created_at TEXT NOT NULL,
  last_run_at TEXT
);
"""


class InventoryStore:
    def __init__(self, path: Path) -> None:
        self.path = path
        self.path.parent.mkdir(parents=True, exist_ok=True)
        self._init()

    def _connect(self) -> sqlite3.Connection:
        return sqlite3.connect(self.path)

    def _init(self) -> None:
        with self._connect() as conn:
            conn.executescript(SCHEMA)

    def upsert_many(self, listings: list[Listing]) -> None:
        with self._connect() as conn:
            conn.executemany(
                """
                INSERT INTO listings (
                  vin, make, model, trim, year, dealer_name, dealer_city, dealer_state,
                  price, mileage, source, last_seen_at, payload
                )
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                ON CONFLICT(vin) DO UPDATE SET
                  make=excluded.make,
                  model=excluded.model,
                  trim=excluded.trim,
                  year=excluded.year,
                  dealer_name=excluded.dealer_name,
                  dealer_city=excluded.dealer_city,
                  dealer_state=excluded.dealer_state,
                  price=excluded.price,
                  mileage=excluded.mileage,
                  source=excluded.source,
                  last_seen_at=excluded.last_seen_at,
                  payload=excluded.payload
                """,
                [
                    (
                        item.vin,
                        item.make,
                        item.model,
                        item.trim,
                        item.year,
                        item.dealer.name,
                        item.dealer.city,
                        item.dealer.state,
                        item.price,
                        item.mileage,
                        item.source,
                        item.last_seen_at.isoformat(),
                        item.model_dump_json(),
                    )
                    for item in listings
                ],
            )
            conn.executemany(
                """
                INSERT INTO listing_snapshots (
                  vin, observed_at, price, mileage, source, payload
                )
                VALUES (?, ?, ?, ?, ?, ?)
                """,
                [
                    (
                        item.vin,
                        item.last_seen_at.isoformat(),
                        item.price,
                        item.mileage,
                        item.source,
                        item.model_dump_json(),
                    )
                    for item in listings
                ],
            )

    def get_by_vin(self, vin: str) -> Listing | None:
        with self._connect() as conn:
            row = conn.execute("SELECT payload FROM listings WHERE vin = ?", (vin,)).fetchone()
        if not row:
            return None
        return Listing.model_validate(json.loads(row[0]))

    def search(self, filters: SearchFilters) -> list[Listing]:
        clauses: list[str] = []
        params: list[object] = []

        if filters.state:
            clauses.append("LOWER(dealer_state) = LOWER(?)")
            params.append(filters.state)
        if filters.make:
            clauses.append("LOWER(make) = LOWER(?)")
            params.append(filters.make)
        if filters.model:
            clauses.append("LOWER(model) LIKE LOWER(?)")
            params.append(f"%{filters.model}%")
        if filters.trim:
            clauses.append("LOWER(trim) LIKE LOWER(?)")
            params.append(f"%{filters.trim}%")
        if filters.year:
            clauses.append("year = ?")
            params.append(filters.year)
        if filters.min_price is not None:
            clauses.append("(price IS NOT NULL AND price >= ?)")
            params.append(filters.min_price)
        if filters.max_price is not None:
            clauses.append("(price IS NOT NULL AND price <= ?)")
            params.append(filters.max_price)
        if filters.max_mileage is not None:
            clauses.append("(mileage IS NOT NULL AND mileage <= ?)")
            params.append(filters.max_mileage)
        if filters.condition:
            clauses.append("json_extract(payload, '$.condition') = ?")
            params.append(filters.condition)

        where = f"WHERE {' AND '.join(clauses)}" if clauses else ""
        params.append(filters.limit)
        with self._connect() as conn:
            rows = conn.execute(
                f"SELECT payload FROM listings {where} ORDER BY last_seen_at DESC LIMIT ?",
                params,
            ).fetchall()
        return [Listing.model_validate(json.loads(row[0])) for row in rows]

    def list_dealers(self, filters: SearchFilters) -> list[Dealer]:
        listings = self.search(filters)
        dealers: dict[str, Dealer] = {}
        for listing in listings:
            dealers[listing.dealer.id] = listing.dealer
        return sorted(dealers.values(), key=lambda dealer: (dealer.state, dealer.city, dealer.name))

    def add_saved_search(self, name: str, filters: SearchFilters) -> SavedSearch:
        created_at = datetime.now(timezone.utc)
        with self._connect() as conn:
            cursor = conn.execute(
                """
                INSERT INTO saved_searches (name, filters, created_at)
                VALUES (?, ?, ?)
                """,
                (name, filters.model_dump_json(), created_at.isoformat()),
            )
            search_id = cursor.lastrowid
        return SavedSearch(id=search_id, name=name, filters=filters, created_at=created_at)

    def list_saved_searches(self) -> list[SavedSearch]:
        with self._connect() as conn:
            rows = conn.execute(
                """
                SELECT id, name, filters, created_at, last_run_at
                FROM saved_searches
                ORDER BY id
                """
            ).fetchall()
        return [self._saved_search_from_row(row) for row in rows]

    def get_saved_search(self, search_id: int) -> SavedSearch | None:
        with self._connect() as conn:
            row = conn.execute(
                """
                SELECT id, name, filters, created_at, last_run_at
                FROM saved_searches
                WHERE id = ?
                """,
                (search_id,),
            ).fetchone()
        return self._saved_search_from_row(row) if row else None

    def mark_saved_search_ran(self, search_id: int) -> None:
        with self._connect() as conn:
            conn.execute(
                "UPDATE saved_searches SET last_run_at = ? WHERE id = ?",
                (datetime.now(timezone.utc).isoformat(), search_id),
            )

    def snapshot_count(self, vin: str) -> int:
        with self._connect() as conn:
            row = conn.execute(
                "SELECT COUNT(*) FROM listing_snapshots WHERE vin = ?",
                (vin,),
            ).fetchone()
        return int(row[0])

    @staticmethod
    def _saved_search_from_row(row: sqlite3.Row | tuple) -> SavedSearch:
        return SavedSearch(
            id=row[0],
            name=row[1],
            filters=SearchFilters.model_validate(json.loads(row[2])),
            created_at=datetime.fromisoformat(row[3]),
            last_run_at=datetime.fromisoformat(row[4]) if row[4] else None,
        )
