package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/blackwell-systems/agent-lsp/internal/uri"
)

func TestClampAutoInitRoot_KeepsInferredRootInsidePin(t *testing.T) {
	allowed := t.TempDir()
	nested := filepath.Join(allowed, "pkg")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := uri.SetAllowedRoot(allowed); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	got, err := clampAutoInitRoot(nested, filepath.Join(nested, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(nested)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("clamp = %q, want %q", got, want)
	}
}

func TestClampAutoInitRoot_ClampsParentWalkToPin(t *testing.T) {
	parent := t.TempDir()
	allowed := filepath.Join(parent, "project")
	if err := os.Mkdir(allowed, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := uri.SetAllowedRoot(allowed); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	got, err := clampAutoInitRoot(parent, filepath.Join(allowed, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(allowed)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("parent walk clamped to %q, want pin %q", got, want)
	}
}

func TestClampAutoInitRoot_RejectsFileOutsidePin(t *testing.T) {
	allowed := t.TempDir()
	outside := t.TempDir()
	if err := uri.SetAllowedRoot(allowed); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	if _, err := clampAutoInitRoot(outside, filepath.Join(outside, "main.go")); err == nil {
		t.Fatal("file outside pin must be rejected")
	}
}
