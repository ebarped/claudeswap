package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/ebarped/claudeswap/pkg/skills"
	"github.com/spf13/cobra"
)

func newSkillsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "skills",
		Short: "List the skills profiles can select and where they live",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			p := paths()
			found, err := skills.Discover(p.UserSkills, p.Skills)
			if err != nil {
				return err
			}
			if len(found) == 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "No skills in %s or %s\n", p.UserSkills, p.Skills)
				return nil
			}
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "SKILL\tSOURCE")
			for _, s := range found {
				where := "~/.claude/skills (on unless a profile leaves it out)"
				if s.Source == skills.Pool {
					where = "pool (only in profiles that list it)"
				}
				fmt.Fprintf(w, "%s\t%s\n", s.Name, where)
			}
			return w.Flush()
		},
	}
}
