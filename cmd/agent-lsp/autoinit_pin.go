package main

import (
	"path/filepath"

	"github.com/blackwell-systems/agent-lsp/internal/uri"
)

// clampAutoInitRoot keeps auto-init inside the process workspace pin.
// A file outside the pin is refused. If inference walked above the pin
// (a parent go.mod or .git), the pin itself becomes the workspace root.
func clampAutoInitRoot(inferred, filePath string) (string, error) {
	if _, err := uri.ConfineToAllowedRoot(filePath); err != nil {
		return "", err
	}
	pin := uri.AllowedRoot()
	if pin == "" {
		return inferred, nil
	}
	if confined, err := uri.ConfineToAllowedRoot(inferred); err == nil {
		return confined, nil
	}
	// The inferred marker sits above the pin. Stay inside the pin; use the
	// file's directory only when it is still inside the pin and the pin
	// itself is not a usable directory root.
	if dir, err := uri.ConfineToAllowedRoot(filepath.Dir(filePath)); err == nil {
		if dir == pin || filepath.Dir(dir) == dir {
			return pin, nil
		}
	}
	return pin, nil
}
