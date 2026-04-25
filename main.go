package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/firesh/sslmon-cli/pkg/domain"
	"github.com/firesh/sslmon-cli/pkg/ssl"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "domain":
		handleDomain()
	case "ssl":
		handleSSL()
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage:
  sslmon-cli domain <domain>    Query domain registration info
  sslmon-cli ssl <domain>       Check SSL certificate info
`)
}

func handleDomain() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Error: domain argument required")
		os.Exit(1)
	}
	info, err := domain.Lookup(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	output(info)
}

func handleSSL() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Error: domain argument required")
		os.Exit(1)
	}

	port := 443
	args := os.Args[3:]
	for i := 0; i < len(args); i++ {
		if args[i] == "--port" && i+1 < len(args) {
			fmt.Sscanf(args[i+1], "%d", &port)
		}
	}

	info, err := ssl.Check(os.Args[2], port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	output(info)
}

func output(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}
