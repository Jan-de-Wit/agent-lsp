package lsp

import "testing"

func TestCacheAutoImportEnabled(t *testing.T) {
	t.Setenv("AGENT_LSP_AUTO_IMPORT_CACHE", "")
	if cacheAutoImportEnabled() {
		t.Fatal("cache auto-import must stay off unless explicitly enabled")
	}
	t.Setenv("AGENT_LSP_AUTO_IMPORT_CACHE", "1")
	if !cacheAutoImportEnabled() {
		t.Fatal("AGENT_LSP_AUTO_IMPORT_CACHE=1 should enable auto-import")
	}
}
