from inventory_cli.filters import SearchFilters
from inventory_cli.providers.sample import SampleProvider


def test_sample_provider_filters_by_model() -> None:
    listings = SampleProvider().search(SearchFilters(state="NJ", model="Tahoe"))

    assert len(listings) == 1
    assert listings[0].model == "Tahoe"


def test_sample_provider_filters_by_price_and_mileage() -> None:
    listings = SampleProvider().search(
        SearchFilters(state="NJ", model="Silverado", max_price=55_000, max_mileage=10)
    )

    assert len(listings) == 1
    assert listings[0].model == "Silverado 1500"
