// Package e2e runs the real claudeswap binary against a fake `claude` that
// records how it was launched. They run with a plain `go test ./...`.
//
// Set CLAUDESWAP_E2E_REAL=1 to also run TestRealClaude, which launches the
// real claude CLI (it makes two tiny API calls).
package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var binDir string // holds the built claudeswap and the fake claude

const fakeClaude = `#!/bin/sh
# Fake claude: append one record per launch to $FAKE_CLAUDE_LOG. The record
# is built in a private file and appended with a single small write, so
# concurrent launches never interleave their lines.
settings=""
prev=""
for a in "$@"; do
  [ "$prev" = "--settings" ] && settings="$a"
  prev="$a"
done
{
  echo "PROFILE=${CLAUDE_PROFILE:-}"
  for a in "$@"; do echo "ARG=$a"; done
  [ -n "$settings" ] && echo "SETTINGS=$(tr -d '\n' < "$settings")"
  echo "END"
} > "$FAKE_CLAUDE_LOG.$$"
cat "$FAKE_CLAUDE_LOG.$$" >> "$FAKE_CLAUDE_LOG"
rm -f "$FAKE_CLAUDE_LOG.$$"
`

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "claudeswap-e2e-")
	if err != nil {
		panic(err)
	}
	binDir = dir
	build := exec.Command("go", "build", "-o", filepath.Join(dir, "claudeswap"), "../..")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		panic(fmt.Sprintf("building claudeswap: %v", err))
	}
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(fakeClaude), 0o755); err != nil {
		panic(err)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// world is an isolated machine: its own HOME, ~/.claude and profiles.
type world struct {
	t          *testing.T
	root       string
	claudeHome string
	profiles   string
	log        string
}

const userSettings = `{"enabledPlugins":{"hud@m":true,"lsp@m":true,"video@m":false},"theme":"dark"}`

func newWorld(t *testing.T) *world {
	t.Helper()
	root := t.TempDir()
	w := &world{
		t:          t,
		root:       root,
		claudeHome: filepath.Join(root, "home", ".claude"),
		profiles:   filepath.Join(root, "home", ".config", "claudeswap", "profiles"),
		log:        filepath.Join(root, "claude.log"),
	}
	must(t, os.MkdirAll(filepath.Join(w.claudeHome, "plugins"), 0o755))
	must(t, os.WriteFile(filepath.Join(w.claudeHome, "plugins", "installed_plugins.json"),
		[]byte(`{"version":2,"plugins":{"hud@m":[{}],"lsp@m":[{}],"video@m":[{}]}}`), 0o644))
	must(t, os.WriteFile(filepath.Join(w.claudeHome, "settings.json"), []byte(userSettings), 0o644))
	for dir, names := range map[string][]string{
		filepath.Join(w.claudeHome, "skills"):                            {"alpha", "beta"},
		filepath.Join(w.root, "home", ".config", "claudeswap", "skills"): {"gamma"},
	} {
		for _, n := range names {
			must(t, os.MkdirAll(filepath.Join(dir, n), 0o755))
			must(t, os.WriteFile(filepath.Join(dir, n, "SKILL.md"), []byte("---\nname: "+n+"\n---\n"+n), 0o644))
		}
	}
	w.profile("developer", "description: Code\nplugins: [lsp@m]\nmodel: opus\nskills: [alpha, gamma]\n")
	w.profile("video-editor", "description: Video\nplugins: [video@m]\nmcpServers:\n  ffmpeg:\n    command: ffmpeg-mcp\n")
	w.profile("researcher", "description: Papers\nplugins: []\nmcpServers: {}\n")
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (w *world) profile(name, content string) {
	must(w.t, os.MkdirAll(w.profiles, 0o755))
	must(w.t, os.WriteFile(filepath.Join(w.profiles, name+".yaml"), []byte(content), 0o644))
}

// env is the environment of a fresh terminal in this world.
func (w *world) env(extra ...string) []string {
	home := filepath.Join(w.root, "home")
	return append([]string{
		"PATH=" + binDir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", "share"),
		"TMPDIR=" + w.root,
		"FAKE_CLAUDE_LOG=" + w.log,
		"TERM=dumb",
	}, extra...)
}

func (w *world) claudeswap(env []string, args ...string) string {
	w.t.Helper()
	c := exec.Command(filepath.Join(binDir, "claudeswap"), args...)
	c.Env = env
	out, err := c.CombinedOutput()
	if err != nil {
		w.t.Fatalf("claudeswap %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// launch simulates typing `claude <args>` in a terminal whose active profile
// is profile ("" = none), through `claudeswap run` like the shell wrapper does.
func (w *world) launch(profile string, args ...string) {
	w.t.Helper()
	w.claudeswap(w.env("CLAUDE_PROFILE="+profile), append([]string{"run", "--"}, args...)...)
}

type launchRecord struct {
	Profile  string
	Args     []string
	Settings map[string]any
}

func (r launchRecord) enabled() map[string]bool {
	out := map[string]bool{}
	ep, _ := r.Settings["enabledPlugins"].(map[string]any)
	for k, v := range ep {
		out[k] = v == true
	}
	return out
}

func (r launchRecord) argAfter(flag string) string {
	if i := slices.Index(r.Args, flag); i >= 0 && i+1 < len(r.Args) {
		return r.Args[i+1]
	}
	return ""
}

func (w *world) launches() []launchRecord {
	w.t.Helper()
	f, err := os.Open(w.log)
	if os.IsNotExist(err) {
		return nil
	}
	must(w.t, err)
	defer f.Close()
	var out []launchRecord
	cur := launchRecord{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "PROFILE="):
			cur.Profile = strings.TrimPrefix(line, "PROFILE=")
		case strings.HasPrefix(line, "ARG="):
			cur.Args = append(cur.Args, strings.TrimPrefix(line, "ARG="))
		case strings.HasPrefix(line, "SETTINGS="):
			must(w.t, json.Unmarshal([]byte(strings.TrimPrefix(line, "SETTINGS=")), &cur.Settings))
		case line == "END":
			out = append(out, cur)
			cur = launchRecord{}
		}
	}
	return out
}

func wantPlugins(t *testing.T, r launchRecord, want map[string]bool) {
	t.Helper()
	got := r.enabled()
	if len(got) != len(want) {
		t.Fatalf("profile %q enabledPlugins = %v, want %v", r.Profile, got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("profile %q plugin %s = %v, want %v (all: %v)", r.Profile, k, got[k], v, got)
		}
	}
}

// Switching profile changes exactly what the next claude session loads.
func TestSwitchingProfileChangesWhatClaudeLoads(t *testing.T) {
	w := newWorld(t)
	w.launch("developer", "-p", "one")
	w.launch("video-editor", "-p", "two")
	w.launch("researcher", "-p", "three")
	w.launch("", "-p", "four")

	l := w.launches()
	if len(l) != 4 {
		t.Fatalf("launches = %d", len(l))
	}

	dev := l[0]
	if dev.Profile != "developer" || dev.Settings["model"] != "opus" {
		t.Fatalf("developer launch = %+v", dev)
	}
	wantPlugins(t, dev, map[string]bool{"hud@m": false, "lsp@m": true, "video@m": false})
	if dev.argAfter("--mcp-config") != "" || slices.Contains(dev.Args, "--strict-mcp-config") {
		t.Fatalf("developer has no mcpServers, so MCP must be inherited: %v", dev.Args)
	}
	if dev.Args[len(dev.Args)-1] != "one" {
		t.Fatalf("user args must be passed last: %v", dev.Args)
	}
	// skills: alpha (user) stays on, beta (user) off, gamma (pool) loaded via --add-dir
	if ov, _ := dev.Settings["skillOverrides"].(map[string]any); len(ov) != 1 || ov["beta"] != "off" {
		t.Fatalf("developer skillOverrides = %v", dev.Settings["skillOverrides"])
	}
	gamma, err := os.ReadFile(filepath.Join(dev.argAfter("--add-dir"), ".claude", "skills", "gamma", "SKILL.md"))
	if err != nil || !strings.HasSuffix(string(gamma), "gamma") {
		t.Fatalf("pool skill gamma not reachable via --add-dir %q: %v", dev.argAfter("--add-dir"), err)
	}

	video := l[1]
	wantPlugins(t, video, map[string]bool{"hud@m": false, "lsp@m": false, "video@m": true})
	if _, ok := video.Settings["skillOverrides"]; ok || video.argAfter("--add-dir") != "" {
		t.Fatalf("video-editor has no skills key: skills must be inherited untouched: %+v", video)
	}
	if !slices.Contains(video.Args, "--strict-mcp-config") {
		t.Fatalf("video-editor must use only its MCP servers: %v", video.Args)
	}
	mcp, err := os.ReadFile(video.argAfter("--mcp-config"))
	must(t, err)
	if !strings.Contains(string(mcp), "ffmpeg-mcp") {
		t.Fatalf("mcp config = %s", mcp)
	}

	wantPlugins(t, l[2], map[string]bool{"hud@m": false, "lsp@m": false, "video@m": false})

	none := l[3]
	if none.Profile != "" || none.Settings != nil || !slices.Equal(none.Args, []string{"-p", "four"}) {
		t.Fatalf("without profile claude must start untouched: %+v", none)
	}
}

// The user's ~/.claude/settings.json is never modified: that is what keeps
// already-open sessions safe.
func TestUserSettingsAreNeverModified(t *testing.T) {
	w := newWorld(t)
	for _, p := range []string{"developer", "video-editor", "researcher", ""} {
		w.launch(p)
	}
	w.claudeswap(w.env("CLAUDESWAP_RESULT_FILE="+filepath.Join(w.root, "r")), "developer")
	w.claudeswap(w.env(), "show", "researcher")
	b, err := os.ReadFile(filepath.Join(w.claudeHome, "settings.json"))
	must(t, err)
	if string(b) != userSettings {
		t.Fatalf("settings.json changed:\n%s", b)
	}
}

// Many terminals launching different profiles at the same time each get
// their own profile, never a neighbour's.
func TestConcurrentTerminalsKeepTheirOwnProfile(t *testing.T) {
	w := newWorld(t)
	profiles := []string{"developer", "video-editor", "researcher"}
	var wg sync.WaitGroup
	for _, p := range profiles {
		for range 5 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c := exec.Command(filepath.Join(binDir, "claudeswap"), "run")
				c.Env = w.env("CLAUDE_PROFILE=" + p)
				if out, err := c.CombinedOutput(); err != nil {
					t.Errorf("%s: %v %s", p, err, out)
				}
			}()
		}
	}
	wg.Wait()

	l := w.launches()
	if len(l) != 15 {
		t.Fatalf("launches = %d", len(l))
	}
	for _, r := range l {
		if !strings.HasPrefix(filepath.Base(r.argAfter("--settings")), r.Profile+".") {
			t.Fatalf("profile %q launched with %q", r.Profile, r.argAfter("--settings"))
		}
		var wantOn string
		switch r.Profile {
		case "developer":
			wantOn = "lsp@m"
		case "video-editor":
			wantOn = "video@m"
		}
		for k, v := range r.enabled() {
			if v != (k == wantOn) {
				t.Fatalf("profile %q got plugin %s=%v", r.Profile, k, v)
			}
		}
	}
}

// Editing a profile affects the next launch only.
func TestEditedProfileAppliesToNextLaunch(t *testing.T) {
	w := newWorld(t)
	w.launch("developer")
	w.profile("developer", "plugins: [lsp@m, hud@m]\n")
	w.launch("developer")
	l := w.launches()
	wantPlugins(t, l[0], map[string]bool{"hud@m": false, "lsp@m": true, "video@m": false})
	wantPlugins(t, l[1], map[string]bool{"hud@m": true, "lsp@m": true, "video@m": false})
}

func TestBrokenProfileDoesNotLaunchClaude(t *testing.T) {
	w := newWorld(t)
	w.profile("broken", "pluginz: [typo]\n")
	c := exec.Command(filepath.Join(binDir, "claudeswap"), "run")
	c.Env = w.env("CLAUDE_PROFILE=broken")
	out, err := c.CombinedOutput()
	if err == nil {
		t.Fatalf("broken profile must fail, output: %s", out)
	}
	if !strings.Contains(string(out), "pluginz") {
		t.Fatalf("error must name the bad field: %s", out)
	}
	if len(w.launches()) != 0 {
		t.Fatal("claude must not start with a broken profile")
	}
}

// --- real shells -----------------------------------------------------------

type shellCase struct {
	name   string
	load   string // loads the integration
	echo   string // prints CLAUDE_PROFILE or "" — %s is a label
	wait   string // waits until file %s exists
	script func(lines ...string) []string
}

var shells = []shellCase{
	{
		name: "fish",
		load: "claudeswap init fish | source",
		echo: `echo "%s=$CLAUDE_PROFILE"`,
		wait: "while not test -e %s; sleep 0.05; end",
		script: func(lines ...string) []string {
			// No --no-config: with it fish neither saves nor loads universal
			// variables, and we must catch a leak through them. HOME and XDG
			// dirs point to the test world, so the user's config is not read.
			return []string{"fish", "-c", strings.Join(lines, "\n")}
		},
	},
	{
		name: "bash",
		load: `eval "$(claudeswap init bash)"`,
		echo: `echo "%s=${CLAUDE_PROFILE:-}"`,
		wait: "while [ ! -e %s ]; do sleep 0.05; done",
		script: func(lines ...string) []string {
			return []string{"bash", "--norc", "--noprofile", "-c", strings.Join(lines, "\n")}
		},
	},
	{
		name: "zsh",
		load: `eval "$(claudeswap init zsh)"`,
		echo: `echo "%s=${CLAUDE_PROFILE:-}"`,
		wait: "while [ ! -e %s ]; do sleep 0.05; done",
		script: func(lines ...string) []string {
			return []string{"zsh", "-f", "-c", strings.Join(lines, "\n")}
		},
	},
}

func (w *world) shell(sc shellCase, lines ...string) *exec.Cmd {
	argv := sc.script(append([]string{sc.load}, lines...)...)
	c := exec.Command(argv[0], argv[1:]...)
	c.Env = w.env()
	return c
}

func requireShell(t *testing.T, name string) {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Skipf("%s not installed", name)
	}
}

