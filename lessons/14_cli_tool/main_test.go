package main

import (
	"bytes"
	"strings"
	"testing"
)

// fakeEnv builds a getenv function from a map, so tests never depend on
// the real environment of the machine running them.
func fakeEnv(vars map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := vars[key]
		return v, ok
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		env        map[string]string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "defaults", args: []string{"web"}, wantStdout: "scale dev-web to 1 replica(s)\n"},
		{name: "env var", args: []string{"web"}, env: map[string]string{"APP_ENV": "stg"}, wantStdout: "scale stg-web"},
		{name: "empty env var uses default", args: []string{"web"}, env: map[string]string{"APP_ENV": ""}, wantStdout: "scale dev-web"},
		{name: "flag beats env", args: []string{"-env", "prd", "-replicas", "3", "web", "api"}, env: map[string]string{"APP_ENV": "stg"}, wantStdout: "scale prd-api to 3"},
		{name: "dry run", args: []string{"-dry-run", "web"}, wantStdout: "[dry-run] scale dev-web"},
		{name: "help", args: []string{"-help"}, wantStderr: "Usage: cli_tool"},
		{name: "invalid env", args: []string{"-env", "qa", "web"}, wantCode: exitUsage, wantStderr: `invalid -env "qa"`},
		{name: "invalid replicas", args: []string{"-replicas", "0", "web"}, wantCode: exitUsage, wantStderr: "invalid -replicas 0"},
		{name: "unknown flag", args: []string{"-color", "web"}, wantCode: exitUsage, wantStderr: "flag provided but not defined"},
		{name: "no service", args: []string{}, wantCode: exitUsage, wantStderr: "at least one SERVICE"},
		{name: "prd guardrail", args: []string{"-env", "prd", "web"}, wantCode: exitError, wantStderr: "at least 2 replicas"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, fakeEnv(tt.env), &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.wantCode, stderr.String())
			}
			if !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
