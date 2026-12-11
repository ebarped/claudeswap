package launcher

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/ebarped/claudeswap/pkg/settings"
)

func TestArgs(t *testing.T) {
	p := &profile.Profile{Name: "dev", ClaudeArgs: []string{"--verbose"}}
	got := Args(p, settings.Files{Settings: "/g/dev.settings.json", MCP: "/g/dev.mcp.json"}, []string{"-p", "hola"})
	want := []string{
		"--settings", "/g/dev.settings.json",
		"--mcp-config", "/g/dev.mcp.json", "--strict-mcp-config",
		"--verbose",
		"-p", "hola",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
}

func TestArgsWithSkillsDir(t *testing.T) {
	got := Args(&profile.Profile{Name: "dev"}, settings.Files{Settings: "/s.json", SkillsDir: "/g/dev.x.skills"}, []string{"-p", "x"})
	want := []string{"--settings", "/s.json", "--add-dir", "/g/dev.x.skills", "-p", "x"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestArgsWithoutMCP(t *testing.T) {
	got := Args(&profile.Profile{Name: "dev"}, settings.Files{Settings: "/s.json"}, nil)
	if !slices.Equal(got, []string{"--settings", "/s.json"}) {
		t.Fatalf("got %v", got)
	}
}

func TestEnvSetsAndReplacesProfile(t *testing.T) {
	got := Env([]string{"A=1", "CLAUDE_PROFILE=old", "B=2"}, "dev")
	if !slices.Equal(got, []string{"A=1", "B=2", "CLAUDE_PROFILE=dev"}) {
		t.Fatalf("got %v", got)
	}
	got = Env([]string{"A=1", "CLAUDE_PROFILE=old"}, "")
	if !slices.Equal(got, []string{"A=1"}) {
		t.Fatalf("empty profile must unset the var, got %v", got)
	}
}

func TestClaudeBinOverride(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "claude")
	os.WriteFile(fake, []byte("#!/bin/sh\n"), 0o755)
	override := func(v string) func(string) string {
		return func(k string) string {
			if k == "CLAUDESWAP_CLAUDE_BIN" {
				return v
			}
			return ""
		}
	}
	bin, err := ClaudeBin(override(fake))
	if err != nil || bin != fake {
		t.Fatalf("got %q, %v", bin, err)
	}
	if _, err := ClaudeBin(override("/nonexistent/claude")); err == nil || !strings.Contains(err.Error(), "/nonexistent/claude") {
		t.Fatalf("a bad override must fail naming the path, got %v", err)
	}
}

func TestClaudeBinFromPath(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "claude")
	os.WriteFile(fake, []byte("#!/bin/sh\n"), 0o755)
	t.Setenv("PATH", dir)
	bin, err := ClaudeBin(os.Getenv)
	if err != nil || bin != fake {
		t.Fatalf("got %q, %v", bin, err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := ClaudeBin(os.Getenv); err == nil {
		t.Fatal("missing claude must fail")
	}
}

func TestClaudeBinOverrideByName(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "my-claude")
	os.WriteFile(fake, []byte("#!/bin/sh\n"), 0o755)
	t.Setenv("PATH", dir)
	bin, err := ClaudeBin(func(k string) string {
		if k == "CLAUDESWAP_CLAUDE_BIN" {
			return "my-claude"
		}
		return ""
	})
	if err != nil || bin != fake {
		t.Fatalf("got %q, %v", bin, err)
	}
}

// The Claude Code "local install" lives in ~/.claude/local/claude and is
// reached through an alias, not PATH.
func TestClaudeBinLocalInstallFallback(t *testing.T) {
	home := t.TempDir()
	local := filepath.Join(home, ".claude", "local", "claude")
	os.MkdirAll(filepath.Dir(local), 0o755)
	os.WriteFile(local, []byte("#!/bin/sh\n"), 0o755)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", home)
	bin, err := ClaudeBin(os.Getenv)
	if err != nil || bin != local {
		t.Fatalf("got %q, %v", bin, err)
	}
}

func TestArgsMCPAddedToUserServersWhenNotStrict(t *testing.T) {
	no := false
	p := &profile.Profile{Name: "dev", MCPStrict: &no}
	got := Args(p, settings.Files{Settings: "/s.json", MCP: "/m.json"}, nil)
	want := []string{"--settings", "/s.json", "--mcp-config", "/m.json"}
	if !slices.Equal(got, want) {
		t.Fatalf("mcpStrict: false must not pass --strict-mcp-config: %v", got)
	}
}
