package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"wpsc/internal/scanner"
)

func printUsage() {
	fmt.Println("==========================================")
	fmt.Println(" WPScanner (wpsc) - Windows TCP Scanner")
	fmt.Println("==========================================")
	fmt.Println("Usage:")
	fmt.Println("  wpsc -t <target> -p <ports> [options]")
	fmt.Println("  wpsc <target> -p <ports> [options]")
	fmt.Println("")
	fmt.Println("Target:")
	fmt.Println("  -t <target>        Target IPv4 address or hostname")
	fmt.Println("")
	fmt.Println("Options:")
	fmt.Println("  -p <ports>         Ports or range, e.g. 1-300 or 80,443,8080 (default: 1-1024)")
	fmt.Println("  -f <code>          Fast profile code (e.g. 124.03.13) or preset: insane, fast, stealth")
	fmt.Println("  -c <num>           Max concurrent connections")
	fmt.Println("  --timeout-ms <ms>  Connection timeout in milliseconds")
	fmt.Println("  --rate-ms <ms>     Delay per connection in milliseconds")
	fmt.Println("  -b                 Grab service banners on open ports")
	fmt.Println("  -o <file.json>     Export real scan results to a JSON file")
	fmt.Println("  -h, -help          Show this help")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  wpsc -t 156.23.56.1 -p 1-300")
	fmt.Println("  wpsc google.com -p 80,443 -f 124.03.13")
	fmt.Println("  wpsc -t 127.0.0.1 -p 80,443 -b -o out.json")
	fmt.Println("==========================================")
}

func pauseIfDirect(launchedDirectly bool) {
	if !launchedDirectly {
		return
	}
	fmt.Println("\nPress Enter to exit...")
	reader := bufio.NewReader(os.Stdin)
	_, _ = reader.ReadString('\n')
}

func runCLI(args []string, launchedDirectly bool) int {
	fs := flag.NewFlagSet("wpsc", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)

	target := fs.String("t", "", "Target IPv4 address or hostname")
	portsSpec := fs.String("p", "1-1024", "Ports list or range")
	fastCode := fs.String("f", "", "Fast profile code or preset")
	concurrency := fs.Int("c", 0, "Max concurrent connections")
	timeoutMS := fs.Int("timeout-ms", 0, "Connection timeout in ms")
	rateMS := fs.Int("rate-ms", 0, "Delay per connection in ms")
	banner := fs.Bool("b", false, "Grab service banners on open ports")
	output := fs.String("o", "", "Export JSON results to file")
	showH := fs.Bool("h", false, "Show help")
	showHelp := fs.Bool("help", false, "Show help")

	fs.Usage = func() {
		printUsage()
	}

	if err := fs.Parse(args); err != nil {
		pauseIfDirect(launchedDirectly)
		return 1
	}

	if *showH || *showHelp || len(args) == 0 {
		printUsage()
		pauseIfDirect(launchedDirectly)
		return 0
	}

	resolvedTarget := strings.TrimSpace(*target)
	if resolvedTarget == "" && fs.NArg() > 0 {
		resolvedTarget = strings.TrimSpace(fs.Arg(0))
	}

	if resolvedTarget == "" {
		printUsage()
		fmt.Println("\nError: target is required (use -t <target>). Nothing was scanned.")
		pauseIfDirect(launchedDirectly)
		return 1
	}

	cfg, err := scanner.BuildConfig(*fastCode, *concurrency, *timeoutMS, *rateMS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		pauseIfDirect(launchedDirectly)
		return 1
	}

	ip, err := scanner.ResolveTarget(resolvedTarget, cfg.TimeoutMS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		pauseIfDirect(launchedDirectly)
		return 1
	}

	ports, err := scanner.ParsePorts(*portsSpec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		pauseIfDirect(launchedDirectly)
		return 1
	}

	fmt.Println("------------------------------------------")
	fmt.Printf("Target      : %s (%s)\n", resolvedTarget, ip.String())
	fmt.Printf("Port Count  : %d\n", len(ports))
	fmt.Printf("Concurrency : %d | Timeout: %dms\n", cfg.Concurrency, cfg.TimeoutMS)
	fmt.Println("------------------------------------------")

	summary := scanner.RunScan(resolvedTarget, ip, ports, cfg, *banner)
	scanner.PrintSummary(summary)

	if *output != "" {
		if err := scanner.ExportJSON(summary, *output); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to export JSON: %v\n", err)
			pauseIfDirect(launchedDirectly)
			return 1
		}
	}

	pauseIfDirect(launchedDirectly)
	return 0
}

func main() {
	launchedDirectly := len(os.Args) == 1
	code := runCLI(os.Args[1:], launchedDirectly)
	os.Exit(code)
}