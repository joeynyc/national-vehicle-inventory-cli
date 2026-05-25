# MVP Plan

## Goal

Build a CLI that lets an agent or human search real dealer inventory by location and vehicle filters, then save results locally for follow-up analysis.

## Phase 1: New Jersey Chevrolet

- Provider integration for one normalized inventory API.
- Commands: `find`, `vin`, `dealers`, `watch add`, `watch run`.
- SQLite cache keyed by VIN.
- JSON output mode for agents.
- Table output mode for humans.
- Availability confidence with source and last-seen timestamps.

## Phase 2: National Chevrolet

- State and ZIP radius search across the USA.
- Dealer normalization and dedupe.
- Price movement tracking by VIN.
- Saved searches and alerts.

## Phase 3: Multi-Make Intelligence

- Add Ford, Toyota, Honda, GMC, Cadillac, Jeep, Ram, and luxury brands.
- Cross-source verification from API provider, OEM inventory, and dealer site.
- Deal scoring based on price, days listed, trim rarity, and distance.
