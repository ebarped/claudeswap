package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type env struct {
	t          *testing.T
	home       string // claudeswap home
	claudeHome string
	result     string
}

// setup isolates every test: fake HOME, claudeswap home, Claude home with two
// installed plugins, and a result file like the shell integration would set.
func setup(t *testing.T) *env {
	t.Helper()
	root := t.TempDir()
	e := &env{
		t:          t,
		home:       filepath.Join(root, "claudeswap"),
		claudeHome: filepath.Join(root, "claude"),
		result:     filepath.Join(root, "result"),
	}
	t.Setenv("HOME", root)
	t.Setenv("CLAUDESWAP_HOME", e.home)
	t.Setenv("CLAUDE_CONFIG_DIR", e.claudeHome)
	t.Setenv("CLAUDESWAP_RESULT_FILE", e.result)
	t.Setenv("CLAUDE_PROFILE", "")
	os.MkdirAll(filepath.Join(e.claudeHome, "plugins"), 0o755)
	os.WriteFile(filepath.Join(e.claudeHome, "plugins", "installed_plugins.json"),
		[]byte(`{"plugins":{"hud@m":[{}],"lsp@m":[{}]}}`), 0o644)
	for dir, names := range map[string][]string{
		filepath.Join(e.claudeHome, "skills"): {"alpha", "beta"},
		filepath.Join(e.home, "skills"):       {"gamma"},
	} {
		for _, n := range names {
			os.MkdirAll(filepath.Join(dir, n), 0o755)
			os.WriteFile(filepath.Join(dir, n, "SKILL.md"), []byte("---\nname: "+n+"\n---\n"), 0o644)
		}
	}
	e.profile("dev", "description: Go dev\nplugins: [lsp@m]\n")
	e.profile("video", "description: Video editing\nplugins: []\nmcpServers: {}\n")
	return e
}

func (e *env) profile(name, content string) {
	os.MkdirAll(filepath.Join(e.home, "profiles"), 0o755)
	if err := os.WriteFile(filepath.Join(e.home, "profiles", name+".yaml"), []byte(content), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) resultValue() string {
	b, _ := os.ReadFile(e.result)
	return string(b)
}

func run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := newRootCmd()
	root.SetArgs(args)
	root.SetOut(&out)
	root.SetErr(&errOut)
	err := root.Execute()
	return out.String(), errOut.String(), err
}

func TestUseWritesResultAndGeneratesSettings(t *testing.T) {
	e := setup(t)
	for _, args := range [][]string{{"dev"}, {"use", "dev"}} {
		os.Remove(e.result)
		out, _, err := run(t, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if e.resultValue() != "dev" {
			t.Fatalf("%v: result = %q", args, e.resultValue())
		}
		if !strings.Contains(out, "dev") {
			t.Fatalf("%v: output = %q", args, out)
		}
	}
	matches, _ := filepath.Glob(filepath.Join(e.home, "generated", "dev.*.settings.json"))
	if len(matches) != 1 {
		t.Fatalf("use must validate the profile by generating its settings: %v", matches)
	}
	b, _ := os.ReadFile(matches[0])
	var s map[string]map[string]bool
	json.Unmarshal(b, &s)
	if !s["enabledPlugins"]["lsp@m"] || s["enabledPlugins"]["hud@m"] {
		t.Fatalf("settings = %s", b)
	}
}

func TestUseUnknownProfileFailsAndKeepsCurrent(t *testing.T) {
	e := setup(t)
	if _, _, err := run(t, "ghost"); err == nil {
		t.Fatal("unknown profile must fail")
	}
	if e.resultValue() != "" {
		t.Fatalf("result must stay empty, got %q", e.resultValue())
	}
}

func TestNone(t *testing.T) {
	e := setup(t)
	if _, _, err := run(t, "none"); err != nil {
		t.Fatal(err)
	}
	if e.resultValue() != "none" {
		t.Fatalf("result = %q", e.resultValue())
	}
}

func TestUseWithoutShellIntegrationPrintsHint(t *testing.T) {
	setup(t)
	t.Setenv("CLAUDESWAP_RESULT_FILE", "")
	_, errOut, err := run(t, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut, "claudeswap init") || !strings.Contains(errOut, "CLAUDE_PROFILE") || !strings.Contains(errOut, "./claudeswap") {
		t.Fatalf("hint missing: %q", errOut)
	}
}

func TestPickerSelectsProfile(t *testing.T) {
	e := setup(t)
	t.Setenv("CLAUDE_PROFILE", "video")
	var got []list.Item
	pick = func(items []list.Item) (string, error) {
		got = items
		return "dev", nil
	}
	t.Cleanup(func() { pick = runPicker })
	if _, _, err := run(t); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].FilterValue() != "dev" {
		t.Fatalf("items = %v", got)
	}
	if !strings.Contains(got[1].(interface{ Description() string }).Description(), "active") {
		t.Fatal("current profile must be marked active in the picker")
	}
	if e.resultValue() != "dev" {
		t.Fatalf("result = %q", e.resultValue())
	}
}

