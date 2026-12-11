package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List profiles (* marks the one active in this shell)",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir := paths().Profiles
			profiles, err := profile.List(dir)
			if err != nil {
				return err
			}
			if len(profiles) == 0 {
				printNoProfiles(cmd, dir)
				return nil
			}
			active := activeName()
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 2, 2, ' ', 0)
			for _, p := range profiles {
				mark := " "
				if p.Name == active {
					mark = "*"
				}
				fmt.Fprintf(w, "%s %s\t%s\n", mark, p.Name, p.Description)
			}
			return w.Flush()
		},
	}
}
