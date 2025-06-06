package release

import (
	"context"
	"fmt"

	"github.com/google/go-github/v71/github"
	"github.com/spf13/cobra"
	"github.com/symfony-cli/terminal"

	"github.com/DataDog/auto_inject/releaser/pkg/config"
	ddgithub "github.com/DataDog/auto_inject/releaser/pkg/github"
)

var publishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish a release",
	Long: `Publish a release

Exemple:
  releaser release publish`,
	Run: func(cmd *cobra.Command, args []string) {
		config := cmd.Context().Value("config").(*config.Config)

		version, _ := cmd.Flags().GetString("version")
		if version == "" {
			terminal.Printfln("<comment>No version provided, latest draft will be selected</comment>")
		}

		client, err := ddgithub.NewClient(config)
		if err != nil {
			terminal.Eprintfln("<error>Error getting client: %s</error>", err)
			return
		}

		releases, _, err := client.Repositories.ListReleases(context.Background(), config.GitHubRepoOwner, config.GitHubRepoName, &github.ListOptions{
			PerPage: 20,
		})
		if err != nil {
			terminal.Eprintfln("<error>Error listing releases: %s</error>", err)
			return
		}

		var target *github.RepositoryRelease
		for _, release := range releases {
			if version == "" && release.GetDraft() {
				target = release
				break
			} else if version == release.GetTagName() {
				target = release
				break
			}
		}

		if target == nil {
			terminal.Eprintfln("<error>Release not found</error>")
			return
		}

		if !terminal.AskConfirmation(fmt.Sprintf("Are you sure you want to publish this release (%s)?", target.GetTagName()), false) {
			terminal.Printfln("<comment>Publish cancelled</comment>")
			return
		}
		terminal.Println()

		target.Draft = github.Ptr(false)
		target, _, err = client.Repositories.EditRelease(context.Background(), config.GitHubRepoOwner, config.GitHubRepoName, target.GetID(), target)
		if err != nil {
			terminal.Eprintfln("<error>Error publishing release: %s</error>", err)
			return
		}

		terminal.Printfln("<info>Release published:</info> %s (%s)", target.GetTagName(), target.GetHTMLURL())
		terminal.Println()

		if noSync, _ := cmd.Flags().GetBool("no-sync"); noSync {
			terminal.Printfln("<comment>Sync skipped</comment>")
			terminal.Println()
		} else {
			terminal.Printfln("<info>Syncing release with the public repository...</info>")
			ddgithub.SyncReleases(config, client, false, 1)
		}

		terminal.Printfln("<info>What to do next?</info>")
		terminal.Printfln("- Follow the release pipeline at %s", "https://gitlab.ddbuild.io/DataDog/auto_inject/-/pipelines?scope=tags&page=1")
		terminal.Printfln("- Monitor the dashboard at %s", "https://app.datadoghq.com/dashboard/vae-tvt-cw3/apm-ssi-debugging")
		terminal.Printfln("- Monitor zendesk tickets at %s", "https://datadog.zendesk.com/agent/search/1?copy&type=ticket&q=single%20step%20order_by%3Acreated_at%20sort%3Adesc")
	},
}

func init() {
	publishCmd.Flags().StringP("version", "v", "", "Release version")
	publishCmd.Flags().BoolP("no-sync", "n", false, "Do not sync the release with the public repository")
}
