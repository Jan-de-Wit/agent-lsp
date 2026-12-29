package main_test

import (
	"os"
	"os/exec"
)

// pinIntegrationWorkspace lets end-to-end tests start_lsp on fixtures and
// temporary workspaces that sit outside the test process working directory.
// The production binary still pins to AGENT_LSP_ALLOWED_ROOT or cwd; these
// tests set the allowed root explicitly so the suite can keep using those
// fixtures. Call this after cmd.Env is fully assigned.
func pinIntegrationWorkspace(cmd *exec.Cmd) {
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	cmd.Env = append(cmd.Env, "AGENT_LSP_ALLOWED_ROOT=/")
}
