package cmd

import (
	"fmt"

	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/ebarped/claudeswap/pkg/skills"
	"github.com/spf13/cobra"
)

func newNewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "new <profile>",
		Short: "Create a profile from a template listing your plugins and skills",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p := paths()
			inv, err := inventory(p)
			if err != nil {
				return err
			}
			t := profile.Template{Plugins: inv.Plugins}
			for _, s := range inv.Skills {
				if s.Source == skills.User {
					t.Skills = append(t.Skills, s.Name)
				} else {
					t.PoolSkills = append(t.PoolSkills, s.Name)
				}
			}
			path, err := profile.Create(p.Profiles, args[0], t)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "🤖 created %s\nEdit it with: claudeswap edit %s\n", path, args[0])
			return nil
		},
	}
}
