package uri

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Process-wide workspace pin. Empty means unpinned, which keeps library
// callers and unit tests that never start the binary on the historical
// "any existing directory" behaviour. The production binary always pins.
var (
	allowedRootMu sync.RWMutex
	allowedRoot   string
)

// AllowedRoot returns the pinned workspace root, or "" when unpinned.
func AllowedRoot() string {
	allowedRootMu.RLock()
	defer allowedRootMu.RUnlock()
	return allowedRoot
}

// SetAllowedRoot pins path confinement to root. root must be an existing
// directory. The stored value is the symlink-resolved absolute path.
func SetAllowedRoot(root string) error {
	if root == "" {
		ClearAllowedRoot()
		return nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("allowed root %q: %w", root, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("allowed root %q: %w", abs, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("allowed root %q is not a directory", abs)
	}
	resolved := abs
	if eval, evalErr := filepath.EvalSymlinks(abs); evalErr == nil {
		resolved = eval
	}
	allowedRootMu.Lock()
	allowedRoot = resolved
	allowedRootMu.Unlock()
	return nil
}

// ClearAllowedRoot removes the process pin. Tests use this to restore the
// unpinned state; the production binary never clears the pin after start.
func ClearAllowedRoot() {
	allowedRootMu.Lock()
	allowedRoot = ""
	allowedRootMu.Unlock()
}

// PinAllowedRootFromEnv pins AGENT_LSP_ALLOWED_ROOT when set, otherwise the
// process working directory. The resolved root is written back to the
// environment so child processes inherit the same pin.
func PinAllowedRootFromEnv() error {
	root := os.Getenv("AGENT_LSP_ALLOWED_ROOT")
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("allowed root: %w", err)
		}
		root = cwd
	}
	if err := SetAllowedRoot(root); err != nil {
		return err
	}
	return os.Setenv("AGENT_LSP_ALLOWED_ROOT", AllowedRoot())
}

// ConfineToAllowedRoot returns path unchanged when no root is pinned. When a
// pin is set, path must resolve inside that root (symlinks followed).
func ConfineToAllowedRoot(path string) (string, error) {
	root := AllowedRoot()
	if root == "" {
		return path, nil
	}
	return ValidatePath(path, root)
}
