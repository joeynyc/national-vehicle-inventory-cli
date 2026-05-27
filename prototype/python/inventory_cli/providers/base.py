from __future__ import annotations

from abc import ABC, abstractmethod

from inventory_cli.filters import SearchFilters
from inventory_cli.models import Listing


class InventoryProvider(ABC):
    name: str

    @abstractmethod
    def search(self, filters: SearchFilters) -> list[Listing]:
        """Return active inventory listings matching the requested filters."""
