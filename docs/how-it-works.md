# How it works

## Flow

```
claudeswap developer
  ├─ loads profiles/developer.yaml           (fails → nothing changes)
  ├─ reads installed plugins from ~/.claude
  ├─ reads skills from ~/.claude/skills and ~/.config/claudeswap/skills
  ├─ writes generated/developer.<hash>.settings.json (+ .mcp.json, + .skills/ links)
  └─ writes "developer" to $CLAUDESWAP_RESULT_FILE
        └─ the shell function runs: set -gx / export CLAUDE_PROFILE=developer

claude --resume
  └─ shell function → claudeswap run -- --resume
        ├─ regenerates the profile files (in case the YAML or the plugins changed)
        └─ exec claude --settings …developer.<hash>.settings.json [--mcp-config … --strict-mcp-config] [--add-dir …developer.<hash>.skills] --resume
```

`run` uses `exec`: the claudeswap process is replaced by `claude`, with no process in between.

## Why every unwanted plugin is set to `false`

Verified with Claude Code 2.1.345: `--settings` is merged with `~/.claude/settings.json`
**key by key** inside `enabledPlugins`.

| `--settings` | Result |
|---|---|
| `{"enabledPlugins":{"claude-hud@claude-hud":false}}` | claude-hud disabled ✅ |
| `{"enabledPlugins":{}}` | Everything still enabled ❌ |

So claudeswap generates the full list: `true` for the profile's plugins and `false` for every other
known plugin. Known plugins are the union of:

- `~/.claude/plugins/installed_plugins.json`
- the `enabledPlugins` keys in `~/.claude/settings.json`

It is recomputed on every launch, so a plugin installed yesterday is disabled today in the profiles
that don't list it.

## Skills without plugins

Verified with Claude Code 2.1.345, and documented in the skills docs:

| Mechanism | Effect |
|---|---|
| `"skillOverrides": {"x": "off"}` in `--settings` | Skill `x` from `~/.claude/skills` disappears from the session ✅ |
| `"permissions": {"deny": ["Skill(x)"]}` | Only blocks invoking it; it stays listed ❌ |
| `--add-dir D` | Loads `D/.claude/skills/*` with their plain names ✅ |
| `--plugin-dir P` | Works, but prefixes every skill (`plugin:skill`) |

So a profile with `skills:` gets `skillOverrides: off` for every unlisted user skill, and a generated
`<profile>.<hash>.skills/.claude/skills/` folder of symlinks to the listed pool skills, passed with
`--add-dir`.

## Why per terminal and not global

If a profile were applied by writing to `~/.claude/settings.json`:

- Open sessions keep the plugins/MCP servers they started with, but Claude Code hot-reloads part of
  the settings (permissions, hooks…). Result: a mix of two profiles.
- Any new `claude`, in any terminal, would use the last profile picked.

claudeswap never writes there. The profile is a shell environment variable and is applied with flags
when `claude` starts. Each session has a fixed profile from start to finish.

## Concurrency

- Every generated file name includes a hash of its content. An existing file is never rewritten
  with different content: if you edit a profile and launch `claude` in another terminal, a new file
  is created and open sessions keep theirs, even if Claude Code were watching that file.
- Files are written to a temp file and renamed (atomic).
- Two terminals with the same profile and content share a file, identical byte for byte.

`TestConcurrentTerminalsKeepTheirOwnProfile` launches 15 sessions in parallel to check this.

## Environment variables

| Variable | Use |
|---|---|
| `CLAUDE_PROFILE` | Active profile of the shell (managed by the integration) |
| `CLAUDESWAP_HOME` | Config root (default `$XDG_CONFIG_HOME/claudeswap`) |
| `CLAUDESWAP_CLAUDE_BIN` | Path (or name in `PATH`) of `claude`. If unset, `claude` from `PATH` or `~/.claude/local/claude` |
| `CLAUDESWAP_RESULT_FILE` | Internal: set by the shell function |
| `CLAUDE_CONFIG_DIR` | Claude Code's own; claudeswap honours it to read your plugins |
