package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeFile is a helper that creates a file inside a temporary directory.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfigFromTestdata(t *testing.T) {
	// Files under testdata/ are ignored by the go tool but available to tests.
	cfg, err := LoadConfig(filepath.Join("testdata", "app.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "billing-api" || cfg.Replicas != 2 || !slices.Equal(cfg.Ports, []int{8080, 9090}) || cfg.Tags["CostCenter"] != "1234" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoadConfigDefaultsAndErrors(t *testing.T) {
	dir := t.TempDir()
	cfg, err := LoadConfig(writeFile(t, dir, "min.yaml", "name: web\n"))
	if err != nil || cfg.Environment != "dev" || cfg.Replicas != 1 {
		t.Errorf("defaults not applied: %+v, %v", cfg, err)
	}

	tests := map[string]string{
		"no name":    "replicas: 2\n",
		"bad env":    "name: web\nenvironment: qa\n",
		"bad yaml":   "name: [unclosed\n",
		"wrong type": "name: web\nreplicas: many\n",
	}
	for name, content := range tests {
		if _, err := LoadConfig(writeFile(t, dir, name+".yaml", content)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if _, err := LoadConfig(filepath.Join(dir, "missing.yaml")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing file: %v", err)
	}
}

func TestToJSON(t *testing.T) {
	out, err := ToJSON(Config{Name: "web", Environment: "dev", Replicas: 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "ports") || !strings.Contains(out, `"name": "web"`) {
		t.Errorf("unexpected JSON:\n%s", out)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.json")
	if err := WriteFileAtomic(path, []byte("v1"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(path, []byte("v2"), 0o640); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	info, _ := os.Stat(path)
	if string(data) != "v2" || info.Mode().Perm() != 0o640 {
		t.Errorf("content %q, mode %v", data, info.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}
	if err := WriteFileAtomic(filepath.Join(path, "x", "y"), nil, 0o600); err == nil {
		t.Error("expected an error for a missing directory")
	}
}

func TestFindLargeFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "small.log", "x")
	writeFile(t, dir, "big.log", strings.Repeat("x", 100))
	writeFile(t, dir, "nested/huge.log", strings.Repeat("x", 200))
	got, err := FindLargeFiles(dir, 50)
	want := []string{"big.log", filepath.Join("nested", "huge.log")}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
	if _, err := FindLargeFiles(filepath.Join(dir, "missing"), 1); err == nil {
		t.Error("expected an error for a missing root")
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.bin", strings.Repeat("x", 10))
	tests := []struct {
		args     []string
		wantCode int
		wantOut  string
	}{
		{[]string{filepath.Join("testdata", "app.yaml")}, 0, `"name": "billing-api"`},
		{[]string{"-scan", dir, "-min-size", "5"}, 0, "a.bin"},
		{[]string{"-scan", filepath.Join(dir, "nope")}, 1, ""},
		{[]string{filepath.Join(dir, "nope.yaml")}, 1, ""},
		{[]string{}, 2, ""},
		{[]string{"-bogus"}, 2, ""},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		if code := run(tt.args, &stdout, &stderr); code != tt.wantCode || !strings.Contains(stdout.String(), tt.wantOut) {
			t.Errorf("run(%v) = %d, stdout %q, stderr %q", tt.args, code, stdout.String(), stderr.String())
		}
	}
}
