package release

import (
	"github.com/spf13/cobra"
	"github.com/symfony-cli/terminal"
)

var rollbackCmd = &cobra.Command{
	Use:   "rollback",
	Short: "Rollback a release",
	Long: `Rollback a release.

Example:
  releaser release rollback`,
	Run: func(cmd *cobra.Command, args []string) {
		terminal.Println()
		terminal.Println("<error>To rollback a release, follow these procedures:</error>")
		terminal.Println("- https://datadoghq.atlassian.net/wiki/spaces/APMINT/pages/4361060721/Setting+the+latest+tag+for+kubernetes")
		terminal.Println("- https://datadoghq.atlassian.net/wiki/spaces/APMINT/pages/4363125045/Setting+the+latest+tag+for+Host+Docker+injection")
	},
}
