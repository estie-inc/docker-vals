package dockervals

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"testing"
)

func captureStdout(t *testing.T, f func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	f()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("io.Copy: %v", err)
	}
	return buf.String()
}

func TestEmitInfo(t *testing.T) {
	out := captureStdout(t, func() { EmitInfo("hello") })
	want := "{\"type\":\"info\",\"message\":\"hello\"}\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestEmitError(t *testing.T) {
	out := captureStdout(t, func() { EmitError("fail") })
	want := "{\"type\":\"error\",\"message\":\"fail\"}\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestEmitRawSetenv(t *testing.T) {
	out := captureStdout(t, func() { EmitRawSetenv("FOO", "bar") })
	want := "{\"type\":\"rawsetenv\",\"message\":\"FOO=bar\"}\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestEmitRawSetenvPreservesSpecialChars(t *testing.T) {
	out := captureStdout(t, func() { EmitRawSetenv("KEY", `val$ue "with" special`) })
	want := fmt.Sprintf("{\"type\":\"rawsetenv\",\"message\":\"KEY=val$ue \\\"with\\\" special\"}\n")
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
