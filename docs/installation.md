# Installation

## 1. Binary

```bash
go install github.com/ebarped/claudeswap@latest
```

Or from the repo:

```bash
make build            # goreleaser, binary goes to dist/
go build -o ~/.local/bin/claudeswap .
```

Requirements: Linux or macOS and Claude Code installed. claudeswap looks for `claude` in this order:

1. `CLAUDESWAP_CLAUDE_BIN` (a path or a name in `PATH`)
2. `claude` in `PATH`
3. `~/.claude/local/claude` (Claude Code's local install, usually reached through an alias)

## 2. Shell integration (required)

A program cannot change the variables of the shell that started it. The integration defines three
functions in your shell:

| Function | What it does |
|---|---|
| `claudeswap` | Calls the binary and exports/unsets `CLAUDE_PROFILE` in **this** shell |
| `claude` | Starts Claude Code with the active profile (`claudeswap run -- …`) |
| `claudeswap_prompt` | Prints `🤖 <profile>` for your prompt |

### fish

`~/.config/fish/config.fish`:

```fish
if type -q claudeswap
    claudeswap init fish | source
end
```

### bash

`~/.bashrc`:

```bash
command -v claudeswap >/dev/null && eval "$(claudeswap init bash)"
```

### zsh

`~/.zshrc`:

```zsh
command -v claudeswap >/dev/null && eval "$(claudeswap init zsh)"
```

If you have an `alias claude=…` (Claude Code's local install adds one), the bash/zsh integration
removes it before defining its functions, because an alias always takes precedence over a function.
Load the integration **after** any `claude` alias, or remove that alias.

### Short name (e.g. `cs`)

Copying or symlinking the binary as `cs` does **not** work: `cs` would run the binary directly and
skip the shell function. Define `cs` as a function that calls the `claudeswap` function instead, after
the integration:

```fish
# fish
function cs --wraps claudeswap
    claudeswap $argv
end
```

```bash
# bash / zsh
cs() { claudeswap "$@"; }
```

Open a new terminal and check:

```console
$ type claude          # must be a function
$ claudeswap current
none
```

## 3. First profile

```bash
claudeswap new developer
claudeswap edit developer
claudeswap developer
```

Next: [switching-profiles.md](switching-profiles.md).

## Uninstall

1. Remove the `claudeswap init` line from your shell config.
2. `rm -rf ~/.config/claudeswap` and the binary.

Your `~/.claude` needs no cleanup: claudeswap never writes there.
