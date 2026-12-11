package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is set by the build process.
var Version = "dev"

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "claudeswap "+Version)
		},
	}
}
