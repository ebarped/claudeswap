# Tests

```bash
make test        # go test ./...
make test-real   # + e2e against the real claude
```

## Unit tests

One `_test.go` file per package. The code was written with TDD: tests first, then the implementation.

| Package | Covers |
|---|---|
| `pkg/config` | Default paths, XDG and overrides |
| `pkg/profile` | Loading, reserved names, `plugins` missing vs `[]` vs empty, unknown fields, template, the `examples/` profiles |
| `pkg/plugins` | Union of installed plugins and settings.json |
| `pkg/skills` | Discovering user and pool skills (hidden dirs, dirs without SKILL.md, symlinks) |
| `pkg/settings` | Settings/MCP generation, explicit `false`, skill selection (`skillOverrides`, pool skills, duplicates), skills dir for `--add-dir`, warnings, atomic writes, a file in use is never rewritten |
| `pkg/launcher` | Arguments, environment and locating `claude` (override, `PATH`, local install) |
| `pkg/shell` | Integration scripts (fish uses `-gx`, never `-U`; bash/zsh drop aliases and survive `set -e`) |
| `internal/tui` | Selection, tab wrap-around, cancel, active marker |
| `cmd` | Every subcommand, with `exec` and the TUI swapped out; every subcommand is a reserved name |

## End-to-end (`test/e2e`)

They run with `go test` like any unit test. `TestMain` builds the real binary and puts a fake
`claude` in `PATH` that records every launch: profile, arguments and the settings received. Each
test creates an isolated `HOME`, so it never touches your configuration.

| Test | Checks |
|---|---|
| `TestSwitchingProfileChangesWhatClaudeLoads` | Each profile launches `claude` with its plugins/skills/MCP/model; without a profile, `claude` is untouched |
| `TestUserSettingsAreNeverModified` | `~/.claude/settings.json` stays identical byte for byte |
| `TestConcurrentTerminalsKeepTheirOwnProfile` | 15 parallel launches, none gets another's profile |
| `TestEditedProfileAppliesToNextLaunch` | Editing the YAML affects the next launch |
| `TestBrokenProfileDoesNotLaunchClaude` | A YAML with errors does not start `claude` |
| `TestShellIntegration/{fish,bash,zsh}` | Full flow in real shells: use, prompt, `current`, launch with args containing spaces/quotes/`--`, an unknown profile keeps the active one, `none` |
| `TestShellIntegrationWithAliasAndStrictMode/{fish,bash,zsh}` | With a pre-existing `alias claude=…` and `set -eu`: the wrapper still works, a failure does not kill the shell and no temp files are left |
| `TestTerminalsDoNotAffectEachOther/{fish,bash,zsh}` | Terminal 1 picks A and waits; terminal 2 switches to B and launches; terminal 1 launches and is still on A; a new terminal starts with B (last chosen) |

Shells that are not installed are skipped (`SKIP`).

### Checking that the tests catch bugs

Several tests were validated by breaking the code on purpose and checking that they fail:

| Bug introduced | Test that catches it |
|---|---|
| fish uses `set -U` instead of `set -gx` | `TestTerminalsDoNotAffectEachOther/fish` |
| Not setting unlisted plugins to `false` | `TestSwitchingProfileChangesWhatClaudeLoads`, `TestEditedProfileAppliesToNextLaunch` |
| Removing the bash `unalias` | `TestShellIntegrationWithAliasAndStrictMode/bash` |

The fish tests run **without** `--no-config`: with that flag fish neither saves nor loads universal
variables, and the test could not catch a leak through `set -U`.

## Against the real Claude (optional)

```bash
CLAUDESWAP_E2E_REAL=1 go test -run TestRealClaude -v ./test/e2e/
```

Starts your real `claude` with a profile that has `plugins: []` and a single pool skill, and checks in
the `init` message of `--output-format stream-json` that none of your installed plugins nor your
`~/.claude/skills` is loaded, that the pool skill is, and that it is not loaded without the profile. It reads your
`~/.claude` but never writes to it. It makes two tiny API calls.
