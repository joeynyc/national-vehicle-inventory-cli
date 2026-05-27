# Printing Press Adoption

## Result

`cli-printing-press` is now the intended backbone for this project.

The existing Python/Typer CLI remains a working prototype and reference
implementation, but the production direction should be a generated Printing
Press CLI:

- Go/Cobra command surface
- MCP server from the same command tree
- agent-native `--agent`, `--json`, `--compact`, `--select`, `--dry-run`
- typed exit codes
- `doctor`, `agent-context`, `which`, `profile`, `feedback`
- local SQLite sync/search infrastructure

## Tooling Verified

Installed generator:

```bash
go install github.com/mvanhorn/cli-printing-press/v4/cmd/cli-printing-press@latest
```

Verified:

```bash
$(go env GOPATH)/bin/cli-printing-press --version
```

Output:

```text
cli-printing-press 4.16.0
```

## Generation Attempts

### Broad Docs Generation

Command:

```bash
cli-printing-press generate \
  --docs https://docs.marketcheck.com/docs/api/cars/inventory/inventory-search \
  --name marketcheck \
  --output /tmp/marketcheck-pp-cli \
  --spec-source docs \
  --json
```

Outcome:

- The docs scraper produced a generated tree.
- It selected unrelated MarketCheck batch/NeoVIN endpoints instead of the active
  vehicle inventory workflow.
- Validation failed because generated projects currently depend on
  `github.com/mvanhorn/agentcookie@v0.14.0-beta.1`, which was not reachable from
  this environment.

### Scoped OpenAPI Generation

To keep generation focused, this repo now includes a narrow OpenAPI seed:

```text
docs/marketcheck-openapi.yaml
```

Command:

```bash
cli-printing-press generate \
  --spec docs/marketcheck-openapi.yaml \
  --name marketcheck-inventory \
  --output /tmp/marketcheck-inventory-pp-cli \
  --spec-source official \
  --validate=false \
  --json
```

Output:

```text
Generated marketcheck-inventory at /tmp/marketcheck-inventory-pp-cli
```

The generated tree is now checked into this repo at:

```text
repo root
```

It contains the expected Printing Press artifacts:

- `cmd/marketcheck-inventory-pp-cli`
- `cmd/marketcheck-inventory-pp-mcp`
- `internal/cli`
- `internal/client`
- `internal/store`
- `README.md`
- `SKILL.md`
- `tools-manifest.json`
- `manifest.json`

## Local Verification

The generated tree originally referenced `github.com/mvanhorn/agentcookie`,
which was unavailable from this environment. That optional secrets-bus lookup
was removed from `internal/config/config.go`; credentials now resolve from
`MARKETCHECK_API_KEY` or the generated config file.

The generated tree is verified with:

```bash
cd /Users/joeyrodriguez/Projects/national-vehicle-inventory-cli
go mod tidy
go test ./...
go build -o bin/marketcheck-inventory-pp-cli ./cmd/marketcheck-inventory-pp-cli
go build -o bin/marketcheck-inventory-pp-mcp ./cmd/marketcheck-inventory-pp-mcp
```

Proof:

```text
ok   marketcheck-inventory-pp-cli/internal/cli
ok   marketcheck-inventory-pp-cli/internal/client
ok   marketcheck-inventory-pp-cli/internal/cliutil
ok   marketcheck-inventory-pp-cli/internal/mcp
ok   marketcheck-inventory-pp-cli/internal/mcp/cobratree
ok   marketcheck-inventory-pp-cli/internal/store
```

Dry-run proof:

```bash
bin/marketcheck-inventory-pp-cli \
  find \
  --api-key test-key \
  --zip 07030 \
  --radius 100 \
  --make Chevrolet \
  --model Tahoe \
  --rows 5 \
  --dry-run \
  --agent
```

Output included:

```text
GET https://api.marketcheck.com/v2/search/car/active
  ?api_key=test-key
  &make=Chevrolet
  &model=Tahoe
  &radius=100
  &rows=5
  &zip=07030
```

## Comparison With Python Prototype

The Python prototype already has useful domain work:

- MarketCheck parameter mapping
- response normalization into vehicle/dealer/listing fields
- JSON/table output
- SQLite latest-listing cache
- listing snapshots
- saved searches/watch commands
- fixture-backed tests

The generated Printing Press CLI has stronger platform infrastructure:

- MCP server
- command introspection via `agent-context`
- `doctor`
- profiles
- feedback capture
- delivery sinks
- data-source strategy flags
- broader SQLite sync/search scaffolding
- agent-friendly global flags and exit code discipline

## Ported Prototype Behavior

The generated tree has been patched with the first domain behaviors from the
Python prototype:

- `find` alias for the generated MarketCheck inventory command
- `vin <vin>` cached listing lookup
- `dealers` cached dealer listing
- `history <vin>` cached listing snapshots
- `watch add/list/run` saved searches backed by local JSON storage
- MarketCheck `listings` response unwrapping
- VIN as the cache key for inventory listings
- `MARKETCHECK_API_KEY` as the runtime credential environment variable
- quota-safe read controls: cache-first default reads, `--refresh`,
  `--offline`, and `--max-live-calls`
- MarketCheck-specific `auth setup` guidance and fixture-backed smoke tests
- GoReleaser packaging configuration plus `make release-check`

## Upstream Follow-Up

Local patch `remove-unavailable-agentcookie-integration` should be upstreamed to
CLI Printing Press. The generator emitted an optional secrets-bus dependency on
`github.com/mvanhorn/agentcookie@v0.14.0-beta.1`; that module was unreachable
from this environment, so this generated tree removes the integration and uses
`MARKETCHECK_API_KEY` or config-file credentials instead.

Before regenerating this CLI, check for an existing issue in
`mvanhorn/cli-printing-press` about optional `agentcookie` generation. If no
issue exists, open one with this summary:

```text
Generated CLIs should not hard-require unreachable optional agentcookie module
```

Then add the issue URL to `.printing-press-patches.json` under
`remove-unavailable-agentcookie-integration.upstream_issue`.

## Required Next Fixes

Remaining cleanup before deleting the Python prototype:

1. Decide whether `prototype/python/` stays as historical reference or is removed.
2. Attach the upstream `agentcookie` issue URL to `.printing-press-patches.json`
   after the issue exists.

## Recommendation

Use the Python implementation as a prototype/reference, not as the final
architecture. The next implementation step should be a generated
`marketcheck-inventory-pp-cli` tree checked into this repo or a sibling repo,
then patched with the six fixes above.
