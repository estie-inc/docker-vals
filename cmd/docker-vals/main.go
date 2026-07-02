package main

import (
	"encoding/json"
	"fmt"
	"os"

	dockervals "github.com/estie-inc/docker-vals"
)

var version = "dev"

func main() {
	args := os.Args[1:]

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
		dockervals.HandleCompose(args[1:])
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
