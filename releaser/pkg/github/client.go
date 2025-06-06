package github

import (
	"context"
	"fmt"
	"regexp"

	"github.com/DataDog/auto_inject/releaser/pkg/config"
	"github.com/google/go-github/v71/github"
	"github.com/symfony-cli/terminal"
	"golang.org/x/oauth2"
)

func NewClient(config *config.Config) (*github.Client, error) {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: config.GitHubToken})
	tc := oauth2.NewClient(ctx, ts)

	return github.NewClient(tc), nil
}

func SyncReleases(config *config.Config, client *github.Client, forceUpdate bool, limit int) error {
	releases, _, err := client.Repositories.ListReleases(context.Background(), config.GitHubRepoOwner, config.GitHubRepoName, &github.ListOptions{
		PerPage: limit,
	})
	if err != nil {
		return err
	}

	var cleanReleaseNotesRegexp = regexp.MustCompile(fmt.Sprintf(`(?m)^.*https://github\.com/%s/%s.*\n?`, config.GitHubRepoOwner, config.GitHubRepoName))

	for _, rel := range releases {
		version := rel.GetTagName()
		terminal.Printf("<info>Syncing version</info> %s: ", version)

		if rel.GetDraft() || rel.GetPrerelease() {
			terminal.Printfln("<comment>Skipping draft or prerelease version: %s</comment>", version)
			continue
		}

		releaseNotes := rel.GetBody()
		// Clean release notes by removing links to auto_inject repo
		releaseNotes = cleanReleaseNotesRegexp.ReplaceAllString(releaseNotes, "")

		// Check if release exists in public repo
		targetRelease, _, err := client.Repositories.GetReleaseByTag(context.Background(), config.GitHubPublicRepoOwner, config.GitHubPublicRepoName, version)
		if err != nil {
			// Create new release
			release := &github.RepositoryRelease{
				TagName: github.Ptr(version),
				Name:    github.Ptr(version),
				Body:    github.Ptr(releaseNotes),
			}
			_, _, err := client.Repositories.CreateRelease(context.Background(), config.GitHubPublicRepoOwner, config.GitHubPublicRepoName, release)
			if err != nil {
				terminal.Eprintfln("<error>Failed to create release %s in %s/%s: %v</error>", version, config.GitHubPublicRepoOwner, config.GitHubPublicRepoName, err)
				continue
			}
			terminal.Printfln("<info>Publishing to %s/%s</info>", config.GitHubPublicRepoOwner, config.GitHubPublicRepoName)
		} else {
			existingNotes := targetRelease.GetBody()
			if releaseNotes != existingNotes {
				if !forceUpdate {
					terminal.Printfln("<comment>Release notes are different, but skipping update as --force-update is not set.</comment>")
					continue
				}

				// Update release
				targetRelease.Body = github.Ptr(releaseNotes)
				_, _, err := client.Repositories.EditRelease(context.Background(), config.GitHubPublicRepoOwner, config.GitHubPublicRepoName, targetRelease.GetID(), targetRelease)
				if err != nil {
					terminal.Eprintfln("<error>Failed to update release %s in %s/%s: %v</error>", version, config.GitHubPublicRepoOwner, config.GitHubPublicRepoName, err)
					continue
				}
				terminal.Printfln("<info>Publishing an UPDATE to %s/%s</info>", config.GitHubPublicRepoOwner, config.GitHubPublicRepoName)
			} else {
				terminal.Printfln("<comment>Release notes for %s already exist in %s/%s and there is nothing to update, skipping.</comment>", version, config.GitHubPublicRepoOwner, config.GitHubPublicRepoName)
			}
		}
	}

	terminal.Println()

	return nil
}