func TestPickerCancelChangesNothing(t *testing.T) {
	e := setup(t)
	pick = func([]list.Item) (string, error) { return "", nil }
	t.Cleanup(func() { pick = runPicker })
	if _, _, err := run(t); err != nil {
		t.Fatal(err)
	}
	if e.resultValue() != "" {
		t.Fatalf("result = %q", e.resultValue())
	}
}

func TestPickerWithoutProfiles(t *testing.T) {
	e := setup(t)
	os.RemoveAll(filepath.Join(e.home, "profiles"))
	pick = func([]list.Item) (string, error) { t.Fatal("picker must not open"); return "", nil }
	t.Cleanup(func() { pick = runPicker })
	out, _, err := run(t)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "claudeswap new") {
		t.Fatalf("output = %q", out)
	}
}

func TestList(t *testing.T) {
	setup(t)
	t.Setenv("CLAUDE_PROFILE", "dev")
	out, _, err := run(t, "list")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "dev") || !strings.Contains(out, "video") || !strings.Contains(out, "Go dev") {
		t.Fatalf("output = %q", out)
	}
	if !strings.Contains(out, "* dev") {
		t.Fatalf("active profile not marked: %q", out)
	}
}

func TestCurrent(t *testing.T) {
	setup(t)
	out, _, _ := run(t, "current")
	if strings.TrimSpace(out) != "none" {
		t.Fatalf("output = %q", out)
	}
	t.Setenv("CLAUDE_PROFILE", "dev")
	out, _, _ = run(t, "current")
	if strings.TrimSpace(out) != "dev" {
		t.Fatalf("output = %q", out)
	}
}

