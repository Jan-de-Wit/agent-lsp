package lsp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateScopeConfig_RefusesSymlinkWrite(t *testing.T) {
	for _, tc := range []struct {
		lang string
		name string
	}{
		{"python", "pyrightconfig.json"},
		{"typescript", "tsconfig.json"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			root := t.TempDir()
			outside := filepath.Join(t.TempDir(), "escaped.json")
			if err := os.Symlink(outside, filepath.Join(root, tc.name)); err != nil {
				t.Fatal(err)
			}
			_, err := GenerateScopeConfig(root, tc.lang, []string{"."})
			if err == nil {
				t.Fatal("expected scope generation to refuse a symlinked config path")
			}
			if _, statErr := os.Lstat(outside); statErr == nil {
				t.Fatal("scope generation wrote through the symlink")
			}
		})
	}
}
