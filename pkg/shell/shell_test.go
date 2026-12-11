package shell

import (
	"strings"
	"testing"
)

func TestInitSupportedShells(t *testing.T) {
	for _, sh := range []string{"fish", "bash", "zsh"} {
		script, err := Init(sh)
		if err != nil {
			t.Fatalf("%s: %v", sh, err)
		}
		for _, want := range []string{"claudeswap", "claude", "claudeswap_prompt", "CLAUDESWAP_RESULT_FILE", "CLAUDE_PROFILE", "command claudeswap"} {
			if !strings.Contains(script, want) {
				t.Errorf("%s script missing %q", sh, want)
			}
		}
	}
}

func TestInitFishUsesGlobalNotUniversal(t *testing.T) {
	s, _ := Init("fish")
	if !strings.Contains(s, "set -gx CLAUDE_PROFILE") || strings.Contains(s, "set -U") {
		t.Fatal("fish must export per-shell (-gx), never universal (-U)")
	}
}

func TestInitUnknownShell(t *testing.T) {
	if _, err := Init("powershell"); err == nil {
		t.Fatal("unknown shell must fail")
	}
}

func TestSupported(t *testing.T) {
	if strings.Join(Supported(), ",") != "bash,fish,zsh" {
		t.Fatalf("got %v", Supported())
	}
}

func TestPosixScriptsSurviveAliasesAndErrexit(t *testing.T) {
	for _, sh := range []string{"bash", "zsh"} {
		s, _ := Init(sh)
		if !strings.Contains(s, "unalias claude") || !strings.Contains(s, "unalias claudeswap") {
			t.Errorf("%s: must drop existing aliases before defining functions", sh)
		}
		if !strings.Contains(s, "|| rc=$?") {
			t.Errorf("%s: must capture the exit code without tripping set -e", sh)
		}
	}
}