func TestShow(t *testing.T) {
	setup(t)
	out, _, err := run(t, "show", "video")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"hud@m": false`, `"mcpServers"`, "--strict-mcp-config"} {
		if !strings.Contains(out, want) {
			t.Fatalf("show missing %q:\n%s", want, out)
		}
	}
	if _, _, err := run(t, "show"); err == nil {
		t.Fatal("show without name and without active profile must fail")
	}
}

func TestNew(t *testing.T) {
	e := setup(t)
	out, _, err := run(t, "new", "writer")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(e.home, "profiles", "writer.yaml")
	if !strings.Contains(out, path) {
		t.Fatalf("output = %q", out)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "- hud@m") || !strings.Contains(string(b), "- lsp@m") {
		t.Fatalf("template must list installed plugins:\n%s", b)
	}
	if !strings.Contains(string(b), "  - alpha") || !strings.Contains(string(b), "# - gamma") {
		t.Fatalf("template must list user skills and suggest pool skills:\n%s", b)
	}
	if _, _, err := run(t, "new", "writer"); err == nil {
		t.Fatal("duplicate must fail")
	}
}

func TestEdit(t *testing.T) {
	e := setup(t)
	log := filepath.Join(e.home, "editor.log")
	editor := filepath.Join(e.home, "editor.sh")
	os.WriteFile(editor, []byte("#!/bin/sh\necho \"$@\" > "+log+"\n"), 0o755)
	t.Setenv("EDITOR", editor)
	if _, _, err := run(t, "edit", "dev"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	if strings.TrimSpace(string(b)) != filepath.Join(e.home, "profiles", "dev.yaml") {
		t.Fatalf("editor args = %q", b)
	}
	if _, _, err := run(t, "edit", "ghost"); err == nil {
		t.Fatal("editing a missing profile must fail")
	}
}

func TestInit(t *testing.T) {
	out, _, err := run(t, "init", "fish")
	if err != nil || !strings.Contains(out, "function claudeswap") {
		t.Fatalf("err=%v out=%q", err, out)
	}
	if _, _, err := run(t, "init", "tcsh"); err == nil {
		t.Fatal("unsupported shell must fail")
	}
}

type execCall struct {
	fake string // path of the fake claude binary
	bin  string
	args []string
	env  []string
}

func captureExec(t *testing.T) *execCall {
	t.Helper()
	c := &execCall{}
	execFn = func(bin string, args, env []string) error {
		c.bin, c.args, c.env = bin, args, env
		return nil
	}
	t.Cleanup(func() { execFn = realExec })
	fake := filepath.Join(t.TempDir(), "claude")
	os.WriteFile(fake, []byte("#!/bin/sh\n"), 0o755)
	t.Setenv("CLAUDESWAP_CLAUDE_BIN", fake)
	c.fake = fake
	return c
}

func TestRunWithProfile(t *testing.T) {
	e := setup(t)
	c := captureExec(t)
	t.Setenv("CLAUDE_PROFILE", "video")
	if _, _, err := run(t, "run", "--", "-p", "hola"); err != nil {
		t.Fatal(err)
	}
	gen := filepath.Join(e.home, "generated") + string(filepath.Separator)
	a := c.args
	if c.bin != c.fake || len(a) != 8 || a[0] != c.fake ||
		a[1] != "--settings" || !strings.HasPrefix(a[2], gen+"video.") ||
		a[3] != "--mcp-config" || !strings.HasPrefix(a[4], gen+"video.") || a[5] != "--strict-mcp-config" ||
		!slices.Equal(a[6:], []string{"-p", "hola"}) {
		t.Fatalf("exec %q %v", c.bin, c.args)
	}
	if !slices.Contains(c.env, "CLAUDE_PROFILE=video") {
		t.Fatal("CLAUDE_PROFILE must reach claude")
	}
}

func TestRunWithoutProfilePassesThrough(t *testing.T) {
	setup(t)
	c := captureExec(t)
	if _, _, err := run(t, "run", "--", "--version"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.args, []string{c.fake, "--version"}) {
		t.Fatalf("args = %v", c.args)
	}
}

func TestRunWithMissingProfileFails(t *testing.T) {
	setup(t)
	captureExec(t)
	t.Setenv("CLAUDE_PROFILE", "ghost")
	if _, _, err := run(t, "run"); err == nil {
		t.Fatal("must fail")
	}
}

func TestVersion(t *testing.T) {
	out, _, err := run(t, "version")
	if err != nil || !strings.HasPrefix(out, "claudeswap ") {
		t.Fatalf("err=%v out=%q", err, out)
	}
}

func TestRunWithNoneProfileIsPlainClaude(t *testing.T) {
	setup(t)
	c := captureExec(t)
	t.Setenv("CLAUDE_PROFILE", "none")
	if _, _, err := run(t, "run", "--", "-p", "x"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.args, []string{c.fake, "-p", "x"}) {
		t.Fatalf("args = %v", c.args)
	}
}

func TestUseWithoutShellIntegrationDoesNotClaimSuccess(t *testing.T) {
	setup(t)
	t.Setenv("CLAUDESWAP_RESULT_FILE", "")
	out, _, err := run(t, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "active in this shell") {
		t.Fatalf("must not claim the shell changed: %q", out)
	}
}

func TestListWithoutProfiles(t *testing.T) {
	e := setup(t)
	os.RemoveAll(filepath.Join(e.home, "profiles"))
	out, _, err := run(t, "list")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "claudeswap new") {
		t.Fatalf("output = %q", out)
	}
}

func TestEveryCommandNameIsReserved(t *testing.T) {
	setup(t)
	for _, c := range newRootCmd().Commands() {
		for _, name := range append([]string{c.Name()}, c.Aliases...) {
			if _, _, err := run(t, "new", name); err == nil {
				t.Errorf("a profile named %q could never be selected with `claudeswap %s`", name, name)
			}
		}
	}
	for _, name := range []string{"help", "completion"} {
		if _, _, err := run(t, "new", name); err == nil {
			t.Errorf("%q must be reserved", name)
		}
	}
}

func TestRunWithStaleProfileSuggestsFix(t *testing.T) {
	setup(t)
	captureExec(t)
	t.Setenv("CLAUDE_PROFILE", "deleted")
	_, _, err := run(t, "run")
	if err == nil || !strings.Contains(err.Error(), "claudeswap none") {
		t.Fatalf("err = %v", err)
	}
}

func TestEditDefaultsToActiveAndPrefersVisual(t *testing.T) {
	e := setup(t)
	log := filepath.Join(e.home, "editor.log")
	visual := filepath.Join(e.home, "visual.sh")
	os.WriteFile(visual, []byte("#!/bin/sh\necho \"visual $@\" > "+log+"\n"), 0o755)
	t.Setenv("VISUAL", visual)
	t.Setenv("EDITOR", "/nonexistent")
	t.Setenv("CLAUDE_PROFILE", "video")
	if _, _, err := run(t, "edit"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	if strings.TrimSpace(string(b)) != "visual "+filepath.Join(e.home, "profiles", "video.yaml") {
		t.Fatalf("editor call = %q", b)
	}
}

func TestEditBlankEditorFallsBack(t *testing.T) {
	setup(t)
	t.Setenv("VISUAL", "   ")
	t.Setenv("EDITOR", "true")
	if _, _, err := run(t, "edit", "dev"); err != nil {
		t.Fatal(err)
	}
}

func TestShowDefaultsToActive(t *testing.T) {
	setup(t)
	t.Setenv("CLAUDE_PROFILE", "dev")
	out, _, err := run(t, "show")
	if err != nil || !strings.Contains(out, "# profile: dev") {
		t.Fatalf("err=%v out=%q", err, out)
	}
}

func TestUsePrintsProfileNameInOrange(t *testing.T) {
	setup(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	out, _, err := run(t, "dev")
	if err != nil {
		t.Fatal(err)
	}
	// #d97757 = rgb(217,119,87)
	if !strings.Contains(out, "\x1b[38;2;217;119;87mdev\x1b[0m") {
		t.Fatalf("profile name not orange: %q", out)
	}
}

func TestSkillsCommand(t *testing.T) {
	setup(t)
	out, _, err := run(t, "skills")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"alpha", "beta", "gamma", "~/.claude/skills", "pool"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}

func TestRunWithSkills(t *testing.T) {
	e := setup(t)
	e.profile("skilled", "skills: [alpha, gamma]\n")
	c := captureExec(t)
	t.Setenv("CLAUDE_PROFILE", "skilled")
	if _, _, err := run(t, "run"); err != nil {
		t.Fatal(err)
	}
	i := slices.Index(c.args, "--add-dir")
	if i < 0 {
		t.Fatalf("pool skill gamma needs --add-dir: %v", c.args)
	}
	if _, err := os.Stat(filepath.Join(c.args[i+1], ".claude", "skills", "gamma", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	settingsFile := c.args[slices.Index(c.args, "--settings")+1]
	b, _ := os.ReadFile(settingsFile)
	if !strings.Contains(string(b), `"beta": "off"`) || strings.Contains(string(b), `"alpha"`) {
		t.Fatalf("settings = %s", b)
	}
}

func (e *env) lastProfile() string {
	b, _ := os.ReadFile(filepath.Join(e.home, "last-profile"))
	return string(b)
}

func TestUseRemembersLastProfileForNewShells(t *testing.T) {
	e := setup(t)
	if _, _, err := run(t, "dev"); err != nil {
		t.Fatal(err)
	}
	if e.lastProfile() != "dev" {
		t.Fatalf("last-profile = %q", e.lastProfile())
	}
	if _, _, err := run(t, "ghost"); err == nil {
		t.Fatal("unknown profile must fail")
	}
	if e.lastProfile() != "dev" {
		t.Fatalf("a failed switch must not change last-profile: %q", e.lastProfile())
	}
	if _, _, err := run(t, "none"); err != nil {
		t.Fatal(err)
	}
	if e.lastProfile() != "none" {
		t.Fatalf("last-profile = %q", e.lastProfile())
	}
}

func TestUseWithoutShellIntegrationDoesNotRemember(t *testing.T) {
	e := setup(t)
	t.Setenv("CLAUDESWAP_RESULT_FILE", "")
	if _, _, err := run(t, "dev"); err != nil {
		t.Fatal(err)
	}
	if e.lastProfile() != "" {
		t.Fatalf("nothing was applied, last-profile = %q", e.lastProfile())
	}
}

func TestInitStartsNewShellWithLastProfile(t *testing.T) {
	e := setup(t)
	want := map[string]string{
		"fish": "set -gx CLAUDE_PROFILE dev",
		"bash": "export CLAUDE_PROFILE=dev",
		"zsh":  "export CLAUDE_PROFILE=dev",
	}
	if out, _, _ := run(t, "init", "fish"); strings.Contains(out, "CLAUDE_PROFILE dev") {
		t.Fatalf("no last profile yet, init must not set one:\n%s", out)
	}
	if _, _, err := run(t, "dev"); err != nil {
		t.Fatal(err)
	}
	for sh, line := range want {
		out, _, err := run(t, "init", sh)
		if err != nil || !strings.Contains(out, line) {
			t.Fatalf("%s: err=%v, missing %q:\n%s", sh, err, line, out)
		}
	}

	// A shell that already has a profile (e.g. a nested shell) keeps it.
	t.Setenv("CLAUDE_PROFILE", "video")
	if out, _, _ := run(t, "init", "bash"); strings.Contains(out, "CLAUDE_PROFILE=dev") {
		t.Fatalf("init must not override an inherited profile:\n%s", out)
	}
	t.Setenv("CLAUDE_PROFILE", "")

	// A deleted profile is not restored.
	os.Remove(filepath.Join(e.home, "profiles", "dev.yaml"))
	if out, _, _ := run(t, "init", "bash"); strings.Contains(out, "CLAUDE_PROFILE=dev") {
		t.Fatalf("deleted profile must not be restored:\n%s", out)
	}
}

func TestInitAfterNoneStartsWithoutProfile(t *testing.T) {
	setup(t)
	run(t, "dev")
	run(t, "none")
	if out, _, _ := run(t, "init", "bash"); strings.Contains(out, "export CLAUDE_PROFILE=dev") {
		t.Fatalf("after none a new shell starts without profile:\n%s", out)
	}
}
