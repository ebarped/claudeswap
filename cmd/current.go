package cmd

import (
	"fmt"

	"github.com/ebarped/claudeswap/pkg/config"
	"github.com/spf13/cobra"
)

func newCurrentCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "current",
		Short: "Print the profile active in this shell (or \"none\")",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			name := activeName()
			if name == "" {
				name = config.NoneProfile
			}
			fmt.Fprintln(cmd.OutOrStdout(), name)
		},
	}
}
