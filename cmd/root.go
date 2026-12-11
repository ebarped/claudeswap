// Package cmd implements the claudeswap CLI.
package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/fang"
	"github.com/charmbracelet/lipgloss"
	"github.com/ebarped/claudeswap/internal/tui"
	"github.com/ebarped/claudeswap/pkg/config"
	"github.com/ebarped/claudeswap/pkg/logger"
	"github.com/ebarped/claudeswap/pkg/plugins"
	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/ebarped/claudeswap/pkg/settings"
	"github.com/ebarped/claudeswap/pkg/skills"
	"github.com/pterm/pterm"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

// profileStyle highlights profile names in messages (no colour without a TTY or with NO_COLOR).
// A fixed colour (not adaptive) avoids querying the terminal background on every switch.
var profileStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(tui.Accent.Dark))

// pick opens the picker and returns the chosen profile ("" = cancelled).
// It is a variable so tests can replace the interactive TUI.
var pick = runPicker

var (
	logLevel string
	log      *zerolog.Logger
)

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "claudeswap [profile|none]",
		Short: "Switch Claude Code profiles (plugins, MCP servers, model, settings) per shell",
		Long:  printLogo(),
		Example: `  claudeswap            # interactive picker
  claudeswap dev        # use the "dev" profile in this shell
  claudeswap none       # back to your plain ~/.claude settings
  claude                # starts Claude Code with the active profile`,
		Args:          cobra.MaximumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			log = logger.New(cmd.ErrOrStderr(), logLevel)
		},
		RunE: rootFunc,
	}
	root.PersistentFlags().StringVar(&logLevel, "loglevel", "info", "loglevel (info/debug)")
	root.AddCommand(
		newUseCmd(), newListCmd(), newCurrentCmd(), newShowCmd(), newNewCmd(),
		newEditCmd(), newInitCmd(), newRunCmd(), newSkillsCmd(), newVersionCmd(),
	)
	return root
}

func rootFunc(cmd *cobra.Command, args []string) error {
	if len(args) == 1 {
		return useProfile(cmd, args[0])
	}

	p := paths()
	profiles, err := profile.List(p.Profiles)
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		printNoProfiles(cmd, p.Profiles)
		return nil
	}
	active := activeName()
	items := make([]list.Item, 0, len(profiles))
	for _, pr := range profiles {
		items = append(items, tui.NewItem(pr.Name, pr.Description, pr.Name == active))
	}
	choice, err := pick(items)
	if err != nil {
		return err
	}
	if choice == "" {
		log.Debug().Msg("picker closed without a selection")
		return nil
	}
	return useProfile(cmd, choice)
}

func printNoProfiles(cmd *cobra.Command, dir string) {
	fmt.Fprintf(cmd.OutOrStdout(), "No profiles in %s yet. Create one with: claudeswap new <name>\n", dir)
}

func runPicker(items []list.Item) (string, error) {
	m := tui.NewModel(items)
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		return "", fmt.Errorf("running picker: %w", err)
	}
	return m.Choice, nil
}

// useProfile validates name, regenerates its files and tells the shell
// integration to export it. "none" clears the active profile.
func useProfile(cmd *cobra.Command, name string) error {
	out := cmd.OutOrStdout()
	if name != config.NoneProfile {
		if _, _, err := prepare(cmd.ErrOrStderr(), name); err != nil {
			return err
		}
	}
	applied, err := writeResult(cmd, name)
	if err != nil || !applied {
		return err
	}
	if name == config.NoneProfile {
		fmt.Fprintln(out, "🤖 no profile: claude uses your plain ~/.claude settings in this shell")
	} else {
		fmt.Fprintf(out, "🤖 profile %s active in this shell\n", profileStyle.Render(name))
	}
	return nil
}

// writeResult hands the selection to the shell function and reports whether
// it did. Without the shell integration nobody can export the variable, so it
// explains how instead.
func writeResult(cmd *cobra.Command, value string) (bool, error) {
	path := os.Getenv(config.EnvResultFile)
	if path == "" {
		export := fmt.Sprintf("export %s=%s", config.EnvProfile, value)
		if value == config.NoneProfile {
			export = "unset " + config.EnvProfile
		}
		fmt.Fprintf(cmd.ErrOrStderr(), `claudeswap: this shell was not changed.
If the integration is loaded, run "claudeswap" by name: calling the binary by path
(./claudeswap, /usr/local/bin/claudeswap...) skips the shell function.
Otherwise load it:
  fish: claudeswap init fish | source
  bash: eval "$(claudeswap init bash)"
  zsh:  eval "$(claudeswap init zsh)"
or set it by hand: %s
`, export)
		return false, nil
	}
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		return false, err
	}
	remember(cmd.ErrOrStderr(), value)
	return true, nil
}

