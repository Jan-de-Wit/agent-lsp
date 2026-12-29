package lsp

import (
	"fmt"
	"net"
	"os"
)

// requireLoopbackAddr rejects passive-mode TCP targets that are not a loopback
// address. Hostnames other than "localhost" are refused without a DNS lookup
// so a tool argument cannot be used as an SSRF probe.
func requireLoopbackAddr(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("passive connect address %q is not loopback: %w", addr, err)
	}
	if host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("passive connect address %q is not loopback", addr)
}

// cacheAutoImportEnabled reports whether start-up may load
// .agent-lsp/cache.db.gz from the workspace. Off unless the host sets
// AGENT_LSP_AUTO_IMPORT_CACHE=1, so a repository cannot feed the cache
// unsolicited entries.
func cacheAutoImportEnabled() bool {
	return os.Getenv("AGENT_LSP_AUTO_IMPORT_CACHE") == "1"
}
