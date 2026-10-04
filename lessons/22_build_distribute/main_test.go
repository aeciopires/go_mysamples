package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
)

func TestReadInfo(t *testing.T) {
	fake := func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abc123"},
			{Key: "vcs.modified", Value: "true"},
			{Key: "GOARCH", Value: "amd64"},
		}}, true
	}
	info := ReadInfo(fake)
	if info.Revision != "abc123" || !info.Modified || info.Version != "dev" || info.OS != runtime.GOOS {
		t.Errorf("got %+v", info)
	}
	none := ReadInfo(func() (*debug.BuildInfo, bool) { return nil, false })
	if none.Revision != "unknown" {
		t.Errorf("got %+v", none)
	}
}

func TestPrint(t *testing.T) {
	var sb strings.Builder
	Print(&sb, Info{Version: "1.0.0", GoVersion: "go1.27.1", OS: "linux", Arch: "arm64", Revision: "r"})
	for _, want := range []string{"version:    1.0.0", "platform:   linux/arm64", "revision:   r (modified: false)"} {
		if !strings.Contains(sb.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, sb.String())
		}
	}
}

// TestLdflagsVersion builds the real binary with -ldflags -X and runs it,
// proving the injection works end to end. Skipped with `go test -short`.
func TestLdflagsVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a binary; skipped in -short mode")
	}
	bin := filepath.Join(t.TempDir(), "app")
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", "-s -w -X main.version=9.8.7", "-o", bin, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	out, err := exec.CommandContext(t.Context(), bin).Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "version:    9.8.7") {
		t.Errorf("version not injected:\n%s", out)
	}
}
