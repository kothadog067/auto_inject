package release

import (
	"github.com/DataDog/auto_inject/releaser/pkg/config"
	ddgithub "github.com/DataDog/auto_inject/releaser/pkg/github"
	"github.com/spf13/cobra"
	"github.com/symfony-cli/terminal"
)

var syncReleasesCmd = &cobra.Command{
	Use:   "sync-releases",
	Short: "Sync releases with the public repository",
	Long: `Sync releases with the public repository.

Example:
  releaser release sync-releases`,
	Run: func(cmd *cobra.Command, args []string) {
		config := cmd.Context().Value("config").(*config.Config)

		client, err := ddgithub.NewClient(config)
		if err != nil {
			terminal.Eprintfln("<error>Error getting client: %s</error>", err)
			return
		}

		forceUpdate, _ := cmd.Flags().GetBool("force-update")
		err = ddgithub.SyncReleases(config, client, forceUpdate, 20)
		if err != nil {
			terminal.Eprintfln("<error>Error syncing releases: %s</error>", err)
			return
		}
	},
}

func init() {
	syncReleasesCmd.Flags().BoolP("force-update", "f", false, "Force update release notes")
}
