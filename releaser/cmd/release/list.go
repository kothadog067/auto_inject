package release

import (
	"context"
	"fmt"

	"github.com/DataDog/auto_inject/releaser/pkg/config"
	ddgithub "github.com/DataDog/auto_inject/releaser/pkg/github"
	"github.com/google/go-github/v71/github"
	"github.com/spf13/cobra"
	"github.com/symfony-cli/terminal"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all releases",
	Long: `Display the list of all releases available.

Example:
  releaser release list`,
	Run: func(cmd *cobra.Command, args []string) {
		config := cmd.Context().Value("config").(*config.Config)

		client, err := ddgithub.NewClient(config)
		if err != nil {
			fmt.Println("Error getting client:", err)
			return
		}

		releases, _, err := client.Repositories.ListReleases(context.Background(), config.GitHubRepoOwner, config.GitHubRepoName, &github.ListOptions{
			PerPage: 20,
		})
		if err != nil {
			fmt.Println("Error listing releases:", err)
			return
		}

		latestFound := false
		for _, release := range releases {
			extra := ""
			if release.GetDraft() {
				extra = " <question>(draft)</question>"
			} else if release.GetPrerelease() {
				extra = " <question>(prerelease)</question>"
			} else if !latestFound {
				extra = " <warning>(latest)</warning>"
				latestFound = true
			}
			terminal.Printfln("<info>%s</info>%s <comment>%s</comment>", release.GetName(), extra, release.GetHTMLURL())
		}
	},
}
