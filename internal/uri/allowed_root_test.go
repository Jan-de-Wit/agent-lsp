package uri

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfineToAllowedRoot_UnpinnedLeavesPath(t *testing.T) {
	ClearAllowedRoot()
	t.Cleanup(ClearAllowedRoot)

	got, err := ConfineToAllowedRoot("/tmp/anywhere")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/tmp/anywhere" {
		t.Fatalf("unpinned confine changed path: %q", got)
	}
}

func TestConfineToAllowedRoot_RejectsOutside(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := SetAllowedRoot(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ClearAllowedRoot)

	if _, err := ConfineToAllowedRoot(outside); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("want outside error, got %v", err)
	}

	nested := filepath.Join(root, "web")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ConfineToAllowedRoot(nested)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(nested)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("nested path = %q, want %q", got, want)
	}
}

func TestConfineToAllowedRoot_RejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	if err := SetAllowedRoot(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ClearAllowedRoot)

	if _, err := ConfineToAllowedRoot(link); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("symlink escape: want outside error, got %v", err)
	}
}

func TestPinAllowedRootFromEnv_UsesEnvThenCwd(t *testing.T) {
	ClearAllowedRoot()
	t.Cleanup(ClearAllowedRoot)

	root := t.TempDir()
	t.Setenv("AGENT_LSP_ALLOWED_ROOT", root)
	if err := PinAllowedRootFromEnv(); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if AllowedRoot() != want {
		t.Fatalf("AllowedRoot = %q, want %q", AllowedRoot(), want)
	}
	if os.Getenv("AGENT_LSP_ALLOWED_ROOT") != want {
		t.Fatalf("pin must publish the resolved root for child processes, got %q", os.Getenv("AGENT_LSP_ALLOWED_ROOT"))
	}
}

func TestValidatePath_FilesystemRootAcceptsDescendants(t *testing.T) {
	dir := t.TempDir()
	got, err := ValidatePath(dir, string(filepath.Separator))
	if err != nil {
		t.Fatalf("path under filesystem root rejected: %v", err)
	}
	if got == "" {
		t.Fatal("expected resolved path")
	}
}

func TestSetAllowedRoot_RejectsMissingDir(t *testing.T) {
	t.Cleanup(ClearAllowedRoot)
	if err := SetAllowedRoot(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected error for missing allowed root")
	}
}
