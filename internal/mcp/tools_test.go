package mcp

import (
	"context"
	"path/filepath"
	"testing"

	"autodev-inventory-pp-cli/internal/store"
	mcplib "github.com/mark3labs/mcp-go/mcp"
)

func TestValidateReadOnlyQuery(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		wantErr bool
	}{
		{name: "select", query: "SELECT vin FROM resources"},
		{name: "cte", query: "WITH recent AS (SELECT 1) SELECT * FROM recent"},
		{name: "leading comments", query: "/* inspect */ -- safe\n SELECT 1;"},
		{name: "semicolon in string", query: "SELECT 'a;b'"},
		{name: "pragma write", query: "PRAGMA user_version=999", wantErr: true},
		{name: "comment disguised pragma", query: "/* inspect */ PRAGMA user_version=999", wantErr: true},
		{name: "attach", query: "ATTACH DATABASE '/tmp/other.db' AS other", wantErr: true},
		{name: "multi statement", query: "SELECT 1; ATTACH DATABASE '/tmp/other.db' AS other", wantErr: true},
		{name: "cte write", query: "WITH row AS (SELECT 1) DELETE FROM resources", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateReadOnlyQuery(tt.query)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateReadOnlyQuery() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestHandleSQLKeepsStoreReadOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".local", "share", "autodev-inventory-pp-cli", "data.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open() error = %v", err)
	}
	if err := db.Upsert("listings", "VIN1", []byte(`{"vin":"VIN1"}`)); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	request := func(query string) mcplib.CallToolRequest {
		return mcplib.CallToolRequest{Params: mcplib.CallToolParams{
			Name:      "sql",
			Arguments: map[string]any{"query": query},
		}}
	}

	result, err := handleSQL(context.Background(), request(`SELECT COUNT(*) AS count FROM resources`))
	if err != nil {
		t.Fatalf("handleSQL(SELECT) error = %v", err)
	}
	if result.IsError {
		t.Fatal("handleSQL(SELECT) returned a tool error")
	}

	result, err = handleSQL(context.Background(), request(`PRAGMA user_version=999`))
	if err != nil {
		t.Fatalf("handleSQL(PRAGMA) error = %v", err)
	}
	if !result.IsError {
		t.Fatal("handleSQL(PRAGMA write) succeeded")
	}
	result, err = handleSQL(context.Background(), request(`WITH candidate AS (SELECT 1) DELETE FROM resources`))
	if err != nil {
		t.Fatalf("handleSQL(CTE write) error = %v", err)
	}
	if !result.IsError {
		t.Fatal("handleSQL(CTE write) succeeded")
	}

	reopened, err := store.Open(path)
	if err != nil {
		t.Fatalf("store.Open() after rejected write error = %v", err)
	}
	defer reopened.Close()
	version, err := reopened.SchemaVersion()
	if err != nil {
		t.Fatalf("SchemaVersion() error = %v", err)
	}
	if version != store.StoreSchemaVersion {
		t.Fatalf("schema version = %d, want %d", version, store.StoreSchemaVersion)
	}
	var count int
	if err := reopened.DB().QueryRow(`SELECT COUNT(*) FROM resources`).Scan(&count); err != nil {
		t.Fatalf("count resources: %v", err)
	}
	if count != 1 {
		t.Fatalf("resource count = %d, want 1", count)
	}
}

func TestMCPClientMetersLiveCalls(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	c, err := newMCPClient()
	if err != nil {
		t.Fatalf("newMCPClient() error = %v", err)
	}
	if c.OnRequest == nil {
		t.Fatal("MCP client does not meter live requests into the quota ledger")
	}
}
