package cmd

import "github.com/spf13/cobra"

func newUseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use <profile|none>",
		Short: "Use a profile in this shell (same as `claudeswap <profile>`)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return useProfile(cmd, args[0])
		},
	}
}
