package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var version = "dev"

func main() {
	args := os.Args[1:]

	// Docker CLI calls plugins as: docker-vals vals <subcommand>
	if len(args) > 0 && args[0] == "vals" {
		args = args[1:]
	}

	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: docker-vals <command>")
		os.Exit(2)
	}

	switch args[0] {
	case "docker-cli-plugin-metadata":
		printPluginMetadata()
	case "compose":
		handleCompose(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		os.Exit(2)
	}
}

func printPluginMetadata() {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]string{
		"SchemaVersion":    "0.1.0",
		"Vendor":           "docker-vals contributors",
		"Version":          version,
		"ShortDescription": "Resolve ref+ secret URIs in Compose via helmfile/vals",
	})
}

func handleCompose(args []string) {
	command, rest := parseComposeArgs(args)

	switch command {
	case "up":
		entries := parseEnvFlags(rest)
		if err := runProvider(entries); err != nil {
			emitError(err.Error())
			os.Exit(1)
		}
	case "down", "stop":
		emitInfo("Provider cleanup complete")
	case "metadata":
		printComposeMetadata()
	default:
		emitError(fmt.Sprintf("unknown compose command: %s", command))
		os.Exit(2)
	}
}

func parseComposeArgs(args []string) (command string, rest []string) {
	for len(args) > 0 && strings.HasPrefix(args[0], "--") {
		args = args[1:]
	}
	if len(args) == 0 {
		emitError("missing compose subcommand")
		os.Exit(2)
	}
	return args[0], args[1:]
}

func parseEnvFlags(args []string) map[string]string {
	entries := make(map[string]string)
	for _, arg := range args {
		if !strings.HasPrefix(arg, "--") {
			continue
		}
		kv := strings.TrimPrefix(arg, "--")
		optName, optValue, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		switch optName {
		case "env":
			if k, v, ok := strings.Cut(optValue, "="); ok {
				entries[k] = v
			}
		}
	}
	return entries
}

func printComposeMetadata() {
	fmt.Fprintln(os.Stdout, "{}")
}
