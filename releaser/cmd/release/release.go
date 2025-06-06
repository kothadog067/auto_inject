package release

import (
	"github.com/spf13/cobra"
)

var ReleaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Manage releases",
	Long:  `Commands to manage the releases of the injector.`,
}

func init() {
	ReleaseCmd.AddCommand(listCmd)
	ReleaseCmd.AddCommand(createCmd)
	ReleaseCmd.AddCommand(publishCmd)
	ReleaseCmd.AddCommand(showCmd)
	ReleaseCmd.AddCommand(rollbackCmd)
	ReleaseCmd.AddCommand(syncReleasesCmd)
}
