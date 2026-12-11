// Package launcher builds the claude command line for a profile.
package launcher

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ebarped/claudeswap/pkg/config"
	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/ebarped/claudeswap/pkg/settings"
)

// Args returns the claude arguments: profile flags first, user args last so
// the user can still override anything on the command line.
func Args(p *profile.Profile, f settings.Files, userArgs []string) []string {
	args := []string{"--settings", f.Settings}
	if f.MCP != "" {
		args = append(args, "--mcp-config", f.MCP)
		if p.StrictMCP() {
			args = append(args, "--strict-mcp-config")
		}
	}
	if f.SkillsDir != "" {
		args = append(args, "--add-dir", f.SkillsDir)
	}
	args = append(args, p.ClaudeArgs...)
	return append(args, userArgs...)
}

// Env returns environ with CLAUDE_PROFILE set to name (removed when empty),
// so statuslines and hooks inside claude can see the active profile.
func Env(environ []string, name string) []string {
	prefix := config.EnvProfile + "="
	out := make([]string, 0, len(environ)+1)
	for _, kv := range environ {
		if !strings.HasPrefix(kv, prefix) {
			out = append(out, kv)
		}
	}
	if name != "" {
		out = append(out, prefix+name)
	}
	return out
}

// ClaudeBin finds the claude executable, in order: $CLAUDESWAP_CLAUDE_BIN
// (a path or a name looked up in PATH), claude in PATH, and Claude Code's
// local install (~/.claude/local/claude, normally reached through an alias).
func ClaudeBin(getenv func(string) string) (string, error) {
	if bin := getenv(config.EnvClaudeBin); bin != "" {
		path, err := exec.LookPath(bin)
		if err != nil {
			return "", fmt.Errorf("%s=%q: %w", config.EnvClaudeBin, bin, err)
		}
		return path, nil
	}
	if path, err := exec.LookPath("claude"); err == nil {
		return path, nil
	}
	if home := getenv("HOME"); home != "" {
		local := filepath.Join(home, ".claude", "local", "claude")
		if st, err := os.Stat(local); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return local, nil
		}
	}
	return "", fmt.Errorf("claude not found in PATH nor in ~/.claude/local (set %s)", config.EnvClaudeBin)
}
