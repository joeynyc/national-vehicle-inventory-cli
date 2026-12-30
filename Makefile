.PHONY: build build-mcp build-all test lint verify dry-run watch-proof auth-proof install install-mcp clean

CLI := bin/autodev-inventory-pp-cli
MCP := bin/autodev-inventory-pp-mcp

# The proofs save a fake key and watches. Drop the variables that would point
# them at the real config, so they only ever touch their temporary HOME.
PROOF_CLI = env -u AUTODEV_INVENTORY_CONFIG -u AUTO_DEV_VEHICLE_TOKEN HOME=$$TMPHOME $(CLI)

build:
	go build -o $(CLI) ./cmd/autodev-inventory-pp-cli

build-mcp:
	go build -o $(MCP) ./cmd/autodev-inventory-pp-mcp

build-all: build build-mcp

test:
	go test ./...

lint:
	golangci-lint run

verify: test build-all dry-run watch-proof auth-proof

dry-run: build
	$(CLI) listings search-vehicle --zip 07030 --distance 100 --vehicle-make Chevrolet --vehicle-model Tahoe --limit 5 --dry-run --agent

watch-proof: build
	TMPHOME=$$(mktemp -d) && \
	$(PROOF_CLI) watch add --zip 07030 --distance 100 --make Chevrolet --model Tahoe --json && \
	$(PROOF_CLI) watch list --json && \
	$(PROOF_CLI) watch run 1 --dry-run --agent

auth-proof: build
	TMPHOME=$$(mktemp -d) && \
	$(PROOF_CLI) auth set-token test-key --json && \
	$(PROOF_CLI) auth status --no-color | grep 'Authenticated'

install:
	go install ./cmd/autodev-inventory-pp-cli

install-mcp:
	go install ./cmd/autodev-inventory-pp-mcp

clean:
	rm -rf bin/
