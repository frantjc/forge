package command

import (
	"fmt"

	"github.com/frantjc/forge/internal/featureflags"
	"github.com/spf13/cobra"
)

// NewVersion returns the command which acts as
// the entrypoint for `forge version`.
func NewVersion(version string) *cobra.Command {
	return setCommon(&cobra.Command{
		Use:   "version",
		Short: "Print the version of forge",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), version)
			return err
		},
	})
}

// New returns the "root" command for `forge`
// which acts as Forge's CLI entrypoint.
func NewForge() *cobra.Command {
	cmd := setCommon(&cobra.Command{Use: "forge"})
	cmd.PersistentFlags().BoolVar(&featureflags.BindMounts, "bind-mounts", true, "Allow use of bind mounts (for Docker running locally)")
	cmd.AddCommand(NewUse(), NewGet(), NewPut(), NewCheck(), NewTask(), NewCloudBuild(), NewCache())
	return cmd
}
