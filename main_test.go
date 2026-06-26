package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPluginMetadata(t *testing.T) {
	out := captureStdout(t, func() { printPluginMetadata() })

	var m map[string]string
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, out)
	}
	if m["SchemaVersion"] != "0.1.0" {
		t.Errorf("SchemaVersion = %q, want 0.1.0", m["SchemaVersion"])
	}
	if m["Version"] != "dev" {
		t.Errorf("Version = %q, want dev", m["Version"])
	}
	if m["ShortDescription"] == "" {
		t.Error("ShortDescription is empty")
	}
}

func TestComposeMetadata(t *testing.T) {
	out := captureStdout(t, func() { printComposeMetadata() })
	if strings.TrimSpace(out) != "{}" {
		t.Errorf("got %q, want {}", strings.TrimSpace(out))
	}
}

func TestParseComposeArgs(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantCommand string
		wantRest    []string
	}{
		{
			name:        "simple command",
			args:        []string{"up", "--env=FOO=bar", "myservice"},
			wantCommand: "up",
			wantRest:    []string{"--env=FOO=bar", "myservice"},
		},
		{
			name:        "skips leading flags",
			args:        []string{"--project-name=test", "--verbose", "up", "--env=X=1"},
			wantCommand: "up",
			wantRest:    []string{"--env=X=1"},
		},
		{
			name:        "metadata command",
			args:        []string{"metadata"},
			wantCommand: "metadata",
			wantRest:    []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, rest := parseComposeArgs(tt.args)
			if cmd != tt.wantCommand {
				t.Errorf("command = %q, want %q", cmd, tt.wantCommand)
			}
			if len(rest) != len(tt.wantRest) {
				t.Fatalf("rest length = %d, want %d: %v", len(rest), len(tt.wantRest), rest)
			}
			for i, v := range tt.wantRest {
				if rest[i] != v {
					t.Errorf("rest[%d] = %q, want %q", i, rest[i], v)
				}
			}
		})
	}
}

func TestParseEnvFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want map[string]string
	}{
		{
			name: "single env flag",
			args: []string{"--env=DB_PASSWORD=ref+awsssm:///app/db_password", "myservice"},
			want: map[string]string{"DB_PASSWORD": "ref+awsssm:///app/db_password"},
		},
		{
			name: "multiple env flags",
			args: []string{
				"--env=FOO=ref+echo://hello",
				"--env=BAR=plain-value",
				"myservice",
			},
			want: map[string]string{"FOO": "ref+echo://hello", "BAR": "plain-value"},
		},
		{
			name: "env value with multiple equals signs",
			args: []string{"--env=KEY=val=ue=with=equals"},
			want: map[string]string{"KEY": "val=ue=with=equals"},
		},
		{
			name: "non-env flags are ignored",
			args: []string{"--project-name=test", "--env=KEEP=this", "--other=skip"},
			want: map[string]string{"KEEP": "this"},
		},
		{
			name: "no env flags",
			args: []string{"--project-name=test", "myservice"},
			want: map[string]string{},
		},
		{
			name: "env flag without value is skipped",
			args: []string{"--env=NOVALUE"},
			want: map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseEnvFlags(tt.args)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d entries, want %d: %v", len(got), len(tt.want), got)
			}
			for k, wantV := range tt.want {
				if gotV, ok := got[k]; !ok {
					t.Errorf("missing key %q", k)
				} else if gotV != wantV {
					t.Errorf("key %q: got %q, want %q", k, gotV, wantV)
				}
			}
		})
	}
}
