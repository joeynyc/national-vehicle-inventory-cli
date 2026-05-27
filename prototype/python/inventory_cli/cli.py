from __future__ import annotations

import json
from pathlib import Path
from typing import Annotated

import typer
from pydantic import ValidationError
from rich.console import Console
from rich.table import Table

from inventory_cli import __version__
from inventory_cli.filters import SearchFilters
from inventory_cli.models import Dealer, Listing, SavedSearch
from inventory_cli.providers.marketcheck import ProviderError
from inventory_cli.providers.registry import PROVIDER_NAMES, build_provider
from inventory_cli.store import InventoryStore

app = typer.Typer(help="National vehicle inventory intelligence CLI.")
watch_app = typer.Typer(help="Manage saved inventory searches.")
app.add_typer(watch_app, name="watch")

console = Console()


def _store(db: Path | None) -> InventoryStore:
    return InventoryStore(db or Path.home() / ".vehicle-inventory" / "inventory.sqlite3")


def _filters(
    *,
    state: str | None = None,
    zip_code: str | None = None,
    radius: int | None = None,
    make: str | None = "Chevrolet",
    model: str | None = None,
    trim: str | None = None,
    year: int | None = None,
    min_price: int | None = None,
    max_price: int | None = None,
    max_mileage: int | None = None,
    condition: str | None = None,
    limit: int = 25,
) -> SearchFilters:
    try:
        return SearchFilters(
            state=state,
            zip_code=zip_code,
            radius=radius,
            make=make,
            model=model,
            trim=trim,
            year=year,
            min_price=min_price,
            max_price=max_price,
            max_mileage=max_mileage,
            condition=condition,
            limit=limit,
        )
    except ValidationError as exc:
        console.print(f"Invalid filters: {exc.errors()[0]['msg']}")
        raise typer.Exit(code=2) from exc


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
    min_price: Annotated[int | None, typer.Option("--min-price", help="Minimum price.")] = None,
    max_price: Annotated[int | None, typer.Option("--max-price", help="Maximum price.")] = None,
    max_mileage: Annotated[int | None, typer.Option("--max-mileage", help="Maximum mileage.")] = None,
    condition: Annotated[
        str | None,
        typer.Option("--condition", help="Vehicle condition: new, used, certified, unknown."),
    ] = None,
    limit: Annotated[int, typer.Option("--limit", help="Maximum rows.")] = 25,
    output: Annotated[str, typer.Option("--format", help="Output format: table or json.")] = "table",
    provider: Annotated[
        str | None,
        typer.Option("--provider", help=f"Inventory provider: {', '.join(PROVIDER_NAMES)}."),
    ] = None,
    cached: Annotated[bool, typer.Option("--cached", help="Search only the local SQLite cache.")] = False,
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    filters = _filters(
        state=state,
        zip_code=zip_code,
        radius=radius,
        make=make,
        model=model,
        trim=trim,
        year=year,
        min_price=min_price,
        max_price=max_price,
        max_mileage=max_mileage,
        condition=condition,
        limit=limit,
    )
    store = _store(db)
    if cached:
        listings = store.search(filters)
    else:
        try:
            listings = build_provider(provider).search(filters)
        except (ProviderError, ValueError) as exc:
            console.print(str(exc))
            raise typer.Exit(code=2) from exc
        store.upsert_many(listings)
    _print_listings(listings, output)