// The full user flow in each shell: switch, check the prompt, launch claude,
// clear the profile, launch again.
func TestShellIntegration(t *testing.T) {
	for _, sc := range shells {
		t.Run(sc.name, func(t *testing.T) {
			requireShell(t, sc.name)
			w := newWorld(t)
			out, err := w.shell(sc,
				"claudeswap developer",
				fmt.Sprintf(sc.echo, "AFTER_USE"),
				`echo "PROMPT=$(claudeswap_prompt)"`,
				`echo "CURRENT=$(claudeswap current)"`,
				`claude -p "hola mundo" "it's" -- --x`,
				"claudeswap ghost",
				fmt.Sprintf(sc.echo, "AFTER_FAILED_USE"),
				"claudeswap none",
				fmt.Sprintf(sc.echo, "AFTER_NONE"),
				"claude -p adios",
			).CombinedOutput()
			text := string(out)
			for _, want := range []string{"AFTER_USE=developer", "PROMPT=🤖 developer", "CURRENT=developer", "AFTER_FAILED_USE=developer", "AFTER_NONE=\n"} {
				if !strings.Contains(text, want) {
					t.Fatalf("missing %q in output:\n%s (err %v)", want, text, err)
				}
			}
			l := w.launches()
			if len(l) != 2 {
				t.Fatalf("launches = %+v\n%s", l, text)
			}
			if l[0].Profile != "developer" || l[0].argAfter("--settings") == "" {
				t.Fatalf("first launch = %+v", l[0])
			}
			if tail := l[0].Args[len(l[0].Args)-5:]; !slices.Equal(tail, []string{"-p", "hola mundo", "it's", "--", "--x"}) {
				t.Fatalf("args must reach claude untouched: %q", tail)
			}
			if l[1].Profile != "" || l[1].Settings != nil {
				t.Fatalf("second launch must be plain claude: %+v", l[1])
			}
		})
	}
}

