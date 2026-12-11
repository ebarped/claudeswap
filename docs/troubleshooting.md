# Troubleshooting

## "this shell was not changed"

The binary ran directly, without the shell function. The usual cause is calling it by path
(`./claudeswap`, `~/go/bin/claudeswap`…): only the bare name `claudeswap` goes through the function.
Otherwise the integration is not loaded. Load the integration
([installation.md](installation.md)) and open a new terminal. Check with `type claudeswap`: it must
be a function.

## `claude` ignores the profile

- `type claude` must say it is a function. In bash/zsh an alias always beats a function. The
  integration removes existing `claude`/`claudeswap` aliases when it loads, but an alias defined
  **afterwards** hides it again: remove it or move the `claudeswap init` line to the end of your rc.
- `claudeswap current` must show the profile.
- `claudeswap show` prints the exact command that is launched.

## "claude not found"

claudeswap cannot find the binary. Point to it: `export CLAUDESWAP_CLAUDE_BIN=/path/to/claude`
(see [installation.md](installation.md)).

## `claude` does not start: "profile X not found"

This terminal's active profile no longer exists (you deleted or renamed it). Pick another with
`claudeswap`, or go back to your normal configuration with `claudeswap none`.

## A plugin is still loaded with the profile

- Check the exact identifier (`name@marketplace`) with `claudeswap show`.
- Plugins enforced by your organization (managed settings) cannot be disabled.
- Inside Claude, `/plugin` shows what is loaded.

## "plugin X is not installed"

The profile lists a plugin that is neither in `installed_plugins.json` nor in your `settings.json`.
Install it (`claude plugin install X`) or remove it from the profile. It is only a warning.

## A skill shows up in a profile that does not list it

- The profile needs a `skills:` key: without it, `~/.claude/skills` is inherited as is.
- `claudeswap skills` shows where each skill lives; `claudeswap show` shows the generated
  `skillOverrides` and `--add-dir`.
- Skills from plugins follow their plugin; built-in and organization skills are always there.

## A pool skill does not load

- It must be a folder with a `SKILL.md` directly inside `~/.config/claudeswap/skills/`.
- The profile must list it by folder name. `claudeswap show` warns about names it cannot find.

## I switched profile but the open session did not change

That is intended: each session keeps the profile it started with. Quit and run `claude --continue`.

## Debug logs

```bash
claudeswap --loglevel debug show developer
CLAUDE_PROFILE=developer claudeswap --loglevel debug run -- --version
```
