package scanner

import (
	"encoding/json"
	"fmt"
	"os"
)

func PrintSummary(summary ScanSummary) {
	fmt.Println("\n--- WPScanner Summary ---")
	fmt.Printf("Target      : %s (%s)\n", summary.Target, summary.IP)
	fmt.Printf("Scanned     : %d ports\n", summary.TotalPorts)
	fmt.Printf("Open Found  : %d\n", len(summary.OpenPorts))
	fmt.Printf("Elapsed Time: %d ms\n", summary.ElapsedMS)
}

func ExportJSON(summary ScanSummary, path string) error {
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}
	fmt.Printf("Saved JSON report to: %s\n", path)
	return nil
}