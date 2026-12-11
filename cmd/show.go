package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/ebarped/claudeswap/pkg/launcher"
	"github.com/spf13/cobra"
)

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show [profile]",
		Short: "Show what a profile generates (default: the active one)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := activeProfile(args)
			if err != nil {
				return err
			}
			p, files, err := prepare(cmd.ErrOrStderr(), name)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "# profile: %s (%s)\n", p.Name, p.Path)
			fmt.Fprintf(out, "# command: claude %s\n\n", strings.Join(launcher.Args(p, files, nil), " "))
			for _, f := range []string{files.Settings, files.MCP} {
				if f == "" {
					continue
				}
				b, err := os.ReadFile(f)
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "# %s\n%s\n\n", f, b)
			}
			return nil
		},
	}
}
