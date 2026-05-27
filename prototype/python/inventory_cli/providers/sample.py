from __future__ import annotations

from inventory_cli.filters import SearchFilters
from inventory_cli.models import Dealer, Listing
from inventory_cli.providers.base import InventoryProvider


class SampleProvider(InventoryProvider):
    name = "sample"

    def search(self, filters: SearchFilters) -> list[Listing]:
        listings = [
            Listing(
                vin="1GNSKPKD0RR000001",
                stock_number="NJ-TAHOE-001",
                year=2024,
                make="Chevrolet",
                model="Tahoe",
                trim="Z71",
                condition="new",
                price=68125,
                mileage=12,
                exterior_color="Summit White",
                dealer=Dealer(
                    id="sample-nj-chevy-1",
                    name="Sample Chevrolet of North Jersey",
                    city="Paramus",
                    state="NJ",
                    zip_code="07652",
                ),
                listing_url="https://example.com/inventory/1GNSKPKD0RR000001",
                source=self.name,
                availability_confidence="medium",
            ),
            Listing(
                vin="3GCUDDED0RG000002",
                stock_number="NJ-SILVERADO-001",
                year=2024,
                make="Chevrolet",
                model="Silverado 1500",
                trim="LT Trail Boss",
                condition="new",
                price=54890,
                mileage=7,
                exterior_color="Black",
                dealer=Dealer(
                    id="sample-nj-chevy-2",
                    name="Sample Chevrolet of Central Jersey",
                    city="Freehold",
                    state="NJ",
                    zip_code="07728",
                ),
                listing_url="https://example.com/inventory/3GCUDDED0RG000002",
                source=self.name,
                availability_confidence="medium",
            ),
        ]
        return [listing for listing in listings if _matches(listing, filters)][: filters.limit]


def _matches(listing: Listing, filters: SearchFilters) -> bool:
    if filters.state and listing.dealer.state.lower() != filters.state.lower():
        return False
    if filters.make and listing.make.lower() != filters.make.lower():
        return False
    if filters.model and filters.model.lower() not in listing.model.lower():
        return False
    if filters.trim and (not listing.trim or filters.trim.lower() not in listing.trim.lower()):
        return False
    if filters.year and listing.year != filters.year:
        return False
    if filters.max_price and listing.price and listing.price > filters.max_price:
        return False
    if filters.min_price and listing.price and listing.price < filters.min_price:
        return False
    if filters.max_mileage and listing.mileage and listing.mileage > filters.max_mileage:
        return False
    if filters.condition and listing.condition != filters.condition:
        return False
    return True
