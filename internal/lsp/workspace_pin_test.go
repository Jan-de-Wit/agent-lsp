package lsp_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blackwell-systems/agent-lsp/internal/lsp"
	"github.com/blackwell-systems/agent-lsp/internal/uri"
)

func TestStartAll_RejectsRootOutsideAllowed(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	if err := uri.SetAllowedRoot(allowed); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	m := lsp.NewMultiServerManager(nil)
	err := m.StartAll(context.Background(), outside)
	if err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("StartAll outside pin: %v", err)
	}
}

func TestStartAll_AllowsNestedRootInsidePin(t *testing.T) {
	allowed := t.TempDir()
	nested := filepath.Join(allowed, "web")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := uri.SetAllowedRoot(allowed); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	m := lsp.NewMultiServerManager(nil)
	if err := m.StartAll(context.Background(), nested); err != nil {
		t.Fatalf("nested root inside pin: %v", err)
	}
}

func TestNewPassiveClient_RejectsNonLoopback(t *testing.T) {
	_, err := lsp.NewPassiveClient("8.8.8.8:53")
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("want loopback rejection, got %v", err)
	}
	_, err = lsp.NewPassiveClient("example.com:80")
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("hostname: want loopback rejection, got %v", err)
	}
}
