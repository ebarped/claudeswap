package cmd

import (
	"os"
	"os/exec"
	"strings"

	"github.com/ebarped/claudeswap/pkg/profile"
	"github.com/spf13/cobra"
)

func newEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit [profile]",
		Short: "Open a profile in $VISUAL / $EDITOR (default: the active one)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := activeProfile(args)
			if err != nil {
				return err
			}
			p, err := profile.Load(paths().Profiles, name)
			if err != nil {
				return err
			}
			editor := strings.Fields(firstNonEmpty(os.Getenv("VISUAL"), os.Getenv("EDITOR"), "vi"))
			c := exec.Command(editor[0], append(editor[1:], p.Path)...)
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr()
			if err := c.Run(); err != nil {
				return err
			}
			// validate after editing so mistakes show up now, not at launch
			_, _, err = prepare(cmd.ErrOrStderr(), name)
			return err
		},
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
