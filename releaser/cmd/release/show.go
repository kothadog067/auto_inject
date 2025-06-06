package release

import (
	"context"
	"fmt"
	"net/http"

	"github.com/DataDog/auto_inject/releaser/pkg/config"
	ddgithub "github.com/DataDog/auto_inject/releaser/pkg/github"
	"github.com/google/go-github/v71/github"
	"github.com/spf13/cobra"
	"github.com/symfony-cli/terminal"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Show a release",
	Long: `Show a release.

Example:
  releaser release show --version 1.0.0`,
	Run: func(cmd *cobra.Command, args []string) {
		config, err := config.NewConfig()
		if err != nil {
			terminal.Eprintfln("<error>Error getting config: %s</error>", err)
			return
		}

		version, _ := cmd.Flags().GetString("version")
		if version == "" {
			terminal.Printfln("<comment>No version provided, latest release will be selected</comment>")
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
			if version == "" && !release.GetDraft() && !release.GetPrerelease() {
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

		terminal.Printfln("<info>Release:</info> <comment>%s</comment> (%s)", target.GetTagName(), target.GetHTMLURL())
		terminal.Printfln("<info>Release notes:</info>\n%s\n", target.GetBody())

		// Check last Gitlab pipeline status
		git, err := gitlab.NewClient(config.GitlabToken, gitlab.WithBaseURL(config.GitlabBaseURL))
		if err != nil {
			terminal.Eprintfln("<error>Failed to create Gitlab client: %v</error>", err)
			return
		}

		projectID := fmt.Sprintf("%s/%s", config.GitlabRepoOwner, config.GitlabRepoName)
		opt := &gitlab.ListProjectPipelinesOptions{
			Ref:         gitlab.Ptr(target.GetTagName()),
			OrderBy:     gitlab.Ptr("id"),
			Sort:        gitlab.Ptr("desc"),
			ListOptions: gitlab.ListOptions{PerPage: 1},
		}

		pipelines, _, err := git.Pipelines.ListProjectPipelines(projectID, opt)
		if err != nil {
			terminal.Eprintfln("<error>Failed to list pipelines: %v</error>", err)
			return
		}

		if len(pipelines) > 0 {
			lastPipelineID := pipelines[0].ID
			pipeline, _, err := git.Pipelines.GetPipeline(projectID, lastPipelineID)
			if err != nil {
				terminal.Printfln("<info>Gitlab pipeline:</info> <error>error: %v</error>", err)
			} else {
				terminal.Printfln("<info>Gitlab pipeline:</info> #%d <comment>%s</comment> (%s)", pipeline.ID, pipeline.Status, pipeline.WebURL)
			}
		} else {
			terminal.Printfln("<info>Gitlab pipeline:</info> <error>not found. Check https://gitlab.ddbuild.io/DataDog/auto_inject/-/pipelines?scope=tags&page=1</error>")
		}

		// Check the tag exists on https://hub.docker.com/r/datadog/apm-inject/tags
		exists, err := dockerTagExists(config.DockerImageName, target.GetTagName())

		status := "<error>not found. Check https://hub.docker.com/r/datadog/apm-inject/tags</error>"
		if err != nil {
			status = fmt.Sprintf("<error>Failed to check if tag exists: %v</error>", err)
		} else if exists {
			status = "<comment>found</comment>"
		}
		terminal.Printfln("<info>Docker tag:</info> %s", status)
	},
}

func init() {
	showCmd.Flags().StringP("version", "v", "", "Release version")
}

func dockerTagExists(image, tag string) (bool, error) {
	url := fmt.Sprintf("https://hub.docker.com/v2/repositories/%s/tags/%s/", image, tag)
	resp, err := http.Get(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
}
