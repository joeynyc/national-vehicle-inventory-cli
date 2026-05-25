from __future__ import annotations

from pydantic import BaseModel


class SearchFilters(BaseModel):
    state: str | None = None
    zip_code: str | None = None
    radius: int | None = None
    make: str | None = "Chevrolet"
    model: str | None = None
    trim: str | None = None
    year: int | None = None
    min_price: int | None = None
    max_price: int | None = None
    max_mileage: int | None = None
    condition: str | None = None
    limit: int = 25