// Real-world shells: an existing `claude` alias (Claude Code's local install
// adds one) and users running with errexit/nounset.
func TestShellIntegrationWithAliasAndStrictMode(t *testing.T) {
	setups := map[string][]string{
		"fish": {"alias claude=/nonexistent/claude"},
		"bash": {"shopt -s expand_aliases", "set -eu", "alias claude=/nonexistent/claude"},
		"zsh":  {"set -eu", "alias claude=/nonexistent/claude"},
	}
	for _, sc := range shells {
		t.Run(sc.name, func(t *testing.T) {
			requireShell(t, sc.name)
			w := newWorld(t)
			lines := append([]string{}, setups[sc.name]...)
			lines = append(lines, sc.load, `type claude | grep -q alias && echo CLAUDE_IS_ALIAS`, "claudeswap developer", "claude -p hola",
				"claudeswap ghost || echo FAILED_AS_EXPECTED", "echo ALIVE")
			argv := sc.script(lines...)
			c := exec.Command(argv[0], argv[1:]...)
			c.Env = w.env()
			out, err := c.CombinedOutput()
			if strings.Contains(string(out), "CLAUDE_IS_ALIAS") {
				t.Fatalf("an existing alias still shadows the claude function:\n%s", out)
			}
			if err != nil || !strings.Contains(string(out), "FAILED_AS_EXPECTED") || !strings.Contains(string(out), "ALIVE") {
				t.Fatalf("err=%v\n%s", err, out)
			}
			if l := w.launches(); len(l) != 1 || l[0].Profile != "developer" {
				t.Fatalf("the alias must not bypass the wrapper: %+v\n%s", l, out)
			}
			leftovers, _ := filepath.Glob(filepath.Join(w.root, "tmp.*"))
			if len(leftovers) != 0 {
				t.Fatalf("temp files leaked: %v", leftovers)
			}
		})
	}
}

