package cli

import (
	"fmt"
	"github.com/spf13/cobra"
)

var renderOutFile string

var renderCmd = &cobra.Command{
	Use:   "render [report_file]",
	Short: "Renders a generated JSON report into an HTML page",
	Args:  cobra.ExactArgs(1), // Requires exactly one argument
	Run: func(cmd *cobra.Command, args []string) {
		reportFile := args[0]

		fmt.Printf("Starting rendering engine...\n")
		fmt.Printf("-> Reading JSON report from: %s\n", reportFile)
		fmt.Printf("-> HTML report will be saved to: %s\n", renderOutFile)

	},
}

func init() {

	renderCmd.Flags().StringVar(&renderOutFile, "out", "report.html", "Path to save the HTML report")
}
