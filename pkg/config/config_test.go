package config

import (
	"path/filepath"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestResolveDefaults(t *testing.T) {
	p := Resolve(env(nil), "/home/u")
	want := Paths{
		Home:       "/home/u/.config/claudeswap",
		Profiles:   "/home/u/.config/claudeswap/profiles",
		Generated:  "/home/u/.config/claudeswap/generated",
		Skills:     "/home/u/.config/claudeswap/skills",
		Last:       "/home/u/.config/claudeswap/last-profile",
		ClaudeHome: "/home/u/.claude",
		UserSkills: "/home/u/.claude/skills",
	}
	if p != want {
		t.Fatalf("got %+v, want %+v", p, want)
	}
}

func TestResolveXDG(t *testing.T) {
	p := Resolve(env(map[string]string{"XDG_CONFIG_HOME": "/xdg"}), "/home/u")
	if p.Home != "/xdg/claudeswap" {
		t.Fatalf("home = %q", p.Home)
	}
}

func TestResolveOverrides(t *testing.T) {
	p := Resolve(env(map[string]string{
		EnvHome:           "/custom",
		"XDG_CONFIG_HOME": "/xdg",
		EnvClaudeHome:     "/claude-cfg",
	}), "/home/u")
	if p.Home != "/custom" || p.Profiles != filepath.Join("/custom", "profiles") || p.Generated != filepath.Join("/custom", "generated") {
		t.Fatalf("unexpected home paths: %+v", p)
	}
	if p.ClaudeHome != "/claude-cfg" || p.UserSkills != "/claude-cfg/skills" || p.Skills != "/custom/skills" {
		t.Fatalf("claude home = %q", p.ClaudeHome)
	}
}
