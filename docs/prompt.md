# Showing the profile in your prompt

The integration exports `CLAUDE_PROFILE` and defines `claudeswap_prompt`, which prints `🤖 <profile>`
(nothing when there is no profile). Reading a variable is instant: it does not slow your prompt down.

## fish

Right prompt (leaves your current prompt alone):

```fish
# ~/.config/fish/functions/fish_right_prompt.fish
function fish_right_prompt
    claudeswap_prompt
end
```

Or inside your existing `fish_prompt`:

```fish
function fish_prompt
    set -l cs (claudeswap_prompt)
    test -n "$cs"; and echo -n (set_color d97757)$cs(set_color normal)' '
    # … rest of your prompt
end
```

### tide

```fish
function _tide_item_claude
    set -q CLAUDE_PROFILE; and _tide_print_item claude '🤖 '$CLAUDE_PROFILE
end
set -U tide_claude_color D97757
set -U tide_claude_bg_color normal
set -Ua tide_right_prompt_items claude
tide reload
```

(Here `set -U` is fine: it configures tide, not the profile.)

## bash

```bash
# ~/.bashrc, after the integration
PS1='$(p=$(claudeswap_prompt); [ -n "$p" ] && printf "%s " "$p")'"$PS1"
```

The single quotes matter: they make it evaluate on every prompt, not once at load time.

## zsh

```zsh
# ~/.zshrc, after the integration
setopt PROMPT_SUBST
RPROMPT='$(claudeswap_prompt)'
```

## starship

No function needed, it reads the variable directly:

```toml
# ~/.config/starship.toml
[env_var.CLAUDE_PROFILE]
format = "[🤖 $env_value]($style) "
style = "bold #d97757"
```

## Inside Claude Code (statusline)

`claude` gets `CLAUDE_PROFILE` in its environment, so the statusline can show it:

```json
{
  "statusLine": {
    "type": "command",
    "command": "echo \"🤖 ${CLAUDE_PROFILE:-none}\""
  }
}
```

If you already use a statusline, add `CLAUDE_PROFILE` to its command instead of replacing it.
You can also put it in the `settings:` block of a specific profile.

### claude-hud

claude-hud shows the output of `--extra-cmd` on its first line. That option only works with
`CLAUDE_HUD_ALLOW_EXTRA_CMD=1` in the HUD's environment. Keep your current `node … statusline.mjs`
command and wrap it like this in `~/.claude/settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "CLAUDE_HUD_ALLOW_EXTRA_CMD=1 '/path/to/node' '/home/you/.claude/plugins/claude-hud/statusline.mjs' --extra-cmd 'printf %s \"${CLAUDE_PROFILE:+🤖 $CLAUDE_PROFILE}\"'"
  }
}
```

Result: `[Opus] │ claudeswap git:(main) │ 🤖 dev`. Without a profile nothing is added. Use absolute
paths (copy them from your current command): `~` is not expanded inside quotes. Running `/hud`
setup again may rewrite the command; add the wrapper back if the profile disappears.
