package cli

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"

	"github.com/spf13/cobra"
	"github.com/steven3002/HostaProbe/internal/engine"
)

var renderOutFile string

// HTML template with color-coded status badges
const htmlTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>HostProbe Scan Report</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif; padding: 2rem; color: #333; background-color: #f9fafb; }
        h1 { color: #111827; margin-bottom: 0.5rem; }
        p { color: #6b7280; margin-top: 0; margin-bottom: 2rem; }
        table { width: 100%; border-collapse: collapse; background: white; box-shadow: 0 1px 3px rgba(0,0,0,0.1); border-radius: 8px; overflow: hidden; }
        th, td { padding: 12px 16px; text-align: left; border-bottom: 1px solid #e5e7eb; }
        th { background-color: #f3f4f6; font-weight: 600; color: #4b5563; font-size: 0.875rem; text-transform: uppercase; letter-spacing: 0.05em; }
        .badge { padding: 4px 12px; border-radius: 9999px; font-size: 0.75rem; font-weight: 600; text-transform: uppercase; }
        .usable { background-color: #d1fae5; color: #065f46; border: 1px solid #a7f3d0; }
        .risky { background-color: #fef3c7; color: #92400e; border: 1px solid #fde68a; }
        .unreachable { background-color: #fee2e2; color: #991b1b; border: 1px solid #fecaca; }
        .pubkey { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; font-size: 0.85em; color: #6b7280; }
    </style>
</head>
<body>
    <h1>HostProbe Scan Report</h1>
    <p>Local vantage point scan results.</p>
    
    <table>
        <thead>
            <tr>
                <th>Status</th>
                <th>Net Address</th>
                <th>Reason Code</th>
                <th>Latency</th>
                <th>Accepting Contracts</th>
                <th>Version</th>
                <th>Public Key</th>
            </tr>
        </thead>
        <tbody>
            {{range .}}
            <tr>
                <td><span class="badge {{.Status}}">{{.Status}}</span></td>
                <td>{{.NetAddress}}</td>
                <td><strong>{{if .ReasonCode}}{{.ReasonCode}}{{else}}-{{end}}</strong></td>
                <td>{{if .LatencyMS}}{{.LatencyMS}}ms{{else}}-{{end}}</td>
                <td>{{if .AcceptingContracts}}Yes{{else}}No{{end}}</td>
                <td>{{if .Version}}{{.Version}}{{else}}-{{end}}</td>
                <td class="pubkey">{{.PublicKey}}</td>
            </tr>
            {{end}}
        </tbody>
    </table>
</body>
</html>
`

var renderCmd = &cobra.Command{
	Use:   "render [report_file]",
	Short: "Renders a generated JSON report into an HTML page",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		reportFile := args[0]

		fmt.Printf("Starting rendering engine...\n")
		fmt.Printf("-> Reading JSON report from: %s\n", reportFile)

		data, err := os.ReadFile(reportFile)
		if err != nil {
			fmt.Printf("Fatal Error: Could not read report file: %v\n", err)
			return
		}

		var results []engine.ScanResult
		if err := json.Unmarshal(data, &results); err != nil {
			fmt.Printf("Fatal Error: Could not parse JSON data: %v\n", err)
			return
		}

		// Create the output HTML file
		outFile, err := os.Create(renderOutFile)
		if err != nil {
			fmt.Printf("Fatal Error: Could not create output HTML file: %v\n", err)
			return
		}
		defer outFile.Close()

		// Parse and execute template
		tmpl, err := template.New("report").Parse(htmlTemplate)
		if err != nil {
			fmt.Printf("Fatal Error: Could not parse HTML template: %v\n", err)
			return
		}

		if err := tmpl.Execute(outFile, results); err != nil {
			fmt.Printf("Fatal Error: Could not render HTML: %v\n", err)
			return
		}

		fmt.Printf("-> Success! HTML report saved to: %s\n", renderOutFile)
	},
}

func init() {
	renderCmd.Flags().StringVar(&renderOutFile, "out", "report.html", "Path to save the HTML report")
}
