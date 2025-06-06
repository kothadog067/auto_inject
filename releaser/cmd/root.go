package cmd

import (
	"context"
	"os"

	"github.com/DataDog/auto_inject/releaser/cmd/release"
	"github.com/DataDog/auto_inject/releaser/pkg/config"
	"github.com/spf13/cobra"
	"github.com/symfony-cli/terminal"
)

var RootCmd = &cobra.Command{
	Use:   "releaser",
	Short: "Manage releases",
	Long:  "A tool to manage releases.",
}

func Execute() {
	ctx := context.Background()

	config, err := config.NewConfig()
	if err != nil {
		terminal.Eprintfln("<error>Error loading config: %s</error>", err)
		os.Exit(1)
	}
	ctx = context.WithValue(ctx, "config", config)

	if err := RootCmd.ExecuteContext(ctx); err != nil {
		terminal.Eprintfln("<error>Error executing command: %s</error>", err)
		os.Exit(1)
	}
}

func init() {
	RootCmd.AddCommand(release.ReleaseCmd)
}
