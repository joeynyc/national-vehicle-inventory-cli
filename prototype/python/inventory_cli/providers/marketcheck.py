from __future__ import annotations

import json
import os
from datetime import datetime, timezone
from typing import Any

import httpx
from pydantic import ValidationError

from inventory_cli.filters import SearchFilters
from inventory_cli.models import Dealer, Listing
from inventory_cli.providers.base import InventoryProvider


class ProviderError(RuntimeError):
    """Raised when a provider cannot return reliable inventory results."""


class MarketCheckProvider(InventoryProvider):
    name = "marketcheck"

    def __init__(
        self,
        api_key: str | None = None,
        base_url: str = "https://api.marketcheck.com/v2",
        timeout: float = 20.0,
    ) -> None:
        self.api_key = api_key or os.getenv("MARKETCHECK_API_KEY")
        self.base_url = base_url.rstrip("/")
        self.timeout = timeout

    def search(self, filters: SearchFilters) -> list[Listing]:
        if not self.api_key:
            raise ProviderError("MARKETCHECK_API_KEY is required when --provider marketcheck is used.")

        params = self._params(filters)
        with httpx.Client(timeout=self.timeout) as client:
            try:
                response = client.get(f"{self.base_url}/search/car/active", params=params)
                response.raise_for_status()
                payload = response.json()
            except httpx.HTTPStatusError as exc:
                raise ProviderError(_status_message(exc.response)) from exc
            except httpx.RequestError as exc:
                raise ProviderError(f"MarketCheck request failed: {exc}") from exc
            except json.JSONDecodeError as exc:
                raise ProviderError("MarketCheck returned a non-JSON response.") from exc

        listings = payload.get("listings")
        if listings is None:
            listings = payload.get("data", [])
        if not isinstance(listings, list):
            raise ProviderError("MarketCheck response did not include a listings array.")

        normalized: list[Listing] = []
        skipped = 0
        for item in listings:
            if not isinstance(item, dict):
                skipped += 1
                continue
            try:
                normalized.append(self._listing_from_marketcheck(item))
            except (KeyError, TypeError, ValueError, ValidationError):
                skipped += 1

        if skipped and not normalized:
            raise ProviderError("MarketCheck returned listings, but none matched the expected schema.")
        return normalized

    def _params(self, filters: SearchFilters) -> dict[str, object]:
        params: dict[str, object] = {
            "api_key": self.api_key or "",
            "rows": min(filters.limit, 50),
        }
        if filters.zip_code:
            params["zip"] = filters.zip_code
        if filters.radius:
            params["radius"] = filters.radius
        if filters.state:
            params["state"] = filters.state
        if filters.make:
            params["make"] = filters.make
        if filters.model:
            params["model"] = filters.model
        if filters.year:
            params["year"] = filters.year
        if filters.trim:
            params["trim"] = filters.trim
        if filters.min_price is not None or filters.max_price is not None:
            low = filters.min_price if filters.min_price is not None else ""
            high = filters.max_price if filters.max_price is not None else ""
            params["price_range"] = f"{low}-{high}"
        if filters.max_mileage is not None:
            params["miles_range"] = f"0-{filters.max_mileage}"
        if filters.condition:
            params["car_type"] = filters.condition
        return params

    def _listing_from_marketcheck(self, item: dict[str, Any]) -> Listing:
        dealer_data = item.get("dealer") or {}
        build = item.get("build") or {}

        dealer_id = str(
            dealer_data.get("id")
            or dealer_data.get("dealer_id")
            or dealer_data.get("name")
            or "marketcheck-unknown"
        )
        dealer = Dealer(
            id=dealer_id,
            name=str(dealer_data.get("name") or "Unknown dealer"),
            city=str(dealer_data.get("city") or ""),
            state=str(dealer_data.get("state") or ""),
            zip_code=dealer_data.get("zip") or dealer_data.get("zip_code"),
            phone=dealer_data.get("phone"),
            website=dealer_data.get("website"),
        )

        return Listing(
            vin=str(item["vin"]),
            stock_number=item.get("stock_no") or item.get("stock_number"),
            year=_int_or_none(build.get("year") or item.get("year")),
            make=str(build.get("make") or item.get("make") or ""),
            model=str(build.get("model") or item.get("model") or ""),
            trim=build.get("trim") or item.get("trim"),
            condition=_condition(item.get("inventory_type") or item.get("car_type")),
            price=_int_or_none(item.get("price")),
            mileage=_int_or_none(item.get("miles")),
            exterior_color=build.get("exterior_color") or item.get("exterior_color"),
            interior_color=build.get("interior_color") or item.get("interior_color"),
            dealer=dealer,
            listing_url=item.get("vdp_url") or item.get("listing_url"),
            source=self.name,
            availability_confidence="medium",
            last_seen_at=_datetime_or_now(item.get("last_seen_at_date") or item.get("last_seen_at")),
        )


def _int_or_none(value: object) -> int | None:
    if value in (None, ""):
        return None
    return int(float(str(value)))


def _condition(value: object) -> str:
    normalized = str(value or "unknown").lower()
    if normalized in {"new", "used", "certified"}:
        return normalized
    if normalized in {"cpo", "certified pre-owned"}:
        return "certified"
    return "unknown"


def _datetime_or_now(value: object) -> datetime:
    if value in (None, ""):
        return datetime.now(timezone.utc)
    if isinstance(value, int | float):
        return datetime.fromtimestamp(value, tz=timezone.utc)
    text = str(value)
    if text.isdigit():
        return datetime.fromtimestamp(int(text), tz=timezone.utc)
    if text.endswith("Z"):
        text = f"{text[:-1]}+00:00"
    return datetime.fromisoformat(text)


def _status_message(response: httpx.Response) -> str:
    if response.status_code in {401, 403}:
        return "MarketCheck authentication failed. Check MARKETCHECK_API_KEY."
    if response.status_code == 429:
        return "MarketCheck rate limit or quota was exceeded."
    if 500 <= response.status_code:
        return f"MarketCheck service error ({response.status_code})."
    return f"MarketCheck request failed with HTTP {response.status_code}."
