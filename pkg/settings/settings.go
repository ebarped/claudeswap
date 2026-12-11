// Package settings turns a profile into the files passed to claude.
package settings

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/ebarped/claudeswap/pkg/skills"
)

// Inventory is what exists on this machine for a profile to pick from.
type Inventory struct {
	Plugins []string       // known plugin ids
	Skills  []skills.Skill // user and pool skills
}

// Result is the generated content for one profile.
type Result struct {
	Settings []byte         // JSON for claude --settings
	MCP      []byte         // JSON for claude --mcp-config, nil when the profile has no mcpServers
	Skills   []skills.Skill // pool skills to expose through --add-dir
	Warnings []string       // non-fatal problems (e.g. a plugin that is not installed)
}

// Files are the on-disk paths of a written Result.
type Files struct {
	Settings  string
	MCP       string // empty when there is no MCP config
	SkillsDir string // dir for --add-dir holding .claude/skills; empty when no pool skills
}

// Build generates the settings for p. When the profile defines plugins, every
// known plugin outside that list is explicitly disabled, because claude merges
// --settings over the user settings key by key and an absent key would keep it
// enabled. Skills work the same way through skillOverrides.
func Build(p *profile.Profile, inv Inventory) (Result, error) {
	known := inv.Plugins
	var r Result
	out := maps.Clone(p.Settings)
	if out == nil {
		out = map[string]any{}
	}

	if p.Plugins != nil {
		enabled := map[string]bool{}
		for _, k := range known {
			enabled[k] = false
		}
		for _, want := range *p.Plugins {
			if !slices.Contains(known, want) {
				r.Warnings = append(r.Warnings, fmt.Sprintf("plugin %q is not installed; install it with `claude plugin install %s`", want, want))
			}
			enabled[want] = true
		}
		out["enabledPlugins"] = enabled
	}
	if p.Skills != nil {
		overrides := selectSkills(&r, *p.Skills, inv.Skills)
		if explicit, ok := out["skillOverrides"].(map[string]any); ok {
			for k, v := range explicit {
				overrides[k] = v // what the profile writes by hand wins
			}
		}
		if len(overrides) > 0 {
			out["skillOverrides"] = overrides
		}
	}
	if p.Model != "" {
		out["model"] = p.Model
	}

	var err error
	if r.Settings, err = json.MarshalIndent(out, "", "  "); err != nil {
		return r, fmt.Errorf("profile %q settings: %w", p.Name, err)
	}
	if p.MCPServers != nil {
		if r.MCP, err = json.MarshalIndent(map[string]any{"mcpServers": p.MCPServers}, "", "  "); err != nil {
			return r, fmt.Errorf("profile %q mcpServers: %w", p.Name, err)
		}
	}
	return r, nil
}

// selectSkills turns off every unlisted user skill and queues the listed pool
// skills for --add-dir. A name present in both places uses the user skill,
// which claude already loads.
func selectSkills(r *Result, want []string, available []skills.Skill) map[string]any {
	overrides := map[string]any{}
	bySource := map[skills.Source]map[string]skills.Skill{skills.User: {}, skills.Pool: {}}
	for _, s := range available {
		bySource[s.Source][s.Name] = s
		if s.Source == skills.User && !slices.Contains(want, s.Name) {
			overrides[s.Name] = "off"
		}
	}
	for _, name := range want {
		if _, ok := bySource[skills.User][name]; ok {
			continue
		}
		if s, ok := bySource[skills.Pool][name]; ok {
			r.Skills = append(r.Skills, s)
			continue
		}
		r.Warnings = append(r.Warnings, fmt.Sprintf("skill %q not found in ~/.claude/skills nor in the claudeswap skills dir", name))
	}
	return overrides
}

// Write stores r under dir as <name>.<hash>.settings.json and
// <name>.<hash>.mcp.json. Names depend on the content, so a file is never
// rewritten with different content: a running claude keeps the exact
// settings it started with even if the profile is edited and launched again.
// Files are written atomically so concurrent launches never read half a file.
func Write(dir, name string, r Result) (Files, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Files{}, err
	}
	var f Files
	var err error
	if f.Settings, err = writeContent(dir, name, "settings", r.Settings); err != nil {
		return Files{}, err
	}
	if r.MCP != nil {
		if f.MCP, err = writeContent(dir, name, "mcp", r.MCP); err != nil {
			return Files{}, err
		}
	}
	if len(r.Skills) > 0 {
		if f.SkillsDir, err = writeSkillsDir(dir, name, r.Skills); err != nil {
			return Files{}, err
		}
	}
	return f, nil
}

// writeSkillsDir builds <name>.<hash>.skills/.claude/skills/<skill> symlinks
// to the pool, the layout claude reads from an --add-dir directory. Like the
// other files it is content-addressed and never modified once created.
func writeSkillsDir(dir, name string, list []skills.Skill) (string, error) {
	var id strings.Builder
	for _, s := range list {
		fmt.Fprintf(&id, "%s=%s\n", s.Name, s.Dir)
	}
	sum := sha256.Sum256([]byte(id.String()))
	final := filepath.Join(dir, fmt.Sprintf("%s.%s.skills", name, hex.EncodeToString(sum[:])[:12]))
	if _, err := os.Stat(final); err == nil {
		return final, nil
	}
	tmp, err := os.MkdirTemp(dir, ".tmp-skills-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	inner := filepath.Join(tmp, ".claude", "skills")
	if err := os.MkdirAll(inner, 0o700); err != nil {
		return "", err
	}
	for _, s := range list {
		if err := os.Symlink(s.Dir, filepath.Join(inner, s.Name)); err != nil {
			return "", err
		}
	}
	if err := os.Rename(tmp, final); err != nil {
		if _, statErr := os.Stat(final); statErr == nil {
			return final, nil // a concurrent launch created it first
		}
		return "", err
	}
	return final, nil
}

func writeContent(dir, name, kind string, data []byte) (string, error) {
	sum := sha256.Sum256(data)
	path := filepath.Join(dir, fmt.Sprintf("%s.%s.%s.json", name, hex.EncodeToString(sum[:])[:12], kind))
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	return path, writeAtomic(path, data)
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
