package main

import (
	"fmt"

	"github.com/helmfile/vals"
)

func runProvider(entries map[string]string) error {
	if len(entries) == 0 {
		emitInfo("No environment variables configured")
		return nil
	}

	emitInfo(fmt.Sprintf("Resolving %d environment variable(s)...", len(entries)))

	template := make(map[string]interface{}, len(entries))
	for k, v := range entries {
		template[k] = v
	}

	resolved, err := vals.Eval(template)
	if err != nil {
		return fmt.Errorf("failed to resolve: %w", err)
	}

	for k, v := range resolved {
		emitSetenv(k, fmt.Sprintf("%v", v))
	}

	emitInfo(fmt.Sprintf("Injected %d environment variable(s)", len(resolved)))
	return nil
}
