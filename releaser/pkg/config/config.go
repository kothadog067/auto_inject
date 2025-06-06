package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mitchellh/go-homedir"
)

const (
	defaultRepoOwner       = "DataDog"
	defaultRepoName        = "auto_inject"
	defaultPublicRepoOwner = "DataDog"
	defaultPublicRepoName  = "dd-apm-inject"
	defaultSlackChannel    = "C07QMUJBPUM"
	defaultGitlabBaseURL   = "https://gitlab.ddbuild.io/api/v4"
	defaultDockerImage     = "datadog/apm-inject"

	fallbackRepoPath = "~/dd/auto_inject"
)

type Config struct {
	RepoPath string

	GitHubToken           string
	GitHubRepoOwner       string
	GitHubRepoName        string
	GitHubPublicRepoOwner string
	GitHubPublicRepoName  string

	GitlabToken     string
	GitlabBaseURL   string
	GitlabRepoOwner string
	GitlabRepoName  string

	SlackToken   string
	SlackChannel string

	DockerImageName string
}

func NewConfig() (*Config, error) {
	repoPath, err := getRepoPath()
	if err != nil {
		return nil, err
	}

	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		return nil, fmt.Errorf("GITHUB_TOKEN is not set")
	}
	githubRepoOwner := os.Getenv("GITHUB_OWNER")
	if githubRepoOwner == "" {
		githubRepoOwner = defaultRepoOwner
	}
	githubRepoName := os.Getenv("GITHUB_REPO")
	if githubRepoName == "" {
		githubRepoName = defaultRepoName
	}
	githubPublicRepoOwner := os.Getenv("GITHUB_PUBLIC_REPO_OWNER")
	if githubPublicRepoOwner == "" {
		githubPublicRepoOwner = defaultPublicRepoOwner
	}
	githubPublicRepoName := os.Getenv("GITHUB_PUBLIC_REPO")
	if githubPublicRepoName == "" {
		githubPublicRepoName = defaultPublicRepoName
	}

	slackToken := os.Getenv("SLACK_TOKEN")
	// if slackToken == "" {
	// 	return nil, fmt.Errorf("SLACK_TOKEN is not set")
	// }
	slackChannel := os.Getenv("SLACK_CHANNEL")
	if slackChannel == "" {
		slackChannel = defaultSlackChannel
	}

	gitlabBaseURL := os.Getenv("GITLAB_BASE_URL")
	if gitlabBaseURL == "" {
		gitlabBaseURL = defaultGitlabBaseURL
	}
	gitlabToken := os.Getenv("GITLAB_PERSONAL_TOKEN") // FIXME: why it doesn't work with GITLAB_TOKEN?
	if gitlabToken == "" {
		return nil, fmt.Errorf("GITLAB_PERSONAL_TOKEN is not set")
	}
	gitlabRepoOwner := os.Getenv("GITLAB_OWNER")
	if gitlabRepoOwner == "" {
		gitlabRepoOwner = defaultRepoOwner
	}
	gitlabRepoName := os.Getenv("GITLAB_REPO")
	if gitlabRepoName == "" {
		gitlabRepoName = defaultRepoName
	}

	dockerImageName := os.Getenv("DOCKER_IMAGE_NAME")
	if dockerImageName == "" {
		dockerImageName = defaultDockerImage
	}

	return &Config{
		RepoPath:              repoPath,
		GitHubToken:           githubToken,
		GitHubRepoOwner:       githubRepoOwner,
		GitHubRepoName:        githubRepoName,
		GitHubPublicRepoOwner: githubPublicRepoOwner,
		GitHubPublicRepoName:  githubPublicRepoName,
		GitlabToken:           gitlabToken,
		GitlabBaseURL:         gitlabBaseURL,
		GitlabRepoOwner:       gitlabRepoOwner,
		GitlabRepoName:        gitlabRepoName,
		SlackToken:            slackToken,
		SlackChannel:          slackChannel,
		DockerImageName:       dockerImageName,
	}, nil
}

func isRepoRoot(dir string) bool {
	if _, err := os.Stat(dir + "/.git"); err != nil {
		return false
	}
	if _, err := os.Stat(dir + "/releasenotes"); err != nil {
		return false
	}
	if _, err := os.Stat(dir + "/preload_go"); err != nil {
		return false
	}

	return true
}

func getRepoPath() (string, error) {
	if os.Getenv("REPO_PATH") != "" {
		return os.Getenv("REPO_PATH"), nil
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if isRepoRoot(wd) {
			return wd, nil
		}
		wd = filepath.Dir(wd)
		if wd == "/" {
			break
		}
	}

	// Fallback
	expandedRepoPath, err := homedir.Expand(fallbackRepoPath)
	if err == nil && isRepoRoot(expandedRepoPath) {
		return expandedRepoPath, nil
	}

	return "", fmt.Errorf("could not find repo path")
}
