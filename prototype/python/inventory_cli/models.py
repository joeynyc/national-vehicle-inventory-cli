from __future__ import annotations

from datetime import datetime, timezone
from typing import Literal

from pydantic import BaseModel, Field

from inventory_cli.filters import SearchFilters


Condition = Literal["new", "used", "certified", "unknown"]
AvailabilityConfidence = Literal["low", "medium", "high"]


class Dealer(BaseModel):
    id: str
    name: str
    city: str
    state: str
    zip_code: str | None = None
    phone: str | None = None
    website: str | None = None


class Listing(BaseModel):
    vin: str
    stock_number: str | None = None
    year: int | None = None
    make: str
    model: str
    trim: str | None = None
    condition: Condition = "unknown"
    price: int | None = None
    mileage: int | None = None
    exterior_color: str | None = None
    interior_color: str | None = None
    dealer: Dealer
    listing_url: str | None = None
    source: str
    availability_confidence: AvailabilityConfidence = "medium"
    last_seen_at: datetime = Field(default_factory=lambda: datetime.now(timezone.utc))


class SavedSearch(BaseModel):
    id: int | None = None
    name: str
    filters: SearchFilters
    created_at: datetime = Field(default_factory=lambda: datetime.now(timezone.utc))
    last_run_at: datetime | None = None
