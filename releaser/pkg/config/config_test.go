package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewConfigRequiredEnvVars(t *testing.T) {
	_, err := NewConfig()
	assert.ErrorContains(t, err, "GITHUB_TOKEN is not set")

	t.Setenv("GITHUB_TOKEN", "github_token")
	_, err = NewConfig()
	assert.ErrorContains(t, err, "GITLAB_PERSONAL_TOKEN is not set")

	t.Setenv("GITLAB_PERSONAL_TOKEN", "gitlab_token")
	_, err = NewConfig()
	assert.Nil(t, err)
}

func TestNewConfig(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "github_token")
	t.Setenv("GITLAB_PERSONAL_TOKEN", "gitlab_token")

	config, err := NewConfig()
	if err != nil {
		t.Fatalf("Error creating config: %v", err)
	}

	assert.Equal(t, "github_token", config.GitHubToken)
	assert.Equal(t, "gitlab_token", config.GitlabToken)
}
