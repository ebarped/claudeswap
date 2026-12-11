# Switching profiles

Every change affects **only the terminal where you make it** and the `claude` sessions you start
afterwards in it.

## Interactive picker

```bash
claudeswap
```

| Key | Action |
|---|---|
| `↑` `↓` / `j` `k` | Move |
| `tab` / `shift+tab` | Next / previous (wraps around) |
| `/` | Filter by name |
| `enter` | Use the profile |
| `esc` / `q` | Quit without changing anything |

The active profile is marked with `· active`.

## Directly

```bash
claudeswap developer        # or: claudeswap use developer
claudeswap none             # no profile: claude uses your ~/.claude as is
```

If the profile does not exist or its YAML has errors, the command fails and **the active profile
does not change**.

## Inspecting the state

```bash
claudeswap current          # active profile name, or "none"
claudeswap list             # every profile, * marks the active one
claudeswap show             # what the active profile generates and the exact claude command
claudeswap show researcher  # same for another profile
claudeswap skills           # every skill a profile can pick, and where it lives
```

## Starting Claude

With the integration loaded, use `claude` as usual; arguments are passed through untouched:

```bash
claude
claude --resume
claude -p "summarize this file"
```

Without the integration, or from scripts:

```bash
CLAUDE_PROFILE=researcher claudeswap run -- -p "hello"
```

To skip the profile once: `command claude` (fish/bash/zsh).

## New terminals

A new terminal starts with the **last profile you chose** in any terminal (`claudeswap init`
reads it from `~/.config/claudeswap/last-profile`). Terminals that are already open keep their own
profile: choosing one only changes the current shell and the default for shells opened later.

- After `claudeswap none`, new terminals start without a profile.
- A shell that inherits `CLAUDE_PROFILE` (e.g. a nested shell) keeps it.
- If the remembered profile was deleted or no longer loads, the new terminal starts without one.

To always start with a fixed profile instead, set it **after** the integration:

```fish
# fish
set -gx CLAUDE_PROFILE developer
```

```bash
# bash / zsh
export CLAUDE_PROFILE=developer
```

Do not use `set -U` in fish: universal variables are shared instantly across all your shells and
would break per-terminal isolation.

## Sessions already running

A `claude` session that is already running keeps its profile. To apply the new one, quit and start
`claude` again (`claude --continue` brings the conversation back).
