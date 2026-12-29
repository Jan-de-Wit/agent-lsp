package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blackwell-systems/agent-lsp/internal/lsp"
	"github.com/blackwell-systems/agent-lsp/internal/uri"
)

func TestFindGoMod_StopsAtAllowedRoot(t *testing.T) {
	parent := t.TempDir()
	if err := os.WriteFile(filepath.Join(parent, "go.mod"), []byte("module example.com/parent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(parent, "svc")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := uri.SetAllowedRoot(project); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	root, mod := findGoMod(project)
	if root != "" || mod != "" {
		t.Fatalf("findGoMod walked above the pin: root=%q mod=%q", root, mod)
	}
}

func TestFindTestFiles_RejectsTestsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "mod.py"), []byte("x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "test_secret.py"), []byte("SECRET = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "tests")); err != nil {
		t.Fatal(err)
	}

	result, err := FindTestFiles(context.Background(), root, "python", filepath.Join(root, "mod.py"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range result.TestFiles {
		if strings.Contains(f, "test_secret") {
			t.Fatalf("glob followed tests symlink outside the workspace: %v", result.TestFiles)
		}
	}
}

func TestHandleDetectChanges_RefusesParentGitRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	parent := t.TempDir()
	runGit(t, parent, "init")
	runGit(t, parent, "config", "user.email", "audit@example.com")
	runGit(t, parent, "config", "user.name", "audit")
	if err := os.WriteFile(filepath.Join(parent, "secret.go"), []byte("package secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, parent, "add", "secret.go")
	runGit(t, parent, "commit", "-m", "init")
	if err := os.WriteFile(filepath.Join(parent, "secret.go"), []byte("package secret\nconst leaked = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	project := filepath.Join(parent, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := uri.SetAllowedRoot(project); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(uri.ClearAllowedRoot)

	client := lsp.NewLSPClient("unused", nil)
	client.SetRootDirForTest(project)
	r, err := HandleDetectChanges(context.Background(), client, map[string]any{
		"workspace_root": project,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError {
		t.Fatalf("detect_changes used a parent git repository: %s", r.Content[0].Text)
	}
	if strings.Contains(r.Content[0].Text, "secret.go") {
		t.Fatalf("parent change leaked into the error: %s", r.Content[0].Text)
	}
}

func TestFilterChangedFiles_RejectsParentRelativePath(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(filepath.Dir(root), "outside.go")
	if err := os.WriteFile(outside, []byte("package outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(outside) })

	got := filterChangedFiles(root, []string{"../" + filepath.Base(outside)})
	if len(got) != 0 {
		t.Fatalf("parent-relative path escaped the workspace: %v", got)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=audit", "GIT_AUTHOR_EMAIL=audit@example.com", "GIT_COMMITTER_NAME=audit", "GIT_COMMITTER_EMAIL=audit@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
