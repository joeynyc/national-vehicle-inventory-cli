---
name: pp-autodev-inventory
description: "Search and analyze Auto.dev vehicle listings with a quota-friendly local SQLite cache."
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata: '{"openclaw":{"requires":{"bins":["autodev-inventory-pp-cli"]},"install":[{"id":"go","kind":"shell","command":"tmp=$(mktemp -d) && git clone --depth 1 https://github.com/joeynyc/national-vehicle-inventory-cli.git \"$tmp/repo\" && cd \"$tmp/repo\" && make install","bins":["autodev-inventory-pp-cli"],"label":"Build and install from source"}]}}'
---

# Autodev Inventory — Printing Press CLI

Search U.S. dealer inventory through the Auto.dev Vehicle Listings API (free Starter tier: 1,000 calls/month) and query cached results locally.

## When Not to Use This CLI

Do not activate this CLI for requests that require creating, updating, deleting, publishing, commenting, upvoting, inviting, ordering, sending messages, booking, purchasing, or changing remote state. This printed CLI exposes read-only commands for inspection, export, sync, and analysis.

## Command Reference

Run `sync` once, then prefer the cached commands: they cost no API calls.

- `autodev-inventory-pp-cli vin|dealers|history|analytics|export` — read cached listings (`vin` does one live lookup on a miss).
- `autodev-inventory-pp-cli listings search-vehicle|get-by-vin`, `sync`, `watch run` — call the API. `watch add|list` manage saved searches.


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
autodev-inventory-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Auth Setup

Store your access token:

```bash
autodev-inventory-pp-cli auth set-token YOUR_TOKEN_HERE
# or, keeping the key out of shell history / process lists:
printf '%s' "$KEY" | autodev-inventory-pp-cli auth set-token -
```

Or set `AUTO_DEV_VEHICLE_TOKEN` as an environment variable.

Run `autodev-inventory-pp-cli doctor` to verify setup. Its `quota` section reports live calls used
this month against the plan cap (default 1,000 on Starter); prefer `--data-source local` when it
warns. Listing data is Auto.dev's, subject to their terms — treat prices and availability as
research signals, not offers.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  autodev-inventory-pp-cli listings get-by-vin 1GCUDEED0PZ000000 --agent --select vin,vehicle.make,retailListing.price
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag

### Response envelope

`listings` commands and `watch run` wrap output in a provenance envelope; other commands print the bare result:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal — piped/agent consumers get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
autodev-inventory-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
autodev-inventory-pp-cli feedback --stdin < notes.txt
autodev-inventory-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.autodev-inventory-pp-cli/feedback.jsonl`. They are never POSTed unless `AUTODEV_INVENTORY_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `AUTODEV_INVENTORY_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with an error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration.

```
autodev-inventory-pp-cli profile save briefing --json
autodev-inventory-pp-cli --profile briefing listings get-by-vin 1GCUDEED0PZ000000
autodev-inventory-pp-cli profile list --json
autodev-inventory-pp-cli profile show briefing
autodev-inventory-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `autodev-inventory-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → CLI installation
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## CLI Installation

1. Check Go is installed: `go version` (requires Go 1.23+)
2. Clone and install:
	```bash
	git clone https://github.com/joeynyc/national-vehicle-inventory-cli.git
	cd national-vehicle-inventory-cli
	make install
	```
3. Verify: `autodev-inventory-pp-cli --version`
4. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

## MCP Server Installation

1. From the cloned repository, install the MCP server:
	```bash
	make install install-mcp
   ```
2. Register with Claude Code:
   ```bash
   claude mcp add autodev-inventory-pp-mcp -- autodev-inventory-pp-mcp
   ```
3. Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which autodev-inventory-pp-cli`
   If not found, offer to install (see CLI Installation above).
2. Match the user query to the best command from the Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   autodev-inventory-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `autodev-inventory-pp-cli <command> --help`.
