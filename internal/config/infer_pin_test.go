package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/blackwell-systems/agent-lsp/internal/uri"
)

func TestInferWorkspaceRoot_StopsAtAllowedRoot(t *testing.T) {
	parent := t.TempDir()
	if err := os.WriteFile(filepath.Join(parent, "go.mod"), []byte("module example.com/parent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(parent, "svc")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(project, "main.go")
	if err := os.WriteFile(file, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := uri.SetAllowedRoot(project); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	root, lang, err := InferWorkspaceRoot(file)
	if err != nil {
		t.Fatal(err)
	}
	if root != "" || lang != "" {
		t.Fatalf("inference walked above the pin: root=%q lang=%q", root, lang)
	}
}
