package cmd

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/DataDog/auto_inject/releaser/cmd/release"
	"github.com/DataDog/auto_inject/releaser/pkg/config"
	"github.com/spf13/cobra"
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
		log.Fatal("Error loading config:", err)
	}
	ctx = context.WithValue(ctx, "config", config)

	if err := RootCmd.ExecuteContext(ctx); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	RootCmd.AddCommand(release.ReleaseCmd)
}
