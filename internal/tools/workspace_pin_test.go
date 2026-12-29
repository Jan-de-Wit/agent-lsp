package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blackwell-systems/agent-lsp/internal/lsp"
	"github.com/blackwell-systems/agent-lsp/internal/session"
	"github.com/blackwell-systems/agent-lsp/internal/uri"
)

func pinAllowed(t *testing.T, root string) {
	t.Helper()
	if err := uri.SetAllowedRoot(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)
}

func TestHandleRunBuild_RejectsWorkspaceOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	pinAllowed(t, allowed)

	r, err := HandleRunBuild(context.Background(), map[string]any{
		"workspace_dir": outside,
		"language":      "go",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside workspace error, got %+v", r)
	}
}

func TestHandleRunTests_RejectsFlagPath(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(t.TempDir(), "pwned")
	r, err := HandleRunTests(context.Background(), map[string]any{
		"workspace_dir": dir,
		"language":      "go",
		"path":          "-exec=touch " + marker,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(strings.ToLower(r.Content[0].Text), "path") {
		t.Fatalf("want path rejection, got %+v", r)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("flag path executed and created marker")
	}
}

func TestHandleCreateSimulationSession_RejectsWorkspaceOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	pinAllowed(t, allowed)

	r, err := HandleCreateSimulationSession(context.Background(), session.NewSessionManager(nil), map[string]any{
		"workspace_root": outside,
		"language":       "go",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside workspace error, got %+v", r)
	}
}

func TestHandleDetectChanges_RejectsWorkspaceOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	if err := os.Mkdir(filepath.Join(outside, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	pinAllowed(t, allowed)

	client := lsp.NewLSPClient("unused", nil)
	client.SetRootDirForTest(allowed)
	r, err := HandleDetectChanges(context.Background(), client, map[string]any{
		"workspace_root": outside,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside workspace error, got %+v", r)
	}
}

func TestHandleAddWorkspaceFolder_RejectsPathOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	pinAllowed(t, allowed)

	client := lsp.NewLSPClient("unused", nil)
	client.SetRootDirForTest(allowed)
	r, err := HandleAddWorkspaceFolder(context.Background(), client, map[string]any{
		"path": outside,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside path error, got %+v", r)
	}
}

func TestHandleDetectLspServers_RejectsWorkspaceOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	pinAllowed(t, allowed)

	r, err := HandleDetectLspServers(context.Background(), nil, map[string]any{
		"workspace_dir": outside,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside workspace error, got %+v", r)
	}
}

func TestHandleGetTestsForFile_RejectsPathOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(outside, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pinAllowed(t, allowed)

	r, err := HandleGetTestsForFile(context.Background(), map[string]any{
		"file_path": outside,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside path error, got %+v", r)
	}
}

func TestHandleGetSymbolDocumentation_RejectsFlagSymbolAndOutsideFile(t *testing.T) {
	allowed := t.TempDir()
	outside := filepath.Join(t.TempDir(), "lib.rs")
	if err := os.WriteFile(outside, []byte("pub fn x() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pinAllowed(t, allowed)

	r, err := HandleGetSymbolDocumentation(context.Background(), map[string]any{
		"symbol":      "-C",
		"language_id": "go",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError {
		t.Fatalf("flag symbol should be rejected, got %+v", r)
	}

	r, err = HandleGetSymbolDocumentation(context.Background(), map[string]any{
		"symbol":      "x",
		"language_id": "rust",
		"file_path":   outside,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside file error, got %+v", r)
	}
}

func TestHandleDidChangeWatchedFiles_RejectsURIOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.go")
	if err := os.WriteFile(outside, []byte("package secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	client := lsp.NewLSPClient("unused", nil)
	client.SetRootDirForTest(root)

	r, err := HandleDidChangeWatchedFiles(context.Background(), client, map[string]any{
		"changes": []any{
			map[string]any{"uri": "file://" + outside, "type": float64(2)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside URI error, got %+v", r)
	}
}

func TestHandleStartLsp_RejectsRootOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	pinAllowed(t, allowed)

	r, err := HandleStartLsp(context.Background(), func() *lsp.LSPClient { return nil }, func(*lsp.LSPClient) {}, "unused", nil, map[string]any{
		"root_dir": outside,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError || !strings.Contains(r.Content[0].Text, "outside") {
		t.Fatalf("want outside root error, got %+v", r)
	}
}
