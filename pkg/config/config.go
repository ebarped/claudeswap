// Package config resolves the directories claudeswap and Claude Code use.
package config

import "path/filepath"

// Environment variables understood by claudeswap.
const (
	// EnvProfile holds the active profile of the current shell.
	EnvProfile = "CLAUDE_PROFILE"
	// EnvResultFile is set by the shell integration: claudeswap writes the
	// selected profile there so the shell function can export it.
	EnvResultFile = "CLAUDESWAP_RESULT_FILE"
	// EnvHome overrides the claudeswap config directory.
	EnvHome = "CLAUDESWAP_HOME"
	// EnvClaudeBin overrides the claude binary used by `claudeswap run`.
	EnvClaudeBin = "CLAUDESWAP_CLAUDE_BIN"
	// EnvClaudeHome is Claude Code's own config dir override.
	EnvClaudeHome = "CLAUDE_CONFIG_DIR"
)

// NoneProfile is the reserved name that clears the active profile.
const NoneProfile = "none"

// Paths groups every directory claudeswap reads or writes.
type Paths struct {
	Home       string // claudeswap config dir
	Profiles   string // profile YAML files
	Generated  string // settings/mcp JSON generated per profile
	Skills     string // claudeswap skill pool, loaded only by profiles
	Last       string // last profile chosen; new shells start with it
	ClaudeHome string // Claude Code config dir (~/.claude)
	UserSkills string // Claude Code user skills (~/.claude/skills)
}

// Resolve computes the paths from the environment and the user's home dir.
func Resolve(getenv func(string) string, userHome string) Paths {
	home := getenv(EnvHome)
	if home == "" {
		base := getenv("XDG_CONFIG_HOME")
		if base == "" {
			base = filepath.Join(userHome, ".config")
		}
		home = filepath.Join(base, "claudeswap")
	}
	claudeHome := getenv(EnvClaudeHome)
	if claudeHome == "" {
		claudeHome = filepath.Join(userHome, ".claude")
	}
	return Paths{
		Home:       home,
		Profiles:   filepath.Join(home, "profiles"),
		Generated:  filepath.Join(home, "generated"),
		Skills:     filepath.Join(home, "skills"),
		Last:       filepath.Join(home, "last-profile"),
		ClaudeHome: claudeHome,
		UserSkills: filepath.Join(claudeHome, "skills"),
	}
}
