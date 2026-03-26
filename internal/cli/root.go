package cli

import (
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "hostprobe",
	Short: "A lightweight, self-serve host usability scanner for Sia",
	Long: `HostProbe is a localized CLI tool that scans a shortlist of Sia hosts 
to determine their current usability, reachability, and configuration 
from your specific machine's vantage point.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {

	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(renderCmd)
}
