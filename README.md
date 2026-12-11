# 🤖 claudeswap

Profile switcher for [Claude Code](https://docs.claude.com/en/docs/claude-code): define profiles
(`developer`, `researcher`, `video-editor`…) with their own plugins, skills, MCP servers, model and settings,
and switch between them **per terminal**, without touching your `~/.claude/settings.json`.

It is [kubeswap](https://github.com/ebarped/kubeswap)'s sibling: same idea (interactive list,
`claudeswap <name>`, `claudeswap none`), but for Claude.

```console
$ claudeswap                # interactive picker
$ claudeswap developer      # use "developer" in this terminal
🤖 profile developer active in this shell
$ claude                    # starts Claude Code with that profile
$ claudeswap none           # back to your normal configuration
```

## Why

Claude Code loads every enabled plugin, skill and MCP server into every session. If you do very
different things (coding, research, video editing), you end up with context and tools you don't
need. claudeswap lets you group all of that into profiles and pick one per terminal.

## Quickstart

```bash
go install github.com/ebarped/claudeswap@latest

# fish (~/.config/fish/config.fish)
claudeswap init fish | source
# bash (~/.bashrc) / zsh (~/.zshrc)
eval "$(claudeswap init bash)"   # or: init zsh

claudeswap new developer         # template listing your installed plugins
claudeswap edit developer        # keep only the ones you want
claudeswap developer
claude
```

Show the active profile in your prompt with `claudeswap_prompt` → [docs/prompt.md](docs/prompt.md).

## How it works

1. A profile is a YAML file in `~/.config/claudeswap/profiles/`.
2. `claudeswap <profile>` validates it, generates `~/.config/claudeswap/generated/<profile>.<hash>.settings.json`
   (plus `.mcp.json` if it defines MCP servers) and exports `CLAUDE_PROFILE=<profile>` **in the current shell only**.
3. The shell integration wraps `claude`: every launch runs
   `claude --settings <profile>.settings.json [--mcp-config … [--strict-mcp-config]] <your args>`.
4. Claude Code merges `--settings` with your `~/.claude/settings.json` **key by key**. That is why the
   profile lists every installed plugin you don't want as `false`: a missing key would leave it enabled.
5. Skills are plain folders, no plugin needed. Skills in `~/.claude/skills/` that the profile leaves out
   get `skillOverrides: off`; skills from claudeswap's own pool (`~/.config/claudeswap/skills/`) that the
   profile lists are exposed through `--add-dir`. See [docs/profiles.md](docs/profiles.md#skills).

Your `~/.claude/settings.json` is never modified. Details in [docs/how-it-works.md](docs/how-it-works.md).

## What happens with several terminals

The question that drove the design: *I have a terminal running Claude with profile A, I switch to
B and open another Claude. Which profile does each one have?*

| Scenario | Terminal 1 (opened with A) | Terminal 2 (switches to B) | New terminal |
|---|---|---|---|
| **claudeswap** (per-shell profile + `--settings`) | **A**, untouched | **B** | **B** (last chosen) |
| Tools that copy files over `~/.claude` | Mixed: A's plugins/MCP already loaded, but B's hot-reloaded settings (permissions, hooks…). Fully B after a restart or `/resume` | B | B |
| fish with `set -U` (universal variable) | Switches to B the next time you launch `claude` | B | B |

That is why claudeswap:

- does **not** write to `~/.claude/settings.json`;
- exports `CLAUDE_PROFILE` with `set -gx` in fish (never `-U`) and `export` in bash/zsh;
- names generated files after their content: if you edit a profile, open sessions keep reading their
  original file, which is never rewritten;
- writes those files atomically, so launching profiles in parallel is safe.

All of this is covered by e2e tests with real shells (`TestTerminalsDoNotAffectEachOther`). The zsh
ones are skipped when zsh is not installed.

## Comparison with other tools

Research from December 2026. ✅ yes · ❌ no · ➖ partial · ❓ not verified.

| Tool | Mechanism | Plugins | MCP | Skills | CLAUDE.md | Scope | Open sessions untouched | TUI | Shell prompt | Stack |
|---|---|---|---|---|---|---|---|---|---|---|
| **claudeswap** | `--settings` + `--mcp-config` + `--add-dir` per launch, per-shell env var | ✅ | ✅ | ✅ plain folders | ❌ | Per terminal | ✅ | ✅ | ✅ fish/bash/zsh | Go |
| [julianleopold/claude-profiles](https://github.com/julianleopold/claude-profiles) | Copies files over `~/.claude` | ✅ | ✅ | ➖ commands | ✅ | Global | ❌ | ❌ | ❌ (statusline yes) | TS/npm |
| [ccprofile](https://github.com/bman95/ccprofile) | Moves skills to `*-disabled/` and edits `enabledPlugins` | ✅ | ✅ | ✅ | ❌ | Global | ❌ | ❌ | ❌ | TS/npm |
| [SkillPool](https://github.com/jijia-Huang/SkillPool) | Launcher with `--settings`, `--strict-mcp-config` | ➖ whole plugin | ✅ | ✅ | ✅ | Per session | ✅ | ❌ | ❌ (statusline yes) | Python + plugin |
| [jhughes-dev/claude-profiles](https://github.com/jhughes-dev/claude-profiles) | One profile = one git branch in `.claude/` | ➖ | ➖ | ✅ | ✅ | Per workspace | ➖ | ✅ (slash cmd) | ❌ | Plugin |
| [mcp-profile-switcher](https://github.com/isaacjaco4911/mcp-profile-switcher) | Switches MCP sets across several clients | ❌ | ✅ | ❌ | ❌ | ❓ | ❓ | ❓ | ❓ | ❓ |
| `CLAUDE_CONFIG_DIR` ([claude-profile-switch](https://github.com/guibes/claude-profile-switch), [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles), [claudenv](https://dev.to/bodasooqa/i-built-nvm-style-account-manager-for-claude-code-47na)…) | A full config directory per profile | ✅ | ✅ | ✅ | ✅ | Per terminal | ✅ | ❓ | ➖ some | various |
| [CC Switch](https://cc-switch.org/) | Switches providers/endpoints | ❌ | ➖ | ❌ | ❌ | ❓ | ❓ | GUI | ❌ | ❓ |

In short:

- Tools that copy files over `~/.claude` are simple but global: switching affects every terminal.
- `CLAUDE_CONFIG_DIR` isolates everything, but **duplicates the whole configuration** (login, history,
  memory) per profile. It is meant for switching accounts, not "work modes".
- claudeswap and SkillPool overlay a profile on top of your normal configuration at launch time.
  claudeswap adds the TUI picker, the shell prompt and a dependency-free binary.

## Limitations

- **Organization-managed plugins** (managed settings) cannot be disabled from a profile.
- **Plugin skills** follow their plugin: enable or disable the plugin. Built-in and organization skills
  are always available.
- **CLAUDE.md** does not change per profile.
- Switching profile affects the **next** `claude` session in that terminal, not one already running.

## Documentation

| Doc | Contents |
|---|---|
| [installation.md](docs/installation.md) | Install and enable the shell integration |
| [switching-profiles.md](docs/switching-profiles.md) | Switch, inspect and clear the active profile |
| [profiles.md](docs/profiles.md) | YAML format, creating and editing profiles, per-profile skills |
| [prompt.md](docs/prompt.md) | Show the profile in fish, bash, zsh, starship, tide and Claude's statusline |
| [how-it-works.md](docs/how-it-works.md) | Internals and design rationale |
| [testing.md](docs/testing.md) | Unit, e2e and real-`claude` tests |
| [troubleshooting.md](docs/troubleshooting.md) | Common problems |

## Development

```bash
make test        # unit + e2e (fake claude, real fish/bash/zsh if installed)
make test-real   # also e2e against the real claude (2 tiny API calls)
make lint
```
# claudeswap
