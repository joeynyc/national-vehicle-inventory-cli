from __future__ import annotations

import os

from inventory_cli.providers.base import InventoryProvider
from inventory_cli.providers.marketcheck import MarketCheckProvider
from inventory_cli.providers.sample import SampleProvider


PROVIDER_NAMES = ("sample", "marketcheck")


def build_provider(name: str | None = None) -> InventoryProvider:
    provider_name = (name or os.getenv("INVENTORY_PROVIDER") or "sample").lower()
    if provider_name == "sample":
        return SampleProvider()
    if provider_name == "marketcheck":
        return MarketCheckProvider()
    supported = ", ".join(PROVIDER_NAMES)
    raise ValueError(f"Unsupported provider {provider_name!r}. Choose one of: {supported}.")
