package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/steven3002/HostaProbe/internal/engine"
	"github.com/steven3002/HostaProbe/internal/parser"
)

var scanOutFile string

var scanCmd = &cobra.Command{
	Use:   "scan [input_file]",
	Short: "Scans a list of Sia hosts in parallel and generates a JSON report",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		inputFile := args[0]

		fmt.Printf("Starting parallel scan engine...\n")

		// Parse Input
		targets, err := parser.ParseHostList(inputFile)
		if err != nil {
			fmt.Printf("Fatal Error: %v\n", err)
			return
		}

		fmt.Printf("-> Loaded %d hosts. Probing all concurrently...\n", len(targets))

		// Run the Engine in Parallel
		var finalReport []engine.ScanResult
		timeout := 10 * time.Second

		var wg sync.WaitGroup
		var mu sync.Mutex

		for _, target := range targets {
			wg.Add(1)

			// Launch the probe in a background Goroutine
			go func(t parser.HostTarget) {
				defer wg.Done()
				result := engine.ProbeHost(t, timeout)

				mu.Lock()
				finalReport = append(finalReport, result)

				// Print status as soon as it finishes
				fmt.Printf("   [%s] %s - %s\n", result.Status, t.NetAddress, result.ReasonCode)
				mu.Unlock()

			}(target)
		}

		// Block and wait until all workers have called wg.Done()
		wg.Wait()

		//  Export to JSON
		fileData, err := json.MarshalIndent(finalReport, "", "  ")
		if err != nil {
			fmt.Printf("Failed to format JSON: %v\n", err)
			return
		}

		err = os.WriteFile(scanOutFile, fileData, 0644)
		if err != nil {
			fmt.Printf("Failed to write report file: %v\n", err)
			return
		}

		fmt.Printf("-> Success! Report saved to: %s\n", scanOutFile)
	},
}

func init() {
	scanCmd.Flags().StringVar(&scanOutFile, "out", "report.json", "Path to save the JSON report")
}
