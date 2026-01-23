package release

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/go-github/v71/github"
	"github.com/spf13/cobra"
	"github.com/symfony-cli/terminal"

	"github.com/DataDog/auto_inject/releaser/pkg/config"
	ddgithub "github.com/DataDog/auto_inject/releaser/pkg/github"
	"github.com/DataDog/auto_inject/releaser/pkg/reno"
)

var versionRegex = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new release",
	Long: `Create a new release draft

Exemple:
  releaser release create`,
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		config := cmd.Context().Value("config").(*config.Config)

		err = reno.IsInstalled()
		if err != nil {
			terminal.Printfln("<error>Could not find `reno` executable. Make sure it is installed.</error>")
			return
		}

		version, _ := cmd.Flags().GetString("version")
		if version == "" {
			terminal.Printfln("<comment>No version provided, asking reno for the next version</comment>")
			version, err = reno.GetNextVersion(config)
			if err != nil {
				terminal.Eprintfln("<error>Error getting next version: %s</error>", err)
				return
			}
			version = "v" + version
		} else {
			if !strings.HasPrefix(version, "v") {
				terminal.Printfln("<comment>Version must start with 'v', adding it</comment>")
				version = "v" + version
			}
		}

		terminal.Printfln("<info>Version:</info> %s", version)
		if !versionRegex.MatchString(version) {
			terminal.Eprintfln("<error>Invalid version format, must be v[0-9]+.[0-9]+.[0-9]+</error>")
			return
		}

		releaseNotes, err := reno.GetReleaseNotes(config, version)
		if err != nil {
			terminal.Eprintfln("<error>Error getting release notes:</error> %s", err)
			return
		}

		terminal.Printfln("<info>Release notes:</info>")
		terminal.Printfln(releaseNotes)

		if !terminal.AskConfirmation("Are you sure you want to create this release?", false) {
			terminal.Printfln("<comment>Release cancelled</comment>")
			return
		}
		terminal.Println()

		client, err := ddgithub.NewClient(config)
		if err != nil {
			terminal.Eprintfln("<error>Error getting client: %s</error>", err)
			return
		}

		release := &github.RepositoryRelease{
			TagName:              github.Ptr(version),
			Name:                 github.Ptr(version),
			Body:                 github.Ptr(releaseNotes),
			MakeLatest:           github.Ptr("true"),
			Draft:                github.Ptr(true),
			GenerateReleaseNotes: github.Ptr(true),
			TargetCommitish:      github.Ptr("main"),
		}

		createdRelease, _, err := client.Repositories.CreateRelease(context.Background(), config.GitHubRepoOwner, config.GitHubRepoName, release)
		if err != nil {
			terminal.Eprintfln("<error>Error creating release: %s</error>", err)
			return
		}

		terminal.Printfln("<info>Release created:</info> %s (%s)", createdRelease.GetName(), createdRelease.GetHTMLURL())
		terminal.Println()

		// FIXME: requires an approved app
		// slackClient := slack.New(config.SlackToken)
		// _, _, err = slackClient.PostMessage(
		// 	config.SlackChannel,
		// 	slack.MsgOptionText(
		// 		fmt.Sprintf(
		// 			"A new release of the injector has been drafted: %s\nPlease review.\n%s",
		// 			createdRelease.GetName(),
		// 			createdRelease.GetHTMLURL(),
		// 		),
		// 		false,
		// 	),
		// )
		// if err != nil {
		// 	terminal.Eprintfln("<warning>Error sending message to Slack:</warning> %s", err)
		// }

		terminal.Printfln("<info>What to do next?</info>")
		terminal.Printfln("- Ask for an approval on #team-injection-platform (https://dd.enterprise.slack.com/archives/C07QMUJBPUM)")
		terminal.Printfln("- Publish the release")
	},
}

func init() {
	createCmd.Flags().StringP("version", "v", "", "Release version")
}
