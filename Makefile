.PHONY: build build-mcp build-all test lint verify dry-run watch-proof auth-proof install install-mcp clean

CLI := bin/autodev-inventory-pp-cli
MCP := bin/autodev-inventory-pp-mcp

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
	TMPHOME=$$(mktemp -d); \
	HOME=$$TMPHOME $(CLI) watch add --zip 07030 --distance 100 --make Chevrolet --model Tahoe --json; \
	HOME=$$TMPHOME $(CLI) watch list --json; \
	HOME=$$TMPHOME $(CLI) watch run 1 --dry-run --agent

auth-proof: build
	TMPHOME=$$(mktemp -d); \
	HOME=$$TMPHOME $(CLI) auth set-token test-key --json; \
	HOME=$$TMPHOME $(CLI) auth status --no-color | grep 'Authenticated'

install:
	go install ./cmd/autodev-inventory-pp-cli

install-mcp:
	go install ./cmd/autodev-inventory-pp-mcp

clean:
	rm -rf bin/