@app.command()
def vin(
    vin_code: Annotated[str, typer.Argument(help="Vehicle VIN.")],
    output: Annotated[str, typer.Option("--format", help="Output format: table or json.")] = "table",
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    listing = _store(db).get_by_vin(vin_code)
    if not listing:
        console.print(f"No cached listing found for VIN {vin_code}. Run `inventory find` first.")
        raise typer.Exit(code=1)
    _print_listings([listing], output)


@app.command()
def dealers(
    state: Annotated[str | None, typer.Option("--state", help="Dealer state, e.g. NJ.")] = None,
    make: Annotated[str | None, typer.Option("--make", help="Vehicle make.")] = "Chevrolet",
    model: Annotated[str | None, typer.Option("--model", help="Vehicle model.")] = None,
    limit: Annotated[int, typer.Option("--limit", help="Maximum cached listings to inspect.")] = 500,
    output: Annotated[str, typer.Option("--format", help="Output format: table or json.")] = "table",
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    filters = _filters(state=state, make=make, model=model, limit=limit)
    _print_dealers(_store(db).list_dealers(filters), output)


@watch_app.command("add")
def watch_add(
    zip_code: Annotated[str, typer.Option("--zip", help="Search ZIP code.")],
    radius: Annotated[int, typer.Option("--radius", help="Radius in miles.")],
    name: Annotated[str | None, typer.Option("--name", help="Saved search name.")] = None,
    state: Annotated[str | None, typer.Option("--state", help="Dealer state, e.g. NJ.")] = None,
    make: Annotated[str, typer.Option("--make", help="Vehicle make.")] = "Chevrolet",
    model: Annotated[str | None, typer.Option("--model", help="Vehicle model.")] = None,
    trim: Annotated[str | None, typer.Option("--trim", help="Vehicle trim.")] = None,
    year: Annotated[int | None, typer.Option("--year", help="Model year.")] = None,
    min_price: Annotated[int | None, typer.Option("--min-price", help="Minimum price.")] = None,
    max_price: Annotated[int | None, typer.Option("--max-price", help="Maximum price.")] = None,
    max_mileage: Annotated[int | None, typer.Option("--max-mileage", help="Maximum mileage.")] = None,
    condition: Annotated[
        str | None,
        typer.Option("--condition", help="Vehicle condition: new, used, certified, unknown."),
    ] = None,
    limit: Annotated[int, typer.Option("--limit", help="Maximum rows.")] = 25,
    output: Annotated[str, typer.Option("--format", help="Output format: table or json.")] = "table",
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    filters = _filters(
        state=state,
        zip_code=zip_code,
        radius=radius,
        make=make,
        model=model,
        trim=trim,
        year=year,
        min_price=min_price,
        max_price=max_price,
        max_mileage=max_mileage,
        condition=condition,
        limit=limit,
    )
    saved = _store(db).add_saved_search(name or _watch_name(filters), filters)
    _print_saved_searches([saved], output)


@watch_app.command("list")
def watch_list(
    output: Annotated[str, typer.Option("--format", help="Output format: table or json.")] = "table",
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    _print_saved_searches(_store(db).list_saved_searches(), output)


@watch_app.command("run")
def watch_run(
    search_id: Annotated[int | None, typer.Argument(help="Saved search id.")] = None,
    provider: Annotated[
        str | None,
        typer.Option("--provider", help=f"Inventory provider: {', '.join(PROVIDER_NAMES)}."),
    ] = None,
    output: Annotated[str, typer.Option("--format", help="Output format: table or json.")] = "table",
    db: Annotated[Path | None, typer.Option("--db", help="SQLite database path.")] = None,
) -> None:
    store = _store(db)
    searches = [store.get_saved_search(search_id)] if search_id else store.list_saved_searches()
    searches = [search for search in searches if search is not None]
    if not searches:
        console.print("No saved searches found.")
        raise typer.Exit(code=1)

    all_listings: list[Listing] = []
    for search in searches:
        try:
            listings = build_provider(provider).search(search.filters)
        except (ProviderError, ValueError) as exc:
            console.print(str(exc))
            raise typer.Exit(code=2) from exc
        store.upsert_many(listings)
        if search.id is not None:
            store.mark_saved_search_ran(search.id)
        all_listings.extend(listings)
    _print_listings(all_listings, output)


def _watch_name(filters: SearchFilters) -> str:
    parts = [filters.make, filters.model, filters.trim, filters.zip_code or filters.state]
    return " ".join(str(part) for part in parts if part) or "inventory search"


def _print_listings(listings: list[Listing], output: str) -> None:
    if output == "json":
        console.print(json.dumps([item.model_dump(mode="json") for item in listings], indent=2))
        return
    if output != "table":
        console.print("Unsupported output format. Choose table or json.")
        raise typer.Exit(code=2)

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


def _print_dealers(dealers_list: list[Dealer], output: str) -> None:
    if output == "json":
        console.print(json.dumps([item.model_dump(mode="json") for item in dealers_list], indent=2))
        return
    if output != "table":
        console.print("Unsupported output format. Choose table or json.")
        raise typer.Exit(code=2)

    table = Table("ID", "Dealer", "City", "State", "ZIP", "Phone", "Website")
    for dealer in dealers_list:
        table.add_row(
            dealer.id,
            dealer.name,
            dealer.city,
            dealer.state,
            dealer.zip_code or "-",
            dealer.phone or "-",
            dealer.website or "-",
        )
    console.print(table)


def _print_saved_searches(searches: list[SavedSearch], output: str) -> None:
    if output == "json":
        console.print(json.dumps([item.model_dump(mode="json") for item in searches], indent=2))
        return
    if output != "table":
        console.print("Unsupported output format. Choose table or json.")
        raise typer.Exit(code=2)

    table = Table("ID", "Name", "Filters", "Created", "Last Run")
    for item in searches:
        table.add_row(
            str(item.id),
            item.name,
            item.filters.model_dump_json(exclude_none=True),
            item.created_at.isoformat(),
            item.last_run_at.isoformat() if item.last_run_at else "-",
        )
    console.print(table)
