package dockervals

import "testing"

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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseEnvFlags(tt.args)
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
