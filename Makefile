.PHONY: build build-mcp build-all test verify dry-run watch-proof auth-proof release-check release-snapshot clean prototype-test

CLI := bin/marketcheck-inventory-pp-cli
MCP := bin/marketcheck-inventory-pp-mcp

build:
	go build -o $(CLI) ./cmd/marketcheck-inventory-pp-cli

build-mcp:
	go build -o $(MCP) ./cmd/marketcheck-inventory-pp-mcp

build-all: build build-mcp

test:
	go test ./...

verify: test build-all dry-run watch-proof auth-proof

dry-run: build
	$(CLI) find --api-key test-key --zip 07030 --radius 100 --make Chevrolet --model Tahoe --rows 5 --dry-run --agent

watch-proof: build
	TMPHOME=$$(mktemp -d); \
	HOME=$$TMPHOME $(CLI) watch add --zip 07030 --radius 100 --make Chevrolet --model Tahoe --json; \
	HOME=$$TMPHOME $(CLI) watch list --json; \
	HOME=$$TMPHOME $(CLI) watch run 1 --api-key test-key --dry-run --agent

auth-proof: build
	TMPHOME=$$(mktemp -d); \
	HOME=$$TMPHOME $(CLI) auth setup --json; \
	HOME=$$TMPHOME $(CLI) auth set-token test-key --json; \
	HOME=$$TMPHOME $(CLI) doctor --json | grep '"auth": "configured"'

release-check:
	go run github.com/goreleaser/goreleaser/v2@latest check

release-snapshot:
	go run github.com/goreleaser/goreleaser/v2@latest release --snapshot --clean

prototype-test:
	cd prototype/python && python3 -m pytest -q && python3 -m ruff check .

clean:
	rm -rf bin/
