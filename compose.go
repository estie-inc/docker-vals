package dockervals

import (
	"fmt"
	"os"
	"strings"
)

func HandleCompose(args []string) {
	command, rest := parseComposeArgs(args)

	switch command {
	case "up":
		entries := ParseEnvFlags(rest)
		if err := RunProvider(entries); err != nil {
			EmitError(err.Error())
			os.Exit(1)
		}
	case "down", "stop":
		EmitInfo("Provider cleanup complete")
	case "metadata":
		fmt.Fprintln(os.Stdout, "{}")
	default:
		EmitError(fmt.Sprintf("unknown compose command: %s", command))
		os.Exit(2)
	}
}

func parseComposeArgs(args []string) (command string, rest []string) {
	for len(args) > 0 && strings.HasPrefix(args[0], "--") {
		args = args[1:]
	}
	if len(args) == 0 {
		EmitError("missing compose subcommand")
		os.Exit(2)
	}
	return args[0], args[1:]
}

func ParseEnvFlags(args []string) map[string]string {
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
