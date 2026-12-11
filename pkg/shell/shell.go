// Package shell renders the shell integration printed by `claudeswap init`.
//
// A child process cannot change its parent's environment, so the integration
// defines a `claudeswap` shell function: it gives the binary a temp file
// (CLAUDESWAP_RESULT_FILE), and after the binary exits it exports
// CLAUDE_PROFILE in the *current* shell only. It also wraps `claude` so every
// session starts with the active profile, and adds `claudeswap_prompt` for
// prompts.
package shell

import (
	"fmt"
	"maps"
	"slices"
)

const fish = `# claudeswap shell integration (fish)
# Load it with: claudeswap init fish | source

# fish aliases are functions: defining ours replaces any "alias claude=...".

function claudeswap --description 'Switch the Claude Code profile of this shell'
    set -l result (command mktemp)
    or return 1
    CLAUDESWAP_RESULT_FILE=$result command claudeswap $argv
    set -l rc $status
    if test -s $result
        set -l selected (string trim < $result)
        if test "$selected" = none
            set -e CLAUDE_PROFILE
        else
            # -gx: this shell only. Never -U, it would leak to every shell.
            set -gx CLAUDE_PROFILE $selected
        end
    end
    command rm -f $result
    return $rc
end

function claude --wraps claude --description 'claude with the active claudeswap profile'
    command claudeswap run -- $argv
end

function claudeswap_prompt --description 'Print the active claudeswap profile'
    if set -q CLAUDE_PROFILE; and test -n "$CLAUDE_PROFILE"
        printf '🤖 %s' $CLAUDE_PROFILE
    end
end
`

const posix = `# claudeswap shell integration (%[1]s)
# Load it with: eval "$(claudeswap init %[1]s)"

# An alias would hijack the function definitions below (and always wins
# over a function), so drop them first.
unalias claudeswap claude 2>/dev/null || true

claudeswap() {
    local result rc selected
    result="$(command mktemp)" || return 1
    rc=0
    CLAUDESWAP_RESULT_FILE="$result" command claudeswap "$@" || rc=$?
    if [ -s "$result" ]; then
        selected="$(cat "$result")"
        if [ "$selected" = none ]; then
            unset CLAUDE_PROFILE
        else
            export CLAUDE_PROFILE="$selected"
        fi
    fi
    command rm -f "$result"
    return $rc
}

claude() {
    command claudeswap run -- "$@"
}

claudeswap_prompt() {
    if [ -n "${CLAUDE_PROFILE:-}" ]; then
        printf '🤖 %%s' "$CLAUDE_PROFILE"
    fi
}
`

var scripts = map[string]string{
	"fish": fish,
	"bash": fmt.Sprintf(posix, "bash"),
	"zsh":  fmt.Sprintf(posix, "zsh"),
}

// Supported lists the shells Init accepts.
func Supported() []string {
	return slices.Sorted(maps.Keys(scripts))
}

// Init returns the integration script for shell.
func Init(shell string) (string, error) {
	s, ok := scripts[shell]
	if !ok {
		return "", fmt.Errorf("unsupported shell %q (supported: %v)", shell, Supported())
	}
	return s, nil
}

// Start returns the line that makes a new shell start with profile name.
func Start(shell, name string) string {
	if shell == "fish" {
		return "set -gx CLAUDE_PROFILE " + name + "\n"
	}
	return "export CLAUDE_PROFILE=" + name + "\n"
}
