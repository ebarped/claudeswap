package profile

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestValidateName(t *testing.T) {
	for _, ok := range []string{"dev", "video-editor", "research_2", "a.b"} {
		if err := ValidateName(ok); err != nil {
			t.Errorf("%q should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "none", "../x", "a/b", "-x", ".hidden", "with space"} {
		if err := ValidateName(bad); err == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestLoadFull(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "dev.yaml", `
description: Go development
plugins:
  - gopls-lsp@claude-plugins-official
model: opus
mcpServers:
  github:
    command: gh-mcp
    args: ["--stdio"]
settings:
  permissions:
    allow: ["Bash(go test:*)"]
claudeArgs: ["--verbose"]
`)
	p, err := Load(dir, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "dev" || p.Description != "Go development" || p.Model != "opus" {
		t.Fatalf("unexpected profile: %+v", p)
	}
	if p.Plugins == nil || !slices.Equal(*p.Plugins, []string{"gopls-lsp@claude-plugins-official"}) {
		t.Fatalf("plugins = %v", p.Plugins)
	}
	gh, ok := p.MCPServers["github"].(map[string]any)
	if !ok || gh["command"] != "gh-mcp" {
		t.Fatalf("mcpServers = %#v", p.MCPServers)
	}
	perms, ok := p.Settings["permissions"].(map[string]any)
	if !ok || perms["allow"] == nil {
		t.Fatalf("settings = %#v", p.Settings)
	}
	if !slices.Equal(p.ClaudeArgs, []string{"--verbose"}) {
		t.Fatalf("claudeArgs = %v", p.ClaudeArgs)
	}
	if p.Path != filepath.Join(dir, "dev.yaml") {
		t.Fatalf("path = %q", p.Path)
	}
}

func TestLoadDistinguishesMissingAndEmptyPlugins(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "inherit.yaml", "description: no plugins key\n")
	write(t, dir, "bare.yaml", "plugins: []\n")

	p, err := Load(dir, "inherit")
	if err != nil {
		t.Fatal(err)
	}
	if p.Plugins != nil {
		t.Fatalf("missing plugins key must be nil (inherit), got %v", *p.Plugins)
	}

	p, err = Load(dir, "bare")
	if err != nil {
		t.Fatal(err)
	}
	if p.Plugins == nil || len(*p.Plugins) != 0 {
		t.Fatalf("plugins: [] must be an empty non-nil list, got %v", p.Plugins)
	}
}

func TestLoadAcceptsYmlExtension(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "alt.yml", "description: yml\n")
	p, err := Load(dir, "alt")
	if err != nil {
		t.Fatal(err)
	}
	if p.Description != "yml" {
		t.Fatalf("description = %q", p.Description)
	}
}

func TestLoadErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "broken.yaml", "plugins: [unclosed\n")
	write(t, dir, "unknown.yaml", "pluginz: []\n")

	if _, err := Load(dir, "missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing profile: err = %v", err)
	}
	if _, err := Load(dir, "broken"); err == nil {
		t.Fatal("broken yaml should fail")
	}
	if _, err := Load(dir, "unknown"); err == nil || !strings.Contains(err.Error(), "pluginz") {
		t.Fatalf("unknown field should fail and name it, err = %v", err)
	}
	if _, err := Load(dir, "../etc"); err == nil {
		t.Fatal("invalid name should fail")
	}
}

