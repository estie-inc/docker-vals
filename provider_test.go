package dockervals

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRunProviderEmpty(t *testing.T) {
	out := captureStdout(t, func() {
		if err := RunProvider(map[string]string{}); err != nil {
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
	err := RunProvider(entries)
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
		if err := RunProvider(entries); err != nil {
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

func TestResolveReturnsValues(t *testing.T) {
	entries := map[string]string{
		"A": "ref+echo://hello",
		"B": "plain",
	}
	resolved, err := Resolve(entries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved["A"] != "hello" {
		t.Errorf("A = %q, want hello", resolved["A"])
	}
	if resolved["B"] != "plain" {
		t.Errorf("B = %q, want plain", resolved["B"])
	}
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
