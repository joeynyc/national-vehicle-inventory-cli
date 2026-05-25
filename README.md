# National Vehicle Inventory CLI

Agent-first CLI for vehicle inventory intelligence across the United States.

The first target market is Chevrolet dealer inventory in New Jersey. The data model is national from day one, so the same CLI can expand to every state, ZIP radius search, and eventually every major make.

## MVP

- Search active listings by state, ZIP code, radius, model, trim, year, price, mileage, and condition.
- Store listings locally in SQLite for fast agent queries and repeat analysis.
- Normalize dealer, vehicle, VIN, price, mileage, source, and last-seen fields.
- Keep provider integrations behind a small interface so MarketCheck, Auto.dev, OEM inventory, and dealer-site checks can be added without changing the CLI surface.
- Report availability as confidence, not certainty. Dealer inventory can lag, so listings should show source and `last_seen_at`.

## Commands

```bash
inventory find --state NJ --make Chevrolet --model Tahoe
inventory find --zip 07030 --radius 100 --make Chevrolet --model "Silverado 1500" --max-price 55000
inventory vin 1GCUDEED0PZ000000
inventory dealers --state NJ --make Chevrolet
inventory watch add --zip 08540 --radius 250 --make Chevrolet --model Corvette
```

## Development

```bash
python -m venv .venv
source .venv/bin/activate
pip install -e ".[dev]"
inventory --help
pytest
```

## Data Sources

The initial scaffold ships with a local sample provider so the CLI can be developed and tested without API keys. Production providers should implement `InventoryProvider` in `inventory_cli/providers/base.py`.

Likely provider order:

1. MarketCheck or Auto.dev for normalized national inventory.
2. Chevrolet official inventory as a second-source validator.
3. Dealer website checks for high-confidence availability.
