package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRunProviderEmpty(t *testing.T) {
	out := captureStdout(t, func() {
		if err := runProvider(map[string]string{}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	if !strings.Contains(out, "No environment variables configured") {
		t.Errorf("expected no-op info message, got %q", out)
	}
}

func TestRunProviderReturnsErrorOnInvalidBackend(t *testing.T) {
	entries := map[string]string{
		"BAD": "ref+nonexistent://should-fail",
	}
	err := runProvider(entries)
	if err == nil {
		t.Fatal("expected error for unknown backend, got nil")
	}
	if !strings.Contains(err.Error(), "failed to resolve") {
		t.Errorf("error message = %q, want it to contain 'failed to resolve'", err.Error())
	}
}

func TestRunProviderResolvesEchoBackend(t *testing.T) {
	entries := map[string]string{
		"SECRET": "ref+echo://resolved-value",
		"PLAIN":  "plain-value",
	}
	out := captureStdout(t, func() {
		if err := runProvider(entries); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	rawsetenvLines := filterByType(t, lines, "rawsetenv")

	if len(rawsetenvLines) != 2 {
		t.Fatalf("expected 2 rawsetenv lines, got %d: %v", len(rawsetenvLines), rawsetenvLines)
	}

	assertRawsetenv(t, rawsetenvLines, "PLAIN", "plain-value")
	assertRawsetenv(t, rawsetenvLines, "SECRET", "resolved-value")
}

func TestRunProviderEmitsAllEntries(t *testing.T) {
	entries := map[string]string{
		"ZZZ": "last",
		"AAA": "first",
		"MMM": "middle",
	}
	out := captureStdout(t, func() {
		if err := runProvider(entries); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	rawsetenvLines := filterByType(t, lines, "rawsetenv")

	if len(rawsetenvLines) != 3 {
		t.Fatalf("expected 3 rawsetenv lines, got %d", len(rawsetenvLines))
	}

	assertRawsetenv(t, rawsetenvLines, "AAA", "first")
	assertRawsetenv(t, rawsetenvLines, "MMM", "middle")
	assertRawsetenv(t, rawsetenvLines, "ZZZ", "last")
}

// Simulates the full Compose provider flow:
// compose.yaml options.env -> CLI flags -> vals resolution -> rawsetenv output
func TestComposeUpEndToEnd(t *testing.T) {
	args := []string{
		"--project-name=test",
		"up",
		"--env=DB_PASSWORD=ref+echo://secret123",
		"--env=API_KEY=ref+echo://key456",
		"--env=PLAIN_VAR=no-ref-just-value",
		"myservice",
	}

	entries := parseEnvFlags(args[2:])

	if len(entries) != 3 {
		t.Fatalf("parseEnvFlags: expected 3 entries, got %d: %v", len(entries), entries)
	}
	if entries["DB_PASSWORD"] != "ref+echo://secret123" {
		t.Errorf("DB_PASSWORD = %q, want ref+echo://secret123", entries["DB_PASSWORD"])
	}
	if entries["PLAIN_VAR"] != "no-ref-just-value" {
		t.Errorf("PLAIN_VAR = %q, want no-ref-just-value", entries["PLAIN_VAR"])
	}

	out := captureStdout(t, func() {
		if err := runProvider(entries); err != nil {
			t.Fatalf("runProvider: %v", err)
		}
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	rawsetenvLines := filterByType(t, lines, "rawsetenv")

	assertRawsetenv(t, rawsetenvLines, "DB_PASSWORD", "secret123")
	assertRawsetenv(t, rawsetenvLines, "API_KEY", "key456")
	assertRawsetenv(t, rawsetenvLines, "PLAIN_VAR", "no-ref-just-value")
}

func filterByType(t *testing.T, lines []string, msgType string) []string {
	t.Helper()
	var msgs []string
	for _, line := range lines {
		var m protocolMessage
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			continue
		}
		if m.Type == msgType {
			msgs = append(msgs, m.Message)
		}
	}
	return msgs
}

func assertRawsetenv(t *testing.T, messages []string, key, wantValue string) {
	t.Helper()
	prefix := key + "="
	for _, msg := range messages {
		if strings.HasPrefix(msg, prefix) {
			got := strings.TrimPrefix(msg, prefix)
			if got != wantValue {
				t.Errorf("rawsetenv %s: got %q, want %q", key, got, wantValue)
			}
			return
		}
	}
	t.Errorf("rawsetenv %s not found in %v", key, messages)
}