// The exact scenario from the design discussion: terminal 1 picks
// "developer"; while it is open, terminal 2 switches to "video-editor" and
// starts claude; then terminal 1 starts claude and must still get
// "developer". A brand new terminal 3 has no profile at all (fish must not
// leak the choice through universal variables).
func TestTerminalsDoNotAffectEachOther(t *testing.T) {
	for _, sc := range shells {
		t.Run(sc.name, func(t *testing.T) {
			requireShell(t, sc.name)
			w := newWorld(t)
			ready := filepath.Join(w.root, "t1-ready")
			release := filepath.Join(w.root, "t2-done")

			t1 := w.shell(sc,
				"claudeswap developer",
				"touch "+ready,
				fmt.Sprintf(sc.wait, release),
				"claude -p from-terminal-1",
			)
			t1Out := &strings.Builder{}
			t1.Stdout, t1.Stderr = t1Out, t1Out
			must(t, t1.Start())

			deadline := time.Now().Add(10 * time.Second)
			for {
				if _, err := os.Stat(ready); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t1.Process.Kill()
					t.Fatalf("terminal 1 never got ready:\n%s", t1Out)
				}
				time.Sleep(20 * time.Millisecond)
			}

			out, err := w.shell(sc, "claudeswap video-editor", "claude -p from-terminal-2").CombinedOutput()
			if err != nil {
				t.Fatalf("terminal 2: %v\n%s", err, out)
			}
			must(t, os.WriteFile(release, nil, 0o644))
			if err := t1.Wait(); err != nil {
				t.Fatalf("terminal 1: %v\n%s", err, t1Out)
			}

			out, err = w.shell(sc, fmt.Sprintf(sc.echo, "T3"), `echo "CURRENT=$(claudeswap current)"`).CombinedOutput()
			if err != nil {
				t.Fatalf("terminal 3: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), "T3=video-editor\n") || !strings.Contains(string(out), "CURRENT=video-editor") {
				t.Fatalf("a new terminal must start with the last chosen profile:\n%s", out)
			}

			l := w.launches()
			if len(l) != 2 {
				t.Fatalf("launches = %+v", l)
			}
			byArg := map[string]launchRecord{}
			for _, r := range l {
				byArg[r.Args[len(r.Args)-1]] = r
			}
			if p := byArg["from-terminal-1"].Profile; p != "developer" {
				t.Fatalf("terminal 1 must keep developer, got %q", p)
			}
			if p := byArg["from-terminal-2"].Profile; p != "video-editor" {
				t.Fatalf("terminal 2 must use video-editor, got %q", p)
			}
			wantPlugins(t, byArg["from-terminal-1"], map[string]bool{"hud@m": false, "lsp@m": true, "video@m": false})
		})
	}
}

