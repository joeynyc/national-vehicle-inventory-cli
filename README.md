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

[![Terminal demo](docs/assets/national-vehicle-inventory-demo.gif)](docs/assets/national-vehicle-inventory-demo-30fps.mp4)

</div>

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
vehicle's price over time, and save searches you run again — all from one binary, with a
local SQLite cache so repeat queries don't burn your API quota.

- 🆓 **Free to run** — Auto.dev's Starter tier gives 1,000 calls/month at no cost.
- 🤖 **Agent-native** — `--json`, `--select`, `--agent`, typed exit codes, and an MCP server. No prompts, ever.
- 💾 **Cache-first** — `sync` once, then query `vin`, `dealers`, and `history` offline, for free.
- 📈 **Price history** — syncs record a snapshot by VIN whenever price or mileage changes, so you can see what moved.

---

## Install

**Prebuilt binaries** (macOS, Linux, Windows; amd64 and arm64) are attached to every
[GitHub release](https://github.com/joeynyc/national-vehicle-inventory-cli/releases) with a
`checksums.txt`. Download the archive for your platform, verify, and put both binaries on your `PATH`:

```bash
# example: macOS on Apple silicon
tar -xzf autodev-inventory-pp-cli_*_darwin_arm64.tar.gz
shasum -a 256 -c checksums.txt --ignore-missing
mv autodev-inventory-pp-cli autodev-inventory-pp-mcp /usr/local/bin/
autodev-inventory-pp-cli --version
```

**From source** requires [Go 1.23+](https://go.dev/dl/):

```bash
git clone https://github.com/joeynyc/national-vehicle-inventory-cli.git
cd national-vehicle-inventory-cli
make build-all       # -> bin/autodev-inventory-pp-cli and bin/autodev-inventory-pp-mcp
```

Put `bin/` on your `PATH`, or run `make install` to drop the CLI in `$(go env GOPATH)/bin`.
Examples below assume it's on your `PATH`; otherwise prefix commands with `bin/`.

---

## Quick start

```bash
# 1. Get a free key at https://www.auto.dev (Starter plan, no card), then store it:
export AUTO_DEV_VEHICLE_TOKEN="your-key-here"   # or: autodev-inventory-pp-cli auth set-token your-key-here
# (keep it out of shell history: printf '%s' "$KEY" | autodev-inventory-pp-cli auth set-token -)

# 2. Check auth + connectivity
autodev-inventory-pp-cli doctor

# 3. Run your first search
autodev-inventory-pp-cli listings search-vehicle \
  --zip 07030 --distance 100 --vehicle-make Chevrolet --vehicle-model Tahoe --limit 5 --agent
```

---

## Commands

| Command | What it does |
|---|---|
| `listings search-vehicle` | Search active dealer listings by location, vehicle, price, mileage, condition (alias: `list`). |
| `listings get-by-vin` | Live lookup of a single listing by 17-char VIN. |
| `vin <vin>` | Show a listing by VIN — cached first, one live lookup on a miss (`--data-source local` stays offline). |
| `dealers` | Roll up unique dealers from cached listings, filterable by make/model/state. |
| `history <vin>` | Price/mileage changes for a VIN, captured over successive syncs. |
| `watch add\|list\|run` | Save searches and re-run them on demand. |
| `sync` | Pull listings into the local SQLite store for offline querying and search. |
| `analytics` | Aggregate queries over synced data. |
| `export listings [vin]` | Export locally synced listings to JSONL or JSON without using API quota. |
| `doctor` | Verify config, credentials, and API connectivity. |
| `auth` | Manage your Auto.dev token (`set-token`, `status`, `logout`). |

Run `autodev-inventory-pp-cli <command> --help` for the full flag list of any command.

### Cache & saved searches

```bash
# Hydrate the local cache once, then query it for free
autodev-inventory-pp-cli sync
autodev-inventory-pp-cli vin 1GNS6TKL1TR119960 --json       # cached listing by VIN
autodev-inventory-pp-cli dealers --make Chevrolet --json     # unique dealers
autodev-inventory-pp-cli history 1GNS6TKL1TR119960 --json    # price/mileage changes over time

# Save a search and re-run it later
autodev-inventory-pp-cli watch add --zip 07030 --distance 100 --make Chevrolet --model Tahoe --json
autodev-inventory-pp-cli watch run 1 --agent
```

---

## Output formats

```bash
# JSON for scripts and agents (default is a human table in a terminal)
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --json

# Narrow nested fields with dotted --select paths (small payloads, best for agents)
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --json \
  --select vin,vehicle.year,vehicle.make,vehicle.model,retailListing.price,retailListing.miles,retailListing.dealer

# Preview the request without sending it
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --dry-run

# Agent mode: JSON + compact + no prompts + no color, in one flag
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --agent
```

> **Tip:** `--compact` (and therefore `--agent`) flattens each listing to what a buyer acts on:
> `vin, year, make, model, trim, price, miles, used, cpo, dealer, city, state, zip, vdp`.
> Raw listings nest under `vehicle.*` and `retailListing.*`; use `--json` without `--compact`
> for the full record, or `--select` with dotted paths to pick exact fields.

---

## Use with AI agents

- **Non-interactive** — never prompts; every input is a flag.
- **Pipeable** — `--json` to stdout, errors to stderr.
- **Filterable** — `--select` returns only the fields you ask for.
- **Previewable** — `--dry-run` shows the request without sending it.
- **Read-only** — it does not create, update, delete, or mutate remote data.
- **Discoverable** — `agent-context` and `which "<capability>"` describe the CLI at runtime.

Exit codes: `0` success · `1` other error · `2` usage · `3` not found · `4` auth · `5` API · `7` rate limited · `10` config.

### MCP server

The repo also builds an MCP server (`autodev-inventory-pp-mcp`) that exposes the supported CLI commands as tools.

```bash
make build-all        # the MCP server calls the CLI, so build both into bin/

# Claude Code:
claude mcp add autodev-inventory "$(pwd)/bin/autodev-inventory-pp-mcp" -e AUTO_DEV_VEHICLE_TOKEN=your-key-here
```

For Claude Desktop, add it under `mcpServers` in `claude_desktop_config.json` with the absolute
binary path and `AUTO_DEV_VEHICLE_TOKEN` in `env`.

---

## Quota-friendly reads

The free tier is low-volume, so `sync` once and read the local cache:

| Flag | Effect |
|---|---|
| `--data-source local` | Read only from the local cache; never call the API. |
| `--data-source live` | Always call the API (no local fallback, no reuse of a recent response). |
| `--data-source auto` | Live with local fallback when the API is unreachable (default). |
| `--no-cache` | Do not reuse a response from the last 5 minutes. |

Searches of the local cache apply the same filters, sort, and paging as the API. A ZIP radius cannot
be checked offline, so a search with `--zip` fails there instead of returning cars from anywhere.

`sync --max-pages N` bounds how many pages a sync pulls (default `5`; `0` = unlimited). Each page
requests up to 100 results; the API may return fewer on lower tiers, and sync keeps paging by
the reported total until exhausted or the cap is hit. `search-vehicle --all` pages through every
match for a query (capped at 25 pages) — prefer a narrow query.

**Quota ledger.** Every live request is counted in the local database. `doctor` shows month-to-date
usage against your plan's cap (`quota.calls / quota.limit / quota.remaining`), and live commands
print a one-time warning at 80%. The cap defaults to the Starter tier (1,000); on a larger plan
set `monthly_call_limit = 5000` in `config.toml`. The count covers this machine only — calls made
elsewhere with the same key are not visible to it.

---

## Configuration

| | |
|---|---|
| **API key** | `AUTO_DEV_VEHICLE_TOKEN` env var, or `auth set-token` (`auth set-token -` reads stdin) |
| **Config file** | `~/.config/autodev-inventory-pp-cli/config.toml` (written `0600`; `doctor` flags looser modes) |
| **Monthly cap** | `monthly_call_limit` in `config.toml` (default 1000) |
| **Local cache** | `~/.local/share/autodev-inventory-pp-cli/data.db` (SQLite) |
| **Base URL override** | `AUTODEV_INVENTORY_BASE_URL` (defaults to `https://api.auto.dev`) |

---

## Troubleshooting

| Symptom | Fix |
|---|---|
| **Auth errors (exit 4)** | Run `doctor`; confirm `$AUTO_DEV_VEHICLE_TOKEN` is set, or re-run `auth set-token`. |
| **Empty `vin`/`dealers`/`history`** | Run `sync` first — these read the local cache. |
| **`dealers --state` returns few rows** | Auto.dev sometimes omits `retailListing.state`; rows without it are skipped by the filter. |
| **Rate limited (exit 7)** | Free-tier ceiling hit. Check `doctor` → Quota; use `--data-source local` or wait for the monthly reset. |
| **`vin` says not found** | The VIN is not in the cache and not currently listed. Drop `--data-source local` to try a live lookup. |

## Support

Open an [issue](https://github.com/joeynyc/national-vehicle-inventory-cli/issues) and paste the
output of `autodev-inventory-pp-cli doctor --json` (it never prints your token) plus the failing
command with `--dry-run --agent`. Include the exit code. Releases follow semver; the CLI reports
its version with `--version`, and a database written by a newer release refuses to open in an
older binary rather than misreading it.

---

## Data use and attribution

Listing data comes from the [Auto.dev Vehicle Listings API](https://docs.auto.dev/v2/products/vehicle-listings)
under your own API key and Auto.dev's terms of service. This project is not affiliated with or
endorsed by Auto.dev. Prices, mileage, and availability are as reported by the listing source at
the time of the call and can be stale or wrong; they are research signals, not offers, and are not
a substitute for the dealer's own inventory system. Before redistributing data from this tool to
customers or third parties, confirm your Auto.dev plan and terms permit it.

The local cache (`~/.local/share/autodev-inventory-pp-cli/data.db`) and HTTP response cache
(`~/.cache/autodev-inventory-pp-cli/`) store listing data on disk, owner-only. Delete both to clear
it; `data.db` also holds the quota ledger.

## License

[Apache-2.0](LICENSE) © joeynyc.
