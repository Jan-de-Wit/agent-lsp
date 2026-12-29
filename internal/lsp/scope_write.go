package lsp

import (
	"fmt"
	"os"

	uripkg "github.com/blackwell-systems/agent-lsp/internal/uri"
)

// refuseSymlink rejects a path that is itself a symlink. os.Stat and
// os.WriteFile follow symlinks, so a dangling project link would otherwise
// create or overwrite the target outside the workspace.
func refuseSymlink(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("scope: refusing to write through symlink %s", path)
	}
	return nil
}

// writeScopeFile writes data to path only when path stays inside root and is
// not a symlink. The open uses O_NOFOLLOW where the platform supports it.
func writeScopeFile(root, path string, data []byte) error {
	if _, err := uripkg.ValidatePath(path, root); err != nil {
		return err
	}
	if _, err := uripkg.ConfineToAllowedRoot(path); err != nil {
		return err
	}
	if err := refuseSymlink(path); err != nil {
		return err
	}
	f, err := openScopeFile(path)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
