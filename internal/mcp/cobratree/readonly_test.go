package cobratree

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
)

func TestReadOnlyToolsCannotDeliver(t *testing.T) {
	dir := t.TempDir()
	ran := filepath.Join(dir, "ran")
	fakeCLI := filepath.Join(dir, "cli")
	if err := os.WriteFile(fakeCLI, []byte("#!/bin/sh\ntouch '"+ran+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	root := &cobra.Command{Use: "root"}
	root.PersistentFlags().String("deliver", "", "sink")
	noop := func(*cobra.Command, []string) {}
	root.AddCommand(
		&cobra.Command{Use: "reader", Run: noop, Annotations: map[string]string{ReadOnlyAnnotation: "true"}},
		&cobra.Command{Use: "writer", Run: noop},
	)
	s := server.NewMCPServer("test", "0")
	RegisterAll(s, root, func() (string, error) { return fakeCLI, nil })

	call := func(tool string, args map[string]any) bool {
		t.Helper()
		_ = os.Remove(ran)
		req := mcplib.CallToolRequest{Params: mcplib.CallToolParams{Name: tool, Arguments: args}}
		if _, err := s.GetTool(tool).Handler(context.Background(), req); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(ran)
		return err == nil
	}
	for _, args := range []map[string]any{
		{"deliver": "file:x"}, {"deliver=file:x": true}, {"args": "--deliver file:x"}, {"args": "--deliver=file:x"},
	} {
		if call("reader", args) {
			t.Errorf("read-only tool ran with %v", args)
		}
	}
	if !call("reader", nil) || !call("writer", map[string]any{"deliver": "file:x"}) {
		t.Error("allowed calls did not run")
	}
	if _, ok := s.GetTool("reader").Tool.InputSchema.Properties["deliver"]; ok {
		t.Error("read-only tool still advertises deliver")
	}
	if _, ok := s.GetTool("writer").Tool.InputSchema.Properties["deliver"]; !ok {
		t.Error("other tools must keep deliver")
	}
}
