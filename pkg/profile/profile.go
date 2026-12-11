// Package profile loads and creates claudeswap profile definitions.
package profile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ebarped/claudeswap/pkg/config"
	"go.yaml.in/yaml/v3"
)

// Profile is one YAML file under the profiles directory.
type Profile struct {
	Name        string `yaml:"-"`
	Path        string `yaml:"-"`
	Description string `yaml:"description"`
	// Plugins is the exact set of enabled plugins. nil (key absent) means
	// "inherit ~/.claude/settings.json"; an empty list disables every plugin.
	Plugins *[]string `yaml:"plugins"`
	// Skills is the exact set of enabled skills, from ~/.claude/skills or
	// from the claudeswap pool. nil (key absent) means "inherit": user skills
	// stay as they are and no pool skill is loaded.
	Skills *[]string `yaml:"skills"`
	// Model sets the model for sessions started with this profile.
	Model string `yaml:"model"`
	// MCPServers, when present, replaces every other MCP server
	// (--strict-mcp-config). An empty map means "no MCP servers".
	// Values like ${VAR} stay literal: claude expands them at launch, so
	// secrets never land in the generated files.
	MCPServers map[string]any `yaml:"mcpServers"`
	// MCPStrict false adds MCPServers to the user's servers and the
	// claude.ai connectors instead of replacing them. nil means true.
	MCPStrict *bool `yaml:"mcpStrict"`
	// Settings is merged as-is into the generated settings file.
	Settings map[string]any `yaml:"settings"`
	// ClaudeArgs are extra CLI flags passed to claude.
	ClaudeArgs []string `yaml:"claudeArgs"`
}

// StrictMCP reports whether MCPServers replace every other MCP server.
func (p *Profile) StrictMCP() bool { return p.MCPStrict == nil || *p.MCPStrict }

var nameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

var extensions = []string{".yaml", ".yml"}

// reserved are names `claudeswap <name>` would not reach: "none" and every
// subcommand (cmd tests keep this list in sync with the real commands).
var reserved = []string{
	config.NoneProfile, "use", "list", "ls", "current", "show", "new", "edit",
	"init", "run", "skills", "version", "help", "completion",
}

// ValidateName rejects names that are empty, reserved or unsafe as filenames.
func ValidateName(name string) error {
	if slices.Contains(reserved, name) {
		return fmt.Errorf("%q is reserved (it is a claudeswap command)", name)
	}
	if !nameRE.MatchString(name) {
		return fmt.Errorf("invalid profile name %q: use letters, digits, '.', '_' or '-'", name)
	}
	return nil
}

// Load reads the profile called name from dir.
func Load(dir, name string) (*Profile, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	for _, ext := range extensions {
		path := filepath.Join(dir, name+ext)
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		p := &Profile{}
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(p); err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("profile %q (%s): %w", name, path, err)
		}
		if err := emptyIfPresent(data, p); err != nil {
			return nil, fmt.Errorf("profile %q (%s): %w", name, path, err)
		}
		p.Name, p.Path = name, path
		return p, nil
	}
	return nil, fmt.Errorf("profile %q not found in %s", name, dir)
}

// emptyIfPresent turns a key written without value ("plugins:") into an
// empty list/map. YAML decodes it as null, which would otherwise mean
// "inherit", the opposite of what someone who deleted every item wants.
func emptyIfPresent(data []byte, p *Profile) error {
	var keys map[string]any
	if err := yaml.Unmarshal(data, &keys); err != nil {
		return err
	}
	if _, ok := keys["plugins"]; ok && p.Plugins == nil {
		p.Plugins = &[]string{}
	}
	if _, ok := keys["skills"]; ok && p.Skills == nil {
		p.Skills = &[]string{}
	}
	if _, ok := keys["mcpServers"]; ok && p.MCPServers == nil {
		p.MCPServers = map[string]any{}
	}
	return nil
}

// List loads every valid profile in dir, sorted by name. A missing dir is
// not an error. Files whose name is not a valid profile name are skipped.
func List(dir string) ([]*Profile, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Profile
	seen := map[string]bool{}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || !slices.Contains(extensions, ext) {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ext)
		if ValidateName(name) != nil || seen[name] {
			continue
		}
		seen[name] = true
		p, err := Load(dir, name)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b *Profile) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

const template = `# claudeswap profile: %s
# Docs: https://github.com/ebarped/claudeswap/blob/main/docs/profiles.md
description: ""

# Exact set of enabled plugins. Any other installed plugin is disabled.
# Delete every item (or write []) to disable all plugins.
# Remove the whole "plugins" key to inherit ~/.claude/settings.json.
plugins:
%s
# Exact set of enabled skills. Unlisted ones in ~/.claude/skills are turned off;
# listed ones from the claudeswap pool (~/.config/claudeswap/skills) are loaded.
# Remove the whole "skills" key to keep ~/.claude/skills as is.
skills:
%s
# model: opus

# Uncomment to use ONLY these MCP servers in this profile ({} = none).
# Add "mcpStrict: false" to keep your other servers and claude.ai connectors.
# ${VAR} is expanded by claude at launch (keep API keys out of the file).
# mcpServers:
#   github:
#     command: github-mcp-server
#     args: ["stdio"]

# Any other Claude Code setting, merged into the generated settings file.
# settings:
#   permissions:
#     allow: ["Bash(go test:*)"]

# Extra flags for the claude CLI.
# claudeArgs: []
`

// Template pre-fills a new profile.
type Template struct {
	Plugins    []string // enabled plugins (typically every known plugin)
	Skills     []string // enabled skills (typically every user skill)
	PoolSkills []string // suggested, commented out
}

// yamlList renders items as a YAML list body, plus commented suggestions.
func yamlList(items, suggested []string) string {
	var b strings.Builder
	if len(items) == 0 {
		b.WriteString("  []\n")
	}
	for _, it := range slices.Sorted(slices.Values(items)) {
		fmt.Fprintf(&b, "  - %s\n", it)
	}
	for _, it := range slices.Sorted(slices.Values(suggested)) {
		fmt.Fprintf(&b, "  # - %s\n", it)
	}
	return b.String()
}

// Create writes a commented template for a new profile and returns its path.
func Create(dir, name string, t Template) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	for _, ext := range extensions {
		if _, err := os.Stat(filepath.Join(dir, name+ext)); err == nil {
			return "", fmt.Errorf("profile %q already exists", name)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+".yaml")
	content := fmt.Sprintf(template, name, yamlList(t.Plugins, nil), yamlList(t.Skills, t.PoolSkills))
	return path, os.WriteFile(path, []byte(content), 0o644)
}
