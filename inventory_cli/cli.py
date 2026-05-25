from __future__ import annotations

from pathlib import Path
from typing import Annotated

import typer
from rich.console import Console
from rich.table import Table

from inventory_cli import __version__
from inventory_cli.filters import SearchFilters
from inventory_cli.providers.sample import SampleProvider
from inventory_cli.store import InventoryStore

app = typer.Typer(help="National vehicle inventory intelligence CLI.")
watch_app = typer.Typer(help="Manage saved inventory searches.")
app.add_typer(watch_app, name="watch")

console = Console()


def _store(db: Path | None) -> InventoryStore:
    return InventoryStore(db or Path.home() / ".vehicle-inventory" / "inventory.sqlite3")


def _provider() -> SampleProvider:
    return SampleProvider()


@app.callback()
def main(
    version: Annotated[bool, typer.Option("--version", help="Show version and exit.")] = False,
) -> None:
    if version:
        console.print(__version__)
        raise typer.Exit


@app.command()
def find(
    state: Annotated[str | None, typer.Option("--state", help="Dealer state, e.g. NJ.")] = None,
    zip_code: Annotated[str | None, typer.Option("--zip", help="Search ZIP code.")] = None,
    radius: Annotated[int | None, typer.Option("--radius", help="Radius in miles.")] = None,
    make: Annotated[str | None, typer.Option("--make", help="Vehicle make.")] = "Chevrolet",
    model: Annotated[str | None, typer.Option("--model", help="Vehicle model.")] = None,
    trim: Annotated[str | None, typer.Option("--trim", help="Vehicle trim.")] = None,
    year: Annotated[int | None, typer.Option("--year", help="Model year.")] = None,
    max_price: Annotated[int | None, typer.Option("--max-price", help="Maximum price.")] = None,
    limit: Annotated[int, typer.Option("--limit", help="Maximum rows.")] = 25,
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    filters = SearchFilters(
        state=state,
        zip_code=zip_code,
        radius=radius,
        make=make,
        model=model,
        trim=trim,
        year=year,
        max_price=max_price,
        limit=limit,
    )
    listings = _provider().search(filters)
    _store(db).upsert_many(listings)
    _print_listings(listings)


@app.command()
def vin(
    vin_code: Annotated[str, typer.Argument(help="Vehicle VIN.")],
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    listing = _store(db).get_by_vin(vin_code)
    if not listing:
        console.print(f"No cached listing found for VIN {vin_code}. Run `inventory find` first.")
        raise typer.Exit(code=1)
    _print_listings([listing])


@watch_app.command("add")
def watch_add(
    zip_code: Annotated[str, typer.Option("--zip", help="Search ZIP code.")],
    radius: Annotated[int, typer.Option("--radius", help="Radius in miles.")],
    make: Annotated[str, typer.Option("--make", help="Vehicle make.")] = "Chevrolet",
    model: Annotated[str | None, typer.Option("--model", help="Vehicle model.")] = None,
) -> None:
    console.print(
        {
            "status": "planned",
            "zip": zip_code,
            "radius": radius,
            "make": make,
            "model": model,
        }
    )


def _print_listings(listings: list) -> None:
    table = Table("VIN", "Vehicle", "Price", "Mileage", "Dealer", "Source", "Confidence")
    for item in listings:
        vehicle = " ".join(
            str(part) for part in [item.year, item.make, item.model, item.trim] if part
        )
        table.add_row(
            item.vin,
            vehicle,
            f"${item.price:,}" if item.price else "-",
            f"{item.mileage:,}" if item.mileage is not None else "-",
            f"{item.dealer.name} ({item.dealer.city}, {item.dealer.state})",
            item.source,
            item.availability_confidence,
        )
    console.print(table)
