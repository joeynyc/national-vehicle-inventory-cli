<div align="center">

# 🚘 National Vehicle Inventory CLI

**Search real U.S. dealer inventory from your terminal — built for humans and AI agents alike.**

Powered by the [Auto.dev](https://www.auto.dev/) Vehicle Listings API and its free tier,
so you can find cars by location, make, model, price, and mileage without spending a cent.

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Data: Auto.dev](https://img.shields.io/badge/data-Auto.dev-1f6feb.svg)](https://www.auto.dev/)
[![Free tier](https://img.shields.io/badge/free%20tier-1%2C000%20calls%2Fmo-2ea043.svg)](https://www.auto.dev/)
[![Agent-ready](https://img.shields.io/badge/agent--ready-MCP%20%7C%20JSON-8957e5.svg)](#use-with-ai-agents)

![National Vehicle Inventory CLI launch visual](docs/assets/national-vehicle-inventory-launch.png)

</div>

---

## Demo

[![National Vehicle Inventory CLI terminal demo](docs/assets/national-vehicle-inventory-demo.gif)](docs/assets/national-vehicle-inventory-demo-30fps.mp4)

[Watch the 30 fps MP4 demo](docs/assets/national-vehicle-inventory-demo-30fps.mp4)

The demo runs the CLI against a local Auto.dev-compatible endpoint so it shows the
real command flow without spending API quota or exposing credentials.

---

## What it does

```console
$ autodev-inventory-pp-cli listings search-vehicle \
    --zip 07030 --distance 100 --vehicle-make Chevrolet --vehicle-model Tahoe --limit 3

  1GNS6TKL1TR119960   2026 Chevrolet Tahoe   $89,486    1,757 mi   Faulkner Cadillac · PA
  1GNS6TKL4TR190375   2026 Chevrolet Tahoe   $88,551       35 mi   Performance Buick GMC · NJ
  1GNS6TKL6TR174338   2026 Chevrolet Tahoe   $89,416      613 mi   The Karl Chevrolet Co · CT
```

Search live dealer listings, look up a VIN, roll up the dealers in your area, track a
vehicle's price over time, and save searches you run again later — all from one binary,
with a local SQLite cache so repeat queries don't burn your API quota.

### Highlights

- 🆓 **Free to run** — Auto.dev's Starter tier gives 1,000 calls/month at no cost.
- 🤖 **Agent-native** — `--json`, `--select`, `--agent`, typed exit codes, and an MCP server. No prompts, ever.
- 💾 **Offline-first cache** — `sync` once, then query `vin`, `dealers`, and `history` with zero API calls.
- 📈 **Price history** — every sync snapshots listings by VIN so you can see what moved.
- 🛡️ **Quota-safe by design** — `sync` once, then `--data-source local` reads the cache for free; `--max-pages` bounds how much a sync pulls.

---

## Table of contents

- [Install](#install)
- [Demo](#demo)
- [Quick start](#quick-start)
- [Commands](#commands)
- [Inventory workflows](#inventory-workflows)
- [Output formats](#output-formats)
- [Use with AI agents](#use-with-ai-agents)
- [Quota-friendly reads](#quota-friendly-reads)
- [Configuration](#configuration)
- [Troubleshooting](#troubleshooting)
- [How it's built](#how-its-built)
- [License](#license)

---

## Install

Requires [Go 1.23+](https://go.dev/dl/). Build both binaries from source:

```bash
git clone https://github.com/joeynyc/national-vehicle-inventory-cli.git
cd national-vehicle-inventory-cli
make build-all       # -> bin/autodev-inventory-pp-cli and bin/autodev-inventory-pp-mcp
```

Then put `bin/` on your `PATH`, or run `make install` to drop the CLI in `$(go env GOPATH)/bin`.

> The examples below use the binary name `autodev-inventory-pp-cli`. If you haven't installed
> it to your `PATH`, prefix commands with `bin/`.

---

## Quick start

**1. Get a free API key** at [auto.dev](https://www.auto.dev/) (Starter plan, no card required).

**2. Store your credentials** — via env var:

```bash
export AUTO_DEV_VEHICLE_TOKEN="your-key-here"
```

…or save it to the config file:

```bash
autodev-inventory-pp-cli auth set-token your-key-here
```

**3. Check everything is wired up:**

```bash
autodev-inventory-pp-cli doctor
```

**4. Run your first search:**

```bash
autodev-inventory-pp-cli listings search-vehicle \
  --zip 07030 --distance 100 --vehicle-make Chevrolet --vehicle-model Tahoe --limit 5 --agent
```

---

## Commands

| Command | What it does |
|---|---|
| `listings search-vehicle` | Search active dealer listings by location, vehicle, price, mileage, condition (alias: `list`). |
| `listings get-by-vin` | Live lookup of a single listing by 17-char VIN. |
| `vin <vin>` | Show a **cached** listing by VIN (offline). |
| `dealers` | Roll up unique dealers from cached listings, filterable by make/model/state. |
| `history <vin>` | Price/availability snapshots for a VIN, captured over successive syncs. |
| `watch add\|list\|run` | Save searches and re-run them on demand. |
| `sync` | Pull listings into the local SQLite store for offline querying and search. |
| `analytics` | Aggregate queries over synced data. |
| `export` / `import` | Move synced data to/from JSONL. |
| `doctor` | Verify config, credentials, and API connectivity. |
| `auth` | Manage your Auto.dev token (`set-token`, `status`, `logout`). |
| `agent-context` / `which` | Machine-readable capability discovery for agents. |

Run `autodev-inventory-pp-cli <command> --help` for the full flag list of any command.

---

## Inventory workflows

```bash
# Search live dealer listings (the headline command)
autodev-inventory-pp-cli listings search-vehicle \
  --zip 07030 --distance 100 --vehicle-make Chevrolet --vehicle-model Tahoe --limit 20 --agent

# Hydrate the local cache once, then query it for free
autodev-inventory-pp-cli sync
autodev-inventory-pp-cli vin 1GNS6TKL1TR119960 --json       # cached listing by VIN
autodev-inventory-pp-cli dealers --make Chevrolet --json     # unique dealers
autodev-inventory-pp-cli history 1GNS6TKL1TR119960 --json    # price/availability over time

# Save a search and re-run it later
autodev-inventory-pp-cli watch add --zip 07030 --distance 100 --make Chevrolet --model Tahoe --json
autodev-inventory-pp-cli watch list --json
autodev-inventory-pp-cli watch run 1 --agent
```

---

## Output formats

```bash
# Human-readable table (default in a terminal; JSON when piped)
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet

# JSON for scripts and agents
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --json

# Narrow nested fields with dotted --select paths (best for agents — small payloads)
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --json \
  --select vin,vehicle.year,vehicle.make,vehicle.model,retailListing.price,retailListing.miles,retailListing.dealer,retailListing.state

# Preview the request without sending it
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --dry-run

# Agent mode: JSON + compact + no prompts + no color, in one flag
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --agent
```

> **Tip:** listing data is nested under `vehicle.*` and `retailListing.*`. Use `--select`
> with dotted paths for compact output — `--compact` keeps only flat top-level fields (like `vin`).

---

## Use with AI agents

This CLI is built for AI agent consumption:

- **Non-interactive** — never prompts; every input is a flag.
- **Pipeable** — `--json` to stdout, errors to stderr.
- **Filterable** — `--select` returns only the fields you ask for.
- **Previewable** — `--dry-run` shows the request without sending it.
- **Read-only** — it does not create, update, delete, or mutate remote data.
- **Discoverable** — `agent-context` and `which "<capability>"` describe the CLI to an agent at runtime.

Exit codes: `0` success · `2` usage · `3` not found · `4` auth · `5` API · `7` rate limited · `10` config.

### MCP server (Claude Desktop / Claude Code)

The repo also builds an MCP server (`autodev-inventory-pp-mcp`) that exposes every command as a tool.

```bash
make build-mcp        # -> bin/autodev-inventory-pp-mcp
```

Register it with Claude Code:

```bash
claude mcp add autodev-inventory "$(pwd)/bin/autodev-inventory-pp-mcp" -e AUTO_DEV_VEHICLE_TOKEN=your-key-here
```

Or add it to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "autodev-inventory": {
      "command": "/absolute/path/to/bin/autodev-inventory-pp-mcp",
      "env": { "AUTO_DEV_VEHICLE_TOKEN": "your-key-here" }
    }
  }
}
```

---

## Quota-friendly reads

The free Auto.dev tier is low-volume, so `sync` once and query the local cache for free:

| Flag | Effect |
|---|---|
| `--data-source local` | Read only from the local cache; never call the API. |
| `--data-source live` | Always call the API (no local fallback). |
| `--data-source auto` | Live with local fallback when the API is unreachable (default). |
| `--no-cache` | Bypass the on-disk HTTP response cache for this call. |

`sync --max-pages N` controls how many pages a sync pulls (default `5`); `--max-pages 0`
means unlimited. Each page requests up to `--limit` results — the API may return fewer
on lower tiers, and sync keeps paging (by the reported total) until the data is exhausted
or the page cap is hit. `listings search-vehicle --all` pages through every result for a
query (capped at 25 pages to protect the free tier) — prefer a narrow query when using it.

---

## Configuration

| | |
|---|---|
| **API key** | `AUTO_DEV_VEHICLE_TOKEN` env var, or `auth set-token` |
| **Config file** | `~/.config/autodev-inventory-pp-cli/config.toml` |
| **Local cache** | `~/.local/share/autodev-inventory-pp-cli/data.db` (SQLite) |
| **Base URL override** | `AUTODEV_INVENTORY_BASE_URL` (defaults to `https://api.auto.dev`) |

See [`.env.example`](.env.example) for a starting point.

---

## Troubleshooting

| Symptom | Fix |
|---|---|
| **Auth errors (exit 4)** | Run `doctor`; confirm `echo $AUTO_DEV_VEHICLE_TOKEN` is set, or re-run `auth set-token`. |
| **Empty results from `vin`/`dealers`/`history`** | Run `sync` first — these read the local cache. |
| **`dealers --state` returns fewer rows than expected** | Auto.dev sometimes omits `retailListing.state`; rows without it are skipped by the state filter. |
| **Rate limited (exit 7)** | You've hit the free-tier ceiling. Use `--data-source local` or wait for the monthly reset. |

---

## How it's built

Scaffolded with [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press) from an
OpenAPI seed ([`docs/autodev-openapi.yaml`](docs/autodev-openapi.yaml)), then extended with
hand-built inventory commands (`vin`, `dealers`, `history`, `watch`) and a per-VIN snapshot
store. Local customizations are tracked in
[`.printing-press-patches.json`](.printing-press-patches.json); see [`AGENTS.md`](AGENTS.md)
for the contributor contract.

Listing data comes from the [Auto.dev Vehicle Listings API](https://docs.auto.dev/v2/products/vehicle-listings).
This project is not affiliated with or endorsed by Auto.dev.

---

## License

[Apache-2.0](LICENSE) © Joey Rodriguez
