package cli

import (
	"fmt"
	"github.com/spf13/cobra"
)

var scanOutFile string

var scanCmd = &cobra.Command{
	Use:   "scan [input_file]",
	Short: "Scans a list of Sia hosts and generates a JSON report",
	Args:  cobra.ExactArgs(1), // Requires exactly one argument
	Run: func(cmd *cobra.Command, args []string) {
		inputFile := args[0]

		fmt.Printf("Starting scan engine...\n")
		fmt.Printf("-> Reading host list from: %s\n", inputFile)
		fmt.Printf("-> Output will be saved to: %s\n", scanOutFile)

	},
}

func init() {

	scanCmd.Flags().StringVar(&scanOutFile, "out", "report.json", "Path to save the JSON report")
}
