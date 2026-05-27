# MarketCheck Inventory CLI

Agent-first vehicle inventory CLI generated with
[CLI Printing Press](https://github.com/mvanhorn/cli-printing-press).

The root project is now the production Go/Cobra CLI plus MCP server. The older
Python/Typer implementation is preserved under `prototype/python/` as a
reference prototype.

## Quick Start

```bash
make build
bin/marketcheck-inventory-pp-cli --help
```

Run a safe dry-run search without sending a request:

```bash
bin/marketcheck-inventory-pp-cli find \
  --api-key test-key \
  --zip 07030 \
  --radius 100 \
  --make Chevrolet \
  --model Tahoe \
  --rows 5 \
  --dry-run \
  --agent
```

For real MarketCheck requests:

```bash
bin/marketcheck-inventory-pp-cli auth setup
bin/marketcheck-inventory-pp-cli auth set-token "<your-key>"
bin/marketcheck-inventory-pp-cli doctor --json
bin/marketcheck-inventory-pp-cli find --zip 07030 --radius 25 --make Chevrolet --model Tahoe --rows 5 --agent
```

To protect low-volume MarketCheck plans, reads are cache-first by default.
Use `--refresh` only when you intentionally want a live API call, `--offline`
to force cached/local data, and `--max-live-calls 0` in scripts that must not
spend quota.

## Commands

Core inventory commands:

```bash
bin/marketcheck-inventory-pp-cli find --zip 07030 --radius 100 --make Chevrolet --model Tahoe --agent
bin/marketcheck-inventory-pp-cli find --zip 07030 --radius 100 --make Chevrolet --model Tahoe --offline --agent
bin/marketcheck-inventory-pp-cli find --zip 07030 --radius 100 --make Chevrolet --model Tahoe --refresh --agent
bin/marketcheck-inventory-pp-cli vin 1GCUDEED0PZ000000 --json
bin/marketcheck-inventory-pp-cli dealers --state NJ --json
bin/marketcheck-inventory-pp-cli history 1GCUDEED0PZ000000 --json
bin/marketcheck-inventory-pp-cli watch add --zip 07030 --radius 100 --make Chevrolet --model Tahoe --json
bin/marketcheck-inventory-pp-cli watch run 1 --agent
```

Agent-native support:

```bash
bin/marketcheck-inventory-pp-cli agent-context --pretty
bin/marketcheck-inventory-pp-cli which "search Tahoe inventory"
```

MCP server:

```bash
make build-mcp
bin/marketcheck-inventory-pp-mcp -transport stdio
```

## Development

```bash
make test
make build-all
make verify
make release-check
```

`make verify` runs Go tests, builds the CLI and MCP binaries, proves the
MarketCheck dry-run path, proves auth setup/token storage, and proves watch
add/list/run. `make release-check` validates the GoReleaser packaging config;
`make release-snapshot` builds local release archives when you need artifact
proof.

## Project Notes

- Printing Press adoption details: `docs/PRINTING_PRESS_ADOPTION.md`
- OpenAPI seed used for generation: `docs/marketcheck-openapi.yaml`
- Original MVP notes: `docs/MVP.md`
- Python prototype: `prototype/python/`
