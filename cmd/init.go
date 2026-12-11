package cmd

import (
	"fmt"
	"strings"

	"github.com/ebarped/claudeswap/pkg/shell"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "init <" + strings.Join(shell.Supported(), "|") + ">",
		Short:     "Print the shell integration (claudeswap/claude functions and prompt helper)",
		Example:   "  claudeswap init fish | source\n  eval \"$(claudeswap init bash)\"",
		Args:      cobra.ExactArgs(1),
		ValidArgs: shell.Supported(),
		RunE: func(cmd *cobra.Command, args []string) error {
			script, err := shell.Init(args[0])
			if err != nil {
				return err
			}
			fmt.Fprint(cmd.OutOrStdout(), script)
			if name := startProfile(); name != "" {
				fmt.Fprint(cmd.OutOrStdout(), "\n# start with the last profile chosen\n"+shell.Start(args[0], name))
			}
			return nil
		},
	}
}
