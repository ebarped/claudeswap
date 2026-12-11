package cmd

import (
	"fmt"
	"os"
	"syscall"

	"github.com/ebarped/claudeswap/pkg/launcher"
	"github.com/spf13/cobra"
)

// execFn replaces the current process; tests swap it to capture the call.
var execFn = realExec

func realExec(bin string, args, env []string) error {
	return syscall.Exec(bin, args, env)
}

func newRunCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "run [-- claude args...]",
		Short: "Start claude with the profile active in this shell",
		Long: `Start claude with the profile in $CLAUDE_PROFILE. Without an active profile
claude starts untouched. The shell integration wraps "claude" with this command.`,
		Example: "  claudeswap run -- --resume\n  CLAUDE_PROFILE=dev claudeswap run -- -p \"hola\"",
		RunE: func(cmd *cobra.Command, args []string) error {
			bin, err := launcher.ClaudeBin(os.Getenv)
			if err != nil {
				return err
			}
			name := activeName()
			if name == "" {
				return execFn(bin, append([]string{bin}, args...), launcher.Env(os.Environ(), ""))
			}
			p, files, err := prepare(cmd.ErrOrStderr(), name)
			if err != nil {
				return fmt.Errorf("%w\nfix the profile, pick another (claudeswap) or start without one (claudeswap none)", err)
			}
			argv := append([]string{bin}, launcher.Args(p, files, args)...)
			log.Debug().Strs("argv", argv).Msg("exec claude")
			return execFn(bin, argv, launcher.Env(os.Environ(), name))
		},
	}
}
