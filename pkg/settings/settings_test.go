package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/ebarped/claudeswap/pkg/skills"
)

func inv(plugins ...string) Inventory { return Inventory{Plugins: plugins} }

func decode(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("invalid json %s: %v", b, err)
	}
	return m
}

func plugins(list ...string) *[]string { return &list }

func TestBuildInheritsPluginsWhenNil(t *testing.T) {
	r, err := Build(&profile.Profile{Name: "x", Model: "sonnet"}, inv("a@m"))
	if err != nil {
		t.Fatal(err)
	}
	m := decode(t, r.Settings)
	if _, ok := m["enabledPlugins"]; ok {
		t.Fatalf("enabledPlugins must not be set when plugins is nil: %v", m)
	}
	if m["model"] != "sonnet" {
		t.Fatalf("model = %v", m["model"])
	}
	if r.MCP != nil {
		t.Fatalf("no mcp expected, got %s", r.MCP)
	}
}

func TestBuildDisablesEveryKnownPluginNotInProfile(t *testing.T) {
	r, err := Build(&profile.Profile{Name: "x", Plugins: plugins("a@m")}, inv("a@m", "b@m", "c@m"))
	if err != nil {
		t.Fatal(err)
	}
	ep := decode(t, r.Settings)["enabledPlugins"].(map[string]any)
	want := map[string]bool{"a@m": true, "b@m": false, "c@m": false}
	if len(ep) != len(want) {
		t.Fatalf("enabledPlugins = %v", ep)
	}
	for k, v := range want {
		if ep[k] != v {
			t.Fatalf("enabledPlugins[%s] = %v, want %v", k, ep[k], v)
		}
	}
	if len(r.Warnings) != 0 {
		t.Fatalf("unexpected warnings %v", r.Warnings)
	}
}

func TestBuildEmptyPluginListDisablesAll(t *testing.T) {
	r, _ := Build(&profile.Profile{Name: "x", Plugins: plugins()}, inv("a@m", "b@m"))
	ep := decode(t, r.Settings)["enabledPlugins"].(map[string]any)
	if ep["a@m"] != false || ep["b@m"] != false {
		t.Fatalf("enabledPlugins = %v", ep)
	}
}

func TestBuildWarnsOnUnknownPlugin(t *testing.T) {
	r, _ := Build(&profile.Profile{Name: "x", Plugins: plugins("ghost@m")}, inv("a@m"))
	ep := decode(t, r.Settings)["enabledPlugins"].(map[string]any)
	if ep["ghost@m"] != true {
		t.Fatalf("unknown plugin should still be enabled: %v", ep)
	}
	if len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0], "ghost@m") {
		t.Fatalf("warnings = %v", r.Warnings)
	}
}

func TestBuildMergesExtraSettings(t *testing.T) {
	p := &profile.Profile{
		Name:    "x",
		Model:   "opus",
		Plugins: plugins("a@m"),
		Settings: map[string]any{
			"model":          "ignored",
			"enabledPlugins": map[string]any{"z@m": true},
			"permissions":    map[string]any{"allow": []any{"Bash(ls)"}},
		},
	}
	m := decode(t, mustBuild(t, p, inv("a@m")).Settings)
	if m["model"] != "opus" {
		t.Fatalf("profile model must win, got %v", m["model"])
	}
	if _, ok := m["enabledPlugins"].(map[string]any)["z@m"]; ok {
		t.Fatal("plugins list must replace settings.enabledPlugins")
	}
	if m["permissions"] == nil {
		t.Fatal("extra settings must be kept")
	}
	if p.Settings["model"] != "ignored" {
		t.Fatal("Build must not mutate the profile")
	}
}

func TestBuildKeepsSettingsEnabledPluginsWhenPluginsNil(t *testing.T) {
	p := &profile.Profile{Name: "x", Settings: map[string]any{"enabledPlugins": map[string]any{"z@m": false}}}
	m := decode(t, mustBuild(t, p, inv()).Settings)
	if m["enabledPlugins"].(map[string]any)["z@m"] != false {
		t.Fatalf("settings = %v", m)
	}
}

func TestBuildMCP(t *testing.T) {
	r := mustBuild(t, &profile.Profile{Name: "x", MCPServers: map[string]any{
		"gh": map[string]any{"command": "gh-mcp"},
	}}, inv())
	m := decode(t, r.MCP)
	if m["mcpServers"].(map[string]any)["gh"] == nil {
		t.Fatalf("mcp = %s", r.MCP)
	}

	r = mustBuild(t, &profile.Profile{Name: "x", MCPServers: map[string]any{}}, inv())
	if r.MCP == nil {
		t.Fatal("empty mcpServers means 'no MCP at all' and must still produce a config")
	}
}

