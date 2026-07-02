package dockervals

import (
	"fmt"

	"github.com/helmfile/vals"
)

func Resolve(entries map[string]string) (map[string]string, error) {
	if len(entries) == 0 {
		return map[string]string{}, nil
	}

	template := make(map[string]interface{}, len(entries))
	for k, v := range entries {
		template[k] = v
	}

	resolved, err := vals.Eval(template)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve: %w", err)
	}

	result := make(map[string]string, len(resolved))
	for k, v := range resolved {
		result[k] = fmt.Sprintf("%v", v)
	}
	return result, nil
}

func RunProvider(entries map[string]string) error {
	if len(entries) == 0 {
		EmitInfo("No environment variables configured")
		return nil
	}

	EmitInfo(fmt.Sprintf("Resolving %d environment variable(s)...", len(entries)))

	resolved, err := Resolve(entries)
	if err != nil {
		return err
	}

	for k, v := range resolved {
		EmitRawSetenv(k, v)
	}

	EmitInfo(fmt.Sprintf("Injected %d environment variable(s)", len(resolved)))
	return nil
}
