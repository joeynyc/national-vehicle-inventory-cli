from __future__ import annotations

import json
from pathlib import Path

import httpx
import pytest

from inventory_cli.filters import SearchFilters
from inventory_cli.providers.marketcheck import MarketCheckProvider, ProviderError


FIXTURES = Path(__file__).parent / "fixtures"


def test_marketcheck_provider_normalizes_listing_payload() -> None:
    payload = json.loads((FIXTURES / "marketcheck_active_search.json").read_text())
    listing = MarketCheckProvider(api_key="test")._listing_from_marketcheck(payload["listings"][0])

    assert listing.vin == "1GCUDEED0PZ000000"
    assert listing.price == 55_000
    assert listing.mileage == 125
    assert listing.dealer.name == "Example Chevrolet"
    assert listing.source == "marketcheck"
    assert listing.last_seen_at.isoformat() == "2026-05-20T12:00:00+00:00"


def test_marketcheck_provider_builds_documented_search_params() -> None:
    provider = MarketCheckProvider(api_key="test")

    params = provider._params(
        SearchFilters(
            zip_code="07030",
            radius=100,
            make="Chevrolet",
            model="Tahoe",
            min_price=50_000,
            max_price=75_000,
            max_mileage=5_000,
            condition="new",
            limit=10,
        )
    )

    assert params == {
        "api_key": "test",
        "rows": 10,
        "zip": "07030",
        "radius": 100,
        "make": "Chevrolet",
        "model": "Tahoe",
        "price_range": "50000-75000",
        "miles_range": "0-5000",
        "car_type": "new",
    }


def test_marketcheck_provider_caps_rows_at_documented_limit() -> None:
    params = MarketCheckProvider(api_key="test")._params(SearchFilters(make="Chevrolet", limit=500))

    assert params["rows"] == 50


def test_marketcheck_provider_search_parses_http_response(monkeypatch: pytest.MonkeyPatch) -> None:
    payload = json.loads((FIXTURES / "marketcheck_active_search.json").read_text())
    captured: dict[str, object] = {}
    original_client = httpx.Client

    def handler(request: httpx.Request) -> httpx.Response:
        captured["url"] = str(request.url)
        return httpx.Response(200, json=payload, request=request)

    monkeypatch.setattr(
        httpx,
        "Client",
        lambda timeout: original_client(transport=httpx.MockTransport(handler)),
    )

    listings = MarketCheckProvider(api_key="test", base_url="https://api.marketcheck.com/v2").search(
        SearchFilters(zip_code="07102", radius=50, make="Chevrolet", model="Silverado 1500")
    )

    assert len(listings) == 1
    assert listings[0].dealer.state == "NJ"
    assert "/search/car/active" in str(captured["url"])


def test_marketcheck_provider_requires_api_key() -> None:
    with pytest.raises(ProviderError, match="MARKETCHECK_API_KEY"):
        MarketCheckProvider(api_key="").search(SearchFilters(make="Chevrolet"))


def test_marketcheck_provider_reports_auth_errors(monkeypatch: pytest.MonkeyPatch) -> None:
    original_client = httpx.Client

    def handler(request: httpx.Request) -> httpx.Response:
        return httpx.Response(401, json={"message": "bad key"}, request=request)

    monkeypatch.setattr(
        httpx,
        "Client",
        lambda timeout: original_client(transport=httpx.MockTransport(handler)),
    )

    with pytest.raises(ProviderError, match="authentication failed"):
        MarketCheckProvider(api_key="bad").search(SearchFilters(make="Chevrolet"))
