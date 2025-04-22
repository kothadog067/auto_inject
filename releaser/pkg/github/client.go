package github

import (
	"context"

	"github.com/DataDog/auto_inject/releaser/pkg/config"
	"github.com/google/go-github/v71/github"
	"golang.org/x/oauth2"
)

func NewClient(config *config.Config) (*github.Client, error) {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: config.GitHubToken})
	tc := oauth2.NewClient(ctx, ts)

	return github.NewClient(tc), nil
}
