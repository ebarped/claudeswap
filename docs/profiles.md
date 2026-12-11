# Profiles

A profile is a YAML file at `~/.config/claudeswap/profiles/<name>.yaml` (or `.yml`).

## Creating

```bash
claudeswap new video-editor
```

It generates a commented template with **all your installed plugins** in `plugins` and **all your
`~/.claude/skills`** in `skills` (pool skills appear commented out). Delete the ones you don't want.

Valid names: letters, digits, `.`, `_` and `-`, starting with a letter or digit.

Reserved names (they could not be selected with `claudeswap <name>`): `none` and the subcommands
`use`, `list`, `ls`, `current`, `show`, `new`, `edit`, `init`, `run`, `version`, `help` and `completion`.

## Editing

```bash
claudeswap edit video-editor   # uses $VISUAL, then $EDITOR, then vi
claudeswap edit                # edits the active profile
```

When the editor closes, claudeswap validates the profile and shows any errors. You can also edit the
file by hand: it is read again **every time you launch `claude`**, no extra steps.

## Format

```yaml
description: Video editing with ffmpeg

# EXACT set of enabled plugins. Any other installed plugin is disabled.
#   - key missing                          → inherit ~/.claude/settings.json
#   - plugins: [] or "plugins:" with no items → disable all
plugins:
  - video-skills@local
  - claude-hud@claude-hud

# EXACT set of enabled skills (plain folders, see "Skills" below).
#   - key missing                          → ~/.claude/skills as is, no pool skills
#   - skills: [] or "skills:" with no items → no skills from either place
skills:
  - ffmpeg-recipes

# Model for this profile's sessions.
model: opus

# If present, ONLY these MCP servers (--strict-mcp-config).
#   - key missing                           → inherit your usual MCP servers
#   - mcpServers: {} or empty "mcpServers:" → no MCP servers
#   - mcpStrict: false → ADD these to your servers and claude.ai connectors
mcpServers:
  ffmpeg:
    command: ffmpeg-mcp
    args: ["--stdio"]

# Any other Claude Code setting, as is.
settings:
  permissions:
    allow: ["Bash(ffmpeg:*)"]

# Extra flags for the claude CLI (before yours).
claudeArgs: []
```

### MCP servers with API keys

Write `${VAR}` instead of the key. claude expands it when it starts, so the key stays in your
environment and never reaches the profile or the generated files. `mcpStrict: false` keeps your
claude.ai connectors (strict mode drops them too):

```yaml
mcpStrict: false
mcpServers:
  context7:
    type: http
    url: https://mcp.context7.com/mcp
    headers:
      CONTEXT7_API_KEY: ${CONTEXT7_API_KEY}
```

| Field | Type | Missing | Present |
|---|---|---|---|
| `description` | string | — | Shown in the picker and in `list` |
| `plugins` | list | Inherit your plugins | Exactly these; the rest `false` (empty = none) |
| `skills` | list | `~/.claude/skills` as is | Exactly these, from `~/.claude/skills` or the pool (empty = none) |
| `model` | string | Inherit | Overrides `settings.model` |
| `mcpServers` | map | Inherit your MCP servers | Only these (`{}` = none); `${VAR}` expanded by claude |
| `mcpStrict` | bool | `true` | `false`: add `mcpServers` to your servers and claude.ai connectors |
| `settings` | map | — | Merged with your settings.json |
| `claudeArgs` | list | — | Added when launching `claude` |

An unknown field (e.g. a typo like `pluginz`) is an error: claudeswap does not start `claude` with a
profile it does not understand.

Plugin identifiers are the ones from `claude plugin list` / `~/.claude/settings.json`
(`name@marketplace`). If you list one that is not installed, claudeswap warns but keeps it enabled.

## Examples

In [`examples/`](../examples): `developer.yaml`, `researcher.yaml`, `video-editor.yaml`.

```bash
cp examples/*.yaml ~/.config/claudeswap/profiles/
```

## Skills

A skill is a plain folder with a `SKILL.md`, no plugin needed. A profile picks skills from two places:

| Place | Without a profile | With a profile that has `skills:` |
|---|---|---|
| `~/.claude/skills/<name>/` | Always loaded | Loaded only if listed; otherwise `skillOverrides: off` |
| `~/.config/claudeswap/skills/<name>/` (the **pool**) | Never loaded | Loaded only if listed, through `--add-dir` |

Rule of thumb:

- Skills you want almost everywhere → keep them in `~/.claude/skills/` and leave them out of the
  profiles that should not have them.
- Skills that only make sense in one or two profiles → move them to the pool, so plain `claude` and
  the other profiles never see them:

```bash
mkdir -p ~/.config/claudeswap/skills
mv ~/.claude/skills/ffmpeg-recipes ~/.config/claudeswap/skills/
```

```console
$ claudeswap skills
SKILL               SOURCE
ffmpeg-recipes      pool (only in profiles that list it)
in-your-own-words   ~/.claude/skills (on unless a profile leaves it out)
```

Details:

- The skill name is its folder name. If it exists in both places, the `~/.claude/skills` one is used.
- `settings.skillOverrides` in a profile wins over the generated one, so you can also use the other
  values Claude Code supports (`name-only`, `user-invocable-only`).
- Skills that come from a plugin follow their plugin (`plugins:`).
- `--add-dir` also gives Claude read access to that generated folder, which only holds links to the
  listed pool skills.

## Where files live

| Path | Contents |
|---|---|
| `~/.config/claudeswap/profiles/` | Your profiles (keep them in your dotfiles) |
| `~/.config/claudeswap/skills/` | Skill pool: skills only loaded by profiles that list them |
| `~/.config/claudeswap/generated/` | Generated settings/MCP (`<profile>.<hash>.settings.json`) and pool skill links (`<profile>.<hash>.skills/`); do not edit them. They can be deleted when no `claude` session is running |

`CLAUDESWAP_HOME` changes the root (`$XDG_CONFIG_HOME/claudeswap` by default). `CLAUDE_CONFIG_DIR`
is honoured when looking for your installed plugins.
