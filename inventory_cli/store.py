from __future__ import annotations

import json
import sqlite3
from pathlib import Path

from inventory_cli.models import Listing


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

    def get_by_vin(self, vin: str) -> Listing | None:
        with self._connect() as conn:
            row = conn.execute("SELECT payload FROM listings WHERE vin = ?", (vin,)).fetchone()
        if not row:
            return None
        return Listing.model_validate(json.loads(row[0]))
