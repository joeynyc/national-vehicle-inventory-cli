# Autodev Inventory CLI

OpenAPI seed for the National Vehicle Inventory CLI, targeting the Auto.dev Vehicle Listings API. Auto.dev returns real dealer inventory (price, mileage, dealer, VIN, specs) and has a genuinely usable free tier (1,000 calls/month, 20 results/page on Starter). Auth is a Bearer token in the Authorization header. This spec is scoped to active listing search and single-VIN lookup, the first production workflow for the CLI.

## Install

### Go

```
go install github.com/mvanhorn/printing-press-library/library/other/autodev-inventory/cmd/autodev-inventory-pp-cli@latest
```

### Binary

Download from [Releases](https://github.com/mvanhorn/printing-press-library/releases).

## Quick Start

### 1. Install

See [Install](#install) above.

### 2. Set Up Credentials

Get your access token from your API provider's developer portal, then store it:

```bash
autodev-inventory-pp-cli auth set-token YOUR_TOKEN_HERE
```

Or set it via environment variable:

```bash
export AUTO_DEV_VEHICLE_TOKEN="your-token-here"
```

### 3. Verify Setup

```bash
autodev-inventory-pp-cli doctor
```

This checks your configuration and credentials.

### 4. Try Your First Command

```bash
autodev-inventory-pp-cli listings get-by-vin mock-value
```

## Usage

Run `autodev-inventory-pp-cli --help` for the full command reference and flag list.

## Commands

### listings

Manage listings

- **`autodev-inventory-pp-cli listings get-by-vin`** - Fetch the active listing matching a specific 17-character VIN.
- **`autodev-inventory-pp-cli listings search-vehicle`** - Search active dealer vehicle listings by location, vehicle attributes, price, mileage, and condition. On the free Starter plan the API caps page size at 20 even if a larger limit is requested.


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
autodev-inventory-pp-cli listings get-by-vin mock-value

# JSON for scripting and agents
autodev-inventory-pp-cli listings get-by-vin mock-value --json

# Filter to specific fields
autodev-inventory-pp-cli listings get-by-vin mock-value --json --select id,name,status

# Dry run — show the request without sending
autodev-inventory-pp-cli listings get-by-vin mock-value --dry-run

# Agent mode — JSON + compact + no prompts in one flag
autodev-inventory-pp-cli listings get-by-vin mock-value --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Read-only by default** - this CLI does not create, update, delete, publish, send, or mutate remote resources
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Use with Claude Code

Install the focused skill — it auto-installs the CLI on first invocation:

```bash
npx skills add mvanhorn/printing-press-library/cli-skills/pp-autodev-inventory -g
```

Then invoke `/pp-autodev-inventory <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:

```bash
go install github.com/mvanhorn/printing-press-library/library/other/autodev-inventory/cmd/autodev-inventory-pp-mcp@latest
```

Then register it:

```bash
claude mcp add autodev-inventory autodev-inventory-pp-mcp -e AUTO_DEV_VEHICLE_TOKEN=<your-token>
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download [`autodev-inventory-pp-mcp-darwin-arm64.mcpb`](https://github.com/mvanhorn/printing-press-library/blob/main/library/other/autodev-inventory/build/autodev-inventory-pp-mcp-darwin-arm64.mcpb) from the public library.
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `AUTO_DEV_VEHICLE_TOKEN` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`); for other platforms, build a bundle with `printing-press bundle <cli-dir> --platform <os>/<arch>` or use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.

```bash
go install github.com/mvanhorn/printing-press-library/library/other/autodev-inventory/cmd/autodev-inventory-pp-mcp@latest
```

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "autodev-inventory": {
      "command": "autodev-inventory-pp-mcp",
      "env": {
        "AUTO_DEV_VEHICLE_TOKEN": "<your-key>"
      }
    }
  }
}
```

</details>

## Health Check

```bash
autodev-inventory-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/auto-dev-vehicle-pp-cli/config.toml`

Environment variables:
- `AUTO_DEV_VEHICLE_TOKEN`

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `autodev-inventory-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $AUTO_DEV_VEHICLE_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

## Inventory Commands (hand-built)

Beyond the generated `listings` commands, this CLI adds local inventory
workflows on top of the synced SQLite cache. These are not produced by the
generator — see `.printing-press-patches.json` (`domain-commands-autodev`).

```bash
# Search active dealer listings (the headline command)
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --distance 100 --vehicle-make Chevrolet --vehicle-model Tahoe --limit 20 --agent

# Cached lookups (run `sync` first to hydrate the local store)
autodev-inventory-pp-cli vin 1GCUDEED0PZ000000 --json
autodev-inventory-pp-cli dealers --state NJ --json
autodev-inventory-pp-cli history 1GCUDEED0PZ000000 --json   # price/availability snapshots over time

# Saved searches
autodev-inventory-pp-cli watch add --zip 07030 --distance 100 --make Chevrolet --model Tahoe --json
autodev-inventory-pp-cli watch list --json
autodev-inventory-pp-cli watch run 1 --dry-run --agent
```

Listing data is nested under `vehicle.*` and `retailListing.*`. For compact
agent output, use `--select` with dotted paths rather than `--compact` (which
keeps only flat top-level fields like `vin`):

```bash
autodev-inventory-pp-cli listings search-vehicle --zip 07030 --vehicle-make Chevrolet --vehicle-model Tahoe --limit 5 \
  --json --select vin,vehicle.year,vehicle.make,vehicle.model,retailListing.price,retailListing.miles,retailListing.dealer,retailListing.state
```

To protect the free Auto.dev tier (1,000 calls/month), reads honor `--offline`
(local cache only), `--refresh` (force a live call), and `--max-live-calls 0`
(block live calls in scripts).

---

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