func mustBuild(t *testing.T, p *profile.Profile, i Inventory) Result {
	t.Helper()
	r, err := Build(p, i)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "generated")
	f, err := Write(dir, "dev", Result{Settings: []byte(`{"a":1}`), MCP: []byte(`{"mcpServers":{}}`)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(f.Settings), "dev.") || !strings.HasSuffix(f.Settings, ".settings.json") ||
		!strings.HasPrefix(filepath.Base(f.MCP), "dev.") || !strings.HasSuffix(f.MCP, ".mcp.json") {
		t.Fatalf("files = %+v", f)
	}
	b, _ := os.ReadFile(f.Settings)
	if string(b) != `{"a":1}` {
		t.Fatalf("settings content = %s", b)
	}
	st, _ := os.Stat(f.Settings)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %v", st.Mode().Perm())
	}

	f, err = Write(dir, "nomcp", Result{Settings: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if f.MCP != "" {
		t.Fatalf("MCP path must be empty when there is no MCP config, got %q", f.MCP)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 3 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

// Files are content-addressed: a running claude keeps reading the exact file
// it started with, even if the profile changes and someone launches again.
func TestWriteNeverRewritesAFileInUse(t *testing.T) {
	dir := t.TempDir()
	a, err := Write(dir, "dev", Result{Settings: []byte(`{"v":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	again, _ := Write(dir, "dev", Result{Settings: []byte(`{"v":1}`)})
	if again.Settings != a.Settings {
		t.Fatalf("same content must reuse the file: %q vs %q", a.Settings, again.Settings)
	}
	b, _ := Write(dir, "dev", Result{Settings: []byte(`{"v":2}`)})
	if b.Settings == a.Settings {
		t.Fatal("new content must go to a new file")
	}
	old, _ := os.ReadFile(a.Settings)
	if string(old) != `{"v":1}` {
		t.Fatalf("old file modified: %s", old)
	}
}

var skillInv = Inventory{Skills: []skills.Skill{
	{Name: "alpha", Source: skills.User, Dir: "/u/alpha"},
	{Name: "beta", Source: skills.User, Dir: "/u/beta"},
	{Name: "gamma", Source: skills.Pool, Dir: "/p/gamma"},
	{Name: "delta", Source: skills.Pool, Dir: "/p/delta"},
}}

func strs(list ...string) *[]string { return &list }

func TestBuildSkillsNilInheritsAndLoadsNoPool(t *testing.T) {
	r := mustBuild(t, &profile.Profile{Name: "x"}, skillInv)
	if _, ok := decode(t, r.Settings)["skillOverrides"]; ok {
		t.Fatal("no skills key: user skills untouched")
	}
	if len(r.Skills) != 0 {
		t.Fatalf("no skills key: no pool skills, got %v", r.Skills)
	}
}

func TestBuildSkillsSelectsExactly(t *testing.T) {
	r := mustBuild(t, &profile.Profile{Name: "x", Skills: strs("alpha", "gamma", "ghost")}, skillInv)
	ov := decode(t, r.Settings)["skillOverrides"].(map[string]any)
	if len(ov) != 1 || ov["beta"] != "off" {
		t.Fatalf("only unlisted user skills are turned off: %v", ov)
	}
	if len(r.Skills) != 1 || r.Skills[0].Name != "gamma" {
		t.Fatalf("listed pool skills must be loaded: %v", r.Skills)
	}
	if len(r.Warnings) != 1 || !strings.Contains(r.Warnings[0], "ghost") {
		t.Fatalf("warnings = %v", r.Warnings)
	}
}

func TestBuildEmptySkillsTurnsAllUserSkillsOff(t *testing.T) {
	r := mustBuild(t, &profile.Profile{Name: "x", Skills: strs()}, skillInv)
	ov := decode(t, r.Settings)["skillOverrides"].(map[string]any)
	if ov["alpha"] != "off" || ov["beta"] != "off" || len(r.Skills) != 0 {
		t.Fatalf("overrides = %v, pool = %v", ov, r.Skills)
	}
}

func TestBuildExplicitSkillOverridesWin(t *testing.T) {
	p := &profile.Profile{Name: "x", Skills: strs(), Settings: map[string]any{
		"skillOverrides": map[string]any{"alpha": "name-only"},
	}}
	ov := decode(t, mustBuild(t, p, skillInv).Settings)["skillOverrides"].(map[string]any)
	if ov["alpha"] != "name-only" || ov["beta"] != "off" {
		t.Fatalf("overrides = %v", ov)
	}
}

func TestBuildSkillInBothPlacesUsesUserOne(t *testing.T) {
	i := Inventory{Skills: []skills.Skill{
		{Name: "dup", Source: skills.User, Dir: "/u/dup"},
		{Name: "dup", Source: skills.Pool, Dir: "/p/dup"},
	}}
	r := mustBuild(t, &profile.Profile{Name: "x", Skills: strs("dup")}, i)
	if len(r.Skills) != 0 {
		t.Fatalf("user skill is already loaded, pool copy must not be added: %v", r.Skills)
	}
	if _, ok := decode(t, r.Settings)["skillOverrides"]; ok {
		t.Fatal("nothing to turn off")
	}
}

func TestWriteMaterializesPoolSkills(t *testing.T) {
	root := t.TempDir()
	gamma := filepath.Join(root, "pool", "gamma")
	os.MkdirAll(gamma, 0o755)
	os.WriteFile(filepath.Join(gamma, "SKILL.md"), []byte("gamma"), 0o644)
	gen := filepath.Join(root, "generated")

	r := Result{Settings: []byte(`{}`), Skills: []skills.Skill{{Name: "gamma", Source: skills.Pool, Dir: gamma}}}
	f, err := Write(gen, "dev", r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(f.SkillsDir), "dev.") {
		t.Fatalf("skills dir = %q", f.SkillsDir)
	}
	b, err := os.ReadFile(filepath.Join(f.SkillsDir, ".claude", "skills", "gamma", "SKILL.md"))
	if err != nil || string(b) != "gamma" {
		t.Fatalf("skill not reachable through --add-dir layout: %v %q", err, b)
	}
	again, err := Write(gen, "dev", r)
	if err != nil || again.SkillsDir != f.SkillsDir {
		t.Fatalf("same skills must reuse the dir: %q vs %q (%v)", again.SkillsDir, f.SkillsDir, err)
	}

	f, _ = Write(gen, "plain", Result{Settings: []byte(`{}`)})
	if f.SkillsDir != "" {
		t.Fatalf("no pool skills, no dir: %q", f.SkillsDir)
	}
}