func TestList(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "zeta.yaml", "description: last\n")
	write(t, dir, "alpha.yml", "description: first\n")
	write(t, dir, "notes.txt", "ignored")
	write(t, dir, "bad name.yaml", "ignored: invalid name")
	if err := os.MkdirAll(filepath.Join(dir, "sub.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}

	ps, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range ps {
		names = append(names, p.Name)
	}
	if !slices.Equal(names, []string{"alpha", "zeta"}) {
		t.Fatalf("names = %v", names)
	}
	if ps[0].Description != "first" {
		t.Fatalf("description not loaded: %+v", ps[0])
	}
}

func TestListMissingDir(t *testing.T) {
	ps, err := List(filepath.Join(t.TempDir(), "nope"))
	if err != nil || len(ps) != 0 {
		t.Fatalf("missing dir should give empty list, got %v, %v", ps, err)
	}
}

func TestCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	path, err := Create(dir, "writer", Template{Plugins: []string{"b@m", "a@m"}, Skills: []string{"y", "x"}, PoolSkills: []string{"z"}})
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "writer.yaml") {
		t.Fatalf("path = %q", path)
	}
	p, err := Load(dir, "writer")
	if err != nil {
		t.Fatalf("template must be loadable: %v", err)
	}
	if p.Plugins == nil || !slices.Equal(*p.Plugins, []string{"a@m", "b@m"}) {
		t.Fatalf("template plugins = %v", p.Plugins)
	}
	// user skills enabled (same as today), pool skills offered as comments
	if p.Skills == nil || !slices.Equal(*p.Skills, []string{"x", "y"}) {
		t.Fatalf("template skills = %v", p.Skills)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), "# - z") {
		t.Fatalf("pool skills must be suggested as comments:\n%s", b)
	}
	if _, err := Create(dir, "writer", Template{}); err == nil {
		t.Fatal("creating an existing profile must fail")
	}
	if _, err := Create(dir, "none", Template{}); err == nil {
		t.Fatal("reserved name must fail")
	}
}

func TestExamplesAreValid(t *testing.T) {
	ps, err := List("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range ps {
		names = append(names, p.Name)
	}
	if !slices.Equal(names, []string{"developer", "researcher", "video-editor"}) {
		t.Fatalf("examples = %v", names)
	}
}

// "plugins:" with no items (what you get after deleting every line of the
// template) must mean "no plugins", not "inherit all".
func TestLoadNullListsMeanEmpty(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "p.yaml", "plugins:\nmcpServers:\nskills:\n")
	p, err := Load(dir, "p")
	if err != nil {
		t.Fatal(err)
	}
	if p.Plugins == nil || len(*p.Plugins) != 0 {
		t.Fatalf("plugins = %v", p.Plugins)
	}
	if p.MCPServers == nil || len(p.MCPServers) != 0 {
		t.Fatalf("mcpServers = %v", p.MCPServers)
	}
	if p.Skills == nil || len(*p.Skills) != 0 {
		t.Fatalf("skills = %v", p.Skills)
	}
}

func TestLoadSkills(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "s.yaml", "skills: [a, b]\n")
	write(t, dir, "inherit.yaml", "description: x\n")
	p, _ := Load(dir, "s")
	if p.Skills == nil || !slices.Equal(*p.Skills, []string{"a", "b"}) {
		t.Fatalf("skills = %v", p.Skills)
	}
	p, _ = Load(dir, "inherit")
	if p.Skills != nil {
		t.Fatal("missing skills key must be nil (inherit)")
	}
}

func TestReservedNames(t *testing.T) {
	for _, name := range []string{"none", "list", "use", "run", "help"} {
		if err := ValidateName(name); err == nil {
			t.Errorf("%q must be reserved", name)
		}
	}
}

func TestLoadMCPStrict(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "add.yaml", "mcpStrict: false\nmcpServers:\n  c7:\n    type: http\n    url: https://x\n    headers:\n      KEY: ${KEY}\n")
	write(t, dir, "only.yaml", "mcpServers: {}\n")
	p, err := Load(dir, "add")
	if err != nil {
		t.Fatal(err)
	}
	if p.StrictMCP() {
		t.Fatal("mcpStrict: false must add servers, not replace them")
	}
	h := p.MCPServers["c7"].(map[string]any)["headers"].(map[string]any)
	if h["KEY"] != "${KEY}" {
		t.Fatalf("env references must stay literal for claude to expand: %v", h)
	}
	if p, _ = Load(dir, "only"); !p.StrictMCP() {
		t.Fatal("mcpServers must be strict by default")
	}
}
