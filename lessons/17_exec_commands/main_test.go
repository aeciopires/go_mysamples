package main

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The tests call standard Unix programs (sh, echo, sleep). The supported
// systems (Linux, macOS and WSL2) all have them.
func requireUnix(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a Unix shell; use WSL2")
	}
}

func TestRunSuccess(t *testing.T) {
	requireUnix(t)
	res, err := Run(t.Context(), time.Second, "echo", "hello", "world; rm -rf /") // no shell: just text
	if err != nil || res.Stdout != "hello world; rm -rf /\n" || res.ExitCode != 0 {
		t.Errorf("got %+v, %v", res, err)
	}
}

func TestRunExitCode(t *testing.T) {
	requireUnix(t)
	res, err := Run(t.Context(), time.Second, "sh", "-c", "echo oops >&2; exit 3")
	if err == nil || res.ExitCode != 3 || !strings.Contains(err.Error(), "oops") {
		t.Errorf("got %+v, %v", res, err)
	}
}

func TestRunTimeout(t *testing.T) {
	requireUnix(t)
	start := time.Now()
	_, err := Run(t.Context(), 50*time.Millisecond, "sleep", "5")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want DeadlineExceeded", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Error("the process was not killed on timeout")
	}
}

func TestRunNotFound(t *testing.T) {
	_, err := Run(t.Context(), time.Second, "this-command-does-not-exist-42")
	if !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("err = %v, want exec.ErrNotFound", err)
	}
}

func TestAvailable(t *testing.T) {
	requireUnix(t)
	got := Available("sh", "this-command-does-not-exist-42")
	if !got["sh"] || got["this-command-does-not-exist-42"] {
		t.Errorf("got %v", got)
	}
}

func TestRunCLI(t *testing.T) {
	requireUnix(t)
	var stdout, stderr strings.Builder
	if code := run(t.Context(), []string{"--", "echo", "hi"}, &stdout, &stderr); code != 0 || stdout.String() != "hi\n" {
		t.Errorf("echo: %d %q", code, stdout.String())
	}
	if code := run(t.Context(), []string{"sh", "-c", "exit 4"}, &stdout, &stderr); code != 4 {
		t.Errorf("exit 4: code %d", code)
	}
	if code := run(t.Context(), []string{"this-command-does-not-exist-42"}, &stdout, &stderr); code != 1 {
		t.Errorf("not found: code %d", code)
	}
	stdout.Reset()
	if code := run(t.Context(), nil, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "kubectl") {
		t.Errorf("no args: %d %q", code, stdout.String())
	}
}
