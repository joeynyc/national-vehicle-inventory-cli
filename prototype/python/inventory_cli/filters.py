from __future__ import annotations

from typing import Literal

from pydantic import BaseModel, Field, model_validator


ConditionFilter = Literal["new", "used", "certified", "unknown"]


class SearchFilters(BaseModel):
    state: str | None = None
    zip_code: str | None = None
    radius: int | None = Field(default=None, ge=1)
    make: str | None = "Chevrolet"
    model: str | None = None
    trim: str | None = None
    year: int | None = Field(default=None, ge=1886)
    min_price: int | None = Field(default=None, ge=0)
    max_price: int | None = Field(default=None, ge=0)
    max_mileage: int | None = Field(default=None, ge=0)
    condition: ConditionFilter | None = None
    limit: int = Field(default=25, ge=1, le=500)

    @model_validator(mode="after")
    def validate_ranges(self) -> "SearchFilters":
        if self.radius is not None and not self.zip_code:
            raise ValueError("--radius requires --zip")
        if self.min_price is not None and self.max_price is not None:
            if self.min_price > self.max_price:
                raise ValueError("--min-price must be less than or equal to --max-price")
        return self