// prepare loads a profile and (re)generates its settings files, printing
// warnings to w. Files are regenerated on every use so they follow the
// plugins currently installed.
func prepare(w io.Writer, name string) (*profile.Profile, settings.Files, error) {
	p := paths()
	pr, err := profile.Load(p.Profiles, name)
	if err != nil {
		return nil, settings.Files{}, err
	}
	inv, err := inventory(p)
	if err != nil {
		return nil, settings.Files{}, err
	}
	res, err := settings.Build(pr, inv)
	if err != nil {
		return nil, settings.Files{}, err
	}
	for _, warn := range res.Warnings {
		fmt.Fprintf(w, "claudeswap: warning: %s\n", warn)
	}
	files, err := settings.Write(p.Generated, name, res)
	if err != nil {
		return nil, settings.Files{}, err
	}
	log.Debug().Str("profile", name).Str("settings", files.Settings).Str("mcp", files.MCP).Msg("profile prepared")
	return pr, files, nil
}

// inventory lists the plugins and skills available on this machine.
func inventory(p config.Paths) (settings.Inventory, error) {
	known, err := plugins.Known(p.ClaudeHome)
	if err != nil {
		return settings.Inventory{}, err
	}
	found, err := skills.Discover(p.UserSkills, p.Skills)
	if err != nil {
		return settings.Inventory{}, err
	}
	return settings.Inventory{Plugins: known, Skills: found}, nil
}

func paths() config.Paths {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return config.Resolve(os.Getenv, home)
}

// activeProfile returns the profile named in args or, if none, the one of
// the current shell.
func activeProfile(args []string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	if name := activeName(); name != "" {
		return name, nil
	}
	return "", errors.New("no profile given and no active profile in this shell")
}

// activeName is the profile of the current shell; "" when there is none.
// A literal "none" (e.g. exported by hand) also means no profile.
func activeName() string {
	if name := os.Getenv(config.EnvProfile); name != config.NoneProfile {
		return name
	}
	return ""
}

// Execute runs the CLI.
func Execute() {
	if err := fang.Execute(context.Background(), newRootCmd()); err != nil {
		os.Exit(1)
	}
}

func printLogo() string {
	logo := pterm.FgLightRed.Sprint(`
   ██████ ██       █████  ██    ██ ██████  ███████ ███████ ██     ██  █████  ██████
  ██      ██      ██   ██ ██    ██ ██   ██ ██      ██      ██     ██ ██   ██ ██   ██
  ██      ██      ███████ ██    ██ ██   ██ █████   ███████ ██  █  ██ ███████ ██████
  ██      ██      ██   ██ ██    ██ ██   ██ ██           ██ ██ ███ ██ ██   ██ ██
   ██████ ███████ ██   ██  ██████  ██████  ███████ ███████  ███ ███  ██   ██ ██
`)
	sub := pterm.FgLightYellow.Sprint("🤖 Switch your Claude Code profiles easily")
	return strings.Join([]string{logo, sub, ""}, "\n")
}

// remember stores the profile a new shell should start with. Failing to
// store it only costs that convenience, so it warns instead of failing.
func remember(w io.Writer, name string) {
	p := paths()
	if err := os.MkdirAll(p.Home, 0o755); err == nil {
		err = os.WriteFile(p.Last, []byte(name), 0o644)
		if err == nil {
			return
		}
	}
	fmt.Fprintf(w, "claudeswap: could not remember %q for new shells\n", name)
}

// startProfile is the profile a new shell starts with: the last one chosen,
// unless the shell already inherited one or that profile no longer loads.
func startProfile() string {
	if activeName() != "" {
		return ""
	}
	p := paths()
	b, err := os.ReadFile(p.Last)
	name := strings.TrimSpace(string(b))
	if err != nil || name == "" || name == config.NoneProfile {
		return ""
	}
	if _, err := profile.Load(p.Profiles, name); err != nil {
		return ""
	}
	return name
}