// --- real claude (opt-in) ----------------------------------------------------

// TestRealClaude checks against the installed claude CLI that a profile
// really disables plugins. It reads your real ~/.claude but never writes it.
func TestRealClaude(t *testing.T) {
	if os.Getenv("CLAUDESWAP_E2E_REAL") != "1" {
		t.Skip("set CLAUDESWAP_E2E_REAL=1 to run against the real claude CLI")
	}
	if runtime.GOOS == "windows" {
		t.Skip("exec is unix-only")
	}
	realClaude, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("claude not installed")
	}
	home, _ := os.UserHomeDir()
	var installed struct {
		Plugins map[string]any `json:"plugins"`
	}
	b, err := os.ReadFile(filepath.Join(home, ".claude", "plugins", "installed_plugins.json"))
	if err != nil || json.Unmarshal(b, &installed) != nil || len(installed.Plugins) == 0 {
		t.Skip("no installed plugins to toggle")
	}

	csHome := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(csHome, "profiles"), 0o755))
	must(t, os.WriteFile(filepath.Join(csHome, "profiles", "bare.yaml"), []byte("plugins: []\nskills: [zz-claudeswap-probe]\n"), 0o644))
	probe := filepath.Join(csHome, "skills", "zz-claudeswap-probe")
	must(t, os.MkdirAll(probe, 0o755))
	must(t, os.WriteFile(filepath.Join(probe, "SKILL.md"),
		[]byte("---\nname: zz-claudeswap-probe\ndescription: claudeswap e2e probe, never use\n---\nprobe\n"), 0o644))
	var userSkills []string
	if entries, err := os.ReadDir(filepath.Join(home, ".claude", "skills")); err == nil {
		for _, e := range entries {
			if _, err := os.Stat(filepath.Join(home, ".claude", "skills", e.Name(), "SKILL.md")); err == nil && !strings.HasPrefix(e.Name(), ".") {
				userSkills = append(userSkills, e.Name())
			}
		}
	}

	type session struct{ plugins, skills []string }
	loaded := func(profile string) session {
		c := exec.Command(filepath.Join(binDir, "claudeswap"), "run", "--",
			"-p", "ok", "--max-turns", "1", "--output-format", "stream-json", "--verbose")
		c.Env = append(os.Environ(), "CLAUDESWAP_HOME="+csHome, "CLAUDESWAP_CLAUDE_BIN="+realClaude, "CLAUDE_PROFILE="+profile)
		out, _ := c.Output()
		for line := range strings.SplitSeq(string(out), "\n") {
			var msg struct {
				Subtype string `json:"subtype"`
				Plugins []struct {
					Name string `json:"name"`
				} `json:"plugins"`
				Skills []any `json:"skills"`
			}
			if json.Unmarshal([]byte(line), &msg) == nil && msg.Subtype == "init" {
				var s session
				for _, p := range msg.Plugins {
					s.plugins = append(s.plugins, p.Name)
				}
				for _, sk := range msg.Skills {
					s.skills = append(s.skills, fmt.Sprint(sk))
				}
				return s
			}
		}
		t.Fatalf("no init message from claude:\n%s", out)
		return session{}
	}

	baseline, bare := loaded(""), loaded("bare")
	for id := range installed.Plugins {
		name, _, _ := strings.Cut(id, "@")
		if slices.Contains(bare.plugins, name) {
			t.Errorf("plugin %s still loaded with an empty profile (loaded: %v)", name, bare.plugins)
		}
	}
	for _, s := range userSkills {
		if slices.Contains(bare.skills, s) {
			t.Errorf("user skill %s not listed in the profile but still loaded: %v", s, bare.skills)
		}
	}
	if !slices.Contains(bare.skills, "zz-claudeswap-probe") {
		t.Errorf("pool skill listed in the profile was not loaded: %v", bare.skills)
	}
	if slices.Contains(baseline.skills, "zz-claudeswap-probe") {
		t.Errorf("pool skill must not load without a profile: %v", baseline.skills)
	}
	t.Logf("without profile: %+v", baseline)
	t.Logf("profile bare:    %+v", bare)
}
